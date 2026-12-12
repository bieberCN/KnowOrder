package campus

import (
	"net/http"
)

// meSchedules returns every schedule slot visible to the caller:
// student = their active enrollments, teacher = their own courses,
// academic = the whole school. Field names match the frontend ScheduleSlot contract.
func (s *Server) meSchedules(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	rows, err := s.DB.Query(r.Context(), `SELECT sc.id, sc.course_id, c.name AS course_name, c.code AS course_code, c.term, sc.teacher_id, u.name AS teacher_name, COALESCE(sc.class_id,'') AS class_id, COALESCE(cl.name,'') AS class_name, sc.weekday, sc.period_start, sc.period_count, sc.room, sc.week_pattern
		FROM campus_schedules sc
		JOIN campus_courses c ON c.id=sc.course_id
		JOIN campus_users u ON u.id=sc.teacher_id
		LEFT JOIN campus_classes cl ON cl.id=sc.class_id
		WHERE (EXISTS(SELECT 1 FROM campus_enrollments e WHERE e.course_id=sc.course_id AND e.student_id=$1 AND e.status='active')
			OR sc.teacher_id=$1
			OR EXISTS(SELECT 1 FROM campus_roles r WHERE r.school_id=c.school_id AND r.user_id=$1 AND r.role='academic' AND r.active))
		ORDER BY sc.weekday, sc.period_start`, a.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, courseID, courseName, code, term, teacherID, teacherName, classID, className, room, weekPattern string
		var weekday, periodStart, periodCount int
		if err = rows.Scan(&id, &courseID, &courseName, &code, &term, &teacherID, &teacherName, &classID, &className, &weekday, &periodStart, &periodCount, &room, &weekPattern); err != nil {
			return err
		}
		out = append(out, map[string]any{
			"id":            id,
			"course_id":     courseID,
			"course_name":   courseName,
			"name":          courseName,
			"course_code":   code,
			"term":          term,
			"class_name":    className,
			"weekday":       weekday,
			"start_section": periodStart,
			"end_section":   periodStart + periodCount - 1,
			"weeks":         weekPattern,
			"location":      room,
			"teacher_id":    teacherID,
			"teacher_name":  teacherName,
			"class_id":      classID,
		})
	}
	success(w, out)
	return rows.Err()
}
