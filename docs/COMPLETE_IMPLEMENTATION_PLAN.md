# KnowOrder 完整功能实施计划

**生成时间**: 2026-12-12  
**基于文档**: CAMPUS-THREE-PORTAL-SPEC.md, PROJECT_COMPLETION_AND_AI_PLAN.md, CORRECT_SYSTEM_DESIGN.md, IMMEDIATE_ACTION_PLAN.md  
**项目路径**: /home/ec2-user/imaagent/KnowOrder  
**目标**: 确保所有规划的功能都能落地实施

---

## 📊 总体完成度概览

```
当前完成度: 55%
目标完成度: 100%

█████████████████░░░░░░░░░░░░░░░░  55%

模块完成度分布:
├─ 基础架构          90% █████████░
├─ 前端视觉设计      85% ████████░░
├─ 前端功能组件      40% ████░░░░░░
├─ 后端API          70% ███████░░░
├─ 数据库设计        85% ████████░░
├─ AI功能           30% ███░░░░░░░
├─ 权限系统          60% ██████░░░░
└─ 三端功能          50% █████░░░░░
```

---

## 🎯 优先级定义

| 优先级 | 定义 | 实施时间 |
|--------|------|----------|
| **P0** | 阻断性问题，影响核心功能，必须立即实施 | 1-2周 |
| **P1** | 重要功能，影响用户体验，尽快实施 | 2-4周 |
| **P2** | 增强功能，优化体验，计划实施 | 4-8周 |

---

## 一、用户管理与认证系统

### 1.1 用户导入与管理 (P0) ❌ 未开始

**当前状态**: 
- ✅ 数据库表已存在 (campus_users)
- ❌ 批量导入API未实现
- ❌ 教务端导入界面未创建
- ✅ 花名册文件已存在 (/docs/计科2606班花名册.xlsx)

**功能需求**:
- 教务端批量导入学生 (Excel/CSV/JSON)
- 智能解析学号、姓名、班级、专业
- 自动创建账号 (默认密码: 123456)
- 导入结果统计和错误报告
- 单个添加学生功能
- 账号管理 (重置密码、禁用/启用)

**需要的文件**:
```
Backend:
  ├─ campus/internal/campus/students.go              (新建)
  ├─ campus/internal/campus/import_parser.go         (新建)
  └─ campus/internal/models/import.go                (新建)

Frontend:
  ├─ campus/frontend/src/views/academic/StudentImport.vue       (新建)
  ├─ campus/frontend/src/views/academic/StudentManagement.vue   (新建)
  └─ campus/frontend/src/components/ImportUploader.vue          (新建)
```

**实施步骤**:
1. **Day 1 上午**: Excel解析器实现
   - 安装依赖: `go get github.com/xuri/excelize/v2`
   - 实现智能列名映射 (学号/Student ID/ID)
   - 支持跳过空行和标题行
   - 数据验证逻辑

2. **Day 1 下午**: 批量导入API
   - POST /api/v1/admin/students/import
   - 检查重复学号
   - 批量创建用户
   - 返回导入统计

3. **Day 2 上午**: 教务端导入界面
   - 文件上传组件
   - 数据预览表格
   - 导入进度显示
   - 结果统计展示

4. **Day 2 下午**: 账号管理界面
   - 学生列表
   - 搜索和筛选
   - 重置密码功能
   - 禁用/启用账号

**预计工时**: 2天  
**依赖关系**: 无

---

### 1.2 登录认证优化 (P0) ⏳ 部分完成

**当前状态**:
- ✅ 基础登录功能已实现
- ✅ 图片验证码后端已实现 (captcha.go)
- ❌ 前端登录页需要简化
- ❌ 移除复杂的自注册流程

**功能需求**:
- 简化登录: 学号 + 密码 + 图片验证码
- 移除学生自注册功能
- 防爬虫机制
- 登录失败锁定 (5次锁定30分钟)

**需要的文件**:
```
Frontend:
  └─ weknora/frontend/src/views/auth/Login.vue       (修改)

Backend:
  ├─ campus/internal/campus/auth.go                  (修改)
  └─ campus/internal/campus/captcha.go               (✅ 已存在)
```

**实施步骤**:
1. **2小时**: 修改Login.vue
   - 移除注册表单
   - 添加图片验证码显示
   - 简化为三个输入框
   - 添加刷新验证码功能

2. **1小时**: 集成验证码API
   - GET /api/v1/auth/captcha
   - 验证逻辑集成到登录流程
   - 失败次数记录

3. **1小时**: 登录失败锁定
   - Redis记录失败次数
   - 5次失败锁定30分钟
   - 锁定状态提示

**预计工时**: 0.5天  
**依赖关系**: 验证码后端已完成

---

