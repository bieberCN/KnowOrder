package campus

import (
	"context"
	"github.com/jackc/pgx/v5"
	"net/http"
	"strings"
	"time"
)

type Course struct {
	ID               string `json:"id"`
	SchoolID         string `json:"school_id"`
	ClassID          string `json:"class_id"`
	ClassName        string `json:"class_name"`
	Name             string `json:"name"`
	Code             string `json:"code"`
	Term             string `json:"term"`
	TeacherID        string `json:"teacher_id"`
	TeacherName      string `json:"teacher_name"`
	Active           bool   `json:"active"`
	EnrollmentStatus string `json:"enrollment_status"`
	Major            string `json:"major"`
	AdmissionYear    int    `json:"admission_year"`
	ProgramVersion   string `json:"program_version"`
}

const courseCols = `c.id,c.school_id,COALESCE(c.class_id,''),COALESCE(cl.name,''),c.name,c.code,c.term,c.teacher_id,u.name,c.active,COALESCE(e.status,''),COALESCE(cl.major,''),COALESCE(cl.admission_year,0),COALESCE(cl.program_version,'')`
const courseJoins = ` FROM campus_courses c JOIN campus_users u ON u.id=c.teacher_id LEFT JOIN campus_classes cl ON cl.id=c.class_id LEFT JOIN campus_enrollments e ON e.course_id=c.id AND e.student_id=$1 `

func scanCourse(row pgx.Row) (Course, error) {
	var c Course
	err := row.Scan(&c.ID, &c.SchoolID, &c.ClassID, &c.ClassName, &c.Name, &c.Code, &c.Term, &c.TeacherID, &c.TeacherName, &c.Active, &c.EnrollmentStatus, &c.Major, &c.AdmissionYear, &c.ProgramVersion)
	return c, err
}
func (s *Server) getCourse(ctx context.Context, id, user string) (Course, error) {
	c, err := scanCourse(s.DB.QueryRow(ctx, `SELECT `+courseCols+courseJoins+`WHERE c.id=$2`, user, id))
	if err == pgx.ErrNoRows {
		return c, notFound()
	}
	return c, err
}
func (s *Server) canManageCourse(ctx context.Context, c Course, user string) bool {
	return s.isAcademic(ctx, c.SchoolID, user) || (c.TeacherID == user && s.hasRole(ctx, c.SchoolID, user, "teacher"))
}

