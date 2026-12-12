package campus

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// orgInfo is the WeKnora organization handle stored next to a campus school
// or space: the organization id plus its current invite code. The invite code
// is regenerated on demand (service account is the org owner) when a join
// fails, because upstream codes carry a 7-day validity by default.
type orgInfo struct {
	OrgID      string `json:"org_id"`
	InviteCode string `json:"-"`
}

// policyKnowledgeBaseID is the WeKnora knowledge base holding school policy
// documents; it lives in the bootstrap admin's tenant (10000), so the campus
// engine service account can only share it if it has permission — otherwise
// the sync reports a skip instead of failing.
const policyKnowledgeBaseID = "24baf6b5-ec72-4063-8072-dc6e00bfacfb"

// createWeKnoraOrg creates a WeKnora organization with the service account
// (the creator tenant automatically becomes an admin member) and returns its
// id and invite code. It lifts the default 50-member cap where the upstream
// supports it (best-effort: older builds ignore the update).
func (s *Server) createWeKnoraOrg(ctx context.Context, name, description string) (orgInfo, error) {
	var out struct {
		Success bool `json:"success"`
		Data    struct {
			ID         string `json:"id"`
			InviteCode string `json:"invite_code"`
		} `json:"data"`
	}
	_, err := s.Engine.JSONStatus(ctx, "POST", "/api/v1/organizations", map[string]any{
		"name":                      name,
		"description":               description,
		"invite_code_validity_days": 0,
		"member_limit":              0,
	}, &out)
	if err != nil {
		return orgInfo{}, err
	}
	if !out.Success || out.Data.ID == "" {
		return orgInfo{}, errors.New("knowledge engine did not create the organization")
	}
	org := orgInfo{OrgID: out.Data.ID, InviteCode: out.Data.InviteCode}
	if org.InviteCode == "" {
		code, err := s.regenerateOrgInviteCode(ctx, org.OrgID)
		if err != nil {
			return orgInfo{}, err
		}
		org.InviteCode = code
	}
	if _, err := s.Engine.JSONStatus(ctx, "PUT", "/api/v1/organizations/"+org.OrgID, map[string]any{"member_limit": 0}, nil); err != nil {
		log.Printf("organization %s member_limit update failed (best-effort): %v", org.OrgID, err)
	}
	return org, nil
}

// regenerateOrgInviteCode asks WeKnora for a fresh invite code. The service
// account created every campus organization, so it is an org admin and the
// call is allowed.
func (s *Server) regenerateOrgInviteCode(ctx context.Context, orgID string) (string, error) {
	var out struct {
		Success bool `json:"success"`
		Data    struct {
			InviteCode string `json:"invite_code"`
		} `json:"data"`
	}
	_, err := s.Engine.JSONStatus(ctx, "POST", "/api/v1/organizations/"+orgID+"/invite-code", nil, &out)
	if err != nil {
		return "", err
	}
	if !out.Success || out.Data.InviteCode == "" {
		return "", errors.New("knowledge engine did not return an invite code")
	}
	return out.Data.InviteCode, nil
}

// ensureSchoolOrg returns the WeKnora organization for a school, creating it
// (and persisting id + invite code) on first use. Idempotent and safe under
// concurrency: a loser of the insert race deletes its duplicate upstream org.
func (s *Server) ensureSchoolOrg(ctx context.Context, schoolID string) (orgInfo, error) {
	var name, orgID, code string
	err := s.DB.QueryRow(ctx, `SELECT name, COALESCE(org_id,''), COALESCE(org_invite_code,'') FROM campus_schools WHERE id=$1`, schoolID).Scan(&name, &orgID, &code)
	if err == pgx.ErrNoRows {
		return orgInfo{}, notFound()
	}
	if err != nil {
		return orgInfo{}, err
	}
	if orgID == "" {
		created, err := s.createWeKnoraOrg(ctx, "湘理-"+name, "学校组织，承载空间库共享")
		if err != nil {
			return orgInfo{}, err
		}
		tag, err := s.DB.Exec(ctx, `UPDATE campus_schools SET org_id=$2, org_invite_code=$3 WHERE id=$1 AND COALESCE(org_id,'')=''`, schoolID, created.OrgID, created.InviteCode)
		if err != nil {
			return orgInfo{}, err
		}
		if tag.RowsAffected() == 0 {
			// Another request won the race; drop our duplicate and reuse theirs.
			_ = s.Engine.JSON(ctx, "DELETE", "/api/v1/organizations/"+created.OrgID, nil, nil)
			var other orgInfo
			if err := s.DB.QueryRow(ctx, `SELECT COALESCE(org_id,''), COALESCE(org_invite_code,'') FROM campus_schools WHERE id=$1`, schoolID).Scan(&other.OrgID, &other.InviteCode); err != nil {
				return orgInfo{}, err
			}
			return other, nil
		}
		return created, nil
	}
	if code == "" {
		c, err := s.regenerateOrgInviteCode(ctx, orgID)
		if err != nil {
			return orgInfo{OrgID: orgID}, err
		}
		_, _ = s.DB.Exec(ctx, `UPDATE campus_schools SET org_invite_code=$2 WHERE id=$1`, schoolID, c)
		code = c
	}
	return orgInfo{OrgID: orgID, InviteCode: code}, nil
}

