package campus

import (
	"context"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
)

type Department struct {
	ID         string `json:"id"`
	SchoolID   string `json:"school_id"`
	Name       string `json:"name"`
	Code       string `json:"code"`
	MajorCount int    `json:"major_count"`
	ClassCount int    `json:"class_count"`
}

type Major struct {
	ID           string `json:"id"`
	SchoolID     string `json:"school_id"`
	DepartmentID string `json:"department_id"`
	Name         string `json:"name"`
	Code         string `json:"code"`
}

func (s *Server) getDepartment(ctx context.Context, id string) (Department, error) {
	var d Department
	err := s.DB.QueryRow(ctx, `SELECT id,school_id,name,code FROM campus_departments WHERE id=$1`, id).Scan(&d.ID, &d.SchoolID, &d.Name, &d.Code)
	if err == pgx.ErrNoRows {
		return d, notFound()
	}
	return d, err
}

// listDepartments lists departments of a school; accessible to academic admins and teachers.
func (s *Server) listDepartments(w http.ResponseWriter, r *http.Request) error {
	school := s.schoolFromRequest(r)
	a := actor(r)
	if !s.isAcademic(r.Context(), school, a.ID) && !s.hasRole(r.Context(), school, a.ID, "teacher") {
		return deny()
	}
	rows, err := s.DB.Query(r.Context(), `SELECT d.id,d.school_id,d.name,d.code,(SELECT count(*) FROM campus_majors m WHERE m.department_id=d.id),(SELECT count(*) FROM campus_classes c WHERE c.department_id=d.id) FROM campus_departments d WHERE d.school_id=$1 ORDER BY d.name`, school)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []Department{}
	for rows.Next() {
		var v Department
		if err = rows.Scan(&v.ID, &v.SchoolID, &v.Name, &v.Code, &v.MajorCount, &v.ClassCount); err != nil {
			return err
		}
		out = append(out, v)
	}
	success(w, out)
	return rows.Err()
}

