package campus

import (
	"net/http"
	"strings"
	"time"
)

func (s *Server) listRoles(w http.ResponseWriter, r *http.Request) error {
	school := s.schoolFromRequest(r)
	if !s.isAcademic(r.Context(), school, actor(r).ID) {
		return deny()
	}
	rows, err := s.DB.Query(r.Context(), `SELECT r.user_id,u.email,u.name,r.role,r.active,COALESCE(tp.teacher_no,''),COALESCE(d.name,''),u.seen_at FROM campus_roles r JOIN campus_users u ON u.id=r.user_id LEFT JOIN campus_teacher_profiles tp ON tp.user_id=r.user_id LEFT JOIN campus_departments d ON d.id=tp.department_id WHERE r.school_id=$1 ORDER BY u.name,r.role`, school)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, email, name, role, teacherNo, departmentName string
		var active bool
		var seenAt time.Time
		if err = rows.Scan(&id, &email, &name, &role, &active, &teacherNo, &departmentName, &seenAt); err != nil {
			return err
		}
		out = append(out, map[string]any{"user_id": id, "email": email, "name": name, "role": role, "active": active, "teacher_no": teacherNo, "department_name": departmentName, "seen_at": seenAt})
	}
	success(w, out)
	return rows.Err()
}
func (s *Server) grantRole(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		SchoolID string `json:"school_id"`
		UserID   string `json:"user_id"`
		Role     string `json:"role"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	a := actor(r)
	if !s.isAcademic(r.Context(), in.SchoolID, a.ID) {
		return deny()
	}
	if !RoleValid(in.Role) {
		return bad("身份无效")
	}
	var exists bool
	if err := s.DB.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM campus_users WHERE id=$1)`, in.UserID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return bad("目标账号需要先登录一次校园入口")
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	if _, err = tx.Exec(r.Context(), `INSERT INTO campus_roles(school_id,user_id,role,created_by) VALUES($1,$2,$3,$4) ON CONFLICT(school_id,user_id,role) DO UPDATE SET active=true,created_by=EXCLUDED.created_by`, in.SchoolID, in.UserID, in.Role, a.ID); err != nil {
		return err
	}
	if err = txAudit(r.Context(), tx, a, "role.grant", in.UserID, map[string]string{"school_id": in.SchoolID, "role": in.Role}); err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	success(w, map[string]bool{"granted": true})
	return nil
}
func (s *Server) revokeRole(w http.ResponseWriter, r *http.Request) error {
	school := s.schoolFromRequest(r)
	a := actor(r)
	if !s.isAcademic(r.Context(), school, a.ID) {
		return deny()
	}
	role := r.PathValue("role")
	user := r.PathValue("user")
	if !RoleValid(role) {
		return bad("身份无效")
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	if _, err = tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtext($1))`, school); err != nil {
		return err
	}
	if role == "academic" {
		var count int
		if err = tx.QueryRow(r.Context(), `SELECT count(*) FROM campus_roles WHERE school_id=$1 AND role='academic' AND active AND user_id<>$2`, school, user).Scan(&count); err != nil {
			return err
		}
		if count == 0 {
			return conflict("不能撤销最后一名教务管理员")
		}
	}
	if _, err = tx.Exec(r.Context(), `UPDATE campus_roles SET active=false WHERE school_id=$1 AND user_id=$2 AND role=$3`, school, user, role); err != nil {
		return err
	}
	if err = txAudit(r.Context(), tx, a, "role.revoke", user, map[string]string{"school_id": school, "role": role}); err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	success(w, map[string]bool{"revoked": true})
	return nil
}

type Class struct {
	ID             string `json:"id"`
	SchoolID       string `json:"school_id"`
	Name           string `json:"name"`
	Major          string `json:"major"`
	AdmissionYear  int    `json:"admission_year"`
	ProgramVersion string `json:"program_version"`
	DepartmentID   string `json:"department_id"`
	MajorID        string `json:"major_id"`
	StudentCount   int    `json:"student_count"`
}

func (s *Server) listClasses(w http.ResponseWriter, r *http.Request) error {
	school := s.schoolFromRequest(r)
	a := actor(r)
	if !s.isAcademic(r.Context(), school, a.ID) && !s.hasRole(r.Context(), school, a.ID, "teacher") {
		return deny()
	}
	rows, err := s.DB.Query(r.Context(), `SELECT c.id,c.school_id,c.name,c.major,c.admission_year,c.program_version,COALESCE(c.department_id,''),COALESCE(c.major_id,''),(SELECT count(*) FROM campus_profiles p WHERE p.class_id=c.id) FROM campus_classes c WHERE c.school_id=$1 ORDER BY c.admission_year DESC,c.name`, school)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []Class{}
	for rows.Next() {
		var v Class
		if err = rows.Scan(&v.ID, &v.SchoolID, &v.Name, &v.Major, &v.AdmissionYear, &v.ProgramVersion, &v.DepartmentID, &v.MajorID, &v.StudentCount); err != nil {
			return err
		}
		out = append(out, v)
	}
	success(w, out)
	return rows.Err()
}
func (s *Server) createClass(w http.ResponseWriter, r *http.Request) error {
	var in Class
	if err := readJSON(r, &in); err != nil {
		return err
	}
	a := actor(r)
	if !s.isAcademic(r.Context(), in.SchoolID, a.ID) {
		return deny()
	}
	if !required(in.Name, 100) || !required(in.Major, 100) || !required(in.ProgramVersion, 100) || in.AdmissionYear < 2000 || in.AdmissionYear > 2100 {
		return bad("请完整填写班级、专业、入学年份和培养方案版本")
	}
	in.ID = ID()
	_, err := s.DB.Exec(r.Context(), `INSERT INTO campus_classes(id,school_id,name,major,admission_year,program_version) VALUES($1,$2,$3,$4,$5,$6)`, in.ID, in.SchoolID, strings.TrimSpace(in.Name), strings.TrimSpace(in.Major), in.AdmissionYear, strings.TrimSpace(in.ProgramVersion))
	if err != nil {
		return conflict("创建班级失败，请检查是否已有同名同年级班级")
	}
	if err = s.auditEvent(r.Context(), a, "class.create", in.ID, map[string]string{"school_id": in.SchoolID}); err != nil {
		return err
	}
	success(w, in)
	return nil
}