// ensureSpaceOrg returns the WeKnora organization bound to one space row
// (campus_spaces.upstream_org_id), creating and persisting it on first use.
func (s *Server) ensureSpaceOrg(ctx context.Context, spaceID string) (orgInfo, error) {
	var name, orgID, code string
	err := s.DB.QueryRow(ctx, `SELECT name, COALESCE(upstream_org_id,''), COALESCE(upstream_org_invite_code,'') FROM campus_spaces WHERE id=$1`, spaceID).Scan(&name, &orgID, &code)
	if err == pgx.ErrNoRows {
		return orgInfo{}, notFound()
	}
	if err != nil {
		return orgInfo{}, err
	}
	if orgID == "" {
		created, err := s.createWeKnoraOrg(ctx, "湘理-"+name, "空间组织，承载空间知识库共享")
		if err != nil {
			return orgInfo{}, err
		}
		tag, err := s.DB.Exec(ctx, `UPDATE campus_spaces SET upstream_org_id=$2, upstream_org_invite_code=$3 WHERE id=$1 AND COALESCE(upstream_org_id,'')=''`, spaceID, created.OrgID, created.InviteCode)
		if err != nil {
			return orgInfo{}, err
		}
		if tag.RowsAffected() == 0 {
			_ = s.Engine.JSON(ctx, "DELETE", "/api/v1/organizations/"+created.OrgID, nil, nil)
			var other orgInfo
			if err := s.DB.QueryRow(ctx, `SELECT COALESCE(upstream_org_id,''), COALESCE(upstream_org_invite_code,'') FROM campus_spaces WHERE id=$1`, spaceID).Scan(&other.OrgID, &other.InviteCode); err != nil {
				return orgInfo{}, err
			}
			return other, nil
		}
		return created, nil
	}
	if code == "" {
		c, err := s.regenerateOrgInviteCode(ctx, orgID)
		if err != nil {
			return orgInfo{OrgID: orgID}, err
		}
		_, _ = s.DB.Exec(ctx, `UPDATE campus_spaces SET upstream_org_invite_code=$2 WHERE id=$1`, spaceID, c)
		code = c
	}
	return orgInfo{OrgID: orgID, InviteCode: code}, nil
}

// shareSpaceKB shares one space knowledge base to its organization with
// viewer permission. WeKnora treats repeated shares as an upsert, so calling
// this on every ensure/sync keeps the share in place idempotently.
func (s *Server) shareSpaceKB(ctx context.Context, upstreamKBID, orgID string) error {
	var share struct {
		Success bool `json:"success"`
	}
	_, err := s.Engine.JSONStatus(ctx, "POST", "/api/v1/knowledge-bases/"+upstreamKBID+"/shares", map[string]string{"organization_id": orgID, "permission": "viewer"}, &share)
	if err != nil {
		return err
	}
	if !share.Success {
		return errors.New("knowledge engine rejected the share")
	}
	return nil
}

// syncSpaceUpstream runs the native sharing steps for one space: ensure its
// organization and share the space knowledge base to it. Callers log errors;
// the space ensure response is never blocked by a failure here.
func (s *Server) syncSpaceUpstream(ctx context.Context, spaceID string) error {
	sp, err := s.getSpace(ctx, spaceID)
	if err != nil {
		return err
	}
	org, err := s.ensureSpaceOrg(ctx, sp.ID)
	if err != nil {
		return err
	}
	return s.shareSpaceKB(ctx, sp.UpstreamID, org.OrgID)
}