### 1.3 首次登录强制流程 (P0) ❌ 未开始

**当前状态**:
- ❌ 检测逻辑未实现
- ❌ 强制修改密码页面未创建
- ❌ 强制绑定邮箱页面未创建
- ⏳ 数据库字段需要添加 (is_first_login)

**功能需求**:
- 检测首次登录标记
- 强制修改密码 (8-20位, 大写+小写+数字)
- 密码强度实时显示
- 弱密码黑名单检查
- 强制绑定邮箱
- 发送验证码到邮箱
- 验证码验证

**需要的文件**:
```
Frontend:
  ├─ campus/frontend/src/views/auth/ForceChangePassword.vue  (新建)
  ├─ campus/frontend/src/views/auth/ForceBindEmail.vue       (新建)
  └─ campus/frontend/src/components/PasswordStrength.vue     (新建)

Backend:
  ├─ campus/internal/campus/auth.go                          (修改)
  ├─ campus/internal/campus/email.go                         (新建)
  └─ campus/internal/campus/password.go                      (新建)
```

**实施步骤**:
1. **数据库迁移** (30分钟):
   ```sql
   ALTER TABLE campus_users 
     ADD COLUMN IF NOT EXISTS is_first_login BOOLEAN DEFAULT TRUE,
     ADD COLUMN IF NOT EXISTS email_verified BOOLEAN DEFAULT FALSE,
     ADD COLUMN IF NOT EXISTS failed_login_attempts INT DEFAULT 0,
     ADD COLUMN IF NOT EXISTS locked_until TIMESTAMP;
   ```

2. **密码验证逻辑** (2小时):
   - 实现password.go
   - 密码强度检查
   - 弱密码黑名单
   - 不能包含学号/姓名

3. **强制修改密码页面** (3小时):
   - 表单设计
   - 实时密码强度显示
   - API对接

4. **强制绑定邮箱页面** (2小时):
   - 邮箱输入
   - 发送验证码
   - 验证码输入
   - 完成绑定

**预计工时**: 1天  
**依赖关系**: 邮件服务配置 (1.4)

---

### 1.4 邮件服务配置 (P0) ❌ 未开始

**当前状态**:
- ❌ SMTP配置未设置
- ❌ 邮件发送代码未实现
- ⏳ 验证码邮件模板需要创建

**功能需求**:
- 配置SMTP服务器 (腾讯企业邮箱)
- 真实发送验证码邮件
- HTML格式邮件模板
- 验证码存储到Redis (10分钟有效)
- 发送频率限制 (1分钟1次)

**需要的文件**:
```
Backend:
  ├─ campus/internal/campus/email.go                 (新建)
  ├─ campus/internal/campus/email_templates.go       (新建)
  └─ .runtime/.env                                   (修改)

Templates:
  └─ campus/templates/email/verification_code.html   (新建)
```

**实施步骤**:
1. **配置SMTP** (1小时):
   ```bash
   # .runtime/.env
   SMTP_HOST=smtp.exmail.qq.com
   SMTP_PORT=465
   SMTP_USERNAME=noreply@xtit.edu.cn
   SMTP_PASSWORD=【需要配置】
   SMTP_FROM=KnowOrder <noreply@xtit.edu.cn>
   ```

2. **实现邮件发送** (2小时):
   - email.go核心发送逻辑
   - TLS连接
   - 认证和发送

3. **验证码邮件模板** (1小时):
   - HTML模板设计
   - 6位数字验证码
   - 湘理品牌样式

4. **API接口** (1小时):
   - POST /api/v1/auth/send-verification-code
   - 频率限制
   - Redis存储

**预计工时**: 0.5天  
**依赖关系**: 需要SMTP密码

---

## 二、前端UI组件

### 2.1 已完成的核心组件 ✅

| 组件 | 文件 | 状态 | 说明 |
|------|------|------|------|
| 登录页面 | Login.vue | ✅ 完成 | 需要功能调整 |
| 主布局 | DashboardLayout.vue | ✅ 完成 | 侧边栏+多层导航 |
| 统一首页 | CampusHome.vue | ✅ 完成 | 三端仪表板 |
| 课程列表 | CourseList.vue | ✅ 完成 | 卡片式设计 |
| 课程详情 | CourseDetail.vue | ✅ 完成 | 多标签页 |
| 考试工作区 | ExamWorkspace.vue | ✅ 完成 | 答题界面 |

---

### 2.2 AI助教界面 (学生端) (P0) ❌ 未开始

**当前状态**:
- ❌ 完全未实现
- ✅ 后端WeKnora Agent系统已存在
- ❌ 前端交互界面缺失

**功能需求**:
- 聊天界面 (与AI对话)
- 错题分析功能
- 知识点诊断
- 学习建议展示
- 对话历史记录

