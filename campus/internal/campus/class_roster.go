package campus

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5"
)

// getClassRoster checks that the actor may read a class roster: academic of
// the class's school, or a teacher who teaches an active course of the class.
func (s *Server) getClassRoster(ctx context.Context, classID, user string) (string, error) {
	var schoolID string
	if err := s.DB.QueryRow(ctx, `SELECT school_id FROM campus_classes WHERE id=$1`, classID).Scan(&schoolID); err == pgx.ErrNoRows {
		return "", notFound()
	} else if err != nil {
		return "", err
	}
	if s.isAcademic(ctx, schoolID, user) {
		return schoolID, nil
	}
	if !s.hasRole(ctx, schoolID, user, "teacher") {
		return "", deny()
	}
	var teaches bool
	if err := s.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM campus_courses c WHERE c.class_id=$1 AND c.teacher_id=$2 AND c.active)`, classID, user).Scan(&teaches); err != nil {
		return "", err
	}
	if !teaches {
		return "", deny()
	}
	return schoolID, nil
}

// classStudents returns the class roster: every student whose profile binds
// the class, ordered by student number.
func (s *Server) classStudents(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	if _, err := s.getClassRoster(r.Context(), r.PathValue("class"), a.ID); err != nil {
		return err
	}
	rows, err := s.DB.Query(r.Context(), `SELECT p.user_id,u.name,u.email,p.student_no FROM campus_profiles p JOIN campus_users u ON u.id=p.user_id WHERE p.class_id=$1 ORDER BY p.student_no`, r.PathValue("class"))
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []map[string]string{}
	for rows.Next() {
		var id, name, email, studentNo string
		if err = rows.Scan(&id, &name, &email, &studentNo); err != nil {
			return err
		}
		out = append(out, map[string]string{"user_id": id, "name": name, "email": email, "student_no": studentNo})
	}
	success(w, out)
	return rows.Err()
}

// classGrades returns released course grades for the class roster. Students
// without any released grade still appear (with an empty course row), so the
// caller can render a complete roster against a sparse grade matrix.
func (s *Server) classGrades(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	if _, err := s.getClassRoster(r.Context(), r.PathValue("class"), a.ID); err != nil {
		return err
	}
	rows, err := s.DB.Query(r.Context(), `SELECT p.user_id,u.name,p.student_no,COALESCE(c.code,''),COALESCE(c.name,''),COALESCE(c.term,''),COALESCE(g.final_score,-1),COALESCE(g.credit,0) FROM campus_profiles p JOIN campus_users u ON u.id=p.user_id LEFT JOIN campus_gradebook g ON g.student_id=p.user_id AND g.status='released' LEFT JOIN campus_courses c ON c.id=g.course_id WHERE p.class_id=$1 ORDER BY p.student_no,c.code`, r.PathValue("class"))
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, name, studentNo, code, courseName, term string
		var score int
		var credit float64
		if err = rows.Scan(&id, &name, &studentNo, &code, &courseName, &term, &score, &credit); err != nil {
			return err
		}
		row := map[string]any{"student_id": id, "name": name, "student_no": studentNo}
		if code != "" {
			row["course_code"] = code
			row["course_name"] = courseName
			row["term"] = term
			row["final_score"] = score
			row["credit"] = credit
			row["status"] = "released"
		}
		out = append(out, row)
	}
	success(w, out)
	return rows.Err()
}
