package campus

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5"
	"net/http"
	"sort"
	"strings"
	"time"
)

type Question struct {
	ID             string   `json:"id"`
	Kind           string   `json:"kind"`
	Prompt         string   `json:"prompt"`
	Options        []string `json:"options"`
	Answer         string   `json:"answer,omitempty"`
	Explanation    string   `json:"explanation,omitempty"`
	Points         int      `json:"points"`
	KnowledgePoint string   `json:"knowledge_point"`
}
type Exam struct {
	ID               string     `json:"id"`
	CourseID         string     `json:"course_id"`
	Title            string     `json:"title"`
	State            string     `json:"state"`
	Questions        []Question `json:"questions,omitempty"`
	DurationMinutes  int        `json:"duration_minutes"`
	OpensAt          time.Time  `json:"opens_at"`
	ClosesAt         time.Time  `json:"closes_at"`
	CanManage        bool       `json:"can_manage"`
	CanRelease       bool       `json:"can_release"`
	ParticipantCount int        `json:"participant_count"`
	AttemptState     string     `json:"attempt_state"`
}
type Attempt struct {
	StudentID   string            `json:"student_id"`
	Name        string            `json:"name"`
	StudentNo   string            `json:"student_no"`
	State       string            `json:"state"`
	Answers     map[string]string `json:"answers"`
	Marks       map[string]int    `json:"marks,omitempty"`
	Score       *int              `json:"score,omitempty"`
	Feedback    string            `json:"feedback,omitempty"`
	StartedAt   *time.Time        `json:"started_at"`
	DeadlineAt  *time.Time        `json:"deadline_at"`
	SubmittedAt *time.Time        `json:"submitted_at"`
	GradedBy    *string           `json:"graded_by,omitempty"`
}

const examCols = `id,course_id,title,state,questions,duration_minutes,opens_at,closes_at`