**需要的文件**:
```
Frontend:
  ├─ campus/frontend/src/views/student/AITutor.vue           (新建)
  ├─ campus/frontend/src/components/ai/ChatInterface.vue     (新建)
  ├─ campus/frontend/src/components/ai/ErrorAnalysis.vue     (新建)
  ├─ campus/frontend/src/components/ai/KnowledgeGraph.vue    (新建)
  └─ campus/frontend/src/stores/ai.ts                        (新建)

Backend:
  ├─ campus/internal/campus/ai_service.go                    (新建)
  └─ campus/internal/campus/ai_tutor.go                      (新建)
```

**实施步骤**:
1. **Day 1**: 聊天界面组件
   - 消息列表展示
   - 输入框和发送
   - Markdown渲染
   - 打字机效果

2. **Day 2**: AI状态管理
   - Pinia store创建
   - 消息历史管理
   - WebSocket连接 (可选)

3. **Day 3**: 后端API对接
   - POST /api/v1/campus/ai/chat
   - POST /api/v1/campus/ai/analyze-weakpoints
   - 集成WeKnora Agent API

4. **Day 4**: 功能组件
   - 错题分析面板
   - 知识点图表
   - 学习建议卡片

**预计工时**: 4天  
**依赖关系**: WeKnora Agent配置

---

### 2.3 AI工作室界面 (教师端) (P0) ❌ 未开始

**当前状态**:
- ❌ 完全未实现
- ✅ 后端exam_ai.go部分存在
- ❌ 前端界面缺失

**功能需求**:
- AI出题工具
- 备课助手
- 实验设计助手
- 反馈生成器
- 题目预览和编辑

**需要的文件**:
```
Frontend:
  ├─ campus/frontend/src/views/teacher/AIStudio.vue                (新建)
  ├─ campus/frontend/src/components/ai/QuestionGenerator.vue       (新建)
  ├─ campus/frontend/src/components/ai/LessonAssistant.vue         (新建)
  ├─ campus/frontend/src/components/ai/ExperimentDesigner.vue      (新建)
  └─ campus/frontend/src/components/ai/QuestionPreview.vue         (新建)

Backend:
  ├─ campus/internal/campus/ai_service.go                          (新建)
  └─ campus/internal/campus/ai_teacher.go                          (新建)
```

**实施步骤**:
1. **Day 1-2**: AI出题工具
   - 参数配置面板 (知识点、难度、题型)
   - 生成按钮和进度
   - 题目列表展示
   - 编辑和保存功能

2. **Day 3**: 备课助手
   - 教案生成
   - PPT大纲生成
   - 参考资料推荐

3. **Day 4**: 实验设计和反馈
   - 实验方案生成
   - 学生反馈批量生成
   - 模板管理

**预计工时**: 4天  
**依赖关系**: WeKnora Agent配置, AI Service后端

---

### 2.4 其他待实现页面 (P1-P2)

| 优先级 | 页面 | 位置 | 预计工时 | 状态 |
|--------|------|------|----------|------|
| P1 | 个人设置页 | /campus/settings | 0.5天 | ❌ |
| P1 | 通知中心 | /campus/notifications | 0.5天 | ❌ |
| P1 | 学分管理 (学生) | /student/credits | 1天 | ❌ |
| P1 | 学分认定 (教务) | /academic/credit-review | 2天 | ❌ |
| P1 | 课表管理 | /campus/schedule | 1天 | ❌ |
| P2 | 成绩查看 (学生) | /student/grades | 0.5天 | ❌ |
| P2 | 成绩审核 (教务) | /academic/grade-review | 1天 | ❌ |
| P2 | 培养方案管理 | /academic/training-plan | 1.5天 | ❌ |
| P2 | 权限管理页 | /academic/permissions | 1天 | ❌ |

---

## 三、后端API系统

### 3.1 已实现的API ✅

| 文件 | 功能 | 状态 | 代码量 |
|------|------|------|--------|
| server.go | HTTP服务器 | ✅ | 12KB |
| courses.go | 课程管理 | ✅ | 8KB |
| exams.go | 考试管理 | ✅ | 20KB |
| exam_ai.go | AI考试功能 | ✅ | 7KB |
| roles.go | 角色权限 | ✅ | 5KB |
| invites.go | 邀请链接 | ✅ | 7KB |
| libraries.go | 知识库 | ✅ | 10KB |
| upstream.go | WeKnora集成 | ✅ | 4KB |
| captcha.go | 图片验证码 | ✅ | 6KB |

**总计**: 9个文件, ~79KB

---

### 3.2 AI服务API (P0) ❌ 未开始

**功能需求**:
- 统一AI服务层
- 知识库范围控制
- Agent管理和调用
- 权限校验
- 限流控制

