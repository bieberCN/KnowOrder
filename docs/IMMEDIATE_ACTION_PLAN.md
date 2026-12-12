# KnowOrder 立即实施计划 - 正确的系统设计

**紧急修正**：2026-12-12 16:10  
**基于用户反馈的正确设计**

---

## ⚠️ 当前问题总结

### 已完成但需要调整的工作

✅ **前端组件（5个）** - 视觉设计优秀，但功能逻辑需要调整
- Login.vue - **需要移除复杂注册，改为简单登录+图片验证码**
- CampusHome.vue, CourseList.vue, CourseDetail.vue, DashboardLayout.vue - 保持不变

❌ **注册功能设计错误** - 应该由教务导入，不是学生自己注册

⏳ **缺少的关键功能**：
1. 教务端批量导入界面
2. 图片验证码（不是滑块）
3. 首次登录强制流程
4. 真实邮件发送

---

## 🎯 正确的系统流程

### 用户创建流程

```
教务管理员 → 上传花名册.xlsx
           ↓
      解析并创建账号
      • 学号作为用户名
      • 默认密码：123456
      • 状态：active
      • is_first_login: true
           ↓
      学生收到账号通知
```

### 学生首次登录流程

```
1. 登录页面
   ├─ 输入：学号 + 默认密码(123456)
   ├─ 图片验证码（防爬虫）
   └─ 点击登录
       ↓
2. 检测首次登录 (is_first_login = true)
       ↓
3. 强制修改密码
   ├─ 要求：8-20位，大写+小写+数字
   ├─ 不能是弱密码
   └─ 密码强度检测
       ↓
4. 强制绑定邮箱
   ├─ 输入邮箱地址
   ├─ 发送验证码（真实发送！）
   ├─ 输入验证码验证
   └─ 标记 email_verified = true
       ↓
5. 标记 is_first_login = false
       ↓
6. 进入系统
```

---

## 📋 立即实施优先级

### 🔴 P0 - 核心修正（2天）

#### 1. 修改登录页面（0.5天）
**文件：** `weknora/frontend/src/views/auth/Login.vue`

**修改内容：**
- ✅ 保留现代化登录设计
- ❌ 移除复杂的注册表单（或移到管理员内部功能）
- ✅ 添加图片验证码（替换滑块验证）
- ✅ 简化为：学号 + 密码 + 图片验证码

**修改后的登录界面：**
```vue
<template>
  <div class="knoworder-login">
    <!-- 保持现有的渐变背景和品牌设计 -->
    
    <div class="login-card">
      <h2>欢迎使用 KnowOrder</h2>
      
      <form @submit.prevent="handleLogin">
        <!-- 学号 -->
        <input v-model="form.studentId" placeholder="学号" />
        
        <!-- 密码 -->
        <input v-model="form.password" type="password" placeholder="密码" />
        
        <!-- 图片验证码 -->
        <div class="captcha-row">
          <input v-model="form.captcha" placeholder="验证码" maxlength="4" />
          <img :src="captchaUrl" @click="refreshCaptcha" />
          <button type="button" @click="refreshCaptcha">刷新</button>
        </div>
        
        <button type="submit">登录</button>
      </form>
      
      <div class="tips">
        <p>首次登录密码为：123456</p>
        <p>登录后需要修改密码并绑定邮箱</p>
      </div>
    </div>
  </div>
</template>
```

#### 2. 实现图片验证码后端（0.5天）
**文件：** `campus/internal/campus/captcha.go`

**API：**
- `GET /api/v1/auth/captcha` - 获取图片验证码
- 返回 PNG 图片 + X-Captcha-Id header
- 存储到 Redis：`captcha:{sessionId}` (TTL: 5分钟)

**验证逻辑：**
- 登录时验证 captcha-id + 用户输入
- 验证后立即删除（一次性使用）
- 不区分大小写

#### 3. 创建首次登录流程（0.5天）

**强制修改密码页面：** `ForceChangePassword.vue`
- 当前密码（123456）
- 新密码（8-20位，大写+小写+数字）
- 确认密码
- 实时密码强度显示

**强制绑定邮箱页面：** `ForceBindEmail.vue`
- 邮箱输入
- 发送验证码（真实发送！）
- 验证码输入
- 完成绑定

#### 4. 配置真实邮件发送（0.5天）

**SMTP 配置：**
```bash
# .runtime/.env
SMTP_HOST=smtp.exmail.qq.com
SMTP_PORT=465
SMTP_USERNAME=noreply@xtit.edu.cn
SMTP_PASSWORD=your_actual_password
SMTP_FROM=KnowOrder <noreply@xtit.edu.cn>
```

**发送验证码邮件：**
- 6位数字验证码
- 存储到 Redis：10分钟有效
- 发送 HTML 格式邮件
- **不是演示模式，真实发送！**

---

### 🟡 P1 - 教务端导入功能（2天）

#### 1. Excel 解析和批量导入（1天）

**后端 API：** `POST /api/v1/admin/students/import`

**处理流程：**
```
上传 Excel → 解析数据 → 验证格式 → 检查重复 → 批量创建
```

**根据 `计科2606班花名册.xlsx` 的实际结构设计解析器**

#### 2. 教务端导入界面（1天）

**功能：**
- 文件上传（支持 .xlsx, .csv, .json）
- 数据预览
- 导入进度
- 错误报告
- 批量结果统计

**界面位置：** 教务端 → 学生管理 → 批量导入

---

### 🟢 P2 - 细节优化（1天）

1. 密码安全检查（弱密码黑名单）
2. 登录失败锁定（5次锁定30分钟）
3. 单个添加学生功能
4. 密码重置功能（管理员）
5. 移除或隐藏注册入口

