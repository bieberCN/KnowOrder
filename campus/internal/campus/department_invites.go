package campus

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type DepartmentInvite struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	ClassIDs  []string  `json:"class_ids"`
	MaxUses   int       `json:"max_uses"`
	Uses      int       `json:"uses"`
	ExpiresAt time.Time `json:"expires_at"`
	Revoked   bool      `json:"revoked"`
	CreatedAt time.Time `json:"created_at"`
}

func dedupeStrings(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, v := range in {
		v = strings.TrimSpace(v)
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func containsString(list []string, v string) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

// createDepartmentInvite issues a department-level invitation token;
// academic admins of the department's school only. class_ids is optional:
// when empty, the invite is not restricted to a class range.
func (s *Server) createDepartmentInvite(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	d, err := s.getDepartment(r.Context(), r.PathValue("department"))
	if err != nil {
		return err
	}
	if !s.isAcademic(r.Context(), d.SchoolID, a.ID) {
		return deny()
	}
	var in struct {
		ClassIDs  []string `json:"class_ids"`
		ValidDays int      `json:"valid_days"`
		MaxUses   int      `json:"max_uses"`
	}
	if err = readJSON(r, &in); err != nil {
		return err
	}
	if in.ValidDays < 1 || in.ValidDays > 30 || in.MaxUses < 1 || in.MaxUses > 1000 {
		return bad("邀请有效期须为 1–30 天，使用次数须为 1–1000")
	}
	classIDs := dedupeStrings(in.ClassIDs)
	for _, cid := range classIDs {
		var classSchool, classDepartment string
		if err = s.DB.QueryRow(r.Context(), `SELECT school_id,COALESCE(department_id,'') FROM campus_classes WHERE id=$1`, cid).Scan(&classSchool, &classDepartment); err == pgx.ErrNoRows {
			return bad("班级不存在，请检查 class_ids")
		} else if err != nil {
			return err
		}
		if classSchool != d.SchoolID {
			return bad("班级不属于该院系所在学校")
		}
		if classDepartment != "" && classDepartment != d.ID {
			return bad("班级不属于该院系")
		}
	}
	token, hash := Token()
	id := ID()
	expires := time.Now().UTC().Add(time.Duration(in.ValidDays) * 24 * time.Hour)
	classJSON, _ := json.Marshal(classIDs)
	_, err = s.DB.Exec(r.Context(), `INSERT INTO campus_invites(id,type,department_id,token_hash,email,require_approval,max_uses,expires_at,created_by,class_ids) VALUES($1,'department',$2,$3,'',false,$4,$5,$6,$7)`, id, d.ID, hash, in.MaxUses, expires, a.ID, string(classJSON))
	if err != nil {
		return err
	}
	if err = s.auditEvent(r.Context(), a, "invite.create", id, map[string]any{"school_id": d.SchoolID, "department_id": d.ID, "class_ids": classIDs, "max_uses": in.MaxUses}); err != nil {
		return err
	}
	success(w, map[string]any{"id": id, "token": token, "join_path": "/platform/campus/onboard?invite=" + token, "expires_at": expires, "class_ids": classIDs})
	return nil
}

// listDepartmentInvites lists department invitations; academic admins only.
func (s *Server) listDepartmentInvites(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	d, err := s.getDepartment(r.Context(), r.PathValue("department"))
	if err != nil {
		return err
	}
	if !s.isAcademic(r.Context(), d.SchoolID, a.ID) {
		return deny()
	}
	rows, err := s.DB.Query(r.Context(), `SELECT id,type,class_ids,max_uses,uses,expires_at,revoked,created_at FROM campus_invites WHERE department_id=$1 AND type='department' ORDER BY created_at DESC LIMIT 100`, d.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []DepartmentInvite{}
	for rows.Next() {
		var v DepartmentInvite
		if err = rows.Scan(&v.ID, &v.Type, &v.ClassIDs, &v.MaxUses, &v.Uses, &v.ExpiresAt, &v.Revoked, &v.CreatedAt); err != nil {
			return err
		}
		out = append(out, v)
	}
	success(w, out)
	return rows.Err()
}

// joinDepartment handles POST /join with a department invite: the student
// picks a class, which must be within the invite's class range (when set)
// and belong to the invite's department (or be department-unassigned).
// The affiliation is recorded in campus_profiles with the department.
func (s *Server) joinDepartment(w http.ResponseWriter, r *http.Request, a Actor, in joinInput, departmentID, creator string, allowedClasses []string) error {
	d, err := s.getDepartment(r.Context(), departmentID)
	if err != nil {
		return err
	}
	if !s.isAcademic(r.Context(), d.SchoolID, creator) {
		return bad("邀请已失效，请联系教务管理员")
	}
	if in.ClassID == "" {
		return bad("请选择要加入的班级")
	}
	var classSchool, classDepartment string
	if err = s.DB.QueryRow(r.Context(), `SELECT school_id,COALESCE(department_id,'') FROM campus_classes WHERE id=$1`, in.ClassID).Scan(&classSchool, &classDepartment); err == pgx.ErrNoRows {
		return bad("所选班级不存在")
	} else if err != nil {
		return err
	}
	if classSchool != d.SchoolID {
		return bad("所选班级不属于该院系所在学校")
	}
	if classDepartment != "" && classDepartment != d.ID {
		return bad("所选班级不属于该院系")
	}
	if len(allowedClasses) > 0 && !containsString(allowedClasses, in.ClassID) {
		return bad("所选班级不在邀请允许范围内")
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	var inv DepartmentInvite
	var email string
	err = tx.QueryRow(r.Context(), `SELECT id,class_ids,max_uses,uses,expires_at,revoked,email FROM campus_invites WHERE token_hash=$1 AND type='department' FOR UPDATE`, HashToken(in.Token)).Scan(&inv.ID, &inv.ClassIDs, &inv.MaxUses, &inv.Uses, &inv.ExpiresAt, &inv.Revoked, &email)
	if err == pgx.ErrNoRows {
		return bad("邀请不存在或已失效")
	}
	if err != nil {
		return err
	}
	if inv.Revoked || !inv.ExpiresAt.After(time.Now()) || (email != "" && !strings.EqualFold(email, a.Email)) {
		return bad("邀请已失效或与当前账号不匹配")
	}
	if inv.Uses >= inv.MaxUses {
		return conflict("邀请使用次数已达上限")
	}
	var suspended bool
	if err = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM campus_roles WHERE school_id=$1 AND user_id=$2 AND role='student' AND NOT active)`, d.SchoolID, a.ID).Scan(&suspended); err != nil {
		return err
	}
	if suspended {
		return deny()
	}
	var existingNo, existingClass, existingDepartment string
	err = tx.QueryRow(r.Context(), `SELECT student_no,COALESCE(class_id,''),COALESCE(department_id,'') FROM campus_profiles WHERE school_id=$1 AND user_id=$2 FOR UPDATE`, d.SchoolID, a.ID).Scan(&existingNo, &existingClass, &existingDepartment)
	if err == nil {
		if existingNo == strings.TrimSpace(in.StudentNo) && existingClass == in.ClassID && (existingDepartment == "" || existingDepartment == d.ID) {
			success(w, map[string]string{"school_id": d.SchoolID, "department_id": d.ID, "class_id": in.ClassID, "status": "active"})
			return nil
		}
		return conflict("该学生已有不同学号或班级的学籍绑定，请教务核实")
	}
	if err != pgx.ErrNoRows {
		return err
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO campus_profiles(school_id,user_id,student_no,class_id,department_id) VALUES($1,$2,$3,$4,$5)`, d.SchoolID, a.ID, strings.TrimSpace(in.StudentNo), in.ClassID, d.ID)
	if err != nil {
		return conflict("该学号已绑定其他账号，请核实")
	}
	if _, err = tx.Exec(r.Context(), `INSERT INTO campus_roles(school_id,user_id,role,created_by) VALUES($1,$2,'student',$3) ON CONFLICT DO NOTHING`, d.SchoolID, a.ID, creator); err != nil {
		return err
	}
	if _, err = tx.Exec(r.Context(), `UPDATE campus_invites SET uses=uses+1 WHERE id=$1`, inv.ID); err != nil {
		return err
	}
	if err = txAudit(r.Context(), tx, a, "department.join", d.ID, map[string]string{"school_id": d.SchoolID, "class_id": in.ClassID}); err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	success(w, map[string]string{"school_id": d.SchoolID, "department_id": d.ID, "class_id": in.ClassID, "status": "active"})
	return nil
}

// revokeDepartmentInvite revokes a department invitation; academic admins of
// the department's school only.
func (s *Server) revokeDepartmentInvite(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	d, err := s.getDepartment(r.Context(), r.PathValue("department"))
	if err != nil {
		return err
	}
	if !s.isAcademic(r.Context(), d.SchoolID, a.ID) {
		return deny()
	}
	result, err := s.DB.Exec(r.Context(), `UPDATE campus_invites SET revoked=true WHERE id=$1 AND type='department' AND department_id=$2`, r.PathValue("invite"), d.ID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return notFound()
	}
	if err = s.auditEvent(r.Context(), a, "invite.revoke", r.PathValue("invite"), map[string]string{"school_id": d.SchoolID, "department_id": d.ID}); err != nil {
		return err
	}
	success(w, map[string]bool{"revoked": true})
	return nil
}