**需要的文件**:
```
Backend:
  ├─ campus/internal/campus/ai_service.go       (新建, ~400行)
  ├─ campus/internal/campus/ai_tutor.go         (新建, ~200行)
  ├─ campus/internal/campus/ai_teacher.go       (新建, ~300行)
  └─ campus/internal/models/ai.go               (新建, ~100行)

Agent配置:
  ├─ .runtime/agents/student-tutor.yaml         (新建)
  └─ .runtime/agents/teacher-assistant.yaml     (新建)
```

**API端点**:
```
学生端:
  POST   /api/v1/campus/ai/chat                 - AI对话
  POST   /api/v1/campus/ai/analyze-weakpoints   - 分析薄弱知识点
  POST   /api/v1/campus/ai/analyze-errors       - 错题分析
  GET    /api/v1/campus/ai/suggestions          - 学习建议

教师端:
  POST   /api/v1/campus/ai/generate-questions   - 生成题目
  POST   /api/v1/campus/ai/generate-lesson      - 生成教案
  POST   /api/v1/campus/ai/generate-experiment  - 生成实验
  POST   /api/v1/campus/ai/generate-feedback    - 生成反馈
```

**实施步骤**:
1. **Day 1**: AI Service核心
   - WeKnora客户端封装
   - 知识库范围计算
   - Agent配置管理

2. **Day 2**: 学生AI助教API
   - 对话接口
   - 知识点分析
   - 错题分析

3. **Day 3**: 教师AI助手API
   - 题目生成
   - 教案生成
   - 实验和反馈

4. **Day 4**: 权限和安全
   - 权限校验中间件
   - 限流实现 (Redis Token Bucket)
   - 安全测试

**预计工时**: 4天  
**依赖关系**: WeKnora Agent系统

---

### 3.3 学分系统API (P1) ❌ 未开始

**功能需求**:
- 学分规则管理
- 学分认定申请
- 材料解析 (AI辅助)
- 人工复核
- 学分台账
- 培养方案管理

**需要的文件**:
```
Backend:
  ├─ campus/internal/campus/credits.go              (新建, ~500行)
  ├─ campus/internal/campus/credit_rules.go         (新建, ~300行)
  ├─ campus/internal/campus/training_plans.go       (新建, ~250行)
  └─ campus/internal/models/credit.go               (新建, ~200行)

Database:
  └─ campus/migrations/008_add_credit_tables.sql    (新建)
```

**数据库表**:
```sql
-- 学分规则
CREATE TABLE campus_credit_rules (
  id UUID PRIMARY KEY,
  school_id UUID NOT NULL,
  name VARCHAR(100) NOT NULL,           -- 必修、选修、实践等
  description TEXT,
  credit_type VARCHAR(50) NOT NULL,
  min_credits DECIMAL(5,2),
  max_credits DECIMAL(5,2),
  applicable_majors JSONB,              -- 适用专业
  applicable_years JSONB,               -- 适用入学年份
  recognition_method VARCHAR(50),       -- 认定方式
  status VARCHAR(20),
  created_at TIMESTAMP,
  updated_at TIMESTAMP
);

-- 培养方案
CREATE TABLE campus_training_plans (
  id UUID PRIMARY KEY,
  school_id UUID NOT NULL,
  major_id UUID NOT NULL,
  entry_year INT NOT NULL,
  version VARCHAR(50) NOT NULL,
  total_credits_required DECIMAL(5,2),
  plan_details JSONB,                   -- 详细要求
  status VARCHAR(20),
  created_at TIMESTAMP,
  updated_at TIMESTAMP
);

-- 学分台账
CREATE TABLE campus_credit_ledger (
  id UUID PRIMARY KEY,
  student_id UUID NOT NULL,
  credit_type VARCHAR(50),
  source_type VARCHAR(50),              -- course/material/competition
  source_id UUID,
  credits DECIMAL(5,2),
  evidence_file_id UUID,
  reviewer_id UUID,
  review_comment TEXT,
  status VARCHAR(20),
  granted_at TIMESTAMP,
  created_at TIMESTAMP
);

-- 学分认定申请
CREATE TABLE campus_credit_applications (
  id UUID PRIMARY KEY,
  student_id UUID NOT NULL,
  credit_type VARCHAR(50),
  evidence_files JSONB,
  extracted_info JSONB,                 -- AI提取的信息
  ai_suggestion JSONB,                  -- AI认定建议
  status VARCHAR(20),
  reviewer_id UUID,
  review_comment TEXT,
  reviewed_at TIMESTAMP,
  created_at TIMESTAMP
);
```