// cachedStudentToken keeps a student's WeKnora access token in memory so one
// sync/onboard run logs in at most once per student.
type cachedStudentToken struct {
	Token     string
	ExpiresAt time.Time
}

// studentToken returns a WeKnora token for the student by logging in on the
// student's behalf. Password sources, in order: a password known at account
// creation (onboard), the exam-flow acceptance default (a12345678), the
// import default (123456) and finally the student number itself. If none
// works the caller degrades (logs and skips) — campus never stores student
// passwords, so legacy accounts with unknown passwords cannot be joined.
func (s *Server) studentToken(ctx context.Context, userID, email, studentNo, knownPassword string) (string, error) {
	s.tokenMu.Lock()
	cached, ok := s.studentTokens[userID]
	s.tokenMu.Unlock()
	if ok && time.Now().Before(cached.ExpiresAt) {
		return cached.Token, nil
	}
	seen := map[string]bool{}
	var candidates []string
	for _, p := range []string{knownPassword, "a12345678", "123456", studentNo} {
		p = strings.TrimSpace(p)
		if p != "" && !seen[p] {
			seen[p] = true
			candidates = append(candidates, p)
		}
	}
	var lastErr error
	for _, pw := range candidates {
		token, tenantID, err := s.Engine.Login(ctx, email, pw)
		if err != nil {
			lastErr = err
			continue
		}
		s.tokenMu.Lock()
		if s.studentTokens == nil {
			s.studentTokens = map[string]cachedStudentToken{}
		}
		s.studentTokens[userID] = cachedStudentToken{Token: token, ExpiresAt: time.Now().Add(20 * time.Hour)}
		s.tokenMu.Unlock()
		if tenantID != "" {
			_, _ = s.DB.Exec(ctx, `UPDATE campus_users SET tenant_id=$2 WHERE id=$1 AND COALESCE(tenant_id,'')=''`, userID, tenantID)
		}
		return token, nil
	}
	return "", fmt.Errorf("cannot login as student %s: %w", email, lastErr)
}

// joinOrgWithCode joins the student's tenant into an organization. On any
// failure it regenerates the invite code once (the service account owns every
// campus org) and retries, persisting the fresh code through saveCode so
// later joins reuse it. Joining an organization the tenant already belongs
// to is a no-op upstream.
func (s *Server) joinOrgWithCode(ctx context.Context, studentToken, orgID, code string, saveCode func(string)) error {
	status, err := s.Engine.JSONStatusAs(ctx, "POST", "/api/v1/organizations/join", studentToken, map[string]string{"invite_code": code}, nil)
	if err == nil {
		return nil
	}
	log.Printf("organization %s join failed (status %d): %v; regenerating invite code", orgID, status, err)
	newCode, e2 := s.regenerateOrgInviteCode(ctx, orgID)
	if e2 != nil {
		return e2
	}
	saveCode(newCode)
	status, err = s.Engine.JSONStatusAs(ctx, "POST", "/api/v1/organizations/join", studentToken, map[string]string{"invite_code": newCode}, nil)
	if err != nil {
		log.Printf("organization %s join retry failed (status %d): %v", orgID, status, err)
		return err
	}
	return nil
}

// studentSpaces returns the campus_spaces rows relevant to one student:
// department / major / class from the profile plus every active enrollment's
// course space. Rows that were never ensured (no upstream KB yet) simply have
// no campus_spaces entry and are skipped.
func (s *Server) studentSpaces(ctx context.Context, schoolID, deptID, majorID, classID, userID string) ([]Space, error) {
	out := []Space{}
	kindRefs := [][2]string{}
	if deptID != "" {
		kindRefs = append(kindRefs, [2]string{"department", deptID})
	}
	if majorID != "" {
		kindRefs = append(kindRefs, [2]string{"major", majorID})
	}
	if classID != "" {
		kindRefs = append(kindRefs, [2]string{"class", classID})
	}
	for _, kr := range kindRefs {
		var sp Space
		err := s.DB.QueryRow(ctx, `SELECT id,kind,ref_id,school_id,name,upstream_id,created_at FROM campus_spaces WHERE school_id=$1 AND kind=$2 AND ref_id=$3`, schoolID, kr[0], kr[1]).Scan(&sp.ID, &sp.Kind, &sp.RefID, &sp.SchoolID, &sp.Name, &sp.UpstreamID, &sp.CreatedAt)
		if err == pgx.ErrNoRows {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, sp)
	}
	rows, err := s.DB.Query(ctx, `SELECT sp.id,sp.kind,sp.ref_id,sp.school_id,sp.name,sp.upstream_id,sp.created_at FROM campus_enrollments e JOIN campus_courses c ON c.id=e.course_id JOIN campus_spaces sp ON sp.kind='course' AND sp.ref_id=c.id AND sp.school_id=c.school_id WHERE e.student_id=$1 AND e.status='active'`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var sp Space
		if err := rows.Scan(&sp.ID, &sp.Kind, &sp.RefID, &sp.SchoolID, &sp.Name, &sp.UpstreamID, &sp.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, sp)
	}
	return out, rows.Err()
}

