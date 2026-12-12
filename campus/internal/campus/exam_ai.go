package campus

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
)

// Generation uses the requesting teacher's model authorization, never the shared
// knowledge principal. No student data or unrelated library content is sent.
func (s *Server) generateQuestions(w http.ResponseWriter, r *http.Request) error {
	c, err := s.getCourse(r.Context(), r.PathValue("course"), actor(r).ID)
	if err != nil {
		return err
	}
	practice := strings.HasSuffix(r.URL.Path, "/generate-practice")
	if !c.Active || (!practice && !s.canManageCourse(r.Context(), c, actor(r).ID)) || (practice && (c.EnrollmentStatus != "active" || !s.canReadCourse(r.Context(), c, actor(r).ID))) {
		return deny()
	}
	var in struct {
		ModelID string `json:"model_id"`
		Topic   string `json:"topic"`
		Count   int    `json:"count"`
	}
	if err = readJSON(r, &in); err != nil {
		return err
	}

	if practice {
		rows, er := s.DB.Query(r.Context(), `SELECT e.questions,a.marks FROM campus_exams e JOIN campus_attempts a ON a.exam_id=e.id WHERE e.course_id=$1 AND e.state='released' AND a.student_id=$2 AND a.state='graded' ORDER BY e.created_at DESC LIMIT 20`, c.ID, actor(r).ID)
		if er != nil {
			return er
		}
		topics := []string{}
		for rows.Next() {
			var qb, mb []byte
			if er = rows.Scan(&qb, &mb); er != nil {
				rows.Close()
				return er
			}
			var qs []Question
			var marks map[string]int
			if er = json.Unmarshal(qb, &qs); er != nil {
				rows.Close()
				return er
			}
			if er = json.Unmarshal(mb, &marks); er != nil {
				rows.Close()
				return er
			}
			for _, q := range qs {
				if marks[q.ID] < q.Points {
					t := q.KnowledgePoint
					if t == "" {
						t = string([]rune(q.Prompt)[:min(100, len([]rune(q.Prompt)))])
					}
					topics = append(topics, t)
				}
			}
		}
		er = rows.Err()
		rows.Close()
		if er != nil {
			return er
		}
		if len(topics) == 0 {
			return bad("暂无已发布成绩的错题，不能生成错题巩固练习")
		}
		if len(topics) > 20 {
			topics = topics[:20]
		}
		in.Topic = "围绕这些来自本人已发布成绩错题的薄弱点生成新的巩固练习：" + strings.Join(topics, "；")
	}
	if practice && len([]rune(in.Topic)) > 2000 {
		in.Topic = string([]rune(in.Topic)[:2000])
	}
	if !required(in.ModelID, 100) || !required(in.Topic, 2000) || in.Count < 1 || in.Count > 10 {
		return bad("请选择模型、填写知识点，并将题量设为 1—10")
	}
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	prompt := fmt.Sprintf("为计算机科学与技术专业课程《%s》生成%d道试题。知识点与要求：%s。仅输出JSON数组，不使用Markdown。每题格式：{\"kind\":\"single或multiple或short\",\"prompt\":\"题干\",\"options\":[\"选项文本\",\"选项文本\"],\"answer\":\"选择题字母A或多选A,C，简答题为参考答案\",\"explanation\":\"解析\",\"points\":10,\"knowledge_point\":\"知识点\"}。选项2至6个，不在文本前加字母。简答题options为空数组。单题分值1至100。必须准确、有明确答案。", c.Name, in.Count, in.Topic)
	mw.WriteField("input", prompt)
	mw.WriteField("documents", "[]")
	mw.WriteField("options", `{"system_prompt":"你是计算机专业教师，生成供教师审核的试题草稿。仅返回指定JSON结构。","temperature":0.4,"max_tokens":6000,"thinking":false}`)
	mw.Close()
	resp, err := s.Engine.request(r.Context(), "POST", "/api/v1/models/"+url.PathEscape(in.ModelID)+"/debug", &body, mw.FormDataContentType(), token)
	if err != nil {
		return apiError{502, "AI 出题请求未完成，请检查模型配置或减少题量后重试"}
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return apiError{502, "当前账号无法调用该模型，请在模型设置中检查权限与配置"}
	}
	var result struct {
		Success bool `json:"success"`
		Data    struct {
			OK  bool `json:"ok"`
			Raw struct {
				Content string `json:"content"`
			} `json:"raw_response"`
		} `json:"data"`
	}
	if err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result); err != nil || !result.Success || !result.Data.OK {
		return apiError{502, "模型未完成出题，请检查模型配置后重试"}
	}
	content := result.Data.Raw.Content
	a, b := strings.Index(content, "["), strings.LastIndex(content, "]")
	if a < 0 || b < a {
		return apiError{502, "模型没有返回有效题目数组，请重试"}
	}
	var qs []Question
	if err = json.Unmarshal([]byte(content[a:b+1]), &qs); err != nil {
		return apiError{502, "模型返回的格式不正确，请重试"}
	}
	if len(qs) != in.Count {
		return apiError{502, "模型生成题量与要求不符，请重试"}
	}
	for i := range qs {
		qs[i].ID = ""
	}
	if err = validateQuestions(qs); err != nil {
		return apiError{502, "模型生成的题目未通过格式校验，请调整要求后重试"}
	}
	if err = s.auditEvent(r.Context(), actor(r), map[bool]string{false: "exam.ai_draft", true: "practice.ai_generate"}[practice], c.ID, map[string]any{"school_id": c.SchoolID, "course_id": c.ID, "count": len(qs), "model_id": in.ModelID}); err != nil {
		return err
	}
	success(w, map[string]any{"questions": qs, "review_required": !practice, "practice_only": practice})
	return nil
}

// Wrong-book answers become visible only after academic release. Each entry is
// scoped to the logged-in student's immutable paper snapshot.
func (s *Server) wrongQuestions(w http.ResponseWriter, r *http.Request) error {
	c, err := s.getCourse(r.Context(), r.PathValue("course"), actor(r).ID)
	if err != nil {
		return err
	}
	if !s.canReadCourse(r.Context(), c, actor(r).ID) {
		return notFound()
	}
	rows, err := s.DB.Query(r.Context(), `SELECT e.id,e.title,e.questions,a.answers,a.marks FROM campus_exams e JOIN campus_attempts a ON a.exam_id=e.id WHERE e.course_id=$1 AND e.state='released' AND a.student_id=$2 AND a.state='graded' ORDER BY e.created_at DESC`, c.ID, actor(r).ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, title string
		var qb, ab, mb []byte
		if err = rows.Scan(&id, &title, &qb, &ab, &mb); err != nil {
			return err
		}
		var qs []Question
		var answers map[string]string
		var marks map[string]int
		if err = json.Unmarshal(qb, &qs); err != nil {
			return err
		}
		if err = json.Unmarshal(ab, &answers); err != nil {
			return err
		}
		if err = json.Unmarshal(mb, &marks); err != nil {
			return err
		}
		for _, q := range qs {
			if marks[q.ID] < q.Points {
				out = append(out, map[string]any{"exam_id": id, "exam_title": title, "question": q, "my_answer": answers[q.ID], "score": marks[q.ID]})
			}
		}
	}
	success(w, out)
	return rows.Err()
}