// createDepartment creates a department; academic admins only.
func (s *Server) createDepartment(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		SchoolID string `json:"school_id"`
		Name     string `json:"name"`
		Code     string `json:"code"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	a := actor(r)
	if !s.isAcademic(r.Context(), in.SchoolID, a.ID) {
		return deny()
	}
	if !required(in.Name, 100) || !required(in.Code, 32) {
		return bad("请填写院系名称与编码")
	}
	d := Department{ID: ID(), SchoolID: in.SchoolID, Name: strings.TrimSpace(in.Name), Code: strings.TrimSpace(in.Code)}
	_, err := s.DB.Exec(r.Context(), `INSERT INTO campus_departments(id,school_id,name,code,created_by) VALUES($1,$2,$3,$4,$5)`, d.ID, d.SchoolID, d.Name, d.Code, a.ID)
	if err != nil {
		return conflict("院系名称或编码已存在")
	}
	if err = s.auditEvent(r.Context(), a, "department.create", d.ID, map[string]string{"school_id": d.SchoolID, "name": d.Name, "code": d.Code}); err != nil {
		return err
	}
	success(w, d)
	return nil
}

// listMajors lists majors of a school, optionally filtered by department;
// accessible to academic admins and teachers.
func (s *Server) listMajors(w http.ResponseWriter, r *http.Request) error {
	school := s.schoolFromRequest(r)
	a := actor(r)
	if !s.isAcademic(r.Context(), school, a.ID) && !s.hasRole(r.Context(), school, a.ID, "teacher") {
		return deny()
	}
	department := strings.TrimSpace(r.URL.Query().Get("department_id"))
	rows, err := s.DB.Query(r.Context(), `SELECT m.id,m.school_id,m.department_id,m.name,m.code FROM campus_majors m WHERE m.school_id=$1 AND ($2='' OR m.department_id=$2) ORDER BY m.department_id,m.name`, school, department)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []Major{}
	for rows.Next() {
		var v Major
		if err = rows.Scan(&v.ID, &v.SchoolID, &v.DepartmentID, &v.Name, &v.Code); err != nil {
			return err
		}
		out = append(out, v)
	}
	success(w, out)
	return rows.Err()
}

// createMajor creates a major under a department; academic admins only.
func (s *Server) createMajor(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		SchoolID     string `json:"school_id"`
		DepartmentID string `json:"department_id"`
		Name         string `json:"name"`
		Code         string `json:"code"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	a := actor(r)
	if !s.isAcademic(r.Context(), in.SchoolID, a.ID) {
		return deny()
	}
	if !required(in.Name, 100) || !required(in.Code, 32) || in.DepartmentID == "" {
		return bad("请填写专业名称、编码与所属院系")
	}
	var depSchool string
	if err := s.DB.QueryRow(r.Context(), `SELECT school_id FROM campus_departments WHERE id=$1`, in.DepartmentID).Scan(&depSchool); err == pgx.ErrNoRows {
		return bad("院系不存在")
	} else if err != nil {
		return err
	}
	if depSchool != in.SchoolID {
		return bad("院系不属于当前学校")
	}
	m := Major{ID: ID(), SchoolID: in.SchoolID, DepartmentID: in.DepartmentID, Name: strings.TrimSpace(in.Name), Code: strings.TrimSpace(in.Code)}
	_, err := s.DB.Exec(r.Context(), `INSERT INTO campus_majors(id,school_id,department_id,name,code,created_by) VALUES($1,$2,$3,$4,$5,$6)`, m.ID, m.SchoolID, m.DepartmentID, m.Name, m.Code, a.ID)
	if err != nil {
		return conflict("专业名称或编码已存在")
	}
	if err = s.auditEvent(r.Context(), a, "major.create", m.ID, map[string]string{"school_id": m.SchoolID, "department_id": m.DepartmentID, "name": m.Name, "code": m.Code}); err != nil {
		return err
	}
	success(w, m)
	return nil
}

// updateDepartment renames a department or changes its code; academic only.
func (s *Server) updateDepartment(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	d, err := s.getDepartment(r.Context(), r.PathValue("department"))
	if err != nil {
		return err
	}
	if !s.isAcademic(r.Context(), d.SchoolID, a.ID) {
		return deny()
	}
	var in struct {
		Name string `json:"name"`
		Code string `json:"code"`
	}
	if err = readJSON(r, &in); err != nil {
		return err
	}
	if in.Name == "" && in.Code == "" {
		return bad("请填写要修改的院系名称或编码")
	}
	if in.Name != "" && !required(in.Name, 100) {
		return bad("院系名称无效")
	}
	if in.Code != "" && !required(in.Code, 32) {
		return bad("院系编码无效")
	}
	name, code := d.Name, d.Code
	if in.Name != "" {
		name = strings.TrimSpace(in.Name)
	}
	if in.Code != "" {
		code = strings.TrimSpace(in.Code)
	}
	if _, err = s.DB.Exec(r.Context(), `UPDATE campus_departments SET name=$1,code=$2 WHERE id=$3`, name, code, d.ID); err != nil {
		return conflict("院系名称或编码已存在")
	}
	if err = s.auditEvent(r.Context(), a, "department.update", d.ID, map[string]string{"school_id": d.SchoolID, "name": name, "code": code}); err != nil {
		return err
	}
	v, err := s.getDepartment(r.Context(), d.ID)
	if err != nil {
		return err
	}
	success(w, v)
	return nil
}