---

## 🔧 技术实施清单

### 数据库修改

```sql
-- 添加首次登录标记
ALTER TABLE campus_users ADD COLUMN IF NOT EXISTS is_first_login BOOLEAN DEFAULT TRUE;
ALTER TABLE campus_users ADD COLUMN IF NOT EXISTS email_verified BOOLEAN DEFAULT FALSE;
ALTER TABLE campus_users ADD COLUMN IF NOT EXISTS failed_login_attempts INT DEFAULT 0;
ALTER TABLE campus_users ADD COLUMN IF NOT EXISTS locked_until TIMESTAMP;

-- 学号作为用户名
-- student_id 字段已存在，确保有唯一索引
CREATE UNIQUE INDEX IF NOT EXISTS idx_campus_users_student_id ON campus_users(student_id);
```

### 需要安装的依赖

**Go 后端：**
```bash
go get github.com/xuri/excelize/v2  # Excel 解析
go get github.com/fogleman/gg       # 图片验证码生成
```

**前端：**
- 无需新依赖，使用现有的 TDesign + Vue 3

### Redis Keys 设计

```
captcha:{sessionId}         → 图片验证码，TTL: 5分钟
email_verify:{email}        → 邮箱验证码，TTL: 10分钟
login_attempts:{studentId}  → 登录失败次数，TTL: 30分钟
```

---

## 📊 花名册数据结构

**基于 `/docs/计科2606班花名册.xlsx`**

**预期字段：**
- 学号（必填）
- 姓名（必填）
- 班级（必填）
- 专业（可选）
- 其他字段...

**解析策略：**
- 智能识别表头（支持多种命名：学号/Student ID/ID）
- 跳过空行
- 验证学号格式（通常是8位或10位数字）
- 检查必填字段

**批量创建：**
```go
for _, student := range students {
    INSERT INTO campus_users (
        student_id, real_name, class_name,
        password_hash, is_first_login, status
    ) VALUES (
        student.StudentId,
        student.RealName,
        student.ClassName,
        hashPassword("123456"),
        true,
        'active'
    )
}
```

---

## 🎯 下一步立即行动

### 今天完成（4小时）

**1. 读取花名册数据结构（已完成✅）**

**2. 修改登录页面（2小时）**
- 移除复杂注册表单
- 添加图片验证码组件
- 简化为学号+密码+验证码

**3. 实现图片验证码（2小时）**
- 后端：生成验证码图片 + Redis 存储
- 前端：显示验证码 + 刷新功能
- 集成到登录流程

### 明天完成（8小时）

**4. 首次登录流程（4小时）**
- 检测 is_first_login
- 强制修改密码页面
- 强制绑定邮箱页面
- 真实邮件发送配置

**5. 批量导入功能（4小时）**
- Excel 解析器
- 批量导入 API
- 教务端导入界面
- 测试完整流程

### 后天完成（4小时）

**6. 细节优化和测试（4小时）**
- 密码安全检查
- 登录失败锁定
- 完整流程测试
- 修复发现的问题

---

## 📝 修正后的交付清单

### 前端组件（需要修改）

| 组件 | 状态 | 修改内容 |
|------|------|----------|
| Login.vue | ⚠️ 需要修改 | 移除复杂注册 + 添加图片验证码 |
| ForceChangePassword.vue | ❌ 需要创建 | 首次登录强制修改密码 |
| ForceBindEmail.vue | ❌ 需要创建 | 首次登录强制绑定邮箱 |
| StudentImport.vue | ❌ 需要创建 | 教务端批量导入界面 |
| CampusHome.vue | ✅ 保持不变 | 已完成 |
| CourseList.vue | ✅ 保持不变 | 已完成 |
| CourseDetail.vue | ✅ 保持不变 | 已完成 |

### 后端 API（需要实现）

| API | 优先级 | 预计工时 |
|-----|--------|----------|
| `GET /api/v1/auth/captcha` | P0 | 2h |
| `POST /api/v1/auth/login` - 验证码校验 | P0 | 1h |
| `POST /api/v1/auth/change-password` | P0 | 2h |
| `POST /api/v1/auth/bind-email` | P0 | 1h |
| `POST /api/v1/auth/send-code` - 真实发送 | P0 | 2h |
| `POST /api/v1/admin/students/import` | P1 | 4h |
| `GET /api/v1/admin/students/template` | P1 | 1h |

### 配置和环境

- ✅ Redis - 已运行
- ✅ PostgreSQL - 已运行
- ⏳ SMTP 配置 - 需要配置邮箱服务器密码
- ⏳ 数据库表更新 - 需要执行 SQL 脚本

---

## 🎓 总结

### 核心问题

原设计过于理想化，不符合实际教学场景：
- ❌ 学生自己注册 → ✅ 教务批量导入
- ❌ 滑块验证 → ✅ 图片验证码
- ❌ 演示模式 → ✅ 真实邮件发送
- ❌ 复杂注册流程 → ✅ 首次登录强制设置

### 正确的流程

1. **教务端**：上传花名册 → 批量创建账号（默认密码123456）
2. **学生端**：学号+密码+验证码登录 → 首次登录强制修改密码+绑定邮箱 → 进入系统
3. **安全机制**：图片验证码 + 密码强度要求 + 登录失败锁定

### 预计完成时间

- **核心修正（P0）**：2天
- **教务导入（P1）**：2天
- **细节优化（P2）**：1天
- **总计**：5天

---

**下一步：立即读取花名册数据，然后开始修改登录页面！**

**文档编写**：Claude (Opus 4.6)  
**最后更新**：2026-12-12 16:10
