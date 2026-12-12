package campus

import (
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type TeacherInvite struct {
	ID             string    `json:"id"`
	DepartmentID   string    `json:"department_id"`
	DepartmentName string    `json:"department_name"`
	MaxUses        int       `json:"max_uses"`
	Uses           int       `json:"uses"`
	ExpiresAt      time.Time `json:"expires_at"`
	Revoked        bool      `json:"revoked"`
	CreatedAt      time.Time `json:"created_at"`
}

// createTeacherInvite issues a teacher onboarding invitation (academic
// admins only). department_id is optional; when set, onboarded teachers land
// in that department, otherwise the teacher picks one at onboarding.
func (s *Server) createTeacherInvite(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	school := s.schoolFromRequest(r)
	if !s.isAcademic(r.Context(), school, a.ID) {
		return deny()
	}
	var in struct {
		DepartmentID string `json:"department_id"`
		ValidDays    int    `json:"valid_days"`
		MaxUses      int    `json:"max_uses"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	if in.ValidDays < 1 || in.ValidDays > 30 || in.MaxUses < 1 || in.MaxUses > 1000 {
		return bad("邀请有效期须为 1–30 天，使用次数须为 1–1000")
	}
	in.DepartmentID = strings.TrimSpace(in.DepartmentID)
	if in.DepartmentID != "" {
		var depSchool string
		if err := s.DB.QueryRow(r.Context(), `SELECT school_id FROM campus_departments WHERE id=$1`, in.DepartmentID).Scan(&depSchool); err == pgx.ErrNoRows {
			return bad("院系不存在，请检查 department_id")
		} else if err != nil {
			return err
		}
		if depSchool != school {
			return bad("院系不属于当前学校")
		}
	}
	token, hash := Token()
	id := ID()
	expires := time.Now().UTC().Add(time.Duration(in.ValidDays) * 24 * time.Hour)
	_, err := s.DB.Exec(r.Context(), `INSERT INTO campus_invites(id,type,department_id,token_hash,email,require_approval,max_uses,expires_at,created_by,class_ids) VALUES($1,'teacher',NULLIF($2,''),$3,'',false,$4,$5,$6,'[]')`, id, in.DepartmentID, hash, in.MaxUses, expires, a.ID)
	if err != nil {
		return err
	}
	if err = s.auditEvent(r.Context(), a, "invite.create", id, map[string]any{"school_id": school, "department_id": in.DepartmentID, "max_uses": in.MaxUses, "kind": "teacher"}); err != nil {
		return err
	}
	success(w, map[string]any{"id": id, "token": token, "join_path": "/platform/campus/onboard?invite=" + token + "&role=teacher", "expires_at": expires, "department_id": in.DepartmentID})
	return nil
}

// listTeacherInvites lists teacher invitations issued by academics of the
// requesting school; academic admins only.
func (s *Server) listTeacherInvites(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	school := s.schoolFromRequest(r)
	if !s.isAcademic(r.Context(), school, a.ID) {
		return deny()
	}
	rows, err := s.DB.Query(r.Context(), `SELECT i.id,COALESCE(i.department_id,''),COALESCE(d.name,''),i.max_uses,i.uses,i.expires_at,i.revoked,i.created_at FROM campus_invites i LEFT JOIN campus_departments d ON d.id=i.department_id WHERE i.type='teacher' AND EXISTS(SELECT 1 FROM campus_roles r WHERE r.user_id=i.created_by AND r.school_id=$1 AND r.role='academic' AND r.active) ORDER BY i.created_at DESC LIMIT 100`, school)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []TeacherInvite{}
	for rows.Next() {
		var v TeacherInvite
		if err = rows.Scan(&v.ID, &v.DepartmentID, &v.DepartmentName, &v.MaxUses, &v.Uses, &v.ExpiresAt, &v.Revoked, &v.CreatedAt); err != nil {
			return err
		}
		out = append(out, v)
	}
	success(w, out)
	return rows.Err()
}

// revokeTeacherInvite revokes a teacher invitation; academic admins only.
func (s *Server) revokeTeacherInvite(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	school := s.schoolFromRequest(r)
	if !s.isAcademic(r.Context(), school, a.ID) {
		return deny()
	}
	result, err := s.DB.Exec(r.Context(), `UPDATE campus_invites SET revoked=true WHERE id=$1 AND type='teacher' AND EXISTS(SELECT 1 FROM campus_roles r WHERE r.user_id=campus_invites.created_by AND r.school_id=$2 AND r.role='academic' AND r.active)`, r.PathValue("invite"), school)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return notFound()
	}
	if err = s.auditEvent(r.Context(), a, "invite.revoke", r.PathValue("invite"), map[string]string{"school_id": school, "kind": "teacher"}); err != nil {
		return err
	}
	success(w, map[string]bool{"revoked": true})
	return nil
}
