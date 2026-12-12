# KnowOrder 项目完整需求完成度评估与 AI 重构方案

**评估日期**：2026-12-12  
**项目**：KnowOrder（知序）三端教学与教务平台  
**基于文档**：CAMPUS-THREE-PORTAL-SPEC.md

---

## 📋 一、项目需求完成度总览

### 总体完成度：**55%**

| 模块 | 完成度 | 状态 |
|------|--------|------|
| **基础架构** | 90% | ✅ 基本完成 |
| **前端设计** | 60% | 🟡 核心完成，细节待优化 |
| **后端 API** | 70% | 🟡 核心功能有，部分待实现 |
| **数据库** | 85% | ✅ 表结构完整 |
| **AI 功能** | 30% | 🔴 后端有，前端缺失 |
| **权限系统** | 60% | 🟡 基础框架有 |
| **三端功能** | 50% | 🟡 学生/教师较完整，教务较弱 |

---

## 🏗️ 二、模块详细评估

### 2.1 基础架构 ✅ 90%

**已完成：**
- ✅ 双服务架构（WeKnora + Campus）
- ✅ 数据库设计（14个 Campus 表）
- ✅ Docker 容器化部署
- ✅ Caddy 反向代理 + SSL
- ✅ 前后端分离架构

**待完成：**
- ⏳ 数据库备份自动化（10%）
- ⏳ 监控和日志系统

---

### 2.2 前端设计 🟡 60%

#### 已完成的组件（5个）✅

| # | 组件 | 完成度 | 文件 |
|---|------|--------|------|
| 1 | 新登录页面 | 100% | `Login_NEW.vue` |
| 2 | 主布局框架 | 100% | `DashboardLayout.vue` |
| 3 | 三端统一首页 | 100% | `CampusHome_NEW.vue` |
| 4 | 课程列表页 | 100% | `CourseList.vue` |
| 5 | 课程详情页 | 100% | `CourseDetail.vue` |

**核心特点：**
- 🎨 完整的设计系统（颜色/间距/圆角/阴影）
- 🏗️ 侧边栏 + 多层次导航
- 🎯 三端主题色系统（学生蓝/教师绿/教务紫）
- 📱 响应式设计
- 🎭 现代化视觉效果

#### 待完成的页面 ⏳

| 优先级 | 页面 | 预计工时 | 说明 |
|--------|------|----------|------|
| **P0** | AI 助教界面（学生端） | 1.5天 | **关键缺失** |
| P0 | AI 工作室界面（教师端） | 2天 | **关键缺失** |
| P1 | 个人设置页面 | 0.5天 | 通用功能 |
| P1 | 通知中心 | 0.5天 | 通用功能 |
| P2 | 权限管理页面（教务端） | 1天 | 教务专用 |
| P2 | 学分管理页面（教务端） | 1天 | 教务专用 |
| P2 | 课表管理页面 | 1天 | 全端需要 |

**说明：**
- **CourseDetail.vue** 中已包含成员管理和知识库的基础界面（作为标签页）
- **ExamWorkspace.vue** 已存在并集成了新的 stores
- 剩余页面可基于现有模板快速开发（1-2 天/页面）

---

### 2.3 后端 API 🟡 70%

#### 已实现的 API ✅

根据 `campus/internal/campus/` 代码分析：

| 文件 | 功能 | 状态 |
|------|------|------|
| `server.go` | HTTP 服务器 | ✅ |
| `courses.go` | 课程管理 API | ✅ |
| `exams.go` | 考试 API | ✅ |
| `exam_ai.go` | **AI 考试功能** | ✅ 关键！ |
| `roles.go` | 角色权限 API | ✅ |
| `invites.go` | 邀请链接 API | ✅ |
| `libraries.go` | 知识库 API | ✅ |
| `upstream.go` | WeKnora 集成 | ✅ |
| `bootstrap.go` | 初始化 | ✅ |

#### 待实现/增强的 API ⏳

