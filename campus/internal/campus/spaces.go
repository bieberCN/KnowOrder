package campus

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

// Space maps one campus entity (院系/专业/班级/课程) to one WeKnora
// knowledge base.
type Space struct {
	ID         string    `json:"id"`
	Kind       string    `json:"kind"`
	RefID      string    `json:"ref_id"`
	SchoolID   string    `json:"school_id"`
	Name       string    `json:"name"`
	UpstreamID string    `json:"-"`
	GrantCount int       `json:"grant_count"`
	CreatedAt  time.Time `json:"created_at"`
}

func (s *Server) getSpace(ctx context.Context, id string) (Space, error) {
	var v Space
	err := s.DB.QueryRow(ctx, `SELECT id,kind,ref_id,school_id,name,upstream_id,created_at FROM campus_spaces WHERE id=$1`, id).Scan(&v.ID, &v.Kind, &v.RefID, &v.SchoolID, &v.Name, &v.UpstreamID, &v.CreatedAt)
	if err == pgx.ErrNoRows {
		return v, notFound()
	}
	return v, err
}

// spaceRef resolves kind+ref_id to a school and a display name.
func (s *Server) spaceRef(ctx context.Context, kind, refID string) (school, name string, err error) {
	switch kind {
	case "department":
		err = s.DB.QueryRow(ctx, `SELECT school_id,name FROM campus_departments WHERE id=$1`, refID).Scan(&school, &name)
	case "major":
		err = s.DB.QueryRow(ctx, `SELECT school_id,name FROM campus_majors WHERE id=$1`, refID).Scan(&school, &name)
	case "class":
		err = s.DB.QueryRow(ctx, `SELECT school_id,name FROM campus_classes WHERE id=$1`, refID).Scan(&school, &name)
	case "course":
		err = s.DB.QueryRow(ctx, `SELECT school_id,name FROM campus_courses WHERE id=$1`, refID).Scan(&school, &name)
	default:
		return "", "", bad("空间类型须为 department、major、class 或 course")
	}
	if err == pgx.ErrNoRows {
		return "", "", notFound()
	}
	return school, name, err
}

