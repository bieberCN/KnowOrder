# KnowOrder 正确的用户管理系统设计

**更新日期**：2026-12-12 16:00  
**设计原则**：教务系统导入，首次登录强制设置

---

## ❌ 原设计的问题

1. **注册流程过于复杂** - 学生不应该自己注册，应该由教务系统统一导入
2. **演示模式不合理** - 验证码应该真实发送，不是演示
3. **缺少图片验证码** - 登录应该有图片验证码防爬虫（不是滑块）
4. **流程不符合实际** - 实际场景是教务批量导入学生名单

---

## ✅ 正确的系统设计

### 一、用户导入系统（教务端）

#### 1.1 批量导入功能

**数据来源：** `/docs/计科2606班花名册.xlsx`

**导入流程：**
```
教务管理员 → 上传 Excel/CSV/JSON
           ↓
        解析文件（学号、姓名、班级、专业等）
           ↓
        批量创建账号
        - 学号作为用户名
        - 默认密码：123456
        - 状态：待激活
           ↓
        生成导入报告（成功/失败/重复）
```

**支持的文件格式：**
- **Excel (.xlsx, .xls)**：推荐，支持多工作表
- **CSV (.csv)**：简单格式
- **JSON (.json)**：API 对接

**必需字段：**
- 学号（唯一标识）
- 姓名
- 班级

**可选字段：**
- 专业
- 入学年份
- 联系电话
- 预设邮箱

#### 1.2 单个添加功能

**界面：**
```
┌─────────────────────────────────────┐
│ 添加学生                            │
├─────────────────────────────────────┤
│ 学号：  [____________] *必填        │
│ 姓名：  [____________] *必填        │
│ 班级：  [2606班▼]     *必填        │
│ 专业：  [计算机科学与技术]          │
│                                     │
│ 默认密码：123456 (首次登录强制修改) │
│                                     │
│        [取消]  [确认添加]           │
└─────────────────────────────────────┘
```

---

### 二、学生首次登录流程

#### 2.1 登录界面（增强版）

**新增：图片验证码**
```
┌─────────────────────────────────────┐
│ 知序教学空间 - 登录                  │
├─────────────────────────────────────┤
│ 学号：  [____________]              │
│ 密码：  [____________]              │
│                                     │
│ 验证码： [____]  [图片验证码]  刷新  │
│          ↑                          │
│      输入框  [4F7K] ← 显示的验证码   │
│                                     │
│        [登录]                       │
└─────────────────────────────────────┘
```

**图片验证码规格：**
- 4位字母+数字组合（不含易混淆字符：0O、1Il等）
- 有干扰线和噪点
- 点击图片可刷新
- 验证码有效期：5分钟
- 存储在 Redis：`captcha:{sessionId}`

#### 2.2 首次登录检测

**检测逻辑：**
```go
if user.IsFirstLogin {
    // 1. 检查密码是否是默认密码
    if user.PasswordHash == hashPassword("123456") {
        redirect("/auth/force-change-password")
        return
    }
    
    // 2. 检查是否已绑定邮箱
    if user.Email == "" || !user.EmailVerified {
        redirect("/auth/force-bind-email")
        return
    }
    
    // 标记为非首次登录
    user.IsFirstLogin = false
}
```

#### 2.3 强制修改密码

**界面：**
```
┌─────────────────────────────────────┐
│ 首次登录 - 必须修改密码              │
├─────────────────────────────────────┤
│ 您正在使用默认密码，为了账号安全，   │
│ 请立即修改密码。                     │
│                                     │
│ 当前密码： [____________]           │
│ 新密码：   [____________]           │
│ 确认密码： [____________]           │
│                                     │
│ 密码要求：                          │
│ ✓ 长度：8-20位                      │
│ ✓ 必须包含：大写字母、小写字母、数字 │
│ ✓ 不能是常见弱密码                  │
│                                     │
│ 密码强度：[████████░░] 强           │
│                                     │
│        [下一步]                     │
└─────────────────────────────────────┘
```