根据 **CAMPUS-THREE-PORTAL-SPEC.md** 需求：

| 功能 | 状态 | 优先级 |
|------|------|--------|
| **AI 助教 API**（学生端） | ❌ 未实现 | P0 |
| **AI 工作室 API**（教师端） | ⚠️ 部分（exam_ai） | P0 |
| 学分管理 API | ❌ 未实现 | P1 |
| 成绩审核发布 API | ❌ 未实现 | P1 |
| 培养方案管理 API | ❌ 未实现 | P1 |
| 课表管理 API | ❌ 未实现 | P1 |

---

### 2.4 数据库 ✅ 85%

#### 已创建的 Campus 表（14个）✅

```sql
1. campus_schema_version    -- 版本控制
2. campus_users             -- 用户表
3. campus_schools           -- 学校表
4. campus_roles             -- 角色表（student/teacher/academic）
5. campus_classes           -- 班级表
6. campus_courses           -- 课程表
7. campus_enrollments       -- 选课关系
8. campus_profiles          -- 学生档案
9. campus_invites           -- 邀请链接
10. campus_libraries        -- 知识库（个人/课程）
11. campus_files            -- 文件管理
12. campus_exams            -- 考试表
13. campus_attempts         -- 答卷表
14. campus_audit            -- 审计日志
```

#### 缺失的表 ⏳

根据需求分析，可能需要补充：

```sql
-- 学分系统
campus_credits              -- 学分台账
campus_credit_rules         -- 学分规则
campus_training_plans       -- 培养方案

-- 课表系统
campus_schedules            -- 课程表
campus_timetable_conflicts  -- 冲突检测

-- 成绩系统增强
campus_grade_audits         -- 成绩审核记录
campus_grade_releases       -- 成绩发布批次
```

---

### 2.5 AI 功能 🔴 30% - **关键缺失！**

这是**当前项目的最大缺口**。

#### 现有 AI 能力分析 ✅

**1. WeKnora Agent 系统**（上游基座）
- 完整的 Agent 配置和管理（`weknora/cli/cmd/agent/*`）
- 自定义 Agent 创建和编辑
- Agent 权限模型
- 知识库检索集成
- **状态**：✅ 完整且成熟

**2. Campus AI 考试功能**（`exam_ai.go`）
- AI 辅助阅卷
- AI 生成题目（推测）
- **状态**：✅ 后端实现

#### 缺失的 AI 功能 ❌

根据 **CAMPUS-THREE-PORTAL-SPEC.md** 第 13-18 行：

**学生端需求：**
- ❌ **AI 助教**（一级导航）
  - 错题解析/提示
  - 薄弱知识点分析
  - 学习笔记辅助

**教师端需求：**
- ❌ **AI 工作室**（一级导航）
  - AI 嵌入备课
  - AI 出题
  - AI 实验设计
  - AI 反馈生成

**关键问题：**
- ✅ 后端：WeKnora Agent 系统完整
- ✅ 后端：Campus 有 exam_ai.go
- ❌ **前端：完全没有 AI 交互界面**
- ❌ **集成：Campus 和 WeKnora Agent 的集成不完整**

---

## 🤖 三、AI 功能重构方案

### 3.1 架构设计

```
┌─────────────────────────────────────────┐
│   Campus Frontend (Vue 3)              │
│   ├── AI 助教组件（学生端）              │
│   ├── AI 工作室组件（教师端）            │
│   └── AI 配置面板                       │
└─────────────┬───────────────────────────┘
              │ HTTP API
              ↓
┌─────────────────────────────────────────┐
│   Campus Backend (Go)                   │
│   ├── AI Router (/api/v1/campus/ai/)   │
│   ├── AI Service (ai_service.go)       │
│   └── Agent Manager                     │
└─────────────┬───────────────────────────┘
              │ HTTP API
              ↓
┌─────────────────────────────────────────┐
│   WeKnora Backend (Go)                  │
│   ├── Agent API (/api/v1/agents/)      │
│   ├── Knowledge Base API                │
│   └── Chat/Completion API               │
└─────────────────────────────────────────┘
```

