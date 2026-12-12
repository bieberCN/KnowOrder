package campus

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// onboardInput is the anonymous onboarding payload. The invite type is the
// authority for which fields matter: department/course invites onboard a
// student (student_no), teacher invites onboard a teacher (teacher_no).
type onboardInput struct {
	Token        string `json:"token"`
	StudentNo    string `json:"student_no"`
	TeacherNo    string `json:"teacher_no"`
	ClassID      string `json:"class_id"`
	DepartmentID string `json:"department_id"`
	RealName     string `json:"real_name"`
	Phone        string `json:"phone"`
	Password     string `json:"password"`
}

// onboardInvite is the invite row locked during onboarding.
type onboardInvite struct {
	ID           string
	Type         string
	CourseID     string
	DepartmentID string
	Creator      string
	MaxUses      int
	Uses         int
	ExpiresAt    time.Time
	Revoked      bool
	ClassIDs     []string
}

func validPhone(p string) bool {
	if len(p) != 11 || p[0] != '1' {
		return false
	}
	for _, r := range p {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func validPassword(p string) bool {
	n := len([]rune(p))
	if n < 8 || n > 32 {
		return false
	}
	var letter, digit bool
	for _, r := range p {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z':
			letter = true
		case r >= '0' && r <= '9':
			digit = true
		}
	}
	return letter && digit
}

// validAccountNo restricts the account number to characters that survive the
// email sanitizer and to a length WeKnora's username rules accept (2–50).
func validAccountNo(no string) bool {
	no = strings.TrimSpace(no)
	if len(no) < 2 || len([]rune(no)) > 40 {
		return false
	}
	first := no[0]
	if !(first >= 'a' && first <= 'z') && !(first >= 'A' && first <= 'Z') && !(first >= '0' && first <= '9') {
		return false
	}
	for _, r := range no[1:] {
		ok := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-'
		if !ok {
			return false
		}
	}
	return true
}

// sanitizeLocalPart lowercases and strips characters that are illegal in an
// email local part. Callers must pre-validate with validAccountNo so the
// result still starts with an alphanumeric character.
func sanitizeLocalPart(no string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(no)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			b.WriteRune(r)
		}
	}
	return strings.Trim(b.String(), ".-")
}

