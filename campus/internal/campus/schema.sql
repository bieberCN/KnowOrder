CREATE TABLE IF NOT EXISTS campus_schema_version(version integer PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS campus_users(id text PRIMARY KEY,email text NOT NULL, name text NOT NULL,seen_at timestamptz NOT NULL DEFAULT now());
CREATE INDEX IF NOT EXISTS campus_users_email ON campus_users(lower(email));
CREATE TABLE IF NOT EXISTS campus_schools(id text PRIMARY KEY,name text NOT NULL,created_by text NOT NULL,created_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS campus_roles(school_id text REFERENCES campus_schools(id),user_id text REFERENCES campus_users(id),role text NOT NULL CHECK(role IN ('academic','teacher','student')),active boolean NOT NULL DEFAULT true,created_by text NOT NULL,created_at timestamptz NOT NULL DEFAULT now(),PRIMARY KEY(school_id,user_id,role));
CREATE TABLE IF NOT EXISTS campus_classes(id text PRIMARY KEY,school_id text NOT NULL REFERENCES campus_schools(id),name text NOT NULL,major text NOT NULL,admission_year integer NOT NULL CHECK(admission_year BETWEEN 2000 AND 2100),program_version text NOT NULL,created_at timestamptz NOT NULL DEFAULT now(),UNIQUE(school_id,name,admission_year));
CREATE TABLE IF NOT EXISTS campus_courses(id text PRIMARY KEY,school_id text NOT NULL REFERENCES campus_schools(id),class_id text REFERENCES campus_classes(id),name text NOT NULL,code text NOT NULL,term text NOT NULL,teacher_id text NOT NULL REFERENCES campus_users(id),active boolean NOT NULL DEFAULT true,created_at timestamptz NOT NULL DEFAULT now());
CREATE INDEX IF NOT EXISTS campus_courses_teacher ON campus_courses(teacher_id,school_id);
CREATE TABLE IF NOT EXISTS campus_enrollments(course_id text REFERENCES campus_courses(id),student_id text REFERENCES campus_users(id),student_no text NOT NULL,real_name text NOT NULL,status text NOT NULL CHECK(status IN ('pending','active','rejected','revoked')),reviewed_by text,created_at timestamptz NOT NULL DEFAULT now(),updated_at timestamptz NOT NULL DEFAULT now(),PRIMARY KEY(course_id,student_id));
CREATE TABLE IF NOT EXISTS campus_profiles(school_id text REFERENCES campus_schools(id),user_id text REFERENCES campus_users(id),student_no text NOT NULL,class_id text REFERENCES campus_classes(id),PRIMARY KEY(school_id,user_id),UNIQUE(school_id,student_no));
CREATE TABLE IF NOT EXISTS campus_invites(id text PRIMARY KEY,course_id text NOT NULL REFERENCES campus_courses(id),token_hash text NOT NULL UNIQUE,email text NOT NULL DEFAULT '',require_approval boolean NOT NULL DEFAULT true,max_uses integer NOT NULL CHECK(max_uses BETWEEN 1 AND 1000),uses integer NOT NULL DEFAULT 0,expires_at timestamptz NOT NULL,revoked boolean NOT NULL DEFAULT false,created_by text NOT NULL,created_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS campus_libraries(id text PRIMARY KEY,name text NOT NULL,scope text NOT NULL CHECK(scope IN ('personal','course')),owner_id text NOT NULL REFERENCES campus_users(id),course_id text REFERENCES campus_courses(id),upstream_id text UNIQUE NOT NULL,created_at timestamptz NOT NULL DEFAULT now(),CHECK((scope='personal' AND course_id IS NULL) OR (scope='course' AND course_id IS NOT NULL)));
CREATE TABLE IF NOT EXISTS campus_files(id text PRIMARY KEY,library_id text NOT NULL REFERENCES campus_libraries(id),upstream_id text NOT NULL UNIQUE,name text NOT NULL,size bigint NOT NULL,created_by text NOT NULL,published boolean NOT NULL DEFAULT false,created_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS campus_audit(id text PRIMARY KEY,actor_id text NOT NULL,action text NOT NULL,target_id text NOT NULL,details jsonb NOT NULL DEFAULT '{}',created_at timestamptz NOT NULL DEFAULT now());
INSERT INTO campus_schema_version(version) VALUES(1) ON CONFLICT DO NOTHING;
CREATE TABLE IF NOT EXISTS campus_exams(id text PRIMARY KEY,course_id text NOT NULL REFERENCES campus_courses(id),title text NOT NULL,state text NOT NULL DEFAULT 'draft' CHECK(state IN('draft','published','closed','grades_submitted','released')),questions jsonb NOT NULL,duration_minutes integer NOT NULL CHECK(duration_minutes BETWEEN 1 AND 240),opens_at timestamptz NOT NULL,closes_at timestamptz NOT NULL,created_by text NOT NULL,created_at timestamptz NOT NULL DEFAULT now(),updated_at timestamptz NOT NULL DEFAULT now(),CHECK(closes_at>opens_at));
CREATE INDEX IF NOT EXISTS campus_exams_course ON campus_exams(course_id);
CREATE TABLE IF NOT EXISTS campus_attempts(exam_id text REFERENCES campus_exams(id),student_id text REFERENCES campus_users(id),state text NOT NULL DEFAULT 'assigned' CHECK(state IN('assigned','started','submitted','graded','absent')),answers jsonb NOT NULL DEFAULT '{}',marks jsonb NOT NULL DEFAULT '{}',score integer NOT NULL DEFAULT 0,feedback text NOT NULL DEFAULT '',started_at timestamptz,deadline_at timestamptz,submitted_at timestamptz,graded_by text,graded_at timestamptz,PRIMARY KEY(exam_id,student_id));
INSERT INTO campus_schema_version(version) VALUES(2) ON CONFLICT DO NOTHING;
-- v3: 院系/专业 + 院系级邀请注册（幂等：全部使用 IF NOT EXISTS / DROP NOT NULL）
CREATE TABLE IF NOT EXISTS campus_departments(id text PRIMARY KEY,school_id text NOT NULL REFERENCES campus_schools(id),name text NOT NULL,code text NOT NULL,created_by text NOT NULL,created_at timestamptz NOT NULL DEFAULT now(),UNIQUE(school_id,name),UNIQUE(school_id,code));
CREATE TABLE IF NOT EXISTS campus_majors(id text PRIMARY KEY,school_id text NOT NULL REFERENCES campus_schools(id),department_id text NOT NULL REFERENCES campus_departments(id),name text NOT NULL,code text NOT NULL,created_by text NOT NULL,created_at timestamptz NOT NULL DEFAULT now(),UNIQUE(department_id,name),UNIQUE(department_id,code));
CREATE INDEX IF NOT EXISTS campus_majors_department ON campus_majors(department_id);
ALTER TABLE campus_classes ADD COLUMN IF NOT EXISTS department_id text REFERENCES campus_departments(id);
ALTER TABLE campus_classes ADD COLUMN IF NOT EXISTS major_id text REFERENCES campus_majors(id);
ALTER TABLE campus_invites ALTER COLUMN course_id DROP NOT NULL;
ALTER TABLE campus_invites ADD COLUMN IF NOT EXISTS type text NOT NULL DEFAULT 'course' CHECK(type IN ('course','department'));
ALTER TABLE campus_invites ADD COLUMN IF NOT EXISTS department_id text REFERENCES campus_departments(id);
ALTER TABLE campus_invites ADD COLUMN IF NOT EXISTS class_ids jsonb NOT NULL DEFAULT '[]';
CREATE INDEX IF NOT EXISTS campus_invites_department ON campus_invites(department_id);
ALTER TABLE campus_profiles ADD COLUMN IF NOT EXISTS department_id text REFERENCES campus_departments(id);
INSERT INTO campus_schema_version(version) VALUES(3) ON CONFLICT DO NOTHING;
-- v4: 排课/课程总评学分/毕业设计/空间模型（幂等：全部 IF NOT EXISTS）
CREATE TABLE IF NOT EXISTS campus_schedules(id text PRIMARY KEY,course_id text NOT NULL REFERENCES campus_courses(id),teacher_id text NOT NULL REFERENCES campus_users(id),class_id text REFERENCES campus_classes(id),weekday integer NOT NULL CHECK(weekday BETWEEN 1 AND 7),period_start integer NOT NULL CHECK(period_start BETWEEN 1 AND 12),period_count integer NOT NULL CHECK(period_count BETWEEN 1 AND 4),room text NOT NULL,week_pattern text NOT NULL,created_by text NOT NULL,created_at timestamptz NOT NULL DEFAULT now());
CREATE INDEX IF NOT EXISTS campus_schedules_course ON campus_schedules(course_id);
CREATE TABLE IF NOT EXISTS campus_gradebook(course_id text REFERENCES campus_courses(id),student_id text REFERENCES campus_users(id),final_score integer NOT NULL CHECK(final_score BETWEEN 0 AND 100),credit numeric NOT NULL CHECK(credit >= 0 AND credit <= 99),status text NOT NULL DEFAULT 'draft' CHECK(status IN ('draft','submitted','approved','released')),reviewed_by text,reviewed_at timestamptz,transcript_id text NOT NULL DEFAULT '',created_at timestamptz NOT NULL DEFAULT now(),updated_at timestamptz NOT NULL DEFAULT now(),PRIMARY KEY(course_id,student_id));
CREATE INDEX IF NOT EXISTS campus_gradebook_student ON campus_gradebook(student_id);
CREATE TABLE IF NOT EXISTS campus_thesis(id text PRIMARY KEY,student_id text NOT NULL REFERENCES campus_users(id),teacher_id text NOT NULL REFERENCES campus_users(id),title text NOT NULL,status text NOT NULL DEFAULT 'topic' CHECK(status IN ('topic','proposal','midterm','defense','passed','failed')),proposal_doc text NOT NULL DEFAULT '',defense_score integer CHECK(defense_score BETWEEN 0 AND 100),created_at timestamptz NOT NULL DEFAULT now(),updated_at timestamptz NOT NULL DEFAULT now());
CREATE INDEX IF NOT EXISTS campus_thesis_student ON campus_thesis(student_id);
CREATE TABLE IF NOT EXISTS campus_spaces(id text PRIMARY KEY,kind text NOT NULL CHECK(kind IN ('department','major','class','course')),ref_id text NOT NULL,school_id text NOT NULL REFERENCES campus_schools(id),name text NOT NULL,upstream_id text UNIQUE NOT NULL,upstream_org_id text NOT NULL DEFAULT '',created_by text NOT NULL,created_at timestamptz NOT NULL DEFAULT now(),UNIQUE(kind,ref_id));
CREATE TABLE IF NOT EXISTS campus_space_grants(space_id text REFERENCES campus_spaces(id),user_id text REFERENCES campus_users(id),role text NOT NULL DEFAULT 'member' CHECK(role IN ('admin','member')),created_by text NOT NULL,created_at timestamptz NOT NULL DEFAULT now(),PRIMARY KEY(space_id,user_id));
INSERT INTO campus_schema_version(version) VALUES(4) ON CONFLICT DO NOTHING;
-- v5: 邀请开通(免登录注册)onboard 链路：手机号字段 + 教师邀请类型 + 教师档案（幂等）
ALTER TABLE campus_users ADD COLUMN IF NOT EXISTS phone text NOT NULL DEFAULT '';
ALTER TABLE campus_profiles ADD COLUMN IF NOT EXISTS phone text NOT NULL DEFAULT '';
DO $$
DECLARE old_check text;
BEGIN
  SELECT conname INTO old_check FROM pg_constraint
  WHERE conrelid = 'campus_invites'::regclass AND contype = 'c' AND conname = 'campus_invites_type_check'
    AND pg_get_constraintdef(oid) NOT LIKE '%teacher%';
  IF old_check IS NOT NULL THEN
    EXECUTE format('ALTER TABLE campus_invites DROP CONSTRAINT %I', old_check);
  END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'campus_invites'::regclass AND conname = 'campus_invites_type_check') THEN
    ALTER TABLE campus_invites ADD CONSTRAINT campus_invites_type_check CHECK(type IN ('course','department','teacher'));
  END IF;
END $$;
CREATE TABLE IF NOT EXISTS campus_teacher_profiles(id text PRIMARY KEY,user_id text NOT NULL UNIQUE REFERENCES campus_users(id),teacher_no text NOT NULL UNIQUE,department_id text REFERENCES campus_departments(id),phone text NOT NULL DEFAULT '',created_at timestamptz NOT NULL DEFAULT now());
INSERT INTO campus_schema_version(version) VALUES(5) ON CONFLICT DO NOTHING;
-- v6: 空间共享落地（幂等）：学校组织（承载政策库）、空间组织邀请码、学生 WeKnora 租户
ALTER TABLE campus_schools ADD COLUMN IF NOT EXISTS org_id text NOT NULL DEFAULT '';
ALTER TABLE campus_schools ADD COLUMN IF NOT EXISTS org_invite_code text NOT NULL DEFAULT '';
ALTER TABLE campus_users ADD COLUMN IF NOT EXISTS tenant_id text NOT NULL DEFAULT '';
ALTER TABLE campus_spaces ADD COLUMN IF NOT EXISTS upstream_org_invite_code text NOT NULL DEFAULT '';
INSERT INTO campus_schema_version(version) VALUES(6) ON CONFLICT DO NOTHING;
-- v7: 课程资料与课程空间库合并：课程资料库每课程唯一（幂等 createLibrary 的并发保护）
CREATE UNIQUE INDEX IF NOT EXISTS campus_libraries_course_uniq ON campus_libraries(course_id) WHERE scope='course';
INSERT INTO campus_schema_version(version) VALUES(7) ON CONFLICT DO NOTHING;