func scanExam(row pgx.Row) (Exam, error) {
	var e Exam
	var raw []byte
	err := row.Scan(&e.ID, &e.CourseID, &e.Title, &e.State, &raw, &e.DurationMinutes, &e.OpensAt, &e.ClosesAt)
	if err == pgx.ErrNoRows {
		return e, notFound()
	}
	if err == nil {
		err = json.Unmarshal(raw, &e.Questions)
	}
	return e, err
}
func (s *Server) getExam(ctx context.Context, id string) (Exam, error) {
	return scanExam(s.DB.QueryRow(ctx, `SELECT `+examCols+` FROM campus_exams WHERE id=$1`, id))
}
func normalizeChoice(v string) string {
	p := strings.Split(strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(v), " ", "")), ",")
	sort.Strings(p)
	return strings.Join(p, ",")
}
func validateQuestions(qs []Question) error {
	if len(qs) < 1 || len(qs) > 50 {
		return bad("试卷需要 1—50 道题")
	}
	ids := map[string]bool{}
	total := 0
	for i := range qs {
		q := &qs[i]
		if q.ID == "" {
			q.ID = ID()
		}
		if !required(q.ID, 64) || ids[q.ID] {
			return bad("题目编号重复或无效")
		}
		ids[q.ID] = true
		if !required(q.Prompt, 5000) || !required(q.Answer, 10000) || q.Points < 1 || q.Points > 100 || len([]rune(q.Explanation)) > 10000 || len([]rune(q.KnowledgePoint)) > 200 {
			return bad("请检查题干、答案、分值和解析长度")
		}
		total += q.Points
		if q.Kind == "short" {
			q.Options = []string{}
			continue
		}
		if q.Kind != "single" && q.Kind != "multiple" {
			return bad("当前支持单选、多选和简答题")
		}
		if len(q.Options) < 2 || len(q.Options) > 6 {
			return bad("选择题需要 2—6 个选项")
		}
		for _, o := range q.Options {
			if !required(o, 2000) {
				return bad("选项不能为空或过长")
			}
		}
		q.Answer = normalizeChoice(q.Answer)
		parts := strings.Split(q.Answer, ",")
		if q.Kind == "single" && len(parts) != 1 {
			return bad("单选题只能有一个正确选项")
		}
		seen := map[string]bool{}
		for _, p := range parts {
			if len(p) != 1 || p[0] < 'A' || int(p[0]-'A') >= len(q.Options) || seen[p] {
				return bad("选择题答案应为有效且不重复的字母，多选用逗号分隔")
			}
			seen[p] = true
		}
	}
	if total > 1000 {
		return bad("试卷总分不能超过 1000")
	}
	return nil
}
func gradeObjective(qs []Question, a map[string]string) map[string]int {
	m := map[string]int{}
	for _, q := range qs {
		if q.Kind != "short" {
			m[q.ID] = 0
			if normalizeChoice(a[q.ID]) == q.Answer {
				m[q.ID] = q.Points
			}
		}
	}
	return m
}
func sumMarks(m map[string]int) int {
	n := 0
	for _, v := range m {
		n += v
	}
	return n
}
func validAnswers(qs []Question, a map[string]string) error {
	ids := map[string]bool{}
	for _, q := range qs {
		ids[q.ID] = true
	}
	for id, v := range a {
		if !ids[id] || len([]rune(v)) > 10000 {
			return bad("答题内容包含未知题目或超出长度限制")
		}
	}
	return nil
}
func (s *Server) examContext(r *http.Request) (Exam, Course, error) {
	e, err := s.getExam(r.Context(), r.PathValue("exam"))
	if err != nil {
		return e, Course{}, err
	}
	c, err := s.getCourse(r.Context(), e.CourseID, actor(r).ID)
	if err != nil {
		return e, c, err
	}
	e.CanManage = c.Active && s.canManageCourse(r.Context(), c, actor(r).ID)
	e.CanRelease = c.Active && s.isAcademic(r.Context(), c.SchoolID, actor(r).ID)
	if !e.CanManage && !s.canReadCourse(r.Context(), c, actor(r).ID) {
		return e, c, notFound()
	}
	return e, c, nil
}
func (s *Server) listExams(w http.ResponseWriter, r *http.Request) error {
	c, err := s.getCourse(r.Context(), r.PathValue("course"), actor(r).ID)
	if err != nil {
		return err
	}
	if !s.canReadCourse(r.Context(), c, actor(r).ID) {
		return notFound()
	}
	manage := s.canManageCourse(r.Context(), c, actor(r).ID)
	release := s.isAcademic(r.Context(), c.SchoolID, actor(r).ID)
	rows, err := s.DB.Query(r.Context(), `SELECT e.id,e.course_id,e.title,e.state,e.duration_minutes,e.opens_at,e.closes_at,COALESCE(a.state,''),(SELECT count(*) FROM campus_attempts p WHERE p.exam_id=e.id) FROM campus_exams e LEFT JOIN campus_attempts a ON a.exam_id=e.id AND a.student_id=$2 WHERE e.course_id=$1 AND ($3 OR (e.state<>'draft' AND a.student_id IS NOT NULL)) ORDER BY e.created_at DESC`, c.ID, actor(r).ID, manage)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []Exam{}
	for rows.Next() {
		var e Exam
		if err = rows.Scan(&e.ID, &e.CourseID, &e.Title, &e.State, &e.DurationMinutes, &e.OpensAt, &e.ClosesAt, &e.AttemptState, &e.ParticipantCount); err != nil {
			return err
		}
		e.CanManage = manage
		e.CanRelease = release
		out = append(out, e)
	}
	success(w, out)
	return rows.Err()
}
func (s *Server) saveExam(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		CourseID        string     `json:"course_id"`
		Title           string     `json:"title"`
		Questions       []Question `json:"questions"`
		DurationMinutes int        `json:"duration_minutes"`
		OpensAt         time.Time  `json:"opens_at"`
		ClosesAt        time.Time  `json:"closes_at"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	c, err := s.getCourse(r.Context(), in.CourseID, actor(r).ID)
	if err != nil {
		return err
	}
	if !c.Active || !s.canManageCourse(r.Context(), c, actor(r).ID) {
		return deny()
	}
	if !required(in.Title, 150) || in.DurationMinutes < 1 || in.DurationMinutes > 240 || !in.ClosesAt.After(in.OpensAt) || in.ClosesAt.Sub(in.OpensAt) > 90*24*time.Hour {
		return bad("请检查标题、时长和考试起止时间")
	}
	if err = validateQuestions(in.Questions); err != nil {
		return err
	}
	raw, _ := json.Marshal(in.Questions)
	id := r.PathValue("exam")
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	action := "exam.create"
	if id == "" {
		id = ID()
		_, err = tx.Exec(r.Context(), `INSERT INTO campus_exams(id,course_id,title,questions,duration_minutes,opens_at,closes_at,created_by) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, id, c.ID, strings.TrimSpace(in.Title), raw, in.DurationMinutes, in.OpensAt, in.ClosesAt, actor(r).ID)
	} else {
		action = "exam.edit"
		tag, er := tx.Exec(r.Context(), `UPDATE campus_exams SET title=$1,questions=$2,duration_minutes=$3,opens_at=$4,closes_at=$5,updated_at=now() WHERE id=$6 AND course_id=$7 AND state='draft'`, strings.TrimSpace(in.Title), raw, in.DurationMinutes, in.OpensAt, in.ClosesAt, id, c.ID)
		err = er
		if err == nil && tag.RowsAffected() != 1 {
			return conflict("只能编辑本课程的草稿")
		}
	}
	if err != nil {
		return err
	}
	if err = txAudit(r.Context(), tx, actor(r), action, id, map[string]string{"school_id": c.SchoolID, "course_id": c.ID}); err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	e, err := s.getExam(r.Context(), id)
	if err != nil {
		return err
	}
	e.CanManage = true
	success(w, e)
	return nil
}