// createWeKnoraSpace creates the upstream knowledge base and returns its id.
func (s *Server) createWeKnoraSpace(ctx context.Context, name string) (string, error) {
	var upstream struct {
		Success bool `json:"success"`
		Data    struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	err := s.Engine.JSON(ctx, "POST", "/api/v1/knowledge-bases", map[string]any{"name": "湘理-" + name, "type": "document", "indexing_strategy": map[string]bool{"vector_enabled": true, "keyword_enabled": true}}, &upstream)
	if err != nil {
		return "", err
	}
	if !upstream.Success || upstream.Data.ID == "" {
		return "", errors.New("knowledge engine did not create a knowledge base")
	}
	return upstream.Data.ID, nil
}

// ensureSpaceUpstream returns the space mapping for kind+ref_id, creating the
// upstream knowledge base and the campus_spaces row on first use, and
// re-running the native sharing pipeline best-effort on every call.
// Authorization is the caller's responsibility (ensureSpace 校验教务管理员,
// createLibrary 校验授课教师), so the course-material library can land on the
// exact same upstream KB that students already see through native shares.
func (s *Server) ensureSpaceUpstream(ctx context.Context, kind, refID, school, name string, a Actor) (Space, error) {
	var existing Space
	err := s.DB.QueryRow(ctx, `SELECT id,kind,ref_id,school_id,name,upstream_id,created_at FROM campus_spaces WHERE kind=$1 AND ref_id=$2`, kind, refID).Scan(&existing.ID, &existing.Kind, &existing.RefID, &existing.SchoolID, &existing.Name, &existing.UpstreamID, &existing.CreatedAt)
	if err == nil {
		// 原生共享落地（尽力而为，不阻断响应）：确保空间组织 + 共享空间库
		if e := s.syncSpaceUpstream(ctx, existing.ID); e != nil {
			log.Printf("ensureSpaceUpstream native sync for %s failed (best-effort): %v", existing.ID, e)
		}
		return existing, nil
	}
	if err != pgx.ErrNoRows {
		return Space{}, err
	}
	upstreamID, err := s.createWeKnoraSpace(ctx, name)
	if err != nil {
		return Space{}, err
	}
	id := ID()
	_, err = s.DB.Exec(ctx, `INSERT INTO campus_spaces(id,kind,ref_id,school_id,name,upstream_id,created_by) VALUES($1,$2,$3,$4,$5,$6,$7)`, id, kind, refID, school, name, upstreamID, a.ID)
	if err != nil {
		s.Engine.JSON(ctx, "DELETE", "/api/v1/knowledge-bases/"+upstreamID, nil, nil)
		// 并发下另一请求可能已建好同一映射：重查并返回
		var again Space
		if e2 := s.DB.QueryRow(ctx, `SELECT id,kind,ref_id,school_id,name,upstream_id,created_at FROM campus_spaces WHERE kind=$1 AND ref_id=$2`, kind, refID).Scan(&again.ID, &again.Kind, &again.RefID, &again.SchoolID, &again.Name, &again.UpstreamID, &again.CreatedAt); e2 == nil {
			if e := s.syncSpaceUpstream(ctx, again.ID); e != nil {
				log.Printf("ensureSpaceUpstream native sync for %s failed (best-effort): %v", again.ID, e)
			}
			return again, nil
		}
		return Space{}, err
	}
	if err = s.auditEvent(ctx, a, "space.ensure", id, map[string]any{"school_id": school, "kind": kind, "ref_id": refID, "upstream_id": upstreamID}); err != nil {
		return Space{}, err
	}
	if e := s.syncSpaceUpstream(ctx, id); e != nil {
		log.Printf("ensureSpaceUpstream native sync for %s failed (best-effort): %v", id, e)
	}
	return s.getSpace(ctx, id)
}

// ensureSpace creates (idempotently) the knowledge base mapping for one
// campus entity; academic admins only.
func (s *Server) ensureSpace(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	var in struct {
		Kind  string `json:"kind"`
		RefID string `json:"ref_id"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	if in.RefID == "" {
		return bad("请填写 ref_id")
	}
	school, name, err := s.spaceRef(r.Context(), in.Kind, in.RefID)
	if err != nil {
		return err
	}
	if !s.isAcademic(r.Context(), school, a.ID) {
		return deny()
	}
	v, err := s.ensureSpaceUpstream(r.Context(), in.Kind, in.RefID, school, name, a)
	if err != nil {
		return err
	}
	success(w, v)
	return nil
}

// listSpaces lists spaces of a school; academic admins and teachers.
func (s *Server) listSpaces(w http.ResponseWriter, r *http.Request) error {
	school := s.schoolFromRequest(r)
	a := actor(r)
	if !s.isAcademic(r.Context(), school, a.ID) && !s.hasRole(r.Context(), school, a.ID, "teacher") {
		return deny()
	}
	rows, err := s.DB.Query(r.Context(), `SELECT sp.id,sp.kind,sp.ref_id,sp.school_id,sp.name,sp.upstream_id,sp.created_at,(SELECT count(*) FROM campus_space_grants g WHERE g.space_id=sp.id) FROM campus_spaces sp WHERE sp.school_id=$1 ORDER BY sp.kind,sp.name`, school)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []Space{}
	for rows.Next() {
		var v Space
		if err = rows.Scan(&v.ID, &v.Kind, &v.RefID, &v.SchoolID, &v.Name, &v.UpstreamID, &v.CreatedAt, &v.GrantCount); err != nil {
			return err
		}
		out = append(out, v)
	}
	success(w, out)
	return rows.Err()
}

// grantSpace records campus-level authorization for one user on a space and
// best-effort shares the upstream knowledge base when the space has an
// upstream organization (WeKnora 仅支持按组织共享；无组织时降级为仅 campus
// 层授权记录).
func (s *Server) grantSpace(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	sp, err := s.getSpace(r.Context(), r.PathValue("space"))
	if err != nil {
		return err
	}
	if !s.isAcademic(r.Context(), sp.SchoolID, a.ID) {
		return deny()
	}
	var in struct {
		UserID string `json:"user_id"`
		Role   string `json:"role"`
	}
	if err = readJSON(r, &in); err != nil {
		return err
	}
	if in.UserID == "" {
		return bad("请填写要授权的用户")
	}
	if in.Role == "" {
		in.Role = "member"
	}
	if in.Role != "admin" && in.Role != "member" {
		return bad("授权角色须为 admin 或 member")
	}
	var exists bool
	if err = s.DB.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM campus_users WHERE id=$1)`, in.UserID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return bad("目标账号需要先登录一次校园入口")
	}
	if _, err = s.DB.Exec(r.Context(), `INSERT INTO campus_space_grants(space_id,user_id,role,created_by) VALUES($1,$2,$3,$4) ON CONFLICT(space_id,user_id) DO UPDATE SET role=EXCLUDED.role,created_by=EXCLUDED.created_by,created_at=now()`, sp.ID, in.UserID, in.Role, a.ID); err != nil {
		return err
	}
	// 尽力调用 WeKnora 原生共享接口：仅当该空间已关联上游组织时可用；
	// 否则仅记录 campus 层授权（降级）。
	var upstreamOrg string
	if err = s.DB.QueryRow(r.Context(), `SELECT upstream_org_id FROM campus_spaces WHERE id=$1`, sp.ID).Scan(&upstreamOrg); err != nil {
		return err
	}
	if upstreamOrg != "" {
		var share struct {
			Success bool `json:"success"`
		}
		if e := s.Engine.JSON(r.Context(), "POST", "/api/v1/knowledge-bases/"+sp.UpstreamID+"/shares", map[string]string{"organization_id": upstreamOrg, "permission": "viewer"}, &share); e != nil {
			log.Printf("space native share failed for %s: %v", sp.ID, e)
		}
	}
	if err = s.auditEvent(r.Context(), a, "space.grant", sp.ID, map[string]any{"school_id": sp.SchoolID, "user_id": in.UserID, "role": in.Role, "native_shared": upstreamOrg != ""}); err != nil {
		return err
	}
	success(w, map[string]any{"space_id": sp.ID, "user_id": in.UserID, "role": in.Role, "native_shared": upstreamOrg != ""})
	return nil
}