**API端点**:
```
学生端:
  GET    /api/v1/campus/credits/my-ledger        - 我的学分台账
  POST   /api/v1/campus/credits/apply            - 申请学分认定
  GET    /api/v1/campus/credits/applications     - 我的申请列表

教务端:
  GET    /api/v1/campus/credits/rules            - 学分规则列表
  POST   /api/v1/campus/credits/rules            - 创建规则
  GET    /api/v1/campus/credits/pending-review   - 待复核列表
  POST   /api/v1/campus/credits/review/:id       - 复核申请
  GET    /api/v1/campus/credits/training-plans   - 培养方案管理
  POST   /api/v1/campus/credits/training-plans   - 创建培养方案
```

**实施步骤**:
1. **Day 1**: 数据库设计和迁移
2. **Day 2**: 学分规则和培养方案API
3. **Day 3**: 学生申请和查询API
4. **Day 4**: 教务复核和管理API
5. **Day 5**: AI材料解析集成
6. **Day 6**: 前端界面开发

**预计工时**: 6天  
**依赖关系**: AI Service (材料解析)

---

### 3.4 课表系统API (P1) ❌ 未开始

**功能需求**:
- 学期和教学周管理
- 节次和教室管理
- 排课安排
- 冲突检测
- 临时调课
- 课表查询

**需要的文件**:
```
Backend:
  ├─ campus/internal/campus/schedules.go        (新建, ~400行)
  ├─ campus/internal/campus/timetable.go        (新建, ~300行)
  └─ campus/internal/models/schedule.go         (新建, ~150行)

Database:
  └─ campus/migrations/009_add_schedule_tables.sql  (新建)
```

**数据库表**:
```sql
-- 学期
CREATE TABLE campus_semesters (
  id UUID PRIMARY KEY,
  school_id UUID NOT NULL,
  name VARCHAR(100) NOT NULL,
  start_date DATE NOT NULL,
  end_date DATE NOT NULL,
  teaching_weeks INT,
  status VARCHAR(20),
  created_at TIMESTAMP
);

-- 课程表
CREATE TABLE campus_schedules (
  id UUID PRIMARY KEY,
  course_id UUID NOT NULL,
  semester_id UUID NOT NULL,
  teacher_id UUID NOT NULL,
  classroom_id UUID,
  day_of_week INT NOT NULL,            -- 1-7
  period_start INT NOT NULL,           -- 第几节开始
  period_end INT NOT NULL,             -- 第几节结束
  week_pattern VARCHAR(100),           -- 单周/双周/全部
  excluded_weeks JSONB,                -- 排除的周次
  status VARCHAR(20),
  created_at TIMESTAMP
);

-- 教室
CREATE TABLE campus_classrooms (
  id UUID PRIMARY KEY,
  school_id UUID NOT NULL,
  building VARCHAR(100),
  room_number VARCHAR(50),
  capacity INT,
  equipment JSONB,
  status VARCHAR(20),
  created_at TIMESTAMP
);

-- 调课记录
CREATE TABLE campus_schedule_changes (
  id UUID PRIMARY KEY,
  schedule_id UUID NOT NULL,
  original_data JSONB,
  new_data JSONB,
  reason TEXT,
  operator_id UUID,
  status VARCHAR(20),
  effective_date DATE,
  created_at TIMESTAMP
);
```

**API端点**:
```
学生端:
  GET    /api/v1/campus/schedule/my-timetable    - 我的课表

教师端:
  GET    /api/v1/campus/schedule/my-teaching     - 我的授课课表

教务端:
  GET    /api/v1/campus/schedule/list            - 排课列表
  POST   /api/v1/campus/schedule/arrange         - 新建排课
  PUT    /api/v1/campus/schedule/:id             - 修改排课
  POST   /api/v1/campus/schedule/check-conflict  - 冲突检测
  POST   /api/v1/campus/schedule/change          - 临时调课
  GET    /api/v1/campus/classrooms               - 教室管理
```

**实施步骤**:
1. **Day 1**: 数据库设计
2. **Day 2**: 基础CRUD API
3. **Day 3**: 冲突检测算法
4. **Day 4**: 课表查询优化
5. **Day 5**: 前端课表组件

**预计工时**: 5天  
**依赖关系**: 课程管理API

---

### 3.5 成绩系统API (P1) ⏳ 部分实现

**当前状态**:
- ⏳ 基础成绩记录存在
- ❌ 成绩发布流程未实现
- ❌ 成绩审核功能未实现
- ❌ 成绩更正机制未实现

**需要补充**:
- 成绩组成权重配置
- 教务批量发布
- 成绩审核工作流
- 成绩更正和版本管理

**预计工时**: 3天  
**依赖关系**: 考试系统

---

## 四、系统基础设施

### 4.1 监控系统 (P0) ❌ 未开始

**功能需求**:
- Prometheus metrics
- Grafana仪表板
- AlertManager告警
- 关键指标监控