// joinStudentOrg joins the student's tenant into the school organization and
// every existing space organization the student belongs to (department /
// major / class / active course spaces), using the student's own token. All
// failures are logged here and returned only as a summary error, so callers
// never block onboarding or sync on native sharing problems.
func (s *Server) joinStudentOrg(ctx context.Context, userID, knownPassword string) error {
	var email, studentNo, classID, deptID, schoolID string
	err := s.DB.QueryRow(ctx, `SELECT u.email, COALESCE(p.student_no,''), COALESCE(p.class_id,''), COALESCE(p.department_id,''), COALESCE(p.school_id,'') FROM campus_users u LEFT JOIN campus_profiles p ON p.user_id=u.id WHERE u.id=$1`, userID).Scan(&email, &studentNo, &classID, &deptID, &schoolID)
	if err == pgx.ErrNoRows {
		return fmt.Errorf("campus user %s not found", userID)
	}
	if err != nil {
		return err
	}
	if schoolID == "" {
		return fmt.Errorf("user %s has no student profile; skipping org join", userID)
	}
	token, err := s.studentToken(ctx, userID, email, studentNo, knownPassword)
	if err != nil {
		return err
	}
	var majorID string
	if classID != "" {
		_ = s.DB.QueryRow(ctx, `SELECT COALESCE(major_id,'') FROM campus_classes WHERE id=$1`, classID).Scan(&majorID)
	}
	joined, failed := 0, 0
	schoolOrg, err := s.ensureSchoolOrg(ctx, schoolID)
	if err != nil {
		log.Printf("joinStudentOrg %s: ensure school org failed: %v", userID, err)
		failed++
	} else if err := s.joinOrgWithCode(ctx, token, schoolOrg.OrgID, schoolOrg.InviteCode, func(code string) {
		_, _ = s.DB.Exec(ctx, `UPDATE campus_schools SET org_invite_code=$2 WHERE id=$1`, schoolID, code)
	}); err != nil {
		log.Printf("joinStudentOrg %s: join school org %s failed: %v", userID, schoolOrg.OrgID, err)
		failed++
	} else {
		joined++
	}
	spaces, err := s.studentSpaces(ctx, schoolID, deptID, majorID, classID, userID)
	if err != nil {
		log.Printf("joinStudentOrg %s: listing student spaces failed: %v", userID, err)
		return err
	}
	for _, sp := range spaces {
		org, err := s.ensureSpaceOrg(ctx, sp.ID)
		if err != nil {
			log.Printf("joinStudentOrg %s: ensure space org for %s failed: %v", userID, sp.ID, err)
			failed++
			continue
		}
		if err := s.joinOrgWithCode(ctx, token, org.OrgID, org.InviteCode, func(code string) {
			_, _ = s.DB.Exec(ctx, `UPDATE campus_spaces SET upstream_org_invite_code=$2 WHERE id=$1`, sp.ID, code)
		}); err != nil {
			log.Printf("joinStudentOrg %s: join space org %s (%s %s) failed: %v", userID, org.OrgID, sp.Kind, sp.Name, err)
			failed++
			continue
		}
		joined++
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d organization joins failed for %s", failed, joined+failed, userID)
	}
	return nil
}

