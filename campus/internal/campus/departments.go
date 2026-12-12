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