**关键指标**:
- 考试在线人数
- 答卷保存成功率
- API延迟 P95/P99
- 判题队列深度
- 数据库连接池使用率

**预计工时**: 1周  
**依赖关系**: 无

---

### 4.2 数据库备份 (P0) ❌ 未开始

**功能需求**:
- 主从流复制
- WAL归档
- 定时备份
- 恢复演练

**配置目标**:
- RTO: 30秒
- RPO: 0
- 全量备份: 每天
- 增量备份: 每4小时

**预计工时**: 1周  
**依赖关系**: 无

---

### 4.3 判题服务隔离 (P0) ❌ 未开始

**功能需求**:
- gVisor容器隔离
- RabbitMQ消息队列
- 完全断网
- 资源限制
- Seccomp系统调用过滤

**预计工时**: 2周  
**依赖关系**: 无

---

## 五、实施路线图

### 🔴 第一阶段: 核心修正 (Week 1-2, P0)

**目标**: 修正用户管理流程，实现基础功能

| 任务 | 预计时间 | 负责模块 |
|------|----------|----------|
| 批量导入学生 | 2天 | 用户管理 |
| 登录认证优化 | 0.5天 | 认证系统 |
| 首次登录流程 | 1天 | 认证系统 |
| 邮件服务配置 | 0.5天 | 基础设施 |
| **小计** | **4天** | |

**验收标准**:
- ✅ 教务可以批量导入学生
- ✅ 学生可以用学号+密码+验证码登录
- ✅ 首次登录强制修改密码和绑定邮箱
- ✅ 验证码邮件真实发送

---

### 🟡 第二阶段: AI功能实现 (Week 3-4, P0)

**目标**: 实现AI助教和AI工作室

| 任务 | 预计时间 | 负责模块 |
|------|----------|----------|
| AI Service后端 | 4天 | AI系统 |
| AI助教前端 | 4天 | 学生端 |
| AI工作室前端 | 4天 | 教师端 |
| Agent配置和测试 | 2天 | AI系统 |
| **小计** | **14天** | |

**验收标准**:
- ✅ 学生可以与AI助教对话
- ✅ AI可以分析学生的薄弱知识点
- ✅ 教师可以使用AI出题
- ✅ AI生成的题目质量可用

---

### 🟢 第三阶段: 学分和课表 (Week 5-7, P1)

**目标**: 完善教务端核心功能

| 任务 | 预计时间 | 负责模块 |
|------|----------|----------|
| 学分系统API | 6天 | 学分系统 |
| 学分管理前端 | 3天 | 教务端 |
| 课表系统API | 5天 | 课表系统 |
| 课表管理前端 | 2天 | 教务端 |
| 成绩系统完善 | 3天 | 成绩系统 |
| **小计** | **19天** | |

**验收标准**:
- ✅ 教务可以配置学分规则
- ✅ 学生可以申请学分认定
- ✅ 教务可以排课和检测冲突
- ✅ 学生可以查看个人课表

---

### 🔵 第四阶段: 系统加固 (Week 8-10, P0)

**目标**: 完善基础设施和安全

| 任务 | 预计时间 | 负责模块 |
|------|----------|----------|
| 监控系统部署 | 1周 | 基础设施 |
| 数据库备份配置 | 1周 | 基础设施 |
| 判题服务隔离 | 2周 | 基础设施 |
| **小计** | **4周** | |

**验收标准**:
- ✅ 监控仪表板正常工作
- ✅ 数据库可以快速恢复
- ✅ 判题服务安全隔离
- ✅ 告警机制有效

---

### ⚪ 第五阶段: 细节优化 (Week 11-12, P2)

**目标**: 完善用户体验

| 任务 | 预计时间 |
|------|----------|
| 个人设置页面 | 0.5天 |
| 通知中心 | 0.5天 |
| 数据可视化 (ECharts) | 2天 |
| 加载骨架屏 | 0.5天 |
| 动画效果 | 1天 |
| 移动端优化 | 2天 |
| 性能优化 | 2天 |
| **小计** | **8.5天** | |

---

## 六、详细任务清单 (按优先级)

### P0 任务 (必须完成)