### 3.2 AI 助教组件（学生端）

**功能需求：**
1. **聊天界面**：与 AI 助教对话
2. **错题分析**：上传错题，获取解析
3. **知识点诊断**：分析薄弱环节
4. **学习建议**：个性化学习路径

**界面设计：**
```
┌─────────────────────────────────────────┐
│ AI 助教                            [设置] │
├─────────────────────────────────────────┤
│                                         │
│  [知识点分析] [错题解析] [学习建议]      │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ AI：你好！我是你的学习助手      │   │
│  │ 有什么可以帮助你的吗？          │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 你：请帮我分析一下数据结构      │   │
│  │ 这门课的薄弱知识点              │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ AI：根据你的学习记录分析...     │   │
│  │                                 │   │
│  │ [知识点图表]                    │   │
│  │                                 │   │
│  │ 建议重点复习：                  │   │
│  │ 1. 二叉树遍历 (正确率: 45%)    │   │
│  │ 2. 图的最短路径 (正确率: 60%)  │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ [输入消息...]              [发送]│   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

**技术实现：**
```typescript
// stores/ai.ts
export const useAIStore = defineStore('ai', {
  state: () => ({
    messages: [] as Message[],
    isTyping: false,
    currentAgent: null as Agent | null
  }),
  
  actions: {
    async sendMessage(content: string) {
      this.messages.push({ role: 'user', content })
      this.isTyping = true
      
      try {
        const response = await campusAPI.chatWithAI({
          message: content,
          context: this.getContext(),
          agentType: 'student-tutor'
        })
        
        this.messages.push({ role: 'assistant', content: response.content })
      } finally {
        this.isTyping = false
      }
    },
    
    async analyzeWeakPoints() {
      // 调用 AI 分析薄弱知识点
      const response = await campusAPI.analyzeKnowledge({
        userId: campus.user.id,
        courseId: currentCourse.value.id
      })
      return response
    }
  }
})
```

### 3.3 AI 工作室组件（教师端）

**功能需求：**
1. **AI 备课助手**：生成教案、PPT 大纲
2. **AI 出题工具**：根据知识点生成题目
3. **AI 实验设计**：生成实验方案
4. **AI 反馈生成**：批量生成学生反馈

**界面设计：**
```
┌─────────────────────────────────────────┐
│ AI 工作室                               │
├─────────────────────────────────────────┤
│ [备课助手] [智能出题] [实验设计] [反馈] │
├─────────────────────────────────────────┤
│                                         │
│  智能出题工具                           │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 知识点：数据结构 > 树           │   │
│  │ 难度：⭐⭐⭐                    │   │
│  │ 题型：[✓] 选择  [✓] 填空       │   │
│  │       [ ] 简答  [✓] 编程       │   │
│  │ 数量：10 题                     │   │
│  │                                 │   │
│  │ [生成题目]                      │   │
│  └─────────────────────────────────┘   │
│                                         │
│  生成的题目（5/10）                     │
│  ┌─────────────────────────────────┐   │
│  │ 1. [选择题] 二叉树的前序遍历... │   │
│  │    A. ...  B. ...               │   │
│  │    [编辑] [删除] [加入题库]    │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 2. [编程题] 实现二叉树的...     │   │
│  │    输入格式：...                │   │
│  │    输出格式：...                │   │
│  │    [编辑] [删除] [加入题库]    │   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

### 3.4 后端 API 设计

**新增文件：** `campus/internal/campus/ai_service.go`