**密码安全要求：**
```javascript
// 密码验证规则
const passwordRules = {
  minLength: 8,
  maxLength: 20,
  requireUppercase: true,    // 必须有大写字母
  requireLowercase: true,    // 必须有小写字母
  requireNumber: true,       // 必须有数字
  requireSpecial: false,     // 特殊字符可选
  
  // 禁止的弱密码列表
  blacklist: [
    '12345678', 'password', 'password123',
    'admin123', 'student123', '88888888',
    '11111111', 'aaaaaaaa', 'qwerty123'
  ],
  
  // 不能包含学号或姓名
  notContainUsername: true,
  notContainRealName: true
}
```

#### 2.4 强制绑定邮箱

**界面：**
```
┌─────────────────────────────────────┐
│ 首次登录 - 绑定邮箱                  │
├─────────────────────────────────────┤
│ 请绑定您的邮箱，用于接收课程通知、   │
│ 找回密码等重要信息。                 │
│                                     │
│ 邮箱地址： [________________@___]   │
│            推荐使用学校邮箱          │
│                                     │
│ 验证码：   [______] [发送验证码] 60s│
│                                     │
│ ✓ 我已阅读并同意《隐私政策》        │
│                                     │
│        [完成绑定]                   │
└─────────────────────────────────────┘
```

**邮箱验证码发送（真实发送）：**
- 生成6位数字验证码
- 存储到 Redis：`email_verify:{email}` (TTL: 10分钟)
- **真实发送邮件**（配置 SMTP 或邮件服务）
- 验证后标记邮箱已验证

---

###三、批量导入 API 设计

#### 3.1 上传文件接口

**接口：** `POST /api/v1/admin/students/import`

**请求：** `multipart/form-data`
```
file: students.xlsx (二进制文件)
classId: 2606 (可选，如果文件中没有班级信息)
```

**处理流程：**
```go
func (s *Server) ImportStudents(w http.ResponseWriter, r *http.Request) {
    // 1. 权限检查：只有教务管理员可以导入
    if !hasRole(r, "academic") {
        http.Error(w, "Forbidden", 403)
        return
    }
    
    // 2. 解析上传的文件
    file, header, err := r.FormFile("file")
    if err != nil {
        http.Error(w, "No file uploaded", 400)
        return
    }
    
    // 3. 根据文件扩展名选择解析器
    ext := filepath.Ext(header.Filename)
    var students []StudentImport
    
    switch ext {
    case ".xlsx", ".xls":
        students, err = parseExcel(file)
    case ".csv":
        students, err = parseCSV(file)
    case ".json":
        students, err = parseJSON(file)
    default:
        http.Error(w, "Unsupported file format", 400)
        return
    }
    
    // 4. 验证数据
    validStudents := []StudentImport{}
    errors := []ImportError{}
    
    for i, student := range students {
        if err := validateStudent(student); err != nil {
            errors = append(errors, ImportError{
                Row: i + 2, // Excel 从第2行开始
                StudentId: student.StudentId,
                Error: err.Error(),
            })
            continue
        }
        validStudents = append(validStudents, student)
    }
    
    // 5. 批量创建账号
    successCount := 0
    duplicates := []string{}
    
    for _, student := range validStudents {
        // 检查是否已存在
        exists, _ := s.checkStudentExists(r.Context(), student.StudentId)
        if exists {
            duplicates = append(duplicates, student.StudentId)
            continue
        }
        
        // 创建账号
        err := s.createStudent(r.Context(), &student)
        if err == nil {
            successCount++
        }
    }
    
    // 6. 返回导入报告
    response := ImportResult{
        Total:       len(students),
        Success:     successCount,
        Failed:      len(errors),
        Duplicates:  len(duplicates),
        Errors:      errors,
        DuplicateIds: duplicates,
    }
    
    json.NewEncoder(w).Encode(response)
}

// 创建学生账号
func (s *Server) createStudent(ctx context.Context, student *StudentImport) error {
    defaultPassword := hashPassword("123456")
    
    _, err := s.db.Exec(ctx, `
        INSERT INTO campus_users (
            id, student_id, real_name, class_name, major,
            password_hash, status, is_first_login, created_at
        ) VALUES (
            gen_random_uuid(), $1, $2, $3, $4,
            $5, 'active', true, NOW()
        )
    `, student.StudentId, student.RealName, student.ClassName, 
       student.Major, defaultPassword)
    
    return err
}
```

