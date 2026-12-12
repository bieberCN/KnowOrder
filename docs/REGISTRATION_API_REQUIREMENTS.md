# KnowOrder 注册功能后端 API 需求

**更新日期**：2026-12-12  
**优先级**：P0（高优先级）

---

## 📋 新增 API 接口

### 1. 发送邮箱验证码

**接口：** `POST /api/v1/auth/send-email-code`

**请求参数：**
```json
{
  "email": "student@xtit.edu.cn"
}
```

**响应示例：**
```json
{
  "success": true,
  "message": "验证码已发送"
}
```

**业务逻辑：**
1. 验证邮箱格式
2. 检查邮箱是否已注册
3. 生成6位随机数字验证码
4. 验证码有效期：10分钟
5. 同一邮箱60秒内只能发送一次
6. 发送验证码邮件
7. 存储验证码到 Redis（key: `email_code:{email}`, TTL: 600秒）

**错误码：**
- `400` - 邮箱格式不正确
- `409` - 邮箱已注册
- `429` - 发送过于频繁，请稍后再试

---

### 2. 注册接口（增强）

**接口：** `POST /api/v1/auth/register`

**请求参数（新增字段）：**
```json
{
  "studentId": "20261001",     // 新增：学号/工号
  "realName": "张三",          // 新增：真实姓名
  "email": "zhangsan@xtit.edu.cn",
  "emailCode": "123456",       // 新增：邮箱验证码
  "password": "password123"
}
```

**响应示例：**
```json
{
  "success": true,
  "message": "注册成功，请等待管理员审核",
  "data": {
    "userId": "usr_abc123",
    "status": "pending"  // 待审核状态
  }
}
```

**业务逻辑：**
1. **验证学号/工号**
   - 格式：6-12位数字
   - 检查是否已被注册
   - 可选：对接学籍系统验证学号有效性

2. **验证真实姓名**
   - 格式：2-10个中文字符
   - 可选：与学籍系统中的姓名匹配

3. **验证邮箱验证码**
   - 从 Redis 获取验证码
   - 比对是否正确
   - 验证后删除 Redis 中的验证码

4. **创建用户账号**
   - 状态：`pending`（待审核）
   - 密码加密存储（bcrypt）
   - 记录注册时间和 IP

5. **发送通知**
   - 给管理员发送审核通知
   - 给用户发送注册成功邮件

**错误码：**
- `400` - 参数格式不正确
- `401` - 邮箱验证码错误或已过期
- `409` - 学号/邮箱已被注册
- `500` - 注册失败

---

## 🛠️ Go 语言参考实现

### 文件：`campus/internal/campus/auth_enhanced.go`

