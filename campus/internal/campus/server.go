package campus

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

//go:embed schema.sql
var schema embed.FS

type Server struct {
	DB             *pgxpool.Pool
	Redis          *redis.Client
	Engine         *Engine
	BootstrapEmail string
	BootstrapID    string
	mux            *http.ServeMux
	tokenMu        sync.Mutex
	studentTokens  map[string]cachedStudentToken
}
type actorKey struct{}
type apiError struct {
	Status  int
	Message string
}

func (e apiError) Error() string    { return e.Message }
func deny() error                   { return apiError{403, "没有执行此操作的权限"} }
func notFound() error               { return apiError{404, "资源不存在或无权访问"} }
func bad(message string) error      { return apiError{400, message} }
func conflict(message string) error { return apiError{409, message} }
func ID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}
func Token() (string, string) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	token := base64.RawURLEncoding.EncodeToString(b[:])
	return token, HashToken(token)
}
func HashToken(token string) string {
	s := sha256.Sum256([]byte(token))
	return hex.EncodeToString(s[:])
}
func actor(r *http.Request) Actor { return r.Context().Value(actorKey{}).(Actor) }
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
func success(w http.ResponseWriter, v any) {
	writeJSON(w, 200, map[string]any{"success": true, "data": v})
}
func readJSON(r *http.Request, v any) error {
	d := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return bad("请求内容格式不正确")
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return bad("请求包含多余内容")
	}
	return nil
}
func required(v string, max int) bool {
	v = strings.TrimSpace(v)
	return len(v) > 0 && len([]rune(v)) <= max
}
func RoleValid(role string) bool { return role == "academic" || role == "teacher" || role == "student" }
func (s *Server) Migrate(ctx context.Context) error {
	body, err := schema.ReadFile("schema.sql")
	if err != nil {
		return err
	}
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(6723901)"); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, string(body)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (s *Server) Handler() http.Handler {
	m := http.NewServeMux()
	s.mux = m
	m.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		if s.DB.Ping(r.Context()) != nil {
			writeJSON(w, 503, map[string]any{"success": false})
			return
		}
		success(w, map[string]any{"status": "ready", "version": "campus-exams-2"})
	})
	// 验证码端点（无需认证）
	m.HandleFunc("GET /api/v1/auth/captcha", func(w http.ResponseWriter, r *http.Request) {
		if err := s.handleCaptcha(w, r); err != nil {
			log.Printf("captcha generation failed: %v", err)
			writeJSON(w, 500, map[string]any{"success": false, "message": "验证码生成失败"})
		}
	})
	// 邀请开通（无需认证）：新用户凭邀请码自助开户；preview 供表单读取邀请类型与可选班级/院系
	m.HandleFunc("GET /api/v1/campus/onboard/preview", s.public(s.previewOnboard))
	m.HandleFunc("POST /api/v1/campus/onboard", s.public(s.onboard))
	route := func(pattern string, fn func(http.ResponseWriter, *http.Request) error) {
		m.HandleFunc(pattern, s.auth(fn))
	}
	p := "/api/v1/campus"
	route("GET "+p+"/me", s.me)
	route("POST "+p+"/bootstrap", s.bootstrap)
	route("GET "+p+"/directory", s.directory)
	route("GET "+p+"/roles", s.listRoles)
	route("POST "+p+"/roles", s.grantRole)
	route("DELETE "+p+"/roles/{user}/{role}", s.revokeRole)
	route("POST "+p+"/students/import", s.importStudents)
	route("GET "+p+"/classes", s.listClasses)
	route("POST "+p+"/classes", s.createClass)
	route("GET "+p+"/classes/{class}/students", s.classStudents)
	route("GET "+p+"/classes/{class}/grades", s.classGrades)
	route("GET "+p+"/departments", s.listDepartments)
	route("POST "+p+"/departments", s.createDepartment)
	route("PATCH "+p+"/departments/{department}", s.updateDepartment)
	route("DELETE "+p+"/departments/{department}", s.deleteDepartment)
	route("GET "+p+"/majors", s.listMajors)
	route("POST "+p+"/majors", s.createMajor)
	route("PATCH "+p+"/majors/{major}", s.updateMajor)
	route("DELETE "+p+"/majors/{major}", s.deleteMajor)
	route("GET "+p+"/departments/{department}/invites", s.listDepartmentInvites)
	route("POST "+p+"/departments/{department}/invites", s.createDepartmentInvite)
	route("DELETE "+p+"/departments/{department}/invites/{invite}", s.revokeDepartmentInvite)
	route("GET "+p+"/teacher-invites", s.listTeacherInvites)
	route("POST "+p+"/teacher-invites", s.createTeacherInvite)
	route("DELETE "+p+"/teacher-invites/{invite}", s.revokeTeacherInvite)
	route("GET "+p+"/courses", s.listCourses)
	route("POST "+p+"/courses", s.createCourse)
	route("GET "+p+"/courses/{course}", s.courseDetail)
	route("GET "+p+"/courses/{course}/members", s.listMembers)
	route("PATCH "+p+"/courses/{course}/members/{student}", s.reviewMember)
	route("GET "+p+"/courses/{course}/invites", s.listInvites)
	route("POST "+p+"/courses/{course}/invites", s.createInvite)
	route("DELETE "+p+"/courses/{course}/invites/{invite}", s.revokeInvite)
	route("POST "+p+"/join", s.join)
	route("GET "+p+"/libraries", s.listLibraries)
	route("POST "+p+"/libraries", s.createLibrary)
	route("GET "+p+"/libraries/{library}/files", s.listFiles)
	route("POST "+p+"/libraries/{library}/files", s.uploadFile)
	route("GET "+p+"/files/{file}/download", s.downloadFile)
	route("PATCH "+p+"/files/{file}", s.publishFile)
	route("GET "+p+"/audit", s.audit)
	route("GET "+p+"/courses/{course}/exams", s.listExams)
	route("POST "+p+"/courses/{course}/generate-questions", s.generateQuestions)
	route("GET "+p+"/courses/{course}/wrong-questions", s.wrongQuestions)
	route("POST "+p+"/courses/{course}/generate-practice", s.generateQuestions)
	route("POST "+p+"/exams", s.saveExam)
	route("PUT "+p+"/exams/{exam}", s.saveExam)
	route("GET "+p+"/exams/{exam}", s.examDetail)
	route("POST "+p+"/exams/{exam}/actions/{action}", s.examTransition)
	route("POST "+p+"/exams/{exam}/start", s.startAttempt)
	route("PUT "+p+"/exams/{exam}/attempt", s.saveAttempt)
	route("POST "+p+"/exams/{exam}/submit", s.saveAttempt)
	route("GET "+p+"/exams/{exam}/attempts", s.listAttempts)
	route("PATCH "+p+"/exams/{exam}/attempts/{student}", s.gradeAttempt)
	route("GET "+p+"/courses/{course}/schedules", s.listSchedules)
	route("POST "+p+"/courses/{course}/schedules", s.createSchedule)
	route("GET "+p+"/courses/{course}/gradebook", s.listGradebook)
	route("PUT "+p+"/courses/{course}/gradebook/{student}", s.putGradebook)
	route("POST "+p+"/courses/{course}/gradebook/submit", s.submitGradebook)
	route("POST "+p+"/courses/{course}/gradebook/review", s.reviewGradebook)
	route("GET "+p+"/me/credits", s.myCredits)
	route("GET "+p+"/me/schedules", s.meSchedules)
	route("GET "+p+"/me/grades", s.myGrades)
	route("POST "+p+"/thesis", s.createThesis)
	route("GET "+p+"/thesis", s.listThesis)
	route("PATCH "+p+"/thesis/{thesis}", s.updateThesis)
	route("POST "+p+"/spaces/ensure", s.ensureSpace)
	route("GET "+p+"/spaces", s.listSpaces)
	route("POST "+p+"/spaces/{space}/grant", s.grantSpace)
	route("POST "+p+"/spaces/{space}/sync", s.syncSpace)
	route("POST "+p+"/school-org/sync", s.syncSchoolOrg)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("campus recovered: %T", rec)
				writeJSON(w, 500, map[string]any{"success": false, "message": "服务暂时不可用"})
			}
		}()
		m.ServeHTTP(w, r)
	})
}