**响应示例：**
```json
{
  "success": true,
  "data": {
    "total": 45,
    "success": 42,
    "failed": 2,
    "duplicates": 1,
    "errors": [
      {
        "row": 15,
        "studentId": "20260101",
        "error": "学号格式不正确"
      },
      {
        "row": 23,
        "studentId": "",
        "error": "学号不能为空"
      }
    ],
    "duplicateIds": ["20260305"]
  }
}
```

#### 3.2 Excel 解析器

```go
func parseExcel(file multipart.File) ([]StudentImport, error) {
    xlsx, err := excelize.OpenReader(file)
    if err != nil {
        return nil, err
    }
    
    // 读取第一个工作表
    sheetName := xlsx.GetSheetName(0)
    rows, err := xlsx.GetRows(sheetName)
    if err != nil {
        return nil, err
    }
    
    // 解析表头（第一行）
    if len(rows) < 2 {
        return nil, errors.New("文件为空或缺少数据")
    }
    
    headers := rows[0]
    columnMap := mapColumns(headers) // 智能映射列名
    
    students := []StudentImport{}
    for i := 1; i < len(rows); i++ {
        row := rows[i]
        
        student := StudentImport{
            StudentId: getColumn(row, columnMap["学号"]),
            RealName:  getColumn(row, columnMap["姓名"]),
            ClassName: getColumn(row, columnMap["班级"]),
            Major:     getColumn(row, columnMap["专业"]),
            Phone:     getColumn(row, columnMap["电话"]),
        }
        
        students = append(students, student)
    }
    
    return students, nil
}

// 智能映射列名（支持多种表头格式）
func mapColumns(headers []string) map[string]int {
    columnMap := make(map[string]int)
    
    for i, header := range headers {
        switch header {
        case "学号", "Student ID", "学生学号", "ID":
            columnMap["学号"] = i
        case "姓名", "Name", "学生姓名", "真实姓名":
            columnMap["姓名"] = i
        case "班级", "Class", "班级名称":
            columnMap["班级"] = i
        case "专业", "Major", "所属专业":
            columnMap["专业"] = i
        case "电话", "Phone", "联系电话", "手机号":
            columnMap["电话"] = i
        }
    }
    
    return columnMap
}
```

---

### 四、图片验证码实现

#### 4.1 生成验证码

```go
package captcha

import (
    "image"
    "image/color"
    "image/draw"
    "image/png"
    "math/rand"
    "time"
)

// 生成验证码图片
func GenerateCaptcha() (code string, img image.Image) {
    // 1. 生成4位随机字符（排除易混淆字符）
    chars := "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
    code = ""
    for i := 0; i < 4; i++ {
        code += string(chars[rand.Intn(len(chars))])
    }
    
    // 2. 创建图片 (120x40)
    img = image.NewRGBA(image.Rect(0, 0, 120, 40))
    
    // 3. 绘制背景
    draw.Draw(img.(*image.RGBA), img.Bounds(), 
        &image.Uniform{color.White}, image.Point{}, draw.Src)
    
    // 4. 添加干扰线
    drawNoise(img.(*image.RGBA))
    
    // 5. 绘制文字
    drawText(img.(*image.RGBA), code)
    
    return code, img
}

// 验证码 API
func (s *Server) GetCaptcha(w http.ResponseWriter, r *http.Request) {
    // 1. 生成验证码
    code, img := GenerateCaptcha()
    
    // 2. 生成 session ID
    sessionId := generateSessionId()
    
    // 3. 存储到 Redis (5分钟有效)
    s.redis.Set(r.Context(), 
        fmt.Sprintf("captcha:%s", sessionId),
        code, 5*time.Minute)
    
    // 4. 返回图片
    w.Header().Set("Content-Type", "image/png")
    w.Header().Set("X-Captcha-Id", sessionId)
    png.Encode(w, img)
}

// 验证验证码
func (s *Server) VerifyCaptcha(ctx context.Context, sessionId, userInput string) bool {
    key := fmt.Sprintf("captcha:%s", sessionId)
    
    // 获取存储的验证码
    storedCode, err := s.redis.Get(ctx, key).Result()
    if err != nil {
        return false
    }
    
    // 验证后删除（一次性）
    s.redis.Del(ctx, key)
    
    // 不区分大小写比较
    return strings.EqualFold(storedCode, userInput)
}
```