// spaceStudents lists the campus user ids authorized for a space by kind:
// class -> profiles of the class, major -> profiles of classes under the
// major, department -> profiles in the department (or a class of it),
// course -> active enrollments.
func (s *Server) spaceStudents(ctx context.Context, sp Space) ([]string, error) {
	var rows pgx.Rows
	var err error
	switch sp.Kind {
	case "class":
		rows, err = s.DB.Query(ctx, `SELECT user_id FROM campus_profiles WHERE class_id=$1`, sp.RefID)
	case "major":
		rows, err = s.DB.Query(ctx, `SELECT p.user_id FROM campus_profiles p JOIN campus_classes c ON c.id=p.class_id WHERE c.major_id=$1`, sp.RefID)
	case "department":
		rows, err = s.DB.Query(ctx, `SELECT p.user_id FROM campus_profiles p LEFT JOIN campus_classes c ON c.id=p.class_id WHERE p.department_id=$1 OR c.department_id=$1`, sp.RefID)
	case "course":
		rows, err = s.DB.Query(ctx, `SELECT student_id FROM campus_enrollments WHERE course_id=$1 AND status='active'`, sp.RefID)
	default:
		return nil, bad("空间类型无效")
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// syncSpace re-runs the native sharing pipeline for one space and joins every
// related student into the organization chain (school + space orgs). Used for
// migrating legacy data once the organization layer exists.
func (s *Server) syncSpace(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	sp, err := s.getSpace(r.Context(), r.PathValue("space"))
	if err != nil {
		return err
	}
	if !s.isAcademic(r.Context(), sp.SchoolID, a.ID) {
		return deny()
	}
	out := map[string]any{"space_id": sp.ID, "kind": sp.Kind, "name": sp.Name}
	org, err := s.ensureSpaceOrg(r.Context(), sp.ID)
	if err != nil {
		return err
	}
	out["org_id"] = org.OrgID
	if err := s.shareSpaceKB(r.Context(), sp.UpstreamID, org.OrgID); err != nil {
		log.Printf("space sync %s: share failed: %v", sp.ID, err)
		out["native_shared"] = false
		out["share_error"] = err.Error()
	} else {
		out["native_shared"] = true
	}
	students, err := s.spaceStudents(r.Context(), sp)
	if err != nil {
		return err
	}
	joined, failed := 0, 0
	var details []map[string]any
	for _, sid := range students {
		if err := s.joinStudentOrg(r.Context(), sid, ""); err != nil {
			failed++
			details = append(details, map[string]any{"user_id": sid, "error": err.Error()})
		} else {
			joined++
		}
	}
	out["students"] = len(students)
	out["joined"] = joined
	out["failed"] = failed
	out["failures"] = details
	if err = s.auditEvent(r.Context(), a, "space.sync", sp.ID, map[string]any{"school_id": sp.SchoolID, "students": len(students), "joined": joined, "failed": failed}); err != nil {
		return err
	}
	success(w, out)
	return nil
}

// syncSchoolOrg ensures the school organization exists and best-effort shares
// the school policy knowledge base to it with viewer permission. The policy
// KB belongs to the bootstrap admin's tenant, so the engine service account
// may lack permission — that case is logged and reported, not fatal.
func (s *Server) syncSchoolOrg(w http.ResponseWriter, r *http.Request) error {
	school := s.schoolFromRequest(r)
	if school == "" {
		return bad("请指定 school_id")
	}
	a := actor(r)
	if !s.isAcademic(r.Context(), school, a.ID) {
		return deny()
	}
	org, err := s.ensureSchoolOrg(r.Context(), school)
	if err != nil {
		return err
	}
	out := map[string]any{"school_id": school, "org_id": org.OrgID}
	var share struct {
		Success bool `json:"success"`
	}
	code, err := s.Engine.JSONStatus(r.Context(), "POST", "/api/v1/knowledge-bases/"+policyKnowledgeBaseID+"/shares", map[string]string{"organization_id": org.OrgID, "permission": "viewer"}, &share)
	if err != nil || !share.Success {
		log.Printf("school org sync %s: policy KB share failed (status %d): %v", school, code, err)
		out["policy_shared"] = false
		out["policy_skip_reason"] = fmt.Sprintf("upstream rejected (status %d); 政策库属于初始化管理员租户,服务账号无共享权限", code)
	} else {
		out["policy_shared"] = true
	}
	if err = s.auditEvent(r.Context(), a, "school_org.sync", school, map[string]any{"org_id": org.OrgID, "policy_shared": out["policy_shared"]}); err != nil {
		return err
	}
	success(w, out)
	return nil
}
