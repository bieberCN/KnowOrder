package campus

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// GradebookRow is one student's final score + credit record for a course.
type GradebookRow struct {
	CourseID    string     `json:"course_id"`
	CourseName  string     `json:"course_name"`
	CourseCode  string     `json:"course_code"`
	Term        string     `json:"term"`
	StudentID   string     `json:"student_id"`
	StudentName string     `json:"student_name"`
	StudentNo   string     `json:"student_no"`
	FinalScore  int        `json:"final_score"`
	Credit      float64    `json:"credit"`
	Status      string     `json:"status"`
	ReviewedBy  string     `json:"reviewed_by,omitempty"`
	ReviewedAt  *time.Time `json:"reviewed_at,omitempty"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

const gradebookCols = `g.course_id,c.name,c.code,c.term,g.student_id,COALESCE(u.name,''),COALESCE(e.student_no,''),g.final_score,g.credit::float8,g.status,COALESCE(g.reviewed_by,''),g.reviewed_at,g.updated_at`
const gradebookJoins = ` FROM campus_gradebook g JOIN campus_courses c ON c.id=g.course_id LEFT JOIN campus_users u ON u.id=g.student_id LEFT JOIN campus_enrollments e ON e.course_id=g.course_id AND e.student_id=g.student_id `

func scanGradebookRow(row pgx.Row) (GradebookRow, error) {
	var v GradebookRow
	err := row.Scan(&v.CourseID, &v.CourseName, &v.CourseCode, &v.Term, &v.StudentID, &v.StudentName, &v.StudentNo, &v.FinalScore, &v.Credit, &v.Status, &v.ReviewedBy, &v.ReviewedAt, &v.UpdatedAt)
	if err == pgx.ErrNoRows {
		return v, notFound()
	}
	return v, err
}

// gradebookTarget carries one row being transitioned by a review action.
type gradebookTarget struct {
	studentID string
	score     int
	credit    float64
	status    string
}

// putGradebook upserts a draft score/credit for one student; the course
// teacher submits it (draft -> submitted). Academic-approved/released rows
// can no longer be edited by the teacher.
func (s *Server) putGradebook(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	c, err := s.getCourse(r.Context(), r.PathValue("course"), a.ID)
	if err != nil {
		return err
	}
	if !s.canManageCourse(r.Context(), c, a.ID) {
		return deny()
	}
	var in struct {
		FinalScore int     `json:"final_score"`
		Credit     float64 `json:"credit"`
		Submit     bool    `json:"submit"`
	}
	if err = readJSON(r, &in); err != nil {
		return err
	}
	if in.FinalScore < 0 || in.FinalScore > 100 {
		return bad("总评成绩须为 0–100")
	}
	if in.Credit < 0 || in.Credit > 99 {
		return bad("学分须在 0–99 之间")
	}
	student := r.PathValue("student")
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	var enrolled bool
	if err = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM campus_enrollments WHERE course_id=$1 AND student_id=$2 AND status='active')`, c.ID, student).Scan(&enrolled); err != nil {
		return err
	}
	if !enrolled {
		return notFound()
	}
	var status string
	err = tx.QueryRow(r.Context(), `SELECT status FROM campus_gradebook WHERE course_id=$1 AND student_id=$2 FOR UPDATE`, c.ID, student).Scan(&status)
	if err != nil && err != pgx.ErrNoRows {
		return err
	}
	if err == nil && (status == "approved" || status == "released") {
		return conflict("成绩已审定或发布，不能修改")
	}
	next := "draft"
	if in.Submit {
		next = "submitted"
	}
	if _, err = tx.Exec(r.Context(), `INSERT INTO campus_gradebook(course_id,student_id,final_score,credit,status) VALUES($1,$2,$3,$4,$5) ON CONFLICT(course_id,student_id) DO UPDATE SET final_score=EXCLUDED.final_score,credit=EXCLUDED.credit,status=EXCLUDED.status,reviewed_by=NULL,reviewed_at=NULL,updated_at=now()`, c.ID, student, in.FinalScore, in.Credit, next); err != nil {
		return err
	}
	if err = txAudit(r.Context(), tx, a, "gradebook.put", student, map[string]any{"school_id": c.SchoolID, "course_id": c.ID, "final_score": in.FinalScore, "credit": in.Credit, "status": next}); err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	success(w, map[string]any{"course_id": c.ID, "student_id": student, "final_score": in.FinalScore, "credit": in.Credit, "status": next})
	return nil
}