// public exposes a campus handler without authentication (invite onboarding).
// Error mapping mirrors auth(): apiError becomes its status+message, anything
// else is logged and answered as a generic 500.
func (s *Server) public(fn func(http.ResponseWriter, *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := fn(w, r); err != nil {
			var e apiError
			if errors.As(err, &e) {
				writeJSON(w, e.Status, map[string]any{"success": false, "message": e.Message})
				return
			}
			log.Printf("campus public request failed: %s %s: %v", r.Method, r.URL.Path, err)
			writeJSON(w, 500, map[string]any{"success": false, "message": "操作未完成，请重试"})
		}
	}
}
func (s *Server) auth(fn func(http.ResponseWriter, *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") || len(header) > 16384 {
			writeJSON(w, 401, map[string]any{"success": false, "message": "请先登录"})
			return
		}
		a, err := s.Engine.Authenticate(r.Context(), strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			writeJSON(w, 401, map[string]any{"success": false, "message": "登录状态无效，请重新登录"})
			return
		}
		_, err = s.DB.Exec(r.Context(), `INSERT INTO campus_users(id,email,name) VALUES($1,$2,$3) ON CONFLICT(id) DO UPDATE SET email=EXCLUDED.email,name=EXCLUDED.name,seen_at=now()`, a.ID, a.Email, a.Name)
		if err == nil {
			err = fn(w, r.WithContext(context.WithValue(r.Context(), actorKey{}, a)))
		}
		if err != nil {
			var e apiError
			if errors.As(err, &e) {
				writeJSON(w, e.Status, map[string]any{"success": false, "message": e.Message})
				return
			}
			log.Printf("campus request failed: %s %s: %v", r.Method, r.URL.Path, err)
			writeJSON(w, 500, map[string]any{"success": false, "message": "操作未完成，请重试"})
		}
	}
}
func (s *Server) hasRole(ctx context.Context, school, user, role string) bool {
	var ok bool
	err := s.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM campus_roles WHERE school_id=$1 AND user_id=$2 AND role=$3 AND active)`, school, user, role).Scan(&ok)
	return err == nil && ok
}
func (s *Server) isAcademic(ctx context.Context, school, user string) bool {
	return s.hasRole(ctx, school, user, "academic")
}
func (s *Server) auditEvent(ctx context.Context, a Actor, action, target string, details any) error {
	body, _ := json.Marshal(details)
	_, err := s.DB.Exec(ctx, `INSERT INTO campus_audit(id,actor_id,action,target_id,details) VALUES($1,$2,$3,$4,$5)`, ID(), a.ID, action, target, body)
	return err
}
func txAudit(ctx context.Context, tx pgx.Tx, a Actor, action, target string, details any) error {
	body, _ := json.Marshal(details)
	_, err := tx.Exec(ctx, `INSERT INTO campus_audit(id,actor_id,action,target_id,details) VALUES($1,$2,$3,$4,$5)`, ID(), a.ID, action, target, body)
	return err
}
func (s *Server) schoolFromRequest(r *http.Request) string {
	return strings.TrimSpace(r.URL.Query().Get("school_id"))
}
func (s *Server) me(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	rows, err := s.DB.Query(r.Context(), `SELECT r.school_id,s.name,r.role FROM campus_roles r JOIN campus_schools s ON s.id=r.school_id WHERE r.user_id=$1 AND r.active ORDER BY s.name,r.role`, a.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	roles := []map[string]string{}
	for rows.Next() {
		var school, name, role string
		if err = rows.Scan(&school, &name, &role); err != nil {
			return err
		}
		roles = append(roles, map[string]string{"school_id": school, "school_name": name, "role": role})
	}
	var count int
	if err = s.DB.QueryRow(r.Context(), `SELECT count(*) FROM campus_schools`).Scan(&count); err != nil {
		return err
	}
	success(w, map[string]any{"user": a, "roles": roles, "initialization_allowed": count == 0 && s.BootstrapID != "" && a.ID == s.BootstrapID && strings.EqualFold(a.Email, s.BootstrapEmail), "initialized": count > 0})
	return rows.Err()
}
func (s *Server) bootstrap(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	if s.BootstrapID == "" || a.ID != s.BootstrapID || !strings.EqualFold(a.Email, s.BootstrapEmail) {
		return deny()
	}
	var in struct {
		Name string `json:"name"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	if !required(in.Name, 100) {
		return bad("请填写学校名称")
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	if _, err = tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(6723902)`); err != nil {
		return err
	}
	var count int
	if err = tx.QueryRow(r.Context(), `SELECT count(*) FROM campus_schools`).Scan(&count); err != nil {
		return err
	}
	if count != 0 {
		return conflict("学校已初始化，不能重复开通")
	}
	id := ID()
	if _, err = tx.Exec(r.Context(), `INSERT INTO campus_schools(id,name,created_by) VALUES($1,$2,$3)`, id, strings.TrimSpace(in.Name), a.ID); err != nil {
		return err
	}
	if _, err = tx.Exec(r.Context(), `INSERT INTO campus_roles(school_id,user_id,role,created_by) VALUES($1,$2,'academic',$2)`, id, a.ID); err != nil {
		return err
	}
	if err = txAudit(r.Context(), tx, a, "school.initialize", id, map[string]string{"name": in.Name}); err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	success(w, map[string]string{"school_id": id})
	return nil
}
func (s *Server) directory(w http.ResponseWriter, r *http.Request) error {
	school := s.schoolFromRequest(r)
	if !s.isAcademic(r.Context(), school, actor(r).ID) {
		return deny()
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) < 2 {
		return bad("请至少输入两个字符搜索已登录过校园入口的账号")
	}
	rows, err := s.DB.Query(r.Context(), `SELECT id,email,name FROM campus_users WHERE email ILIKE $1 OR name ILIKE $1 ORDER BY seen_at DESC LIMIT 15`, "%"+q+"%")
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []Actor{}
	for rows.Next() {
		var a Actor
		if err = rows.Scan(&a.ID, &a.Email, &a.Name); err != nil {
			return err
		}
		out = append(out, a)
	}
	success(w, out)
	return rows.Err()
}
func (s *Server) audit(w http.ResponseWriter, r *http.Request) error {
	school := s.schoolFromRequest(r)
	if !s.isAcademic(r.Context(), school, actor(r).ID) {
		return deny()
	}
	rows, err := s.DB.Query(r.Context(), `SELECT a.id,a.actor_id,a.action,a.target_id,a.details,a.created_at FROM campus_audit a WHERE a.details->>'school_id'=$1 OR a.target_id=$1 ORDER BY a.created_at DESC LIMIT 100`, school)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, by, action, target string
		var details json.RawMessage
		var at time.Time
		if err = rows.Scan(&id, &by, &action, &target, &details, &at); err != nil {
			return err
		}
		out = append(out, map[string]any{"id": id, "actor_id": by, "action": action, "target_id": target, "details": details, "created_at": at})
	}
	success(w, out)
	return rows.Err()
}

var _ = fmt.Sprint