// onboard opens a brand-new WeKnora account from an invite token, without any
// prior login. The invite type is the authority for the role being opened:
// department/course invites onboard students, teacher invites onboard
// teachers. Idempotent: a retry after partial upstream failure resumes
// (WeKnora returns the existing user), and a retry after full success answers
// a consistent 409 instead of a 500.
func (s *Server) onboard(w http.ResponseWriter, r *http.Request) error {
	var in onboardInput
	if err := readJSON(r, &in); err != nil {
		return err
	}
	if len(in.Token) != 43 || !required(in.RealName, 80) || !validPhone(in.Phone) || !validPassword(in.Password) {
		return bad("请完整填写邀请、姓名、手机号和密码（8–32 位，须含字母和数字）")
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	var inv onboardInvite
	err = tx.QueryRow(r.Context(), `SELECT id,type,COALESCE(course_id,''),COALESCE(department_id,''),created_by,max_uses,uses,expires_at,revoked,class_ids FROM campus_invites WHERE token_hash=$1 FOR UPDATE`, HashToken(in.Token)).Scan(&inv.ID, &inv.Type, &inv.CourseID, &inv.DepartmentID, &inv.Creator, &inv.MaxUses, &inv.Uses, &inv.ExpiresAt, &inv.Revoked, &inv.ClassIDs)
	if err == pgx.ErrNoRows {
		return conflict("邀请不存在或已失效")
	}
	if err != nil {
		return err
	}
	if inv.Revoked {
		return conflict("邀请已被撤销")
	}
	if !inv.ExpiresAt.After(time.Now()) {
		return conflict("邀请已过期，请联系发码教师或教务")
	}
	if inv.Uses >= inv.MaxUses {
		return conflict("邀请使用次数已达上限")
	}
	switch inv.Type {
	case "department":
		return s.onboardStudent(r.Context(), w, tx, inv, in, inv.DepartmentID)
	case "course":
		return s.onboardStudent(r.Context(), w, tx, inv, in, "")
	case "teacher":
		return s.onboardTeacher(r.Context(), w, tx, inv, in)
	default:
		return conflict("邀请类型无效")
	}
}

// onboardStudent binds a new student account. For department invites the
// student picks a class from the invite's allowed range; for course invites
// the course's administrative class binds the profile and an active
// enrollment is written immediately.
func (s *Server) onboardStudent(ctx context.Context, w http.ResponseWriter, tx pgx.Tx, inv onboardInvite, in onboardInput, inviteDepartment string) error {
	no := strings.TrimSpace(in.StudentNo)
	if !validAccountNo(no) {
		return bad("学号须为 2–40 位字母或数字（可含 . _ -）")
	}
	var schoolID, classID, departmentID string
	if inv.Type == "department" {
		if in.ClassID == "" {
			return bad("请选择要加入的班级")
		}
		var classSchool, classDepartment string
		if err := tx.QueryRow(ctx, `SELECT school_id,COALESCE(department_id,'') FROM campus_classes WHERE id=$1`, in.ClassID).Scan(&classSchool, &classDepartment); err == pgx.ErrNoRows {
			return bad("所选班级不存在")
		} else if err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT school_id FROM campus_departments WHERE id=$1`, inv.DepartmentID).Scan(&schoolID); err == pgx.ErrNoRows {
			return conflict("邀请已失效，请联系教务管理员")
		} else if err != nil {
			return err
		}
		if classSchool != schoolID || (classDepartment != "" && classDepartment != inv.DepartmentID) {
			return bad("所选班级不属于该院系所在学校")
		}
		if len(inv.ClassIDs) > 0 && !containsString(inv.ClassIDs, in.ClassID) {
			return bad("所选班级不在邀请允许范围内")
		}
		classID, departmentID = in.ClassID, inv.DepartmentID
	} else {
		var courseSchool, courseClass string
		if err := tx.QueryRow(ctx, `SELECT school_id,COALESCE(class_id,'') FROM campus_courses WHERE id=$1`, inv.CourseID).Scan(&courseSchool, &courseClass); err == pgx.ErrNoRows {
			return conflict("邀请已失效，请联系任课教师")
		} else if err != nil {
			return err
		}
		schoolID = courseSchool
		classID = courseClass
		if courseClass != "" {
			if err := tx.QueryRow(ctx, `SELECT COALESCE(department_id,'') FROM campus_classes WHERE id=$1`, courseClass).Scan(&departmentID); err != nil && err != pgx.ErrNoRows {
				return err
			}
		}
	}
	return s.finishOnboard(ctx, w, tx, inv, in, schoolID, classID, departmentID, "student", no)
}

// onboardTeacher binds a new teacher account. When the invite pins a
// department the teacher lands there; otherwise the teacher may pick any
// department of the issuing school.
func (s *Server) onboardTeacher(ctx context.Context, w http.ResponseWriter, tx pgx.Tx, inv onboardInvite, in onboardInput) error {
	no := strings.TrimSpace(in.TeacherNo)
	if !validAccountNo(no) {
		return bad("工号须为 2–40 位字母或数字（可含 . _ -）")
	}
	var schoolID, departmentID string
	if inv.DepartmentID != "" {
		if err := tx.QueryRow(ctx, `SELECT school_id FROM campus_departments WHERE id=$1`, inv.DepartmentID).Scan(&schoolID); err == pgx.ErrNoRows {
			return conflict("邀请已失效，请联系教务管理员")
		} else if err != nil {
			return err
		}
		departmentID = inv.DepartmentID
		if in.DepartmentID != "" && in.DepartmentID != inv.DepartmentID {
			return bad("所选院系与邀请不匹配")
		}
	} else {
		if err := tx.QueryRow(ctx, `SELECT school_id FROM campus_roles WHERE user_id=$1 AND role='academic' AND active ORDER BY created_at LIMIT 1`, inv.Creator).Scan(&schoolID); err == pgx.ErrNoRows {
			return conflict("邀请已失效，请联系教务管理员")
		} else if err != nil {
			return err
		}
		if in.DepartmentID != "" {
			var depSchool string
			if err := tx.QueryRow(ctx, `SELECT school_id FROM campus_departments WHERE id=$1`, in.DepartmentID).Scan(&depSchool); err == pgx.ErrNoRows {
				return bad("所选院系不存在")
			} else if err != nil {
				return err
			}
			if depSchool != schoolID {
				return bad("所选院系不属于该校")
			}
			departmentID = in.DepartmentID
		}
	}
	return s.finishOnboard(ctx, w, tx, inv, in, schoolID, "", departmentID, "teacher", no)
}

// finishOnboard creates the WeKnora account, writes the campus rows and
// consumes one invite use. The upstream call runs while the invite row is
// locked, which serialises concurrent onboarding of the same invite.
func (s *Server) finishOnboard(ctx context.Context, w http.ResponseWriter, tx pgx.Tx, inv onboardInvite, in onboardInput, schoolID, classID, departmentID, role, no string) error {
	if schoolID == "" {
		return conflict("邀请已失效，请联系管理员")
	}
	if role == "student" {
		var dup bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM campus_profiles WHERE school_id=$1 AND student_no=$2)`, schoolID, no).Scan(&dup); err != nil {
			return err
		}
		if dup {
			return conflict("该学号已开通，可直接用学号登录")
		}
	} else {
		var dup bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM campus_teacher_profiles WHERE teacher_no=$1)`, no).Scan(&dup); err != nil {
			return err
		}
		if dup {
			return conflict("该工号已开通，可直接用工号登录")
		}
	}
	internalEmail := sanitizeLocalPart(no) + "@knoworder.internal"
	username := strings.TrimSpace(no)
	// WeKnora 建号（幂等：同一身份再次提交返回 200 与既有用户，不校验新密码）
	var created struct {
		User struct {
			ID    string `json:"id"`
			Email string `json:"email"`
		} `json:"user"`
	}
	code, err := s.Engine.JSONStatus(ctx, "POST", "/api/v1/system/admin/users/create", map[string]any{"username": username, "email": internalEmail, "password": in.Password}, &created)
	if err != nil {
		switch code {
		case 400:
			return bad("密码不符合要求（8–32 位，须含字母和数字）")
		case 409:
			return conflict("学号/工号与已有账号冲突，请联系管理员")
		case 403:
			return bad("开户服务暂不可用，请联系管理员")
		}
		return err
	}
	if created.User.ID == "" || !strings.EqualFold(created.User.Email, internalEmail) {
		return conflict("学号/工号与已有账号冲突，请联系管理员")
	}
	userID := created.User.ID
	name := strings.TrimSpace(in.RealName)
	if _, err = tx.Exec(ctx, `INSERT INTO campus_users(id,email,name,phone) VALUES($1,$2,$3,$4) ON CONFLICT(id) DO UPDATE SET email=EXCLUDED.email,name=EXCLUDED.name,phone=EXCLUDED.phone,seen_at=now()`, userID, internalEmail, name, in.Phone); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO campus_roles(school_id,user_id,role,created_by) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING`, schoolID, userID, role, inv.Creator); err != nil {
		return err
	}
	if role == "student" {
		if _, err = tx.Exec(ctx, `INSERT INTO campus_profiles(school_id,user_id,student_no,class_id,department_id,phone) VALUES($1,$2,$3,NULLIF($4,''),NULLIF($5,''),$6) ON CONFLICT DO NOTHING`, schoolID, userID, no, classID, departmentID, in.Phone); err != nil {
			return err
		}
		if inv.Type == "course" {
			if _, err = tx.Exec(ctx, `INSERT INTO campus_enrollments(course_id,student_id,student_no,real_name,status) VALUES($1,$2,$3,$4,'active') ON CONFLICT(course_id,student_id) DO NOTHING`, inv.CourseID, userID, no, name); err != nil {
				return err
			}
		}
	} else {
		if _, err = tx.Exec(ctx, `INSERT INTO campus_teacher_profiles(id,user_id,teacher_no,department_id,phone) VALUES($1,$2,$3,NULLIF($4,''),$5) ON CONFLICT(user_id) DO NOTHING`, ID(), userID, no, departmentID, in.Phone); err != nil {
			return err
		}
	}
	if _, err = tx.Exec(ctx, `UPDATE campus_invites SET uses=uses+1 WHERE id=$1`, inv.ID); err != nil {
		return err
	}
	if err = txAudit(ctx, tx, Actor{ID: userID, Email: internalEmail, Name: name}, "onboard.create", inv.ID, map[string]string{"school_id": schoolID, "type": inv.Type, "role": role}); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	// 原生共享闭环：学生开通成功后立即加入学校组织与其班级/课程空间组织。
	// 建号密码在此刻已知，可直接代学生登录拿 token；失败仅记日志，不阻断开通。
	if role == "student" {
		joinCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 90*time.Second)
		if err := s.joinStudentOrg(joinCtx, userID, in.Password); err != nil {
			log.Printf("onboard org join for %s failed (non-blocking): %v", userID, err)
		}
		cancel()
	}
	success(w, map[string]any{"email": internalEmail, "username": username, "role": role, "school_id": schoolID})
	return nil
}

