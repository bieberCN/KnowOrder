KnowOrder 验证码功能实现文档
=====================================

## 实现概述

已成功实现图片验证码后端功能，用于防止登录爆破攻击。

## 创建/修改的文件

1. /home/ec2-user/imaagent/KnowOrder/campus/internal/campus/captcha.go (新建)
   - 实现验证码生成、图片渲染、Redis存储和验证功能

2. /home/ec2-user/imaagent/KnowOrder/campus/internal/campus/server.go (修改)
   - 添加 Redis 客户端到 Server 结构体
   - 注册验证码路由 GET /api/v1/auth/captcha

3. /home/ec2-user/imaagent/KnowOrder/campus/cmd/campus-api/main.go (修改)
   - 添加 Redis 客户端初始化
   - 从环境变量 REDIS_URL 读取 Redis 配置

4. /home/ec2-user/imaagent/KnowOrder/campus/go.mod (修改)
   - 添加依赖: github.com/redis/go-redis/v9
   - 添加依赖: golang.org/x/image

## 功能特性

### 验证码生成
- 4位随机字符码
- 字符集: 23456789ABCDEFGHJKMNPQRSTUVWXYZ (排除易混淆字符 0O1Il)
- 图片尺寸: 120x40 像素
- 格式: PNG

### 图片效果
- 随机浅色背景
- 随机深色文字
- 字符位置随机偏移
- 5条随机干扰线
- 100个随机干扰点

### Redis存储
- Key格式: captcha:{sessionId}
- TTL: 5分钟
- 验证后自动删除（防止重复使用）

## API 端点

### GET /api/v1/auth/captcha

**描述**: 生成验证码图片

**认证**: 无需认证（公开端点）

**请求**:
```bash
GET /api/v1/auth/captcha HTTP/1.1
Host: localhost:8091
```

**响应**:
```
HTTP/1.1 200 OK
Content-Type: image/png
X-Captcha-Id: 1a2b3c4d5e6f7g8h9i0j1k2l3m4n5o6p
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Expires: 0

[PNG 图片数据]
```

**响应头**:
- `Content-Type`: image/png
- `X-Captcha-Id`: 验证码会话ID（用于后续验证）
- `Cache-Control`: 禁止缓存

## 核心函数

### 1. GenerateCaptchaCode(length int) (string, error)
生成指定长度的随机验证码字符串

### 2. GenerateCaptchaImage(code string) ([]byte, error)
根据验证码生成PNG图片字节数组

### 3. StoreCaptcha(ctx, sessionID, code string) error
将验证码存储到Redis，TTL为5分钟

### 4. VerifyCaptcha(ctx, sessionID, userInput string) bool
验证用户输入的验证码是否正确
- 不区分大小写
- 验证后自动删除
- 返回 true/false

### 5. handleCaptcha(w, r) error
HTTP处理函数，生成验证码并返回图片

### 6. validateCaptcha(r *http.Request) error
中间件函数，从请求头验证验证码
- 读取 X-Captcha-Id 和 X-Captcha-Code 请求头
- 返回错误或 nil

## 环境变量配置

在启动服务前需要设置以下环境变量：

```bash
# Redis 配置（必需）
export REDIS_URL="redis://localhost:6379/0"
# 或者使用密码认证
export REDIS_URL="redis://:password@localhost:6379/0"
# 或者使用 Redis Cluster
export REDIS_URL="redis://host1:6379,host2:6379/0"

# 其他已有的环境变量
export DATABASE_URL="postgres://user:pass@localhost:5432/dbname"
export KNOWLEDGE_ENGINE_URL="http://localhost:8080"
export ENGINE_SERVICE_EMAIL="service@example.com"
export ENGINE_SERVICE_PASSWORD="password"
export BOOTSTRAP_ADMIN_EMAIL="admin@example.com"
export BOOTSTRAP_ADMIN_ID="admin-id"
export LISTEN_ADDR=":8091"
```

## 使用示例

### 1. 获取验证码

```bash
# 请求验证码
curl -v http://localhost:8091/api/v1/auth/captcha -o captcha.png

# 从响应头提取 X-Captcha-Id
# X-Captcha-Id: 1a2b3c4d5e6f7g8h9i0j1k2l3m4n5o6p
```

### 2. 在登录时验证验证码

假设你有一个登录端点，可以这样集成验证码验证：

```go
// 在登录处理函数中
func (s *Server) login(w http.ResponseWriter, r *http.Request) error {
    // 1. 验证验证码
    if err := s.validateCaptcha(r); err != nil {
        return err
    }

    // 2. 继续登录逻辑
    // ... 验证用户名密码等
}
```