type querier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func loadAttempt(ctx context.Context, db querier, exam, student string) (Attempt, error) {
	var a Attempt
	var ab, mb []byte
	var score int
	err := db.QueryRow(ctx, `SELECT a.student_id,COALESCE(e.real_name,u.name),COALESCE(e.student_no,''),a.state,a.answers,a.marks,a.score,a.feedback,a.started_at,a.deadline_at,a.submitted_at,a.graded_by FROM campus_attempts a JOIN campus_users u ON u.id=a.student_id JOIN campus_exams x ON x.id=a.exam_id LEFT JOIN campus_enrollments e ON e.course_id=x.course_id AND e.student_id=a.student_id WHERE a.exam_id=$1 AND a.student_id=$2`, exam, student).Scan(&a.StudentID, &a.Name, &a.StudentNo, &a.State, &ab, &mb, &score, &a.Feedback, &a.StartedAt, &a.DeadlineAt, &a.SubmittedAt, &a.GradedBy)
	if err == pgx.ErrNoRows {
		return a, notFound()
	}
	if err != nil {
		return a, err
	}
	if err = json.Unmarshal(ab, &a.Answers); err != nil {
		return a, err
	}
	if err = json.Unmarshal(mb, &a.Marks); err != nil {
		return a, err
	}
	a.Score = &score
	return a, nil
}
func (s *Server) examDetail(w http.ResponseWriter, r *http.Request) error {
	e, _, err := s.examContext(r)
	if err != nil {
		return err
	}
	if e.CanManage {
		success(w, map[string]any{"exam": e})
		return nil
	}
	a, err := loadAttempt(r.Context(), s.DB, e.ID, actor(r).ID)
	if err != nil {
		return err
	}
	now := time.Now()
	if e.State == "draft" {
		return notFound()
	}
	if a.State == "assigned" || now.Before(e.OpensAt) {
		e.Questions = nil
	} else if e.State != "released" {
		for i := range e.Questions {
			e.Questions[i].Answer = ""
			e.Questions[i].Explanation = ""
		}
	}
	if e.State != "released" {
		a.Marks = nil
		a.Score = nil
		a.Feedback = ""
		a.GradedBy = nil
	}
	success(w, map[string]any{"exam": e, "attempt": a, "server_time": now})
	return nil
}
func (s *Server) examTransition(w http.ResponseWriter, r *http.Request) error {
	e, c, err := s.examContext(r)
	if err != nil {
		return err
	}
	if !e.CanManage {
		return deny()
	}
	action := r.PathValue("action")
	if action == "release" && !e.CanRelease {
		return deny()
	}
	if action == "publish" {
		var in struct {
			Reviewed bool `json:"reviewed"`
		}
		if err = readJSON(r, &in); err != nil {
			return err
		}
		if !in.Reviewed {
			return bad("发布前请核验题目、答案和评分规则")
		}
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	locked, err := scanExam(tx.QueryRow(r.Context(), `SELECT `+examCols+` FROM campus_exams WHERE id=$1 FOR UPDATE`, e.ID))
	if err != nil {
		return err
	}
	next := ""
	switch action {
	case "publish":
		if locked.State != "draft" || !locked.ClosesAt.After(time.Now()) {
			return conflict("只能发布未过期草稿")
		}
		if err = validateQuestions(locked.Questions); err != nil {
			return err
		}
		tag, er := tx.Exec(r.Context(), `INSERT INTO campus_attempts(exam_id,student_id) SELECT $1,e.student_id FROM campus_enrollments e JOIN campus_roles r ON r.user_id=e.student_id AND r.school_id=$3 AND r.role='student' AND r.active WHERE e.course_id=$2 AND e.status='active'`, e.ID, c.ID, c.SchoolID)
		if er != nil {
			return er
		}
		if tag.RowsAffected() == 0 {
			return bad("课程没有审核通过的学生，不能分发试卷")
		}
		next = "published"
	case "close":
		if locked.State != "published" {
			return conflict("只能结束已分发的考试")
		}
		rows, er := tx.Query(r.Context(), `SELECT student_id,answers FROM campus_attempts WHERE exam_id=$1 AND state='started'`, e.ID)
		if er != nil {
			return er
		}
		type pending struct {
			id string
			a  map[string]string
		}
		ps := []pending{}
		for rows.Next() {
			var p pending
			var raw []byte
			if er = rows.Scan(&p.id, &raw); er != nil {
				rows.Close()
				return er
			}
			if er = json.Unmarshal(raw, &p.a); er != nil {
				rows.Close()
				return er
			}
			ps = append(ps, p)
		}
		er = rows.Err()
		rows.Close()
		if er != nil {
			return er
		}
		for _, p := range ps {
			m := gradeObjective(locked.Questions, p.a)
			raw, _ := json.Marshal(m)
			if _, err = tx.Exec(r.Context(), `UPDATE campus_attempts SET state='submitted',marks=$1,score=$2,submitted_at=now() WHERE exam_id=$3 AND student_id=$4`, raw, sumMarks(m), e.ID, p.id); err != nil {
				return err
			}
		}
		if _, err = tx.Exec(r.Context(), `UPDATE campus_attempts SET state='absent',submitted_at=now() WHERE exam_id=$1 AND state='assigned'`, e.ID); err != nil {
			return err
		}
		next = "closed"
	case "submit-grades":
		if locked.State != "closed" {
			return conflict("请先结束考试并完成阅卷")
		}
		var n int
		if err = tx.QueryRow(r.Context(), `SELECT count(*) FROM campus_attempts WHERE exam_id=$1 AND state NOT IN('graded','absent')`, e.ID).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return conflict("仍有未完成评阅的答卷")
		}
		next = "grades_submitted"
	case "release":
		if locked.State != "grades_submitted" {
			return conflict("教师提交成绩后才能审核发布")
		}
		next = "released"
	default:
		return notFound()
	}
	if _, err = tx.Exec(r.Context(), `UPDATE campus_exams SET state=$1,updated_at=now() WHERE id=$2`, next, e.ID); err != nil {
		return err
	}
	if err = txAudit(r.Context(), tx, actor(r), "exam."+action, e.ID, map[string]string{"school_id": c.SchoolID, "course_id": c.ID, "from": locked.State, "to": next}); err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	success(w, map[string]string{"state": next})
	return nil
}
func (s *Server) startAttempt(w http.ResponseWriter, r *http.Request) error {
	e, _, err := s.examContext(r)
	if err != nil {
		return err
	}
	if e.CanManage {
		return bad("课程管理者不能参加本课程考试")
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	locked, err := scanExam(tx.QueryRow(r.Context(), `SELECT `+examCols+` FROM campus_exams WHERE id=$1 FOR UPDATE`, e.ID))
	if err != nil {
		return err
	}
	a, err := loadAttempt(r.Context(), tx, e.ID, actor(r).ID)
	if err != nil {
		return err
	}
	now := time.Now()
	if locked.State != "published" || now.Before(locked.OpensAt) || !now.Before(locked.ClosesAt) {
		return conflict("当前不在考试开放时间")
	}
	if a.State == "assigned" {
		deadline := now.Add(time.Duration(locked.DurationMinutes) * time.Minute)
		if deadline.After(locked.ClosesAt) {
			deadline = locked.ClosesAt
		}
		if _, err = tx.Exec(r.Context(), `UPDATE campus_attempts SET state='started',started_at=$1,deadline_at=$2 WHERE exam_id=$3 AND student_id=$4`, now, deadline, e.ID, actor(r).ID); err != nil {
			return err
		}
	} else if a.State != "started" {
		return conflict("答卷已经提交，不能重新开始")
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	return s.examDetail(w, r)
}
func (s *Server) saveAttempt(w http.ResponseWriter, r *http.Request) error {
	e, _, err := s.examContext(r)
	if err != nil {
		return err
	}
	if e.CanManage {
		return deny()
	}
	var in struct {
		Answers map[string]string `json:"answers"`
	}
	if err = readJSON(r, &in); err != nil {
		return err
	}
	if in.Answers == nil {
		in.Answers = map[string]string{}
	}
	if err = validAnswers(e.Questions, in.Answers); err != nil {
		return err
	}
	submit := r.Method == "POST"
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	locked, err := scanExam(tx.QueryRow(r.Context(), `SELECT `+examCols+` FROM campus_exams WHERE id=$1 FOR UPDATE`, e.ID))
	if err != nil {
		return err
	}
	a, err := loadAttempt(r.Context(), tx, e.ID, actor(r).ID)
	if err != nil {
		return err
	}
	if submit && (a.State == "submitted" || a.State == "graded") {
		success(w, map[string]string{"state": a.State})
		return nil
	}
	if locked.State != "published" || a.State != "started" || a.DeadlineAt == nil {
		return conflict("考试未开始或答卷已锁定")
	}
	expired := !time.Now().Before(*a.DeadlineAt)
	answers := in.Answers
	if expired {
		answers = a.Answers
	}
	raw, _ := json.Marshal(answers)
	state := "started"
	marks := a.Marks
	score := 0
	if expired || submit {
		state = "submitted"
		marks = gradeObjective(locked.Questions, answers)
		score = sumMarks(marks)
	}
	mb, _ := json.Marshal(marks)
	if _, err = tx.Exec(r.Context(), `UPDATE campus_attempts SET answers=$1,state=$2,marks=$3,score=$4,submitted_at=CASE WHEN $2='submitted' THEN now() ELSE submitted_at END WHERE exam_id=$5 AND student_id=$6`, raw, state, mb, score, e.ID, actor(r).ID); err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	success(w, map[string]any{"state": state, "expired": expired, "server_time": time.Now()})
	return nil
}
func (s *Server) listAttempts(w http.ResponseWriter, r *http.Request) error {
	e, _, err := s.examContext(r)
	if err != nil {
		return err
	}
	if !e.CanManage {
		return deny()
	}
	rows, err := s.DB.Query(r.Context(), `SELECT student_id FROM campus_attempts WHERE exam_id=$1 ORDER BY student_id`, e.ID)
	if err != nil {
		return err
	}
	ids := []string{}
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	out := []Attempt{}
	for _, id := range ids {
		a, er := loadAttempt(r.Context(), s.DB, e.ID, id)
		if er != nil {
			return er
		}
		out = append(out, a)
	}
	success(w, out)
	return nil
}
func (s *Server) gradeAttempt(w http.ResponseWriter, r *http.Request) error {
	e, c, err := s.examContext(r)
	if err != nil {
		return err
	}
	if !e.CanManage {
		return deny()
	}
	var in struct {
		Marks    map[string]int `json:"marks"`
		Feedback string         `json:"feedback"`
	}
	if err = readJSON(r, &in); err != nil {
		return err
	}
	if len([]rune(in.Feedback)) > 5000 {
		return bad("评语过长")
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	locked, err := scanExam(tx.QueryRow(r.Context(), `SELECT `+examCols+` FROM campus_exams WHERE id=$1 FOR UPDATE`, e.ID))
	if err != nil {
		return err
	}
	if locked.State != "closed" {
		return conflict("请先结束考试；提交教务后的成绩不可修改")
	}
	a, err := loadAttempt(r.Context(), tx, e.ID, r.PathValue("student"))
	if err != nil {
		return err
	}
	if a.State != "submitted" && a.State != "graded" {
		return conflict("该学生没有可评阅的答卷")
	}
	m := gradeObjective(locked.Questions, a.Answers)
	needed := map[string]bool{}
	for _, q := range locked.Questions {
		if q.Kind == "short" {
			needed[q.ID] = true
			p, ok := in.Marks[q.ID]
			if !ok || p < 0 || p > q.Points {
				return bad("请逐题评阅简答题，分数不能超出分值")
			}
			m[q.ID] = p
		}
	}
	for id := range in.Marks {
		if !needed[id] {
			return bad("只能提交简答题评分；客观题由服务器判定")
		}
	}
	raw, _ := json.Marshal(m)
	score := sumMarks(m)
	if _, err = tx.Exec(r.Context(), `UPDATE campus_attempts SET state='graded',marks=$1,score=$2,feedback=$3,graded_by=$4,graded_at=now() WHERE exam_id=$5 AND student_id=$6`, raw, score, strings.TrimSpace(in.Feedback), actor(r).ID, e.ID, a.StudentID); err != nil {
		return err
	}
	if err = txAudit(r.Context(), tx, actor(r), "exam.grade", e.ID, map[string]any{"school_id": c.SchoolID, "student_id": a.StudentID, "previous_score": a.Score, "score": score}); err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	success(w, map[string]int{"score": score})
	return nil
}