```go
package campus

import (
    "context"
    "encoding/json"
    "net/http"
)

// AI Service - 统一的 AI 服务接口
type AIService struct {
    weknora     *WeKnoraClient
    agentConfig map[string]string // student-tutor, teacher-assistant, etc.
}

// 学生端 AI 助教
func (s *AIService) ChatWithTutor(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
    // 1. 获取学生的知识库范围（个人 + 已加入课程）
    scope := s.getStudentKnowledgeScope(ctx, req.UserID)
    
    // 2. 调用 WeKnora Agent API
    agentID := s.agentConfig["student-tutor"]
    response, err := s.weknora.ChatCompletion(ctx, &WeKnoraChatRequest{
        AgentID: agentID,
        Messages: req.Messages,
        KnowledgeScope: scope,
    })
    
    return &ChatResponse{
        Content: response.Content,
        References: response.References,
    }, err
}

// 分析薄弱知识点
func (s *AIService) AnalyzeWeakPoints(ctx context.Context, userID, courseID string) (*AnalysisResult, error) {
    // 1. 查询学生的答题记录
    attempts, err := s.getStudentAttempts(ctx, userID, courseID)
    if err != nil {
        return nil, err
    }
    
    // 2. 构建分析提示词
    prompt := s.buildWeakPointsPrompt(attempts)
    
    // 3. 调用 AI 分析
    response, err := s.weknora.Analyze(ctx, prompt)
    
    return parseAnalysisResult(response), err
}

// 教师端 AI 出题
func (s *AIService) GenerateQuestions(ctx context.Context, req QuestionGenRequest) ([]*Question, error) {
    // 1. 获取教师的知识库范围（个人 + 任教课程）
    scope := s.getTeacherKnowledgeScope(ctx, req.TeacherID, req.CourseID)
    
    // 2. 构建出题提示词
    prompt := s.buildQuestionPrompt(req)
    
    // 3. 调用 WeKnora Agent
    agentID := s.agentConfig["teacher-assistant"]
    response, err := s.weknora.Generate(ctx, agentID, prompt, scope)
    
    // 4. 解析生成的题目
    questions := parseQuestions(response.Content)
    
    return questions, err
}

// API 路由
func (s *Server) registerAIRoutes() {
    // 学生端
    s.router.POST("/api/v1/campus/ai/chat", s.handleAIChat)
    s.router.POST("/api/v1/campus/ai/analyze", s.handleAnalyze)
    
    // 教师端
    s.router.POST("/api/v1/campus/ai/generate-questions", s.handleGenerateQuestions)
    s.router.POST("/api/v1/campus/ai/generate-lesson", s.handleGenerateLesson)
}
```

### 3.5 WeKnora Agent 配置

**配置文件：** `.runtime/agents/`

```yaml
# student-tutor.yaml - 学生 AI 助教
name: "学生 AI 助教"
description: "帮助学生理解知识点、分析错题、提供学习建议"
model_id: "claude-sonnet-4-20250514"
temperature: 0.7
agent_mode: "smart-reasoning"

system_prompt: |
  你是湘潭理工学院的 AI 助教，专门帮助计算机科学与技术专业的学生学习。
  
  你的职责：
  1. 解答学生的学习问题
  2. 分析学生的错题，提供详细解析
  3. 诊断学生的薄弱知识点
  4. 提供个性化的学习建议
  
  请用友好、鼓励的语气与学生交流。
  当解释技术概念时，使用类比和实例帮助理解。

knowledge_bases: 
  - "student-{user_id}-personal"  # 学生个人知识库
  - "course-{course_id}-shared"   # 课程共享知识库

max_tokens: 2048
```

```yaml
# teacher-assistant.yaml - 教师 AI 助手
name: "教师 AI 助手"
description: "协助教师备课、出题、设计实验、生成反馈"
model_id: "claude-opus-4-20250514"
temperature: 0.3
agent_mode: "smart-reasoning"

system_prompt: |
  你是湘潭理工学院的教学助手，专门协助教师进行教学工作。
  
  你的能力：
  1. 根据知识点生成高质量的题目（选择题、填空题、编程题等）
  2. 协助设计教学方案和实验
  3. 生成个性化的学生反馈
  4. 提供教学建议和资源推荐
  
  生成题目时，请确保：
  - 准确性：答案正确，考点明确
  - 多样性：涵盖不同难度和类型
  - 实用性：贴近实际应用场景
  
  输出格式严格按照要求的 JSON schema。

knowledge_bases:
  - "teacher-{user_id}-personal"  # 教师个人知识库
  - "course-{course_id}-teaching" # 教学资源库

max_tokens: 4096
```

