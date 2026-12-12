package campus

import (
	"github.com/jackc/pgx/v5"
	"net/http"
	"strings"
	"time"
)

type Invite struct {
	ID              string    `json:"id"`
	Email           string    `json:"email"`
	RequireApproval bool      `json:"require_approval"`
	MaxUses         int       `json:"max_uses"`
	Uses            int       `json:"uses"`
	ExpiresAt       time.Time `json:"expires_at"`
	Revoked         bool      `json:"revoked"`
}

func (s *Server) createInvite(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	c, err := s.getCourse(r.Context(), r.PathValue("course"), a.ID)
	if err != nil {
		return err
	}
	if !c.Active || !s.canManageCourse(r.Context(), c, a.ID) {
		return deny()
	}
	var in struct {
		Email           string `json:"email"`
		ValidDays       int    `json:"valid_days"`
		MaxUses         int    `json:"max_uses"`
		RequireApproval bool   `json:"require_approval"`
	}
	if err = readJSON(r, &in); err != nil {
		return err
	}
	if in.ValidDays < 1 || in.ValidDays > 30 || in.MaxUses < 1 || in.MaxUses > 1000 {
		return bad("邀请有效期须为 1–30 天，使用次数须为 1–1000")
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if len(email) > 254 || (email != "" && !strings.Contains(email, "@")) {
		return bad("绑定邮箱格式不正确")
	}
	token, hash := Token()
	id := ID()
	expires := time.Now().UTC().Add(time.Duration(in.ValidDays) * 24 * time.Hour)
	_, err = s.DB.Exec(r.Context(), `INSERT INTO campus_invites(id,course_id,token_hash,email,require_approval,max_uses,expires_at,created_by) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, id, c.ID, hash, email, in.RequireApproval, in.MaxUses, expires, a.ID)
	if err != nil {
		return err
	}
	if err = s.auditEvent(r.Context(), a, "invite.create", id, map[string]any{"school_id": c.SchoolID, "course_id": c.ID, "max_uses": in.MaxUses}); err != nil {
		return err
	}
	success(w, map[string]any{"id": id, "token": token, "join_path": "/platform/campus?invite=" + token, "expires_at": expires})
	return nil
}
func (s *Server) listInvites(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	c, err := s.getCourse(r.Context(), r.PathValue("course"), a.ID)
	if err != nil {
		return err
	}
	if !s.canManageCourse(r.Context(), c, a.ID) {
		return deny()
	}
	rows, err := s.DB.Query(r.Context(), `SELECT id,email,require_approval,max_uses,uses,expires_at,revoked FROM campus_invites WHERE course_id=$1 ORDER BY created_at DESC LIMIT 100`, c.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []Invite{}
	for rows.Next() {
		var v Invite
		if err = rows.Scan(&v.ID, &v.Email, &v.RequireApproval, &v.MaxUses, &v.Uses, &v.ExpiresAt, &v.Revoked); err != nil {
			return err
		}
		out = append(out, v)
	}
	success(w, out)
	return rows.Err()
}
func (s *Server) revokeInvite(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	c, err := s.getCourse(r.Context(), r.PathValue("course"), a.ID)
	if err != nil {
		return err
	}
	if !s.canManageCourse(r.Context(), c, a.ID) {
		return deny()
	}
	result, err := s.DB.Exec(r.Context(), `UPDATE campus_invites SET revoked=true WHERE id=$1 AND course_id=$2`, r.PathValue("invite"), c.ID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return notFound()
	}
	if err = s.auditEvent(r.Context(), a, "invite.revoke", r.PathValue("invite"), map[string]string{"school_id": c.SchoolID, "course_id": c.ID}); err != nil {
		return err
	}
	success(w, map[string]bool{"revoked": true})
	return nil
}

type joinInput struct {
	Token     string `json:"token"`
	StudentNo string `json:"student_no"`
	RealName  string `json:"real_name"`
	ClassID   string `json:"class_id"`
}

// join dispatches on the invite type: 'course' keeps the original flow,
// 'department' lets a student pick a class within the invite's allowed range.
func (s *Server) join(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	var in joinInput
	if err := readJSON(r, &in); err != nil {
		return err
	}
	if len(in.Token) != 43 || !required(in.StudentNo, 40) || !required(in.RealName, 80) {
		return bad("请填写有效邀请、学号和姓名")
	}
	var inviteType, previewCourse, previewDepartment, previewCreator string
	var classIDs []string
	if err := s.DB.QueryRow(r.Context(), `SELECT type,COALESCE(course_id,''),COALESCE(department_id,''),created_by,class_ids FROM campus_invites WHERE token_hash=$1`, HashToken(in.Token)).Scan(&inviteType, &previewCourse, &previewDepartment, &previewCreator, &classIDs); err != nil {
		return bad("邀请不存在或已失效")
	}
	if inviteType == "department" {
		return s.joinDepartment(w, r, a, in, previewDepartment, previewCreator, classIDs)
	}
	return s.joinCourse(w, r, a, in, previewCourse, previewCreator)
}
func (s *Server) joinCourse(w http.ResponseWriter, r *http.Request, a Actor, in joinInput, previewCourse, previewCreator string) error {
	c, err := s.getCourse(r.Context(), previewCourse, a.ID)
	if err != nil {
		return err
	}
	if !c.Active || !s.canManageCourse(r.Context(), c, previewCreator) {
		return bad("邀请已失效，请联系任课教师")
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	var inv Invite
	var courseID, creator string
	err = tx.QueryRow(r.Context(), `SELECT id,course_id,email,require_approval,max_uses,uses,expires_at,revoked,created_by FROM campus_invites WHERE token_hash=$1 FOR UPDATE`, HashToken(in.Token)).Scan(&inv.ID, &courseID, &inv.Email, &inv.RequireApproval, &inv.MaxUses, &inv.Uses, &inv.ExpiresAt, &inv.Revoked, &creator)
	if err == pgx.ErrNoRows {
		return bad("邀请不存在或已失效")
	}
	if err != nil {
		return err
	}
	if inv.Revoked || !inv.ExpiresAt.After(time.Now()) || (inv.Email != "" && !strings.EqualFold(inv.Email, a.Email)) {
		return bad("邀请已失效或与当前账号不匹配")
	}
	var status string
	err = tx.QueryRow(r.Context(), `SELECT status FROM campus_enrollments WHERE course_id=$1 AND student_id=$2`, c.ID, a.ID).Scan(&status)
	if err == nil {
		if status == "active" || status == "pending" {
			success(w, map[string]string{"course_id": c.ID, "status": status})
			return nil
		}
		return deny()
	}
	if err != pgx.ErrNoRows {
		return err
	}
	if inv.Uses >= inv.MaxUses {
		return conflict("邀请使用次数已达上限")
	}
	var suspended bool
	if err = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM campus_roles WHERE school_id=$1 AND user_id=$2 AND role='student' AND NOT active)`, c.SchoolID, a.ID).Scan(&suspended); err != nil {
		return err
	}
	if suspended {
		return deny()
	}
	status = "active"
	if inv.RequireApproval {
		status = "pending"
	}
	if status == "active" {
		if err = applyEnrollmentProfile(r.Context(), tx, c, a.ID, strings.TrimSpace(in.StudentNo)); err != nil {
			return err
		}
	}
	if _, err = tx.Exec(r.Context(), `INSERT INTO campus_roles(school_id,user_id,role,created_by) VALUES($1,$2,'student',$3) ON CONFLICT DO NOTHING`, c.SchoolID, a.ID, creator); err != nil {
		return err
	}
	if _, err = tx.Exec(r.Context(), `INSERT INTO campus_enrollments(course_id,student_id,student_no,real_name,status) VALUES($1,$2,$3,$4,$5)`, c.ID, a.ID, strings.TrimSpace(in.StudentNo), strings.TrimSpace(in.RealName), status); err != nil {
		return conflict("加入申请已存在，请刷新查看")
	}
	if _, err = tx.Exec(r.Context(), `UPDATE campus_invites SET uses=uses+1 WHERE id=$1`, inv.ID); err != nil {
		return err
	}
	if err = txAudit(r.Context(), tx, a, "enrollment.request", c.ID, map[string]string{"school_id": c.SchoolID, "status": status}); err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	success(w, map[string]string{"course_id": c.ID, "status": status})
	return nil
}
