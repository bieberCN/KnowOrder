package campus

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestTokenAndRoles(t *testing.T) {
	a, h := Token()
	b, _ := Token()
	if len(a) != 43 || a == b || h != HashToken(a) || strings.Contains(h, a) {
		t.Fatal("invalid invitation token")
	}
	for _, r := range []string{"admin", "owner", "", "Teacher"} {
		if RoleValid(r) {
			t.Fatal("accepted invalid role", r)
		}
	}
}

func TestCampusAuthorizationLifecycle(t *testing.T) {
	url := os.Getenv("CAMPUS_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set CAMPUS_TEST_DATABASE_URL for isolated PostgreSQL integration")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Second)
	defer cancel()
	adminDB, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer adminDB.Close()
	schema := "test_" + ID()
	if _, err = adminDB.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer adminDB.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	cfg.ConnConfig.RuntimeParams["synchronous_commit"] = "off"
	cfg.MaxConns = 8
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/auth/me" {
			id := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			if id == "bad" || id == "" {
				w.WriteHeader(401)
				return
			}
			json.NewEncoder(w).Encode(map[string]any{"success": true, "data": map[string]any{"user": map[string]any{"id": id, "email": id + "@test.edu", "username": id}}})
			return
		}
		if r.URL.Path == "/api/v1/auth/login" {
			fmt.Fprint(w, `{"success":true,"token":"SERVICE_SECRET"}`)
			return
		}
		if r.URL.Path == "/api/v1/knowledge-bases" {
			json.NewEncoder(w).Encode(map[string]any{"success": true, "data": map[string]string{"id": "engine-" + ID()}})
			return
		}
		if r.URL.Path == "/api/v1/models/mock/debug" {
			if r.Header.Get("Authorization") != "Bearer teacher" && r.Header.Get("Authorization") != "Bearer student" {
				t.Error("AI used service principal or wrong user")
			}
			json.NewEncoder(w).Encode(map[string]any{"success": true, "data": map[string]any{"ok": true, "raw_response": map[string]any{"content": `[{"kind":"single","prompt":"下标从哪里开始？","options":["0","1"],"answer":"A","points":10,"knowledge_point":"数组"}]`}}})
			return
		}
		if strings.HasSuffix(r.URL.Path, "/download") {
			fmt.Fprint(w, "published material")
			return
		}
		w.WriteHeader(404)
	}))
	defer upstream.Close()
	s := &Server{DB: db, Engine: &Engine{BaseURL: upstream.URL, Email: "engine", Password: "secret", Client: upstream.Client()}}
	if err = s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err = s.InitialGrant(ctx, "admin", "admin@test.edu", "admin", "测试学校"); err != nil {
		t.Fatal(err)
	}
	h := s.Handler()
	call := func(user, method, path string, body any, status int) map[string]any {
		t.Helper()
		var buf bytes.Buffer
		if body != nil {
			json.NewEncoder(&buf).Encode(body)
		}
		r := httptest.NewRequest(method, "/api/v1/campus"+path, &buf).WithContext(ctx)
		if user != "" {
			r.Header.Set("Authorization", "Bearer "+user)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status {
			t.Errorf("%s %s as %s: got %d want %d: %s", method, path, user, w.Code, status, w.Body.String())
		}
		var out map[string]any
		json.Unmarshal(w.Body.Bytes(), &out)
		if strings.Contains(w.Body.String(), "SERVICE_SECRET") || strings.Contains(w.Body.String(), "upstream_id") {
			t.Fatal("engine credentials/IDs leaked")
		}
		return out
	}
	data := func(v map[string]any) map[string]any { return v["data"].(map[string]any) }
	call("", "GET", "/me", nil, 401)
	call("bad", "GET", "/me", nil, 401)
	for _, u := range []string{"teacher", "other", "student", "stranger"} {
		call(u, "GET", "/me", nil, 200)
	}
	var school string
	db.QueryRow(ctx, "SELECT id FROM campus_schools").Scan(&school)
	call("student", "POST", "/roles", map[string]string{"school_id": school, "user_id": "student", "role": "academic"}, 403)
	call("admin", "DELETE", "/roles/admin/academic?school_id="+school, nil, 409)
	for _, u := range []string{"teacher", "other"} {
		call("admin", "POST", "/roles", map[string]string{"school_id": school, "user_id": u, "role": "teacher"}, 200)
	}
	cl := data(call("admin", "POST", "/classes", map[string]any{"school_id": school, "name": "2601", "major": "计算机科学与技术", "admission_year": 2026, "program_version": "2026版"}, 200))["id"].(string)
	c := data(call("teacher", "POST", "/courses", map[string]string{"school_id": school, "class_id": cl, "name": "C语言", "code": "CS101", "term": "2026秋", "teacher_id": "teacher"}, 200))["id"].(string)
	call("other", "POST", "/courses/"+c+"/invites", map[string]any{"valid_days": 7, "max_uses": 1, "require_approval": true}, 403)
	inv := data(call("teacher", "POST", "/courses/"+c+"/invites", map[string]any{"valid_days": 7, "max_uses": 1, "require_approval": true}, 200))
	token := inv["token"].(string)
	join := map[string]string{"token": token, "student_no": "2026001", "real_name": "张同学"}
	call("student", "POST", "/join", join, 200)
	call("student", "POST", "/join", join, 200)
	call("stranger", "POST", "/join", map[string]string{"token": token, "student_no": "2026002", "real_name": "李同学"}, 409)
	call("student", "GET", "/libraries?course_id="+c, nil, 404)
	call("teacher", "PATCH", "/courses/"+c+"/members/student", map[string]string{"status": "active"}, 200)
	l := data(call("teacher", "POST", "/libraries", map[string]string{"name": "课程材料", "scope": "course", "course_id": c}, 200))["id"].(string)
	fid := ID()
	_, err = db.Exec(ctx, `INSERT INTO campus_files(id,library_id,upstream_id,name,size,created_by) VALUES($1,$2,'engine-file','test.txt',12,'teacher')`, fid, l)
	if err != nil {
		t.Fatal(err)
	}
	call("student", "GET", "/files/"+fid+"/download", nil, 404)
	listed := data(call("student", "GET", "/libraries/"+l+"/files", nil, 200))
	if len(listed["files"].([]any)) != 0 {
		t.Fatal("student saw draft")
	}
	call("student", "PATCH", "/files/"+fid, map[string]bool{"published": true}, 404)
	call("teacher", "PATCH", "/files/"+fid, map[string]bool{"published": true}, 200)
	call("student", "GET", "/files/"+fid+"/download", nil, 200)
	// Examination lifecycle: immutable paper, server-only grading, release boundary.
	qs := []map[string]any{{"id": "choice", "kind": "single", "prompt": "C语言数组下标从多少开始？", "options": []string{"0", "1"}, "answer": "A", "explanation": "下标从0开始", "points": 30, "knowledge_point": "数组"}, {"id": "essay", "kind": "short", "prompt": "解释循环的终止条件", "options": []string{}, "answer": "循环条件为假时退出", "explanation": "说明条件判断与退出", "points": 70, "knowledge_point": "循环"}}
	paper := map[string]any{"course_id": c, "title": "C语言单元测验", "questions": qs, "duration_minutes": 30, "opens_at": time.Now().Add(-time.Minute).UTC().Format(time.RFC3339), "closes_at": time.Now().Add(time.Hour).UTC().Format(time.RFC3339)}
	ex := data(call("teacher", "POST", "/exams", paper, 200))["id"].(string)
	call("student", "GET", "/exams/"+ex, nil, 404)
	call("other", "GET", "/exams/"+ex, nil, 404)
	call("teacher", "POST", "/exams/"+ex+"/actions/publish", map[string]bool{"reviewed": false}, 400)
	call("teacher", "POST", "/exams/"+ex+"/actions/publish", map[string]bool{"reviewed": true}, 200)
	call("teacher", "PUT", "/exams/"+ex, paper, 409)
	before := data(call("student", "GET", "/exams/"+ex, nil, 200))
	if _, ok := before["exam"].(map[string]any)["questions"]; ok {
		t.Fatal("paper leaked before start")
	}
	started := data(call("student", "POST", "/exams/"+ex+"/start", map[string]any{}, 200))
	deadline := started["attempt"].(map[string]any)["deadline_at"]
	for _, q := range started["exam"].(map[string]any)["questions"].([]any) {
		if q.(map[string]any)["answer"] != nil || q.(map[string]any)["explanation"] != nil {
			t.Fatal("answer leaked before grade release")
		}
	}
	again := data(call("student", "POST", "/exams/"+ex+"/start", map[string]any{}, 200))
	if again["attempt"].(map[string]any)["deadline_at"] != deadline {
		t.Fatal("retry extended exam timer")
	}
	call("stranger", "POST", "/exams/"+ex+"/start", map[string]any{}, 404)
	call("student", "PUT", "/exams/"+ex+"/attempt", map[string]any{"answers": map[string]string{"choice": "A", "essay": "条件为假时结束"}}, 200)
	call("student", "POST", "/exams/"+ex+"/submit", map[string]any{"answers": map[string]string{"choice": "A"}, "score": 100}, 400)
	call("student", "POST", "/exams/"+ex+"/submit", map[string]any{"answers": map[string]string{"choice": "A", "essay": "条件为假时结束"}}, 200)
	call("student", "POST", "/exams/"+ex+"/submit", map[string]any{"answers": map[string]string{}}, 200)
	call("student", "PUT", "/exams/"+ex+"/attempt", map[string]any{"answers": map[string]string{}}, 409)
	hidden := data(call("student", "GET", "/exams/"+ex, nil, 200))
	if hidden["attempt"].(map[string]any)["score"] != nil {
		t.Fatal("unreleased score leaked")
	}
	call("student", "GET", "/exams/"+ex+"/attempts", nil, 403)
	call("teacher", "POST", "/exams/"+ex+"/actions/close", map[string]any{}, 200)
	call("teacher", "POST", "/exams/"+ex+"/actions/submit-grades", map[string]any{}, 409)
	call("teacher", "PATCH", "/exams/"+ex+"/attempts/student", map[string]any{"marks": map[string]int{"essay": 71}}, 400)
	call("teacher", "PATCH", "/exams/"+ex+"/attempts/student", map[string]any{"marks": map[string]int{"essay": 50, "choice": 30}}, 400)
	call("teacher", "PATCH", "/exams/"+ex+"/attempts/student", map[string]any{"marks": map[string]int{"essay": 50}, "feedback": "注意终止条件"}, 200)
	call("teacher", "POST", "/exams/"+ex+"/actions/submit-grades", map[string]any{}, 200)
	call("teacher", "POST", "/exams/"+ex+"/actions/release", map[string]any{}, 403)
	call("teacher", "PATCH", "/exams/"+ex+"/attempts/student", map[string]any{"marks": map[string]int{"essay": 70}}, 409)
	call("admin", "POST", "/exams/"+ex+"/actions/release", map[string]any{}, 200)
	released := data(call("student", "GET", "/exams/"+ex, nil, 200))
	if released["attempt"].(map[string]any)["score"] != float64(80) {
		t.Fatal("wrong released grade")
	}
	wrongBook := call("student", "GET", "/courses/"+c+"/wrong-questions", nil, 200)["data"].([]any)
	if len(wrongBook) != 1 {
		t.Fatal("wrong book must include only partial-credit short answer")
	}
	call("student", "POST", "/courses/"+c+"/generate-questions", map[string]any{"model_id": "mock", "topic": "数组", "count": 1}, 403)
	call("teacher", "POST", "/courses/"+c+"/generate-questions", map[string]any{"model_id": "mock", "topic": "数组", "count": 1}, 200)
	call("student", "POST", "/courses/"+c+"/generate-practice", map[string]any{"model_id": "mock", "count": 1}, 200)
	// Late writes cannot replace the last answer saved before the server deadline.
	ex2 := data(call("teacher", "POST", "/exams", paper, 200))["id"].(string)
	call("teacher", "POST", "/exams/"+ex2+"/actions/publish", map[string]bool{"reviewed": true}, 200)
	call("student", "POST", "/exams/"+ex2+"/start", map[string]any{}, 200)
	call("student", "PUT", "/exams/"+ex2+"/attempt", map[string]any{"answers": map[string]string{"choice": "B"}}, 200)
	if _, er := db.Exec(ctx, `UPDATE campus_attempts SET deadline_at=now()-interval '1 minute' WHERE exam_id=$1 AND student_id='student'`, ex2); er != nil {
		t.Fatal(er)
	}
	call("student", "POST", "/exams/"+ex2+"/submit", map[string]any{"answers": map[string]string{"choice": "A"}}, 200)
	var lateAnswer string
	if er := db.QueryRow(ctx, `SELECT answers->>'choice' FROM campus_attempts WHERE exam_id=$1 AND student_id='student'`, ex2).Scan(&lateAnswer); er != nil || lateAnswer != "B" {
		t.Fatal("late response replaced stored answer")
	}
	private := data(call("student", "POST", "/libraries", map[string]string{"name": "个人笔记", "scope": "personal"}, 200))["id"].(string)
	call("admin", "GET", "/libraries/"+private+"/files", nil, 404)
	call("teacher", "GET", "/libraries/"+private+"/files", nil, 404)
	call("teacher", "PATCH", "/courses/"+c+"/members/student", map[string]string{"status": "revoked"}, 200)
	call("student", "GET", "/files/"+fid+"/download", nil, 404)
	call("student", "POST", "/join", join, 403)
	// A one-seat invitation stays bounded under simultaneous requests and pool pressure.
	iv := data(call("teacher", "POST", "/courses/"+c+"/invites", map[string]any{"valid_days": 7, "max_uses": 1, "require_approval": true}, 200))
	var wg sync.WaitGroup
	codes := make(chan int, 12)
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			b, _ := json.Marshal(map[string]string{"token": iv["token"].(string), "student_no": fmt.Sprint("C", i), "real_name": "并发"})
			r := httptest.NewRequest("POST", "/api/v1/campus/join", bytes.NewReader(b)).WithContext(ctx)
			r.Header.Set("Authorization", fmt.Sprint("Bearer concurrent", i))
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			codes <- w.Code
		}(i)
	}
	wg.Wait()
	close(codes)
	ok := 0
	for code := range codes {
		if code == 200 {
			ok++
		} else if code != 409 {
			t.Errorf("unexpected concurrent status %d", code)
		}
	}
	if ok != 1 {
		t.Fatalf("one-seat invite accepted %d requests", ok)
	}
	if err = s.InitialGrant(ctx, "stranger", "stranger@test.edu", "stranger", "不应重置"); err != nil {
		t.Fatal(err)
	}
	if s.isAcademic(ctx, school, "stranger") {
		t.Fatal("bootstrap granted twice")
	}
}