```
□ 1. 批量导入学生 (2天)
  □ 1.1 Excel解析器实现
  □ 1.2 批量导入API
  □ 1.3 教务端导入界面
  □ 1.4 账号管理功能

□ 2. 登录认证优化 (0.5天)
  □ 2.1 修改Login.vue
  □ 2.2 集成图片验证码
  □ 2.3 登录失败锁定

□ 3. 首次登录流程 (1天)
  □ 3.1 数据库字段添加
  □ 3.2 密码验证逻辑
  □ 3.3 强制修改密码页面
  □ 3.4 强制绑定邮箱页面

□ 4. 邮件服务配置 (0.5天)
  □ 4.1 SMTP配置
  □ 4.2 邮件发送实现
  □ 4.3 验证码邮件模板
  □ 4.4 API接口

□ 5. AI Service后端 (4天)
  □ 5.1 AI Service核心
  □ 5.2 学生AI助教API
  □ 5.3 教师AI助手API
  □ 5.4 权限和安全

□ 6. AI助教前端 (4天)
  □ 6.1 聊天界面组件
  □ 6.2 AI状态管理
  □ 6.3 后端API对接
  □ 6.4 功能组件

□ 7. AI工作室前端 (4天)
  □ 7.1 AI出题工具
  □ 7.2 备课助手
  □ 7.3 实验设计和反馈
  □ 7.4 题目管理

□ 8. 监控系统部署 (1周)
  □ 8.1 Prometheus安装
  □ 8.2 Grafana配置
  □ 8.3 指标收集
  □ 8.4 告警规则

□ 9. 数据库备份配置 (1周)
  □ 9.1 主从流复制
  □ 9.2 WAL归档
  □ 9.3 定时备份脚本
  □ 9.4 恢复演练

□ 10. 判题服务隔离 (2周)
  □ 10.1 gVisor配置
  □ 10.2 RabbitMQ集成
  □ 10.3 资源限制
  □ 10.4 安全测试
```

### P1 任务 (重要功能)

```
□ 11. 学分系统 (6天)
  □ 11.1 数据库设计
  □ 11.2 学分规则API
  □ 11.3 学生申请API
  □ 11.4 教务复核API
  □ 11.5 AI材料解析
  □ 11.6 前端界面

□ 12. 课表系统 (5天)
  □ 12.1 数据库设计
  □ 12.2 基础CRUD API
  □ 12.3 冲突检测算法
  □ 12.4 课表查询优化
  □ 12.5 前端课表组件

□ 13. 成绩系统完善 (3天)
  □ 13.1 权重配置
  □ 13.2 批量发布
  □ 13.3 审核工作流
  □ 13.4 更正机制

□ 14. 个人设置页面 (0.5天)
□ 15. 通知中心 (0.5天)
```

### P2 任务 (优化增强)

```
□ 16. 数据可视化 (2天)
  □ 16.1 ECharts集成
  □ 16.2 学情分析图表
  □ 16.3 学分进度图表
  □ 16.4 考试统计图表

□ 17. UI优化 (4天)
  □ 17.1 加载骨架屏
  □ 17.2 动画效果
  □ 17.3 移动端适配
  □ 17.4 无障碍优化

□ 18. 性能优化 (2天)
  □ 18.1 前端打包优化
  □ 18.2 API限流
  □ 18.3 数据库索引
  □ 18.4 缓存策略
```

---

## 七、工时汇总

| 优先级 | 任务数 | 总工时 | 周数 |
|--------|--------|--------|------|
| P0 | 10项 | 23.5天 + 4周 | ~8周 |
| P1 | 5项 | 15天 | ~3周 |
| P2 | 3项 | 8天 | ~1.6周 |
| **总计** | **18项** | **46.5天 + 4周** | **~12-14周** |

**说明**: 
- P0的4周包括监控(1周)、备份(1周)、判题隔离(2周)，可以并行进行
- 实际工时会根据团队规模和并行能力调整
- 建议采用敏捷迭代方式，每2周一个sprint

---

## 八、关键依赖关系

```
graph TD
    A[批量导入学生] --> B[登录认证]
    B --> C[首次登录流程]
    C --> D[邮件服务]
    
    E[AI Service后端] --> F[AI助教前端]
    E --> G[AI工作室前端]
    E --> H[学分系统AI材料解析]
    
    I[课程管理] --> J[课表系统]
    I --> K[成绩系统]
    
    L[基础设施] --> M[监控系统]
    L --> N[数据库备份]
    L --> O[判题隔离]
```

**关键路径**:
1. 用户管理 → 认证系统 → 邮件服务
2. AI Service → AI前端功能
3. 基础架构 → 系统加固

---

## 九、风险和缓解措施

### 风险1: AI功能开发复杂度高

**风险等级**: 高  
**影响**: 可能延期2-3周

**缓解措施**:
- 提前配置和测试WeKnora Agent
- 分阶段实现 (先聊天，再分析，最后生成)
- 准备降级方案 (手动功能)

---

### 风险2: 判题服务隔离技术难度大

**风险等级**: 中  
**影响**: 可能延期1-2周

**缓解措施**:
- 参考开源项目 (Piston)
- 先实现基础隔离，再优化
- 考虑使用第三方服务

---

### 风险3: 数据库备份和监控配置复杂

**风险等级**: 中  
**影响**: 可能延期1周