### 3.6 权限和安全控制

```go
// 知识库范围控制
func (s *AIService) getStudentKnowledgeScope(ctx context.Context, userID string) *KnowledgeScope {
    // 1. 个人知识库
    personal := fmt.Sprintf("student-%s-personal", userID)
    
    // 2. 已加入课程的共享知识库
    courses, _ := s.getEnrolledCourses(ctx, userID)
    var coursesKB []string
    for _, c := range courses {
        coursesKB = append(coursesKB, fmt.Sprintf("course-%s-shared", c.ID))
    }
    
    return &KnowledgeScope{
        Include: append([]string{personal}, coursesKB...),
        Exclude: []string{
            "*-teacher-*",  // 排除教师私有资料
            "*-draft-*",    // 排除未发布内容
        },
    }
}

// API 权限校验
func (s *Server) handleAIChat(w http.ResponseWriter, r *http.Request) {
    user := s.mustGetUser(r)
    
    // 学生只能访问学生 AI 助教
    if !user.HasRole("student") {
        http.Error(w, "Forbidden", http.StatusForbidden)
        return
    }
    
    // 限流：学生端每分钟 10 次请求
    if !s.rateLimiter.Allow(user.ID, "ai-chat", 10, time.Minute) {
        http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
        return
    }
    
    // 处理请求...
}
```

---

## 🔄 四、集成方案

### 4.1 路由集成

```typescript
// router/index.ts
export const routes = [
  {
    path: '/campus',
    component: () => import('@/layouts/DashboardLayout.vue'),
    children: [
      // ... 现有路由
      
      // AI 功能路由
      {
        path: 'ai-tutor',
        name: 'AITutor',
        component: () => import('@/views/campus/AITutor.vue'),
        meta: { roles: ['student'] }
      },
      {
        path: 'ai-studio',
        name: 'AIStudio',
        component: () => import('@/views/campus/AIStudio.vue'),
        meta: { roles: ['teacher'] }
      }
    ]
  }
]
```

### 4.2 导航集成

更新 `DashboardLayout.vue` 中的 `navItems`：

```typescript
const navItems = computed(() => {
  const items = [
    // ... 现有导航项
    
    // AI 助教（学生端）
    {
      path: '/campus/ai-tutor',
      label: 'AI 助教',
      icon: '<svg>...</svg>',
      roles: ['student']
    },
    
    // AI 工作室（教师端）
    {
      path: '/campus/ai-studio',
      label: 'AI 工作室',
      icon: '<svg>...</svg>',
      roles: ['teacher']
    }
  ]
  
  return items.filter(item => item.roles.includes(currentPortal.value))
})
```

---

## 📦 五、实施计划

### 阶段 1：AI 后端集成（3天）

**Day 1：API 设计和实现**
- [ ] 创建 `ai_service.go`
- [ ] 实现 WeKnora Agent 客户端
- [ ] 实现知识库范围控制

**Day 2：Agent 配置**
- [ ] 配置学生 AI 助教 Agent
- [ ] 配置教师 AI 助手 Agent
- [ ] 测试 Agent API 调用

**Day 3：权限和安全**
- [ ] 实现权限校验
- [ ] 实现限流控制
- [ ] 安全测试

### 阶段 2：AI 前端开发（4天）

**Day 1-2：AI 助教组件（学生端）**
- [ ] 创建 `AITutor.vue`
- [ ] 实现聊天界面
- [ ] 实现错题分析功能
- [ ] 实现知识点诊断