#### 4.2 前端集成

```vue
<template>
  <div class="captcha-container">
    <input
      v-model="captchaInput"
      placeholder="验证码"
      maxlength="4"
      class="captcha-input"
    />
    <img
      :src="captchaUrl"
      @click="refreshCaptcha"
      class="captcha-image"
      alt="点击刷新"
      title="点击刷新验证码"
    />
    <button @click="refreshCaptcha" class="refresh-btn">
      <svg>刷新图标</svg>
    </button>
  </div>
</template>

<script setup>
const captchaUrl = ref('')
const captchaId = ref('')
const captchaInput = ref('')

const refreshCaptcha = async () => {
  const response = await fetch('/api/v1/auth/captcha')
  captchaId.value = response.headers.get('X-Captcha-Id')
  
  const blob = await response.blob()
  captchaUrl.value = URL.createObjectURL(blob)
}

onMounted(() => {
  refreshCaptcha()
})
</script>
```

---

### 五、真实邮件发送配置

#### 5.1 SMTP 配置

```go
package mail

import (
    "crypto/tls"
    "fmt"
    "net/smtp"
)

type SMTPConfig struct {
    Host     string
    Port     int
    Username string
    Password string
    From     string
}

func SendEmail(config *SMTPConfig, to, subject, body string) error {
    // 1. 连接 SMTP 服务器
    addr := fmt.Sprintf("%s:%d", config.Host, config.Port)
    
    // 2. TLS 配置
    tlsConfig := &tls.Config{
        ServerName: config.Host,
    }
    
    // 3. 连接
    conn, err := tls.Dial("tcp", addr, tlsConfig)
    if err != nil {
        return err
    }
    defer conn.Close()
    
    // 4. SMTP 客户端
    client, err := smtp.NewClient(conn, config.Host)
    if err != nil {
        return err
    }
    defer client.Quit()
    
    // 5. 认证
    auth := smtp.PlainAuth("", config.Username, config.Password, config.Host)
    if err := client.Auth(auth); err != nil {
        return err
    }
    
    // 6. 设置发件人和收件人
    if err := client.Mail(config.From); err != nil {
        return err
    }
    if err := client.Rcpt(to); err != nil {
        return err
    }
    
    // 7. 发送邮件内容
    writer, err := client.Data()
    if err != nil {
        return err
    }
    
    message := fmt.Sprintf(
        "From: %s\r\n"+
        "To: %s\r\n"+
        "Subject: %s\r\n"+
        "Content-Type: text/html; charset=UTF-8\r\n"+
        "\r\n"+
        "%s",
        config.From, to, subject, body)
    
    _, err = writer.Write([]byte(message))
    if err != nil {
        return err
    }
    
    return writer.Close()
}

// 发送验证码邮件
func SendVerificationCode(to, code string) error {
    config := &SMTPConfig{
        Host:     "smtp.exmail.qq.com", // 腾讯企业邮箱
        Port:     465,
        Username: "noreply@xtit.edu.cn",
        Password: os.Getenv("SMTP_PASSWORD"),
        From:     "KnowOrder <noreply@xtit.edu.cn>",
    }
    
    subject := "KnowOrder 邮箱验证码"
    body := fmt.Sprintf(`
        <div style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto;">
            <h2 style="color: #667eea;">KnowOrder 邮箱绑定</h2>
            <p>您好，</p>
            <p>您的验证码是：</p>
            <div style="background: #f5f7fa; padding: 20px; text-align: center; font-size: 32px; font-weight: bold; color: #667eea; letter-spacing: 5px; margin: 20px 0;">
                %s
            </div>
            <p style="color: #666;">验证码将在10分钟后失效。</p>
            <p style="color: #666;">如非本人操作，请忽略此邮件。</p>
            <hr style="border: none; border-top: 1px solid #e0e0e0; margin: 30px 0;">
            <p style="color: #999; font-size: 12px;">
                湘潭理工学院 KnowOrder 教学平台<br>
                此邮件由系统自动发送，请勿回复
            </p>
        </div>
    `, code)
    
    return SendEmail(config, to, subject, body)
}
```