**缓解措施**:
- 使用成熟方案 (Patroni, Prometheus)
- 参考最佳实践文档
- 寻求DevOps专家支持

---

### 风险4: 前端组件数量多，开发工作量大

**风险等级**: 中  
**影响**: 可能延期2-3周

**缓解措施**:
- 复用现有组件库 (TDesign)
- 建立组件模式库
- 采用组件驱动开发

---

## 十、成功标准

### 功能完整性

- ✅ 所有P0功能100%实现
- ✅ 所有P1功能80%以上实现
- ✅ 核心用户流程打通

### 性能指标

- ✅ 首屏加载 < 3秒
- ✅ API响应时间 P95 < 200ms
- ✅ 考试答题保存成功率 > 99.9%

### 可用性

- ✅ 系统可用性 > 99.5%
- ✅ 数据备份RTO < 30秒
- ✅ 监控告警及时准确

### 用户体验

- ✅ 界面现代美观
- ✅ 操作流畅直观
- ✅ 移动端适配良好

---

## 十一、下一步行动

### 立即执行 (本周)

1. **确认花名册结构**
   ```bash
   # 位置: /home/ec2-user/imaagent/KnowOrder/docs/计科2606班花名册.xlsx
   # 确认字段名和数据格式
   ```

2. **开始P0任务**
   - 批量导入学生 (2天)
   - 登录认证优化 (0.5天)
   - 首次登录流程 (1天)
   - 邮件服务配置 (0.5天)

3. **准备AI Agent配置**
   - 研究WeKnora Agent API
   - 准备Agent配置文件
   - 测试Agent调用

### 本月目标

- 完成所有P0用户管理任务 (Week 1-2)
- 开始AI功能后端开发 (Week 3)
- 完成AI助教前端 (Week 4)

### 季度目标

- 完成所有P0任务 (8周)
- 完成大部分P1任务 (3周)
- 系统基本可用

---

## 十二、附录

### A. 花名册位置

```
文件: /home/ec2-user/imaagent/KnowOrder/docs/计科2606班花名册.xlsx
需要确认字段: 学号、姓名、班级、专业等
```

### B. 核心配置文件

```
环境配置:
  ├─ .runtime/.env                          # 环境变量
  ├─ .runtime/agents/student-tutor.yaml    # 学生AI助教配置
  └─ .runtime/agents/teacher-assistant.yaml # 教师AI助手配置

数据库迁移:
  ├─ campus/migrations/008_add_credit_tables.sql
  └─ campus/migrations/009_add_schedule_tables.sql
```

### C. 参考文档

```
核心设计:
  ├─ CAMPUS-THREE-PORTAL-SPEC.md           # 权威规格说明
  ├─ CORRECT_SYSTEM_DESIGN.md              # 正确的系统设计
  └─ IMMEDIATE_ACTION_PLAN.md              # 立即行动计划

前端开发:
  ├─ FRONTEND_COMPLETE_GUIDE.md            # 前端开发指南 (118页)
  └─ DESIGN_PROPOSAL.md                    # 设计提案

项目评估:
  └─ PROJECT_COMPLETION_AND_AI_PLAN.md     # 完成度评估与AI计划
```

### D. 技术栈

**前端**:
- Vue 3 + TypeScript
- TDesign UI
- Pinia 状态管理
- Vite 构建工具

**后端**:
- Go 1.21+
- Gin Web框架
- PostgreSQL 14+
- Redis 7+

**基础设施**:
- Docker + Docker Compose
- Caddy Gateway
- Prometheus + Grafana
- RabbitMQ (判题队列)

---

## 十三、总结

本实施计划涵盖了KnowOrder项目的所有规划功能，分为P0/P1/P2三个优先级，预计总工时**12-14周**。

**关键里程碑**:
- Week 2: 用户管理流程修正完成
- Week 4: AI功能基本可用
- Week 7: 学分和课表系统上线
- Week 10: 系统加固完成
- Week 12: 全部功能完成

**建议实施策略**:
1. 采用敏捷迭代，每2周一个sprint
2. P0任务优先，快速验证
3. 关键功能提前测试
4. 持续集成和部署
5. 定期回顾和调整

**成功关键**:
- 团队协作和沟通
- 技术难点提前攻克
- 风险及时识别和缓解
- 用户反馈快速响应

---

**文档编写**: Claude Opus 4.6  
**生成时间**: 2026-12-12  
**版本**: v1.0  
**状态**: 待执行

---

**📋 下载和打印**: 建议将本文档打印或导出为PDF，作为项目实施的核心参考。

**🔄 更新频率**: 建议每周更新一次完成状态，每月回顾一次计划。

**✅ 任务追踪**: 建议使用项目管理工具 (Jira/Trello/GitHub Projects) 跟踪任务进度。