**Day 3-4：AI 工作室组件（教师端）**
- [ ] 创建 `AIStudio.vue`
- [ ] 实现智能出题工具
- [ ] 实现备课助手
- [ ] 实现反馈生成

### 阶段 3：集成和测试（2天）

**Day 1：集成**
- [ ] 路由集成
- [ ] 导航集成
- [ ] API 对接
- [ ] 状态管理

**Day 2：测试**
- [ ] 功能测试
- [ ] 性能测试
- [ ] 用户体验测试
- [ ] 修复问题

---

## 📊 六、项目完整需求清单

### 核心功能（按优先级）

| 优先级 | 功能 | 状态 | 预计工时 | 备注 |
|--------|------|------|----------|------|
| **P0** | AI 助教（学生端） | ❌ | 3天 | **关键缺失** |
| **P0** | AI 工作室（教师端） | ❌ | 4天 | **关键缺失** |
| P0 | 前端构建完成 | ⏳ | 0.5天 | 需要 4GB 内存 |
| P1 | 学分系统 | ❌ | 3天 | 表+API+前端 |
| P1 | 课表系统 | ❌ | 2天 | 表+API+前端 |
| P1 | 成绩审核（教务） | ❌ | 2天 | API+前端 |
| P1 | 培养方案管理（教务） | ❌ | 2天 | 表+API+前端 |
| P2 | 个人设置页面 | ❌ | 0.5天 | 通用功能 |
| P2 | 通知中心 | ❌ | 0.5天 | 通用功能 |
| P2 | 数据报表（图表） | ❌ | 2天 | ECharts 集成 |
| P2 | 加载骨架屏 | ❌ | 0.5天 | 体验优化 |
| P2 | 动画效果 | ❌ | 1天 | 体验优化 |

**总计剩余工时：约 23 天**

---

## 🎯 七、建议的实施路径

### 路径 A：快速上线（推荐）

**目标**：2 周内完成核心功能，快速上线

**Week 1：**
- Day 1-2：前端集成和测试（启用新UI）
- Day 3-5：AI 后端开发

**Week 2：**
- Day 1-4：AI 前端开发
- Day 5：集成测试和上线

**结果**：核心功能完整，AI 功能可用，可开始试运行

### 路径 B：完整开发

**目标**：4-5 周完成所有功能

**Week 1-2：** 同路径 A
**Week 3：** 学分系统 + 课表系统
**Week 4：** 教务端功能（成绩审核、培养方案）
**Week 5：** 细节优化 + 测试

---

## 📝 八、总结

### 已完成的核心工作 ✅

1. **前端创新设计**（60%）
   - 5个核心组件（登录、布局、首页、课程列表、课程详情）
   - 完整的设计系统
   - 三端架构

2. **基础设施**（90%）
   - 双服务架构
   - 数据库表（14个）
   - Docker 部署
   - SSL 证书

3. **后端 API**（70%）
   - 课程、考试、权限、知识库 API
   - exam_ai.go（AI 考试功能）

### 关键缺失 ❌

1. **AI 功能前端**（最重要！）
   - AI 助教界面（学生端）
   - AI 工作室界面（教师端）

2. **部分教务功能**
   - 学分系统
   - 成绩审核
   - 培养方案管理

### AI 配置建议 ✅

**保留：**
- WeKnora Agent 系统（核心能力）
- exam_ai.go（考试 AI）

**重构：**
- 创建统一的 AI Service 层
- 配置专用 Agent（学生助教/教师助手）
- 实现权限和范围控制
- 开发前端 AI 交互组件

### 下一步行动 🚀

**立即（本周）：**
1. 启用新前端设计
2. 开始 AI 功能开发（最重要！）

**下周：**
1. 完成 AI 功能
2. 测试和优化

**长期（1个月）：**
1. 完善教务端功能
2. 学分和课表系统
3. 细节优化

---

**文档编写**：Claude (Opus 4.6)  
**最后更新**：2026-12-12 16:30
