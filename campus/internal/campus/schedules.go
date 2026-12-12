package campus

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Schedule is one weekly time-slot of a course (排课).
type Schedule struct {
	ID          string    `json:"id"`
	CourseID    string    `json:"course_id"`
	TeacherID   string    `json:"teacher_id"`
	TeacherName string    `json:"teacher_name"`
	ClassID     string    `json:"class_id"`
	ClassName   string    `json:"class_name"`
	Weekday     int       `json:"weekday"`
	PeriodStart int       `json:"period_start"`
	PeriodCount int       `json:"period_count"`
	Room        string    `json:"room"`
	WeekPattern string    `json:"week_pattern"`
	CreatedAt   time.Time `json:"created_at"`
}

const scheduleCols = `sc.id,sc.course_id,sc.teacher_id,u.name,COALESCE(sc.class_id,''),COALESCE(cl.name,''),sc.weekday,sc.period_start,sc.period_count,sc.room,sc.week_pattern,sc.created_at`
const scheduleJoins = ` FROM campus_schedules sc JOIN campus_users u ON u.id=sc.teacher_id LEFT JOIN campus_classes cl ON cl.id=sc.class_id `

func scanSchedule(row pgx.Row) (Schedule, error) {
	var v Schedule
	err := row.Scan(&v.ID, &v.CourseID, &v.TeacherID, &v.TeacherName, &v.ClassID, &v.ClassName, &v.Weekday, &v.PeriodStart, &v.PeriodCount, &v.Room, &v.WeekPattern, &v.CreatedAt)
	if err == pgx.ErrNoRows {
		return v, notFound()
	}
	return v, err
}

func (s *Server) getSchedule(ctx context.Context, id string) (Schedule, error) {
	return scanSchedule(s.DB.QueryRow(ctx, `SELECT `+scheduleCols+scheduleJoins+`WHERE sc.id=$1`, id))
}

// scheduleConflicts validates the three overlap rules (teacher / room / class)
// using pure SQL checks against the same weekday and overlapping periods.
func (s *Server) scheduleConflicts(ctx context.Context, teacherID, classID, room string, weekday, start, count int) (string, error) {
	var overlap bool
	teacherQ := `SELECT EXISTS(SELECT 1 FROM campus_schedules WHERE teacher_id=$1 AND weekday=$2 AND period_start<$3 AND $4<period_start+period_count)`
	if err := s.DB.QueryRow(ctx, teacherQ, teacherID, weekday, start+count, start).Scan(&overlap); err != nil {
		return "", err
	}
	if overlap {
		return "任课教师在该时段已有其他排课", nil
	}
	if room != "" {
		roomQ := `SELECT EXISTS(SELECT 1 FROM campus_schedules WHERE room=$1 AND weekday=$2 AND period_start<$3 AND $4<period_start+period_count)`
		if err := s.DB.QueryRow(ctx, roomQ, room, weekday, start+count, start).Scan(&overlap); err != nil {
			return "", err
		}
		if overlap {
			return "该教室在该时段已被占用", nil
		}
	}
	if classID != "" {
		classQ := `SELECT EXISTS(SELECT 1 FROM campus_schedules WHERE class_id=$1 AND weekday=$2 AND period_start<$3 AND $4<period_start+period_count)`
		if err := s.DB.QueryRow(ctx, classQ, classID, weekday, start+count, start).Scan(&overlap); err != nil {
			return "", err
		}
		if overlap {
			return "该班级在该时段已有其他课程", nil
		}
	}
	return "", nil
}

// createSchedule adds a schedule slot; academic admins or the course teacher may write.
func (s *Server) createSchedule(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	c, err := s.getCourse(r.Context(), r.PathValue("course"), a.ID)
	if err != nil {
		return err
	}
	if !s.canManageCourse(r.Context(), c, a.ID) {
		return deny()
	}
	var in struct {
		TeacherID   string `json:"teacher_id"`
		ClassID     string `json:"class_id"`
		Weekday     int    `json:"weekday"`
		PeriodStart int    `json:"period_start"`
		PeriodCount int    `json:"period_count"`
		Room        string `json:"room"`
		WeekPattern string `json:"week_pattern"`
	}
	if err = readJSON(r, &in); err != nil {
		return err
	}
	if in.TeacherID == "" {
		in.TeacherID = c.TeacherID
	}
	if in.ClassID == "" {
		in.ClassID = c.ClassID
	}
	if in.Weekday < 1 || in.Weekday > 7 || in.PeriodStart < 1 || in.PeriodStart > 12 || in.PeriodCount < 1 || in.PeriodCount > 4 || in.PeriodStart+in.PeriodCount > 13 {
		return bad("请检查星期（1–7）与节次范围（起始 1–12，连堂不超过 4 节，最晚至第 12 节）")
	}
	if !required(in.Room, 50) || !required(in.WeekPattern, 100) {
		return bad("请填写教室与周次模式（如 1-16 或 1-16 单）")
	}
	if !s.hasRole(r.Context(), c.SchoolID, in.TeacherID, "teacher") {
		return bad("任课教师需要先取得本校教师身份")
	}
	if in.ClassID != "" {
		var classSchool string
		if err = s.DB.QueryRow(r.Context(), `SELECT school_id FROM campus_classes WHERE id=$1`, in.ClassID).Scan(&classSchool); err == pgx.ErrNoRows {
			return bad("上课班级不存在")
		} else if err != nil {
			return err
		}
		if classSchool != c.SchoolID {
			return bad("上课班级不属于当前学校")
		}
	}
	if msg, err := s.scheduleConflicts(r.Context(), in.TeacherID, in.ClassID, strings.TrimSpace(in.Room), in.Weekday, in.PeriodStart, in.PeriodCount); err != nil {
		return err
	} else if msg != "" {
		return conflict(msg)
	}
	id := ID()
	if _, err = s.DB.Exec(r.Context(), `INSERT INTO campus_schedules(id,course_id,teacher_id,class_id,weekday,period_start,period_count,room,week_pattern,created_by) VALUES($1,$2,$3,NULLIF($4,''),$5,$6,$7,$8,$9,$10)`, id, c.ID, in.TeacherID, in.ClassID, in.Weekday, in.PeriodStart, in.PeriodCount, strings.TrimSpace(in.Room), strings.TrimSpace(in.WeekPattern), a.ID); err != nil {
		return err
	}
	if err = s.auditEvent(r.Context(), a, "schedule.create", id, map[string]any{"school_id": c.SchoolID, "course_id": c.ID, "weekday": in.Weekday, "period_start": in.PeriodStart, "period_count": in.PeriodCount}); err != nil {
		return err
	}
	v, err := s.getSchedule(r.Context(), id)
	if err != nil {
		return err
	}
	success(w, v)
	return nil
}

// listSchedules lists all schedules of a course; course members may read.
func (s *Server) listSchedules(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	c, err := s.getCourse(r.Context(), r.PathValue("course"), a.ID)
	if err != nil {
		return err
	}
	if !s.canReadCourse(r.Context(), c, a.ID) {
		return notFound()
	}
	rows, err := s.DB.Query(r.Context(), `SELECT `+scheduleCols+scheduleJoins+`WHERE sc.course_id=$1 ORDER BY sc.weekday,sc.period_start,sc.created_at`, c.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []Schedule{}
	for rows.Next() {
		v, err := scanSchedule(rows)
		if err != nil {
			return err
		}
		out = append(out, v)
	}
	success(w, out)
	return rows.Err()
}
