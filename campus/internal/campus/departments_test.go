package campus

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestDedupeClassIDs(t *testing.T) {
	got := dedupeStrings([]string{" a ", "b", "", "a", "c"})
	if len(got) != 3 || got[0] != "a" || got[1] != "b" || got[2] != "c" {
		t.Fatalf("unexpected dedupe result: %v", got)
	}
	if !containsString(got, "b") || containsString(got, "x") {
		t.Fatal("containsString failed")
	}
}

// TestDepartmentInviteLifecycle covers permission boundaries (academic can
// create departments/majors/invites, teacher gets 403) and the department
// invite join flow with class-range enforcement. Skipped without an isolated
// CAMPUS_TEST_DATABASE_URL (never runs against the production database).
func TestDepartmentInviteLifecycle(t *testing.T) {
	url := os.Getenv("CAMPUS_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set CAMPUS_TEST_DATABASE_URL for isolated PostgreSQL integration")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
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
			id := r.Header.Get("Authorization")
			if len(id) <= len("Bearer ") {
				w.WriteHeader(401)
				return
			}
			id = id[len("Bearer "):]
			json.NewEncoder(w).Encode(map[string]any{"success": true, "data": map[string]any{"user": map[string]any{"id": id, "email": id + "@test.edu", "username": id}}})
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
		return out
	}
	data := func(v map[string]any) map[string]any { return v["data"].(map[string]any) }
	var school string
	db.QueryRow(ctx, "SELECT id FROM campus_schools").Scan(&school)
	// 目标账号需要先登录一次校园入口（auth 中间件写入 campus_users），与现有测试一致。
	call("teacher", "GET", "/me", nil, 200)
	call("admin", "POST", "/roles", map[string]string{"school_id": school, "user_id": "teacher", "role": "teacher"}, 200)

	// 院系/专业权限：academic 可建、teacher 403，academic/teacher 可列。
	dep := data(call("admin", "POST", "/departments", map[string]string{"school_id": school, "name": "计算机学院", "code": "CS"}, 200))
	call("teacher", "POST", "/departments", map[string]string{"school_id": school, "name": "冒牌院系", "code": "X"}, 403)
	call("admin", "POST", "/departments", map[string]string{"school_id": school, "name": "计算机学院", "code": "CS2"}, 409)
	call("teacher", "GET", "/departments?school_id="+school, nil, 200)
	call("student", "GET", "/departments?school_id="+school, nil, 403)
	call("admin", "POST", "/majors", map[string]string{"school_id": school, "department_id": dep["id"].(string), "name": "软件工程", "code": "SE"}, 200)
	call("teacher", "POST", "/majors", map[string]string{"school_id": school, "department_id": dep["id"].(string), "name": "冒牌专业", "code": "X"}, 403)
	call("admin", "GET", "/majors?school_id="+school+"&department_id="+dep["id"].(string), nil, 200)

	// 院系邀请：academic 生成，class_ids 限制班级范围。
	cl := data(call("admin", "POST", "/classes", map[string]any{"school_id": school, "name": "2601", "major": "软件工程", "admission_year": 2026, "program_version": "2026版"}, 200))["id"].(string)
	cl2 := data(call("admin", "POST", "/classes", map[string]any{"school_id": school, "name": "2602", "major": "网络工程", "admission_year": 2026, "program_version": "2026版"}, 200))["id"].(string)
	call("teacher", "POST", "/departments/"+dep["id"].(string)+"/invites", map[string]any{"class_ids": []string{cl}, "valid_days": 7, "max_uses": 10}, 403)
	inv := data(call("admin", "POST", "/departments/"+dep["id"].(string)+"/invites", map[string]any{"class_ids": []string{cl}, "valid_days": 7, "max_uses": 10}, 200))
	if len(inv["token"].(string)) != 43 {
		t.Fatal("department invite token has wrong length")
	}
	call("teacher", "GET", "/departments/"+dep["id"].(string)+"/invites", nil, 403)
	listed := call("admin", "GET", "/departments/"+dep["id"].(string)+"/invites", nil, 200)
	if len(listed["data"].([]any)) != 1 {
		t.Fatalf("expected 1 department invite, got %v", listed["data"])
	}
	// 学生加入：班级须在邀请允许范围内。
	join := func(user, token, no, name, classID string, status int) map[string]any {
		return call(user, "POST", "/join", map[string]string{"token": token, "student_no": no, "real_name": name, "class_id": classID}, status)
	}
	join("student", inv["token"].(string), "2026001", "张同学", cl, 200)
	join("student2", inv["token"].(string), "2026002", "李同学", cl2, 400) // 班级不在邀请范围
	join("student2", inv["token"].(string), "2026002", "李同学", cl, 200)
	join("student2", inv["token"].(string), "2026002", "李同学", cl, 200) // 幂等重放，不消耗次数
	var profileDepartment, profileClass string
	if err = db.QueryRow(ctx, `SELECT department_id,class_id FROM campus_profiles WHERE school_id=$1 AND user_id='student'`, school).Scan(&profileDepartment, &profileClass); err != nil {
		t.Fatal(err)
	}
	if profileDepartment != dep["id"].(string) || profileClass != cl {
		t.Fatalf("profile affiliation not recorded: department=%s class=%s", profileDepartment, profileClass)
	}
	var uses int
	db.QueryRow(ctx, `SELECT uses FROM campus_invites WHERE token_hash=$1`, HashToken(inv["token"].(string))).Scan(&uses)
	if uses != 2 {
		t.Fatalf("department invite consumed %d uses, want 2", uses)
	}
	// 空 class_ids 的院系邀请：可加入该院系班级，拒绝已归属其他院系的班级。
	dep2 := data(call("admin", "POST", "/departments", map[string]string{"school_id": school, "name": "外国语学院", "code": "FL"}, 200))
	if _, err = db.Exec(ctx, `UPDATE campus_classes SET department_id=$1 WHERE id=$2`, dep2["id"].(string), cl2); err != nil {
		t.Fatal(err)
	}
	inv2 := data(call("admin", "POST", "/departments/"+dep2["id"].(string)+"/invites", map[string]any{"valid_days": 7, "max_uses": 10}, 200))
	join("student3", inv2["token"].(string), "2026003", "王同学", cl2, 200)
	if _, err = db.Exec(ctx, `UPDATE campus_classes SET department_id=$1 WHERE id=$2`, dep["id"].(string), cl); err != nil {
		t.Fatal(err)
	}
	join("student5", inv2["token"].(string), "2026005", "陈同学", cl, 400) // cl 已归属其他院系

	// 课程邀请（回归）：type='course' 默认路径保持原行为。
	course := data(call("teacher", "POST", "/courses", map[string]string{"school_id": school, "class_id": cl, "name": "C语言", "code": "CS101", "term": "2026秋", "teacher_id": "teacher"}, 200))
	iv := data(call("teacher", "POST", "/courses/"+course["id"].(string)+"/invites", map[string]any{"valid_days": 7, "max_uses": 5, "require_approval": true}, 200))
	call("student4", "POST", "/join", map[string]string{"token": iv["token"].(string), "student_no": "2026004", "real_name": "赵同学"}, 200)

	// 迁移幂等：v3 追加段（ALTER ... IF NOT EXISTS）可在已迁移库上重复执行。
	if err = s.Migrate(ctx); err != nil {
		t.Fatalf("schema migration is not idempotent: %v", err)
	}
}