// previewOnboard is the anonymous invite-info endpoint backing the onboarding
// form: it returns the invite type, status and the selectable classes /
// departments, without exposing the token owner or any account data.
func (s *Server) previewOnboard(w http.ResponseWriter, r *http.Request) error {
	token := strings.TrimSpace(r.URL.Query().Get("invite"))
	if len(token) != 43 {
		return bad("缺少邀请参数")
	}
	var inv onboardInvite
	err := s.DB.QueryRow(r.Context(), `SELECT id,type,COALESCE(course_id,''),COALESCE(department_id,''),created_by,max_uses,uses,expires_at,revoked,class_ids FROM campus_invites WHERE token_hash=$1`, HashToken(token)).Scan(&inv.ID, &inv.Type, &inv.CourseID, &inv.DepartmentID, &inv.Creator, &inv.MaxUses, &inv.Uses, &inv.ExpiresAt, &inv.Revoked, &inv.ClassIDs)
	if err == pgx.ErrNoRows {
		return conflict("邀请不存在或已失效")
	}
	if err != nil {
		return err
	}
	out := map[string]any{"type": inv.Type}
	switch {
	case inv.Revoked:
		out["status"] = "revoked"
	case !inv.ExpiresAt.After(time.Now()):
		out["status"] = "expired"
	case inv.Uses >= inv.MaxUses:
		out["status"] = "exhausted"
	default:
		out["status"] = "valid"
	}
	switch inv.Type {
	case "department":
		var schoolName, departmentName string
		if err = s.DB.QueryRow(r.Context(), `SELECT s.name,d.name FROM campus_departments d JOIN campus_schools s ON s.id=d.school_id WHERE d.id=$1`, inv.DepartmentID).Scan(&schoolName, &departmentName); err == nil {
			out["school_name"], out["department_name"] = schoolName, departmentName
		}
		query := `SELECT c.id,c.name FROM campus_classes c JOIN campus_departments d ON d.id=$1 WHERE c.school_id=d.school_id AND (COALESCE(c.department_id,'')='' OR c.department_id=$1)`
		args := []any{inv.DepartmentID}
		if len(inv.ClassIDs) > 0 {
			query += ` AND c.id = ANY($2)`
			args = append(args, inv.ClassIDs)
		}
		query += ` ORDER BY c.admission_year,c.name`
		rows, err := s.DB.Query(r.Context(), query, args...)
		if err != nil {
			return err
		}
		classes := []map[string]string{}
		for rows.Next() {
			var id, name string
			if err = rows.Scan(&id, &name); err != nil {
				rows.Close()
				return err
			}
			classes = append(classes, map[string]string{"id": id, "name": name})
		}
		rows.Close()
		if err = rows.Err(); err != nil {
			return err
		}
		out["classes"] = classes
	case "course":
		var schoolName, courseName string
		if err = s.DB.QueryRow(r.Context(), `SELECT s.name,c.name FROM campus_courses c JOIN campus_schools s ON s.id=c.school_id WHERE c.id=$1`, inv.CourseID).Scan(&schoolName, &courseName); err == nil {
			out["school_name"], out["course_name"] = schoolName, courseName
		}
	case "teacher":
		schoolID := ""
		var schoolName, departmentName string
		if inv.DepartmentID != "" {
			err = s.DB.QueryRow(r.Context(), `SELECT s.id,s.name,d.name FROM campus_departments d JOIN campus_schools s ON s.id=d.school_id WHERE d.id=$1`, inv.DepartmentID).Scan(&schoolID, &schoolName, &departmentName)
		} else {
			err = s.DB.QueryRow(r.Context(), `SELECT r.school_id,s.name FROM campus_roles r JOIN campus_schools s ON s.id=r.school_id WHERE r.user_id=$1 AND r.role='academic' AND r.active ORDER BY r.created_at LIMIT 1`, inv.Creator).Scan(&schoolID, &schoolName)
		}
		if err != nil || schoolID == "" {
			break
		}
		out["school_name"] = schoolName
		if departmentName != "" {
			out["department_name"] = departmentName
			out["department_id"] = inv.DepartmentID
		}
		rows, err := s.DB.Query(r.Context(), `SELECT id,name FROM campus_departments WHERE school_id=$1 ORDER BY name`, schoolID)
		if err != nil {
			return err
		}
		departments := []map[string]string{}
		for rows.Next() {
			var id, name string
			if err = rows.Scan(&id, &name); err != nil {
				rows.Close()
				return err
			}
			departments = append(departments, map[string]string{"id": id, "name": name})
		}
		rows.Close()
		if err = rows.Err(); err != nil {
			return err
		}
		out["departments"] = departments
	}
	success(w, out)
	return nil
}