```go
package campus

import (
    "context"
    "crypto/rand"
    "encoding/json"
    "fmt"
    "math/big"
    "net/http"
    "regexp"
    "time"

    "github.com/go-redis/redis/v8"
)

// SendEmailCodeRequest 发送验证码请求
type SendEmailCodeRequest struct {
    Email string `json:"email" validate:"required,email"`
}

// RegisterEnhancedRequest 增强注册请求
type RegisterEnhancedRequest struct {
    StudentId string `json:"studentId" validate:"required,min=6,max=12"`
    RealName  string `json:"realName" validate:"required,min=2,max=10"`
    Email     string `json:"email" validate:"required,email"`
    EmailCode string `json:"emailCode" validate:"required,len=6"`
    Password  string `json:"password" validate:"required,min=6,max=20"`
}

// SendEmailCode 发送邮箱验证码
func (s *Server) SendEmailCode(w http.ResponseWriter, r *http.Request) {
    var req SendEmailCodeRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid request", http.StatusBadRequest)
        return
    }

    // 1. 验证邮箱格式
    emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
    if !emailRegex.MatchString(req.Email) {
        http.Error(w, "Invalid email format", http.StatusBadRequest)
        return
    }

    // 2. 检查邮箱是否已注册
    exists, err := s.checkEmailExists(r.Context(), req.Email)
    if err != nil {
        http.Error(w, "Database error", http.StatusInternalServerError)
        return
    }
    if exists {
        http.Error(w, "Email already registered", http.StatusConflict)
        return
    }

    // 3. 检查发送频率（Redis）
    rateLimitKey := fmt.Sprintf("email_rate:%s", req.Email)
    exists, err = s.redis.Exists(r.Context(), rateLimitKey).Result()
    if err == nil && exists > 0 {
        http.Error(w, "Please wait 60 seconds before retry", http.StatusTooManyRequests)
        return
    }

    // 4. 生成6位验证码
    code := generateVerificationCode()

    // 5. 存储验证码到 Redis（10分钟有效）
    codeKey := fmt.Sprintf("email_code:%s", req.Email)
    s.redis.Set(r.Context(), codeKey, code, 10*time.Minute)
    s.redis.Set(r.Context(), rateLimitKey, "1", 60*time.Second)

    // 6. 发送邮件
    if err := s.sendVerificationEmail(req.Email, code); err != nil {
        http.Error(w, "Failed to send email", http.StatusInternalServerError)
        return
    }

    // 7. 返回成功
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]interface{}{
        "success": true,
        "message": "验证码已发送",
    })
}

// RegisterEnhanced 增强注册接口
func (s *Server) RegisterEnhanced(w http.ResponseWriter, r *http.Request) {
    var req RegisterEnhancedRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid request", http.StatusBadRequest)
        return
    }

    // 1. 验证学号/工号格式
    studentIdRegex := regexp.MustCompile(`^[0-9]{6,12}$`)
    if !studentIdRegex.MatchString(req.StudentId) {
        http.Error(w, "Invalid student ID format", http.StatusBadRequest)
        return
    }

    // 2. 验证真实姓名格式（中文）
    nameRegex := regexp.MustCompile(`^[\p{Han}]{2,10}$`)
    if !nameRegex.MatchString(req.RealName) {
        http.Error(w, "Invalid real name format", http.StatusBadRequest)
        return
    }

    // 3. 检查学号是否已注册
    exists, err := s.checkStudentIdExists(r.Context(), req.StudentId)
    if err != nil {
        http.Error(w, "Database error", http.StatusInternalServerError)
        return
    }
    if exists {
        http.Error(w, "Student ID already registered", http.StatusConflict)
        return
    }

    // 4. 验证邮箱验证码
    codeKey := fmt.Sprintf("email_code:%s", req.Email)
    storedCode, err := s.redis.Get(r.Context(), codeKey).Result()
    if err == redis.Nil {
        http.Error(w, "Verification code expired", http.StatusUnauthorized)
        return
    }
    if storedCode != req.EmailCode {
        http.Error(w, "Invalid verification code", http.StatusUnauthorized)
        return
    }

    // 5. 删除已使用的验证码
    s.redis.Del(r.Context(), codeKey)

    // 6. 创建用户（状态：pending）
    userID, err := s.createPendingUser(r.Context(), &req, r.RemoteAddr)
    if err != nil {
        http.Error(w, "Failed to create user", http.StatusInternalServerError)
        return
    }

    // 7. 发送通知邮件
    go s.sendRegistrationNotifications(req.Email, req.RealName)

    // 8. 返回成功
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]interface{}{
        "success": true,
        "message": "注册成功，请等待管理员审核",
        "data": map[string]interface{}{
            "userId": userID,
            "status": "pending",
        },
    })
}

// 辅助函数：生成6位验证码
func generateVerificationCode() string {
    code := ""
    for i := 0; i < 6; i++ {
        n, _ := rand.Int(rand.Reader, big.NewInt(10))
        code += fmt.Sprintf("%d", n)
    }
    return code
}

// 辅助函数：检查邮箱是否存在
func (s *Server) checkEmailExists(ctx context.Context, email string) (bool, error) {
    var exists bool
    err := s.db.QueryRow(ctx, 
        "SELECT EXISTS(SELECT 1 FROM campus_users WHERE email = $1)", 
        email,
    ).Scan(&exists)
    return exists, err
}

// 辅助函数：检查学号是否存在
func (s *Server) checkStudentIdExists(ctx context.Context, studentId string) (bool, error) {
    var exists bool
    err := s.db.QueryRow(ctx,
        "SELECT EXISTS(SELECT 1 FROM campus_users WHERE student_id = $1)",
        studentId,
    ).Scan(&exists)
    return exists, err
}

// 辅助函数：创建待审核用户
func (s *Server) createPendingUser(ctx context.Context, req *RegisterEnhancedRequest, ip string) (string, error) {
    userID := generateUserID()
    hashedPassword := hashPassword(req.Password)

    _, err := s.db.Exec(ctx, `
        INSERT INTO campus_users (
            id, student_id, real_name, email, password_hash, 
            status, created_at, registration_ip
        ) VALUES ($1, $2, $3, $4, $5, 'pending', NOW(), $6)
    `, userID, req.StudentId, req.RealName, req.Email, hashedPassword, ip)

    return userID, err
}

// 辅助函数：发送验证码邮件
func (s *Server) sendVerificationEmail(email, code string) error {
    // TODO: 实现邮件发送
    // 可以使用 SMTP 或邮件服务商 API（阿里云 DirectMail、SendGrid 等）
    
    subject := "KnowOrder 注册验证码"
    body := fmt.Sprintf(`
        <h2>欢迎注册 KnowOrder</h2>
        <p>您的验证码是：<strong style="font-size:24px;color:#667eea;">%s</strong></p>
        <p>验证码将在10分钟后失效。</p>
        <p>如非本人操作，请忽略此邮件。</p>
        <hr>
        <p style="color:#999;font-size:12px;">湘潭理工学院 KnowOrder 教学平台</p>
    `, code)

    return s.emailService.Send(email, subject, body)
}

// 辅助函数：发送注册通知
func (s *Server) sendRegistrationNotifications(email, name string) {
    // 1. 给用户发送注册成功邮件
    // 2. 给管理员发送审核通知
}
```