// submitGradebook submits every draft row of the course (teacher action).
func (s *Server) submitGradebook(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	c, err := s.getCourse(r.Context(), r.PathValue("course"), a.ID)
	if err != nil {
		return err
	}
	if !s.canManageCourse(r.Context(), c, a.ID) {
		return deny()
	}
	result, err := s.DB.Exec(r.Context(), `UPDATE campus_gradebook SET status='submitted',updated_at=now() WHERE course_id=$1 AND status='draft'`, c.ID)
	if err != nil {
		return err
	}
	if err = s.auditEvent(r.Context(), a, "gradebook.submit", c.ID, map[string]any{"school_id": c.SchoolID, "course_id": c.ID, "count": result.RowsAffected()}); err != nil {
		return err
	}
	success(w, map[string]int64{"submitted": result.RowsAffected()})
	return nil
}

// reviewGradebook lets academic admins approve, release or reject (退回) rows.
// Without student_id the action applies to every row in the source state.
func (s *Server) reviewGradebook(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	c, err := s.getCourse(r.Context(), r.PathValue("course"), a.ID)
	if err != nil {
		return err
	}
	if !s.isAcademic(r.Context(), c.SchoolID, a.ID) {
		return deny()
	}
	var in struct {
		Action    string `json:"action"`
		StudentID string `json:"student_id"`
	}
	if err = readJSON(r, &in); err != nil {
		return err
	}
	if in.Action != "approve" && in.Action != "release" && in.Action != "reject" {
		return bad("操作须为 approve、release 或 reject（退回）")
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	if _, err = tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtext($1))`, c.ID); err != nil {
		return err
	}
	// approve: submitted -> approved; release: approved -> released;
	// reject (退回): submitted/approved -> draft.
	from := map[string]string{"approve": "submitted", "release": "approved"}[in.Action]
	var rows pgx.Rows
	if in.Action == "reject" {
		if in.StudentID != "" {
			rows, err = tx.Query(r.Context(), `SELECT g.student_id,g.final_score,g.credit::float8,g.status FROM campus_gradebook g WHERE g.course_id=$1 AND g.student_id=$2 AND g.status IN('submitted','approved') FOR UPDATE`, c.ID, in.StudentID)
		} else {
			rows, err = tx.Query(r.Context(), `SELECT g.student_id,g.final_score,g.credit::float8,g.status FROM campus_gradebook g WHERE g.course_id=$1 AND g.status IN('submitted','approved') FOR UPDATE`, c.ID)
		}
	} else if in.StudentID != "" {
		rows, err = tx.Query(r.Context(), `SELECT g.student_id,g.final_score,g.credit::float8,g.status FROM campus_gradebook g WHERE g.course_id=$1 AND g.student_id=$2 AND g.status=$3 FOR UPDATE`, c.ID, in.StudentID, from)
	} else {
		rows, err = tx.Query(r.Context(), `SELECT g.student_id,g.final_score,g.credit::float8,g.status FROM campus_gradebook g WHERE g.course_id=$1 AND g.status=$2 FOR UPDATE`, c.ID, from)
	}
	if err != nil {
		return err
	}
	targets := []gradebookTarget{}
	for rows.Next() {
		var t gradebookTarget
		if err = rows.Scan(&t.studentID, &t.score, &t.credit, &t.status); err != nil {
			rows.Close()
			return err
		}
		targets = append(targets, t)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return err
	}
	if len(targets) == 0 {
		if in.StudentID != "" {
			return notFound()
		}
		return conflict("当前没有可执行该操作的成绩记录")
	}
	next := map[string]string{"approve": "approved", "release": "released", "reject": "draft"}[in.Action]
	for _, t := range targets {
		if _, err = tx.Exec(r.Context(), `UPDATE campus_gradebook SET status=$1,reviewed_by=$2,reviewed_at=now(),updated_at=now() WHERE course_id=$3 AND student_id=$4`, next, a.ID, c.ID, t.studentID); err != nil {
			return err
		}
	}
	if err = txAudit(r.Context(), tx, a, "gradebook."+in.Action, c.ID, map[string]any{"school_id": c.SchoolID, "course_id": c.ID, "student_id": in.StudentID, "count": len(targets)}); err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	if in.Action == "release" {
		s.publishTranscripts(r.Context(), a, c, targets)
	}
	success(w, map[string]any{"updated": len(targets), "status": next})
	return nil
}

// publishTranscripts generates a transcript markdown per released student and
// uploads it into their personal knowledge base (best effort; failures are
// logged and never block the release).
func (s *Server) publishTranscripts(ctx context.Context, a Actor, c Course, targets []gradebookTarget) {
	for _, t := range targets {
		if err := s.publishTranscript(ctx, a, c, t.studentID, t.score, t.credit); err != nil {
			log.Printf("transcript upload failed for %s in course %s: %v", t.studentID, c.ID, err)
		}
	}
}

// publishTranscript uploads one released course transcript into the student's
// personal knowledge base. Missing personal library is skipped silently.
func (s *Server) publishTranscript(ctx context.Context, a Actor, c Course, studentID string, score int, credit float64) error {
	var no, name, teacher string
	if err := s.DB.QueryRow(ctx, `SELECT e.student_no,e.real_name,COALESCE(u.name,'') FROM campus_enrollments e JOIN campus_courses c ON c.id=e.course_id JOIN campus_users u ON u.id=c.teacher_id WHERE e.course_id=$1 AND e.student_id=$2`, c.ID, studentID).Scan(&no, &name, &teacher); err != nil {
		return err
	}
	var releasedAt time.Time
	if err := s.DB.QueryRow(ctx, `SELECT COALESCE(reviewed_at,updated_at) FROM campus_gradebook WHERE course_id=$1 AND student_id=$2 AND status='released'`, c.ID, studentID).Scan(&releasedAt); err != nil {
		return err
	}
	var libID, upstream string
	err := s.DB.QueryRow(ctx, `SELECT id,upstream_id FROM campus_libraries WHERE scope='personal' AND owner_id=$1 ORDER BY created_at DESC LIMIT 1`, studentID).Scan(&libID, &upstream)
	if err == pgx.ErrNoRows {
		return nil // 无个人库则跳过，不报错
	}
	if err != nil {
		return err
	}
	markdown := fmt.Sprintf("# 课程成绩单\n\n- 学生：%s（学号 %s）\n- 课程：%s（%s）\n- 学期：%s\n- 学分：%g\n- 总评成绩：%d\n- 成绩状态：已发布\n- 发布时间：%s\n- 任课教师：%s\n", name, no, c.Name, c.Code, c.Term, credit, score, releasedAt.Format("2006-01-02 15:04"), teacher)
	filename := "成绩单-" + safeName(c.Code) + "-" + safeName(c.Term) + ".md"
	knowledgeID, err := s.uploadMarkdown(ctx, upstream, filename, markdown)
	if err != nil {
		return err
	}
	if _, err = s.DB.Exec(ctx, `UPDATE campus_gradebook SET transcript_id=$1 WHERE course_id=$2 AND student_id=$3`, knowledgeID, c.ID, studentID); err != nil {
		return err
	}
	// 登记 campus_files,让学生在自己的资料列表能看到成绩单
	if _, err = s.DB.Exec(ctx, `INSERT INTO campus_files(id,library_id,upstream_id,name,size,created_by,published) VALUES($1,$2,$3,$4,$5,$6,false) ON CONFLICT(upstream_id) DO NOTHING`, ID(), libID, knowledgeID, filename, len(markdown), studentID); err != nil {
		return err
	}
	_ = s.auditEvent(ctx, a, "transcript.upload", studentID, map[string]string{"library_id": libID, "course_id": c.ID, "knowledge_id": knowledgeID})
	return nil
}

func safeName(v string) string {
	v = strings.NewReplacer("/", "-", "\\", "-", " ", "-", "：", "-", ":", "-", "（", "-", "）", "-", "(", "-", ")", "-").Replace(strings.TrimSpace(v))
	if v == "" {
		return "未命名"
	}
	return v
}

// uploadMarkdown uploads markdown content as a knowledge file into a WeKnora
// knowledge base; returns the upstream knowledge id.
func (s *Server) uploadMarkdown(ctx context.Context, upstreamID, filename, content string) (string, error) {
	reader, writer := io.Pipe()
	form := multipart.NewWriter(writer)
	go func() {
		part, e := form.CreateFormFile("file", filename)
		if e == nil {
			_, e = io.WriteString(part, content)
		}
		if e == nil {
			e = form.Close()
		}
		writer.CloseWithError(e)
	}()
	defer reader.Close()
	resp, err := s.Engine.Stream(ctx, "POST", "/api/v1/knowledge-bases/"+upstreamID+"/knowledge/file", reader, form.FormDataContentType())
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var result struct {
		Success bool `json:"success"`
		Data    struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result); err != nil {
		return "", err
	}
	if !result.Success || result.Data.ID == "" {
		return "", errors.New("knowledge engine did not accept the transcript")
	}
	return result.Data.ID, nil
}

// listGradebook lists rows of a course: teachers see all; a student sees only
// their own released rows.
func (s *Server) listGradebook(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	c, err := s.getCourse(r.Context(), r.PathValue("course"), a.ID)
	if err != nil {
		return err
	}
	manage := s.canManageCourse(r.Context(), c, a.ID)
	if !manage && !(c.EnrollmentStatus == "active" && s.hasRole(r.Context(), c.SchoolID, a.ID, "student")) {
		return notFound()
	}
	var rows pgx.Rows
	if manage {
		rows, err = s.DB.Query(r.Context(), `SELECT `+gradebookCols+gradebookJoins+`WHERE g.course_id=$1 ORDER BY g.student_id`, c.ID)
	} else {
		rows, err = s.DB.Query(r.Context(), `SELECT `+gradebookCols+gradebookJoins+`WHERE g.course_id=$1 AND g.student_id=$2 AND g.status='released'`, c.ID, a.ID)
	}
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []GradebookRow{}
	for rows.Next() {
		v, err := scanGradebookRow(rows)
		if err != nil {
			return err
		}
		out = append(out, v)
	}
	success(w, out)
	return rows.Err()
}

// myGrades returns the caller's own released grades (read-tool endpoint for
// the knowledge assistant; strictly self-scoped).
func (s *Server) myGrades(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	rows, err := s.DB.Query(r.Context(), `SELECT `+gradebookCols+gradebookJoins+`WHERE g.student_id=$1 AND g.status='released' ORDER BY g.updated_at DESC`, a.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []GradebookRow{}
	for rows.Next() {
		v, err := scanGradebookRow(rows)
		if err != nil {
			return err
		}
		out = append(out, v)
	}
	success(w, out)
	return rows.Err()
}

// myCredits returns the caller's own released credits with the total sum.
func (s *Server) myCredits(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	rows, err := s.DB.Query(r.Context(), `SELECT `+gradebookCols+gradebookJoins+`WHERE g.student_id=$1 AND g.status='released' ORDER BY g.updated_at DESC`, a.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []GradebookRow{}
	total := 0.0
	for rows.Next() {
		v, err := scanGradebookRow(rows)
		if err != nil {
			return err
		}
		total += v.Credit
		out = append(out, v)
	}
	success(w, map[string]any{"total_credit": total, "items": out})
	return rows.Err()
}