#### 5.2 环境配置

```bash
# .runtime/.env
SMTP_HOST=smtp.exmail.qq.com
SMTP_PORT=465
SMTP_USERNAME=noreply@xtit.edu.cn
SMTP_PASSWORD=your_password_here
SMTP_FROM=KnowOrder <noreply@xtit.edu.cn>
```

---

### 六、数据库表更新

```sql
-- 更新 campus_users 表
ALTER TABLE campus_users 
  ADD COLUMN IF NOT EXISTS is_first_login BOOLEAN DEFAULT TRUE,
  ADD COLUMN IF NOT EXISTS email_verified BOOLEAN DEFAULT FALSE,
  ADD COLUMN IF NOT EXISTS last_password_change TIMESTAMP,
  ADD COLUMN IF NOT EXISTS failed_login_attempts INT DEFAULT 0,
  ADD COLUMN IF NOT EXISTS locked_until TIMESTAMP;

-- 添加索引
CREATE INDEX IF NOT EXISTS idx_campus_users_failed_attempts 
  ON campus_users(failed_login_attempts);

-- 添加注释
COMMENT ON COLUMN campus_users.is_first_login IS '是否首次登录（需要强制修改密码和绑定邮箱）';
COMMENT ON COLUMN campus_users.email_verified IS '邮箱是否已验证';
COMMENT ON COLUMN campus_users.failed_login_attempts IS '登录失败次数（5次后锁定）';
COMMENT ON COLUMN campus_users.locked_until IS '账号锁定至（NULL表示未锁定）';
```

---

### 七、实施步骤

#### 阶段 1：教务端批量导入（2天）
1. ✅ 读取 `计科2606班花名册.xlsx` 确认数据结构
2. 实现 Excel/CSV/JSON 解析器
3. 实现批量导入 API
4. 创建教务端导入界面
5. 测试批量导入功能

#### 阶段 2：登录流程改造（1.5天）
1. 实现图片验证码生成和验证
2. 修改登录界面（添加图片验证码）
3. 实现首次登录检测
4. 实现强制修改密码流程
5. 实现强制绑定邮箱流程

#### 阶段 3：邮件服务配置（0.5天）
1. 配置 SMTP 服务器
2. 实现真实邮件发送
3. 测试验证码邮件发送

#### 阶段 4：移除注册功能（0.5天）
1. 移除前端注册入口
2. 注册 API 改为内部 API（仅管理员）

**总计：4.5天**

---

## 📋 交付清单

### 后端 API
- `POST /api/v1/admin/students/import` - 批量导入学生
- `POST /api/v1/admin/students/add` - 单个添加学生
- `GET /api/v1/auth/captcha` - 获取图片验证码
- `POST /api/v1/auth/change-password` - 修改密码
- `POST /api/v1/auth/bind-email` - 绑定邮箱
- `POST /api/v1/auth/send-verification-code` - 发送验证码

### 前端界面
- 教务端：学生批量导入界面
- 教务端：单个添加学生界面
- 登录页：图片验证码
- 首次登录：强制修改密码界面
- 首次登录：强制绑定邮箱界面

### 配置和文档
- SMTP 邮件服务配置
- 花名册模板文件
- 导入操作手册
- 密码安全规范文档

---

**文档编写**：Claude (Opus 4.6)  
**最后更新**：2026-12-12 16:00