---

## 📊 数据库表更新

### 更新 `campus_users` 表

```sql
ALTER TABLE campus_users ADD COLUMN IF NOT EXISTS student_id VARCHAR(20) UNIQUE;
ALTER TABLE campus_users ADD COLUMN IF NOT EXISTS real_name VARCHAR(50);
ALTER TABLE campus_users ADD COLUMN IF NOT EXISTS status VARCHAR(20) DEFAULT 'pending';
ALTER TABLE campus_users ADD COLUMN IF NOT EXISTS registration_ip VARCHAR(45);

CREATE INDEX IF NOT EXISTS idx_campus_users_student_id ON campus_users(student_id);
CREATE INDEX IF NOT EXISTS idx_campus_users_status ON campus_users(status);

COMMENT ON COLUMN campus_users.student_id IS '学号或工号';
COMMENT ON COLUMN campus_users.real_name IS '真实姓名';
COMMENT ON COLUMN campus_users.status IS '账号状态: pending(待审核), active(已激活), rejected(已拒绝), suspended(已停用)';
```

---

## 🔧 配置要求

### 1. Redis 配置

```yaml
# .runtime/.env
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
```

### 2. 邮件服务配置

**选项 A：SMTP（推荐用于开发/测试）**
```yaml
SMTP_HOST=smtp.exmail.qq.com
SMTP_PORT=465
SMTP_USERNAME=noreply@xtit.edu.cn
SMTP_PASSWORD=your_password
SMTP_FROM=KnowOrder <noreply@xtit.edu.cn>
```

**选项 B：阿里云 DirectMail（推荐用于生产）**
```yaml
ALIYUN_ACCESS_KEY_ID=your_key
ALIYUN_ACCESS_KEY_SECRET=your_secret
ALIYUN_DIRECT_MAIL_REGION=cn-hangzhou
ALIYUN_DIRECT_MAIL_FROM=noreply@mail.xtit.edu.cn
```

**选项 C：SendGrid/Mailgun（国际化方案）**
```yaml
SENDGRID_API_KEY=your_api_key
SENDGRID_FROM=noreply@xtit.edu.cn
```

---

## 📝 路由注册

### 更新 `campus/internal/campus/server.go`

```go
func (s *Server) registerRoutes() {
    // ... 现有路由

    // 认证增强接口
    s.router.POST("/api/v1/auth/send-email-code", s.SendEmailCode)
    s.router.POST("/api/v1/auth/register", s.RegisterEnhanced)
}
```

---

## ✅ 测试检查清单

### 前端测试
- [ ] 学号格式验证（6-12位数字）
- [ ] 真实姓名格式验证（2-10个中文字符）
- [ ] 邮箱格式验证
- [ ] 发送验证码功能（60秒倒计时）
- [ ] 验证码输入验证（6位数字）
- [ ] 滑块验证功能
- [ ] 注册成功提示
- [ ] 表单重置

### 后端测试
- [ ] 验证码生成和存储
- [ ] 验证码过期（10分钟）
- [ ] 发送频率限制（60秒）
- [ ] 学号唯一性检查
- [ ] 邮箱唯一性检查
- [ ] 验证码校验
- [ ] 用户创建（pending 状态）
- [ ] 邮件发送

### 安全测试
- [ ] SQL 注入防护
- [ ] XSS 防护
- [ ] CSRF 防护
- [ ] 验证码暴力破解防护
- [ ] 密码强度要求
- [ ] IP 频率限制

---

## 📅 实施时间表

**阶段 1：后端 API 开发**（2天）
- Day 1: 实现验证码发送和存储
- Day 2: 实现增强注册接口和邮件服务

**阶段 2：测试和优化**（1天）
- 功能测试
- 安全测试
- 性能测试

**阶段 3：上线**（0.5天）
- 部署到生产环境
- 监控和验证

**预计总工时：3.5天**

---

## 🔗 相关资源

**邮件服务文档：**
- 阿里云 DirectMail：https://help.aliyun.com/product/29412.html
- SendGrid：https://docs.sendgrid.com/
- SMTP 配置示例：https://github.com/go-gomail/gomail

**安全最佳实践：**
- OWASP 认证备忘单：https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html
- 密码存储：使用 bcrypt，cost factor >= 12

---

**文档编写**：Claude (Opus 4.6)  
**最后更新**：2026-12-12 15:40