// canAuthorExams restricts exam authoring (建卷/出题) to the course's
// assigned teacher. Academics manage the organisation but keep only
// view/review/release on exams (权限定稿:教务不建卷).
func (s *Server) canAuthorExams(ctx context.Context, c Course, user string) bool {
	return c.TeacherID == user && s.hasRole(ctx, c.SchoolID, user, "teacher")
}
func (s *Server) canReadCourse(ctx context.Context, c Course, user string) bool {
	return c.Active && (s.canManageCourse(ctx, c, user) || (c.EnrollmentStatus == "active" && s.hasRole(ctx, c.SchoolID, user, "student")))
}
func (s *Server) listCourses(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	rows, err := s.DB.Query(r.Context(), `SELECT `+courseCols+courseJoins+`WHERE c.active AND (EXISTS(SELECT 1 FROM campus_roles ar WHERE ar.school_id=c.school_id AND ar.user_id=$1 AND ar.role='academic' AND ar.active) OR (c.teacher_id=$1 AND EXISTS(SELECT 1 FROM campus_roles tr WHERE tr.school_id=c.school_id AND tr.user_id=$1 AND tr.role='teacher' AND tr.active)) OR e.status IN ('pending','active','rejected','revoked')) ORDER BY c.created_at DESC`, a.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []Course{}
	for rows.Next() {
		c, err := scanCourse(rows)
		if err != nil {
			return err
		}
		out = append(out, c)
	}
	success(w, out)
	return rows.Err()
}
func (s *Server) createCourse(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		SchoolID  string `json:"school_id"`
		ClassID   string `json:"class_id"`
		Name      string `json:"name"`
		Code      string `json:"code"`
		Term      string `json:"term"`
		TeacherID string `json:"teacher_id"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	a := actor(r)
	academic := s.isAcademic(r.Context(), in.SchoolID, a.ID)
	if !academic && !s.hasRole(r.Context(), in.SchoolID, a.ID, "teacher") {
		return deny()
	}
	if in.TeacherID == "" {
		in.TeacherID = a.ID
	}
	if !academic && in.TeacherID != a.ID {
		return deny()
	}
	if !s.hasRole(r.Context(), in.SchoolID, in.TeacherID, "teacher") {
		return bad("任课人需要先取得本校教师身份")
	}
	if !required(in.Name, 100) || !required(in.Code, 32) || !required(in.Term, 50) || in.ClassID == "" {
		return bad("请完整填写课程、课程编号、学期和行政班")
	}
	var classSchool string
	if err := s.DB.QueryRow(r.Context(), `SELECT school_id FROM campus_classes WHERE id=$1`, in.ClassID).Scan(&classSchool); err != nil || classSchool != in.SchoolID {
		return bad("行政班不属于当前学校")
	}
	id := ID()
	if _, err := s.DB.Exec(r.Context(), `INSERT INTO campus_courses(id,school_id,class_id,name,code,term,teacher_id) VALUES($1,$2,$3,$4,$5,$6,$7)`, id, in.SchoolID, in.ClassID, strings.TrimSpace(in.Name), strings.TrimSpace(in.Code), strings.TrimSpace(in.Term), in.TeacherID); err != nil {
		return err
	}
	if err := s.auditEvent(r.Context(), a, "course.create", id, map[string]string{"school_id": in.SchoolID}); err != nil {
		return err
	}
	c, err := s.getCourse(r.Context(), id, a.ID)
	if err != nil {
		return err
	}
	success(w, c)
	return nil
}
func (s *Server) courseDetail(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	c, err := s.getCourse(r.Context(), r.PathValue("course"), a.ID)
	if err != nil {
		return err
	}
	if !s.canReadCourse(r.Context(), c, a.ID) && c.EnrollmentStatus == "" {
		return notFound()
	}
	success(w, map[string]any{"course": c, "can_manage": s.canManageCourse(r.Context(), c, a.ID), "can_read": s.canReadCourse(r.Context(), c, a.ID)})
	return nil
}
func (s *Server) listMembers(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	c, err := s.getCourse(r.Context(), r.PathValue("course"), a.ID)
	if err != nil {
		return err
	}
	if !s.canManageCourse(r.Context(), c, a.ID) {
		return deny()
	}
	rows, err := s.DB.Query(r.Context(), `SELECT e.student_id,e.student_no,e.real_name,u.email,e.status,e.created_at FROM campus_enrollments e JOIN campus_users u ON u.id=e.student_id WHERE e.course_id=$1 ORDER BY e.created_at DESC`, c.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, no, name, email, status string
		var at time.Time
		if err = rows.Scan(&id, &no, &name, &email, &status, &at); err != nil {
			return err
		}
		out = append(out, map[string]any{"student_id": id, "student_no": no, "real_name": name, "email": email, "status": status, "created_at": at})
	}
	success(w, out)
	return rows.Err()
}
func applyEnrollmentProfile(ctx context.Context, tx pgx.Tx, c Course, user, no string) error {
	var existingNo, existingClass string
	err := tx.QueryRow(ctx, `SELECT student_no,COALESCE(class_id,'') FROM campus_profiles WHERE school_id=$1 AND user_id=$2 FOR UPDATE`, c.SchoolID, user).Scan(&existingNo, &existingClass)
	if err != nil && err != pgx.ErrNoRows {
		return err
	}
	if err == nil && (existingNo != no || existingClass != c.ClassID) {
		return conflict("该学生已有不同学号或班级的学籍绑定，请教务核实")
	}
	_, err = tx.Exec(ctx, `INSERT INTO campus_profiles(school_id,user_id,student_no,class_id) VALUES($1,$2,$3,$4) ON CONFLICT(school_id,user_id) DO NOTHING`, c.SchoolID, user, no, c.ClassID)
	if err != nil {
		return conflict("该学号已绑定其他账号，请核实")
	}
	return nil
}
func (s *Server) reviewMember(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	c, err := s.getCourse(r.Context(), r.PathValue("course"), a.ID)
	if err != nil {
		return err
	}
	if !s.canManageCourse(r.Context(), c, a.ID) {
		return deny()
	}
	var in struct {
		Status string `json:"status"`
	}
	if err = readJSON(r, &in); err != nil {
		return err
	}
	if in.Status != "active" && in.Status != "rejected" && in.Status != "revoked" {
		return bad("审核状态无效")
	}
	student := r.PathValue("student")
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	var no, status string
	if err = tx.QueryRow(r.Context(), `SELECT student_no,status FROM campus_enrollments WHERE course_id=$1 AND student_id=$2 FOR UPDATE`, c.ID, student).Scan(&no, &status); err == pgx.ErrNoRows {
		return notFound()
	} else if err != nil {
		return err
	}
	if in.Status == "active" {
		if err = applyEnrollmentProfile(r.Context(), tx, c, student, no); err != nil {
			return err
		}
	}
	if _, err = tx.Exec(r.Context(), `UPDATE campus_enrollments SET status=$1,reviewed_by=$2,updated_at=now() WHERE course_id=$3 AND student_id=$4`, in.Status, a.ID, c.ID, student); err != nil {
		return err
	}
	if err = txAudit(r.Context(), tx, a, "enrollment."+in.Status, student, map[string]string{"school_id": c.SchoolID, "course_id": c.ID, "previous_status": status}); err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	success(w, map[string]string{"status": in.Status})
	return nil
}