客户端请求示例：
```bash
curl -X POST http://localhost:8091/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -H "X-Captcha-Id: 1a2b3c4d5e6f7g8h9i0j1k2l3m4n5o6p" \
  -H "X-Captcha-Code: A3B7" \
  -d '{"email":"user@example.com","password":"secret"}'
```

### 3. 直接验证验证码（编程方式）

```go
// 在你的处理函数中
captchaID := r.Header.Get("X-Captcha-Id")
captchaCode := r.Header.Get("X-Captcha-Code")

if !s.VerifyCaptcha(r.Context(), captchaID, captchaCode) {
    return bad("验证码错误或已过期")
}
```

## 测试命令

### 1. 安装依赖
```bash
cd /home/ec2-user/imaagent/KnowOrder/campus
go mod tidy
```

### 2. 编译
```bash
go build -o campus-api ./cmd/campus-api
```

### 3. 启动服务
```bash
# 设置必需的环境变量
export REDIS_URL="redis://localhost:6379/0"
export DATABASE_URL="postgres://user:pass@localhost:5432/campus"
# ... 其他环境变量

# 启动服务
./campus-api
```

### 4. 测试验证码生成
```bash
# 获取验证码图片
curl -v http://localhost:8091/api/v1/auth/captcha -o test_captcha.png

# 查看响应头中的 X-Captcha-Id
# 使用图片查看器打开 test_captcha.png 查看验证码
```

### 5. 测试验证码验证（需要先集成到登录端点）
```bash
# 假设验证码为 A3B7，Session ID 为 abc123
curl -X POST http://localhost:8091/api/v1/auth/login \
  -H "X-Captcha-Id: abc123" \
  -H "X-Captcha-Code: A3B7" \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password"}'
```

## 安全性特性

1. **验证码复杂度**: 使用加密随机数生成器 (crypto/rand)
2. **一次性使用**: 验证后立即从 Redis 删除
3. **时间限制**: 5分钟后自动过期
4. **字符集优化**: 排除易混淆字符 (0O1Il)
5. **不区分大小写**: 提高用户体验
6. **缓存控制**: 响应头禁止浏览器缓存

## 集成到登录流程

要在现有的登录端点集成验证码验证，只需：

1. 在登录处理函数开头调用 `s.validateCaptcha(r)`
2. 客户端在登录请求时携带验证码头：
   - X-Captcha-Id: 从获取验证码接口返回的会话ID
   - X-Captcha-Code: 用户输入的验证码

示例修改 server.go：
```go
route("POST /api/v1/auth/login", s.login)

func (s *Server) login(w http.ResponseWriter, r *http.Request) error {
    // 验证验证码
    if err := s.validateCaptcha(r); err != nil {
        return err
    }

    // 原有的登录逻辑
    // ...
}
```

## 依赖说明

- **github.com/redis/go-redis/v9**: Redis 客户端，用于存储验证码
- **golang.org/x/image/font**: 字体渲染
- **golang.org/x/image/font/basicfont**: 基础字体（内置）
- **golang.org/x/image/math/fixed**: 固定点数学运算
- **image/png**: PNG 图片编码
- **crypto/rand**: 加密安全的随机数生成

## 注意事项

1. Redis 必须正确配置并可访问，否则服务启动失败
2. REDIS_URL 环境变量默认值为 "redis://localhost:6379/0"
3. 验证码区分大小写存储，但验证时不区分大小写
4. 验证码仅可使用一次，验证后自动删除
5. 建议在登录、注册等敏感操作前验证验证码

## 故障排查

### Redis 连接失败
```
Error: redis unavailable
解决: 检查 REDIS_URL 配置和 Redis 服务状态
```

### 验证码生成失败
```
Error: captcha generation failed
解决: 检查日志中的详细错误信息
```

### 验证码验证失败
```
Error: 验证码错误或已过期
原因:
- 验证码输入错误
- 验证码已过期（超过5分钟）
- 验证码已被使用
- Redis 连接问题
```

## 性能考虑

- 验证码生成是计算密集型操作，建议在生产环境监控响应时间
- Redis 操作都是异步的，不会阻塞主线程
- 图片大小约 2-3KB，网络传输开销小
- 建议对验证码端点实施速率限制，防止滥用

## 后续优化建议

1. 添加速率限制（防止频繁请求验证码）
2. 添加 Prometheus 指标监控
3. 支持多语言验证码（中文、英文等）
4. 支持音频验证码（无障碍访问）
5. 添加验证码难度级别配置
6. 支持自定义字体
7. 添加验证码刷新机制