// deleteDepartment removes a department only when it has no majors or
// classes; academic only.
func (s *Server) deleteDepartment(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	d, err := s.getDepartment(r.Context(), r.PathValue("department"))
	if err != nil {
		return err
	}
	if !s.isAcademic(r.Context(), d.SchoolID, a.ID) {
		return deny()
	}
	var majors, classes int
	if err = s.DB.QueryRow(r.Context(), `SELECT (SELECT count(*) FROM campus_majors WHERE department_id=$1),(SELECT count(*) FROM campus_classes WHERE department_id=$1)`, d.ID).Scan(&majors, &classes); err != nil {
		return err
	}
	if majors > 0 || classes > 0 {
		return conflict("请先移除该院系下的专业与班级，再删除院系")
	}
	result, err := s.DB.Exec(r.Context(), `DELETE FROM campus_departments WHERE id=$1`, d.ID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return notFound()
	}
	if err = s.auditEvent(r.Context(), a, "department.delete", d.ID, map[string]string{"school_id": d.SchoolID, "name": d.Name}); err != nil {
		return err
	}
	success(w, map[string]bool{"deleted": true})
	return nil
}

// updateMajor renames a major or changes its code; academic only.
func (s *Server) updateMajor(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	var m Major
	err := s.DB.QueryRow(r.Context(), `SELECT id,school_id,department_id,name,code FROM campus_majors WHERE id=$1`, r.PathValue("major")).Scan(&m.ID, &m.SchoolID, &m.DepartmentID, &m.Name, &m.Code)
	if err == pgx.ErrNoRows {
		return notFound()
	}
	if err != nil {
		return err
	}
	if !s.isAcademic(r.Context(), m.SchoolID, a.ID) {
		return deny()
	}
	var in struct {
		Name string `json:"name"`
		Code string `json:"code"`
	}
	if err = readJSON(r, &in); err != nil {
		return err
	}
	if in.Name == "" && in.Code == "" {
		return bad("请填写要修改的专业名称或编码")
	}
	if in.Name != "" && !required(in.Name, 100) {
		return bad("专业名称无效")
	}
	if in.Code != "" && !required(in.Code, 32) {
		return bad("专业编码无效")
	}
	name, code := m.Name, m.Code
	if in.Name != "" {
		name = strings.TrimSpace(in.Name)
	}
	if in.Code != "" {
		code = strings.TrimSpace(in.Code)
	}
	if _, err = s.DB.Exec(r.Context(), `UPDATE campus_majors SET name=$1,code=$2 WHERE id=$3`, name, code, m.ID); err != nil {
		return conflict("专业名称或编码已存在")
	}
	if err = s.auditEvent(r.Context(), a, "major.update", m.ID, map[string]string{"school_id": m.SchoolID, "department_id": m.DepartmentID, "name": name, "code": code}); err != nil {
		return err
	}
	success(w, Major{ID: m.ID, SchoolID: m.SchoolID, DepartmentID: m.DepartmentID, Name: name, Code: code})
	return nil
}

// deleteMajor removes a major only when no class references it; academic only.
func (s *Server) deleteMajor(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	var m Major
	err := s.DB.QueryRow(r.Context(), `SELECT id,school_id,department_id,name,code FROM campus_majors WHERE id=$1`, r.PathValue("major")).Scan(&m.ID, &m.SchoolID, &m.DepartmentID, &m.Name, &m.Code)
	if err == pgx.ErrNoRows {
		return notFound()
	}
	if err != nil {
		return err
	}
	if !s.isAcademic(r.Context(), m.SchoolID, a.ID) {
		return deny()
	}
	var classes int
	if err = s.DB.QueryRow(r.Context(), `SELECT count(*) FROM campus_classes WHERE major_id=$1`, m.ID).Scan(&classes); err != nil {
		return err
	}
	if classes > 0 {
		return conflict("请先移除该专业下的班级，再删除专业")
	}
	if _, err = s.DB.Exec(r.Context(), `DELETE FROM campus_majors WHERE id=$1`, m.ID); err != nil {
		return err
	}
	if err = s.auditEvent(r.Context(), a, "major.delete", m.ID, map[string]string{"school_id": m.SchoolID, "name": m.Name}); err != nil {
		return err
	}
	success(w, map[string]bool{"deleted": true})
	return nil
}
