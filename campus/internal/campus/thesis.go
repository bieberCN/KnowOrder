package campus

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Thesis is a graduation project record (毕业设计).
type Thesis struct {
	ID           string    `json:"id"`
	StudentID    string    `json:"student_id"`
	StudentName  string    `json:"student_name"`
	TeacherID    string    `json:"teacher_id"`
	TeacherName  string    `json:"teacher_name"`
	Title        string    `json:"title"`
	Status       string    `json:"status"`
	ProposalDoc  string    `json:"proposal_doc"`
	DefenseScore *int      `json:"defense_score,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

var thesisStages = map[string]int{"topic": 0, "proposal": 1, "midterm": 2, "defense": 3, "passed": 4, "failed": 4}

const thesisCols = `t.id,t.student_id,su.name,t.teacher_id,tu.name,t.title,t.status,t.proposal_doc,t.defense_score,t.created_at,t.updated_at`
const thesisJoins = ` FROM campus_thesis t JOIN campus_users su ON su.id=t.student_id JOIN campus_users tu ON tu.id=t.teacher_id `

func scanThesis(row pgx.Row) (Thesis, error) {
	var v Thesis
	err := row.Scan(&v.ID, &v.StudentID, &v.StudentName, &v.TeacherID, &v.TeacherName, &v.Title, &v.Status, &v.ProposalDoc, &v.DefenseScore, &v.CreatedAt, &v.UpdatedAt)
	if err == pgx.ErrNoRows {
		return v, notFound()
	}
	return v, err
}

func (s *Server) getThesis(ctx context.Context, id string) (Thesis, error) {
	return scanThesis(s.DB.QueryRow(ctx, `SELECT `+thesisCols+thesisJoins+`WHERE t.id=$1`, id))
}

// createThesis lets a student pick a topic under a teacher of a school they
// both belong to (学生选题).
func (s *Server) createThesis(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	var in struct {
		TeacherID string `json:"teacher_id"`
		Title     string `json:"title"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	if in.TeacherID == "" || !required(in.Title, 200) {
		return bad("请选择指导教师并填写课题名称")
	}
	var school string
	if err := s.DB.QueryRow(r.Context(), `SELECT s1.school_id FROM campus_roles s1 JOIN campus_roles s2 ON s2.school_id=s1.school_id AND s2.user_id=$2 AND s2.role='teacher' AND s2.active WHERE s1.user_id=$1 AND s1.role='student' AND s1.active LIMIT 1`, a.ID, in.TeacherID).Scan(&school); err == pgx.ErrNoRows {
		return bad("指导教师与当前学生不属于同一学校，请核实")
	} else if err != nil {
		return err
	}
	if in.TeacherID == a.ID {
		return bad("不能选择自己作为指导教师")
	}
	var ongoing bool
	if err := s.DB.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM campus_thesis WHERE student_id=$1 AND status NOT IN('passed','failed'))`, a.ID).Scan(&ongoing); err != nil {
		return err
	}
	if ongoing {
		return conflict("你已有进行中的毕业设计，不能重复选题")
	}
	t := Thesis{ID: ID(), StudentID: a.ID, TeacherID: in.TeacherID, Title: strings.TrimSpace(in.Title), Status: "topic", ProposalDoc: ""}
	if _, err := s.DB.Exec(r.Context(), `INSERT INTO campus_thesis(id,student_id,teacher_id,title,status) VALUES($1,$2,$3,$4,'topic')`, t.ID, t.StudentID, t.TeacherID, t.Title); err != nil {
		return err
	}
	if err := s.auditEvent(r.Context(), a, "thesis.create", t.ID, map[string]any{"school_id": school, "teacher_id": t.TeacherID, "title": t.Title}); err != nil {
		return err
	}
	v, err := s.getThesis(r.Context(), t.ID)
	if err != nil {
		return err
	}
	success(w, v)
	return nil
}

// listThesis returns the caller's own theses with mine=1, or all theses of a
// school for academic admins (?school_id=).
func (s *Server) listThesis(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	var rows pgx.Rows
	var err error
	if r.URL.Query().Get("mine") == "1" {
		rows, err = s.DB.Query(r.Context(), `SELECT `+thesisCols+thesisJoins+`WHERE t.student_id=$1 OR t.teacher_id=$1 ORDER BY t.updated_at DESC`, a.ID)
	} else {
		school := s.schoolFromRequest(r)
		if !s.isAcademic(r.Context(), school, a.ID) {
			return deny()
		}
		rows, err = s.DB.Query(r.Context(), `SELECT `+thesisCols+thesisJoins+`WHERE EXISTS(SELECT 1 FROM campus_roles r WHERE r.user_id=t.student_id AND r.school_id=$1 AND r.role='student' AND r.active) ORDER BY t.updated_at DESC`, school)
	}
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []Thesis{}
	for rows.Next() {
		v, err := scanThesis(rows)
		if err != nil {
			return err
		}
		out = append(out, v)
	}
	success(w, out)
	return rows.Err()
}

// updateThesis lets the supervising teacher advance the status or score
// (校验 teacher_id=actor).
func (s *Server) updateThesis(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	t, err := s.getThesis(r.Context(), r.PathValue("thesis"))
	if err != nil {
		return err
	}
	if t.TeacherID != a.ID {
		return deny()
	}
	var in struct {
		Status       string `json:"status"`
		ProposalDoc  string `json:"proposal_doc"`
		DefenseScore *int   `json:"defense_score"`
	}
	if err = readJSON(r, &in); err != nil {
		return err
	}
	next := t.Status
	if in.Status != "" {
		stage, ok := thesisStages[in.Status]
		if !ok {
			return bad("毕业设计状态无效")
		}
		cur := thesisStages[t.Status]
		if stage <= cur {
			return conflict("状态只能按 topic → proposal → midterm → defense → passed/failed 顺序推进")
		}
		if (in.Status == "passed" || in.Status == "failed") && t.Status != "defense" {
			return conflict("通过答辩后才能评定通过或不通过")
		}
		next = in.Status
	}
	if len([]rune(in.ProposalDoc)) > 500 {
		return bad("开题文档编号或链接过长")
	}
	if in.DefenseScore != nil && (*in.DefenseScore < 0 || *in.DefenseScore > 100) {
		return bad("答辩成绩须为 0–100")
	}
	if (next == "passed" || next == "failed" || next == "defense") && in.DefenseScore == nil && t.DefenseScore == nil {
		return bad("进入答辩及后续阶段需要先录入答辩成绩")
	}
	doc := t.ProposalDoc
	if strings.TrimSpace(in.ProposalDoc) != "" {
		doc = strings.TrimSpace(in.ProposalDoc)
	}
	score := t.DefenseScore
	if in.DefenseScore != nil {
		score = in.DefenseScore
	}
	if _, err = s.DB.Exec(r.Context(), `UPDATE campus_thesis SET status=$1,proposal_doc=$2,defense_score=$3,updated_at=now() WHERE id=$4`, next, doc, score, t.ID); err != nil {
		return err
	}
	if err = s.auditEvent(r.Context(), a, "thesis.update", t.ID, map[string]any{"from": t.Status, "to": next, "student_id": t.StudentID}); err != nil {
		return err
	}
	v, err := s.getThesis(r.Context(), t.ID)
	if err != nil {
		return err
	}
	success(w, v)
	return nil
}
