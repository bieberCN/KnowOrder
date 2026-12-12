# KnowOrder 三端教学平台 - 架构修复方案

**文档版本:** v1.0  
**评审日期:** 2026-12-12  
**评审人:** 资深架构师  
**紧急程度:** 🔴 高危 - 当前系统不适合大规模生产部署

---

## 📊 执行摘要

**当前状态:**
- ✅ **MVP 可用**: 适合小规模试点 (< 100 用户)
- ⚠️ **生产不就绪**: 存在严重的安全、性能和可靠性风险
- ❌ **禁止大规模部署**: 判题隔离、监控、容灾、前端架构均未完善

**关键风险:**
1. **代码判题服务无隔离** - 学生可提交恶意代码攻击服务器
2. **零监控告警系统** - 考试期间故障无法及时发现
3. **无容灾备份方案** - 数据库故障可能导致答卷丢失
4. **AI检索与权限未打通** - 核心功能缺失
5. **前端架构严重缺陷** - 考试稳定性和用户体验存在重大隐患

**修复时间线:**
- **Phase 1 (立即, 2周)**: 修复 P0 阻断性问题,建立基础监控
- **Phase 2 (1个月)**: 完善安全和性能,重构前端架构
- **Phase 3 (2个月)**: 生产就绪,支持全校规模部署

---

## 🚨 P0 级问题 - 阻断性缺陷 (必须立即修复)

### 问题 1: 代码判题服务无安全隔离

**风险等级:** 🔴 Critical  
**影响范围:** 安全、稳定性、数据安全  
**当前状态:** 未实现

#### 问题描述

```
文档提到: "判题进独立队列和隔离执行服务"
实际状况: 
❌ 无详细隔离架构设计
❌ 无资源配额限制
❌ 无网络隔离方案
❌ 无恶意代码防御
❌ 无并发能力测试
```

**攻击场景:**
```python
# 学生提交的"考试代码"
import os
os.system("rm -rf /")  # 删除服务器文件

# 或者
while True:
    os.fork()  # fork炸弹,耗尽系统资源

# 或者
with open("/dev/urandom", "rb") as f:
    data = f.read(10**10)  # 耗尽内存
```

#### 修复方案

**架构设计:**

```yaml
judge_service_architecture:
  
  # 1. 隔离技术选型
  isolation:
    primary: "gVisor (runsc)"  # Google 的容器沙箱
    fallback: "Firecracker"    # AWS 的轻量级虚拟机
    reason: |
      gVisor 在系统调用层面拦截,比 Docker 更安全
      不需要完整 VM 的开销,启动快 (< 100ms)
  
  # 2. 资源限制配置
  resource_limits:
    per_execution:
      cpu: "1 core"
      memory: "512MB"
      disk_read: "50MB"
      disk_write: "10MB"
      max_pids: 32          # 防止 fork 炸弹
      max_open_files: 64
      execution_timeout: "30s"  # 编译 + 运行总时长
      
  # 3. 网络隔离
  network:
    outbound: "DENY ALL"    # 完全禁止外网访问
    inbound: "DENY ALL"     # 不接受外部连接
    loopback: "ALLOW"       # 允许 localhost (某些编译器需要)
    dns: "DENY"             # 禁止 DNS 查询
    
  # 4. 文件系统限制
  filesystem:
    root: "read-only"       # 根文件系统只读
    tmp: "tmpfs, 50MB max"  # 临时目录限制大小
    student_code_dir: "noexec, nosuid"  # 禁止执行权限提升
    allowed_dirs:
      - "/tmp/judge-{execution_id}"  # 唯一的工作目录
    
  # 5. 系统调用白名单 (Seccomp)
  syscall_whitelist:
    allow:
      - read, write, open, close, stat
      - mmap, munmap, brk, mprotect
      - exit, exit_group
      - rt_sigaction, rt_sigreturn
      - getpid, getuid, getgid
    deny:
      - socket, connect, bind, listen  # 禁止网络
      - mount, umount, chroot          # 禁止挂载
      - ptrace, process_vm_readv       # 禁止进程调试
      - reboot, kexec_load             # 禁止系统重启
      
  # 6. 队列架构
  queue:
    type: "RabbitMQ"
    exchanges:
      exam: "priority=10"      # 正式考试最高优先级
      practice: "priority=5"   # 练习中等优先级
      batch: "priority=1"      # 批量测试最低优先级
    max_queue_depth: 1000
    dead_letter_queue: true    # 失败任务进入死信队列分析
    
  # 7. Worker 池设计
  workers:
    min_count: 2
    max_count: 20
    scale_up_threshold: "queue_depth > 50"
    scale_down_threshold: "queue_depth < 10 for 5min"
    worker_lifecycle:
      - "pull task from queue"
      - "create isolated container"
      - "copy student code (read-only)"
      - "run compilation (timeout: 10s)"
      - "run test cases (timeout: 5s each)"
      - "collect results"
      - "destroy container (force kill)"
      - "cleanup all temp files"
    health_check: "30s interval"
    
  # 8. 恶意代码预扫描
  pre_scan:
    patterns:
      - regex: "while\s*\(\s*true\s*\)" 
        severity: "warn"
        message: "检测到无限循环"
      - regex: "os\.system|subprocess\.call|exec"
        severity: "error" 
        message: "禁止使用系统命令"
      - regex: "socket\(|connect\(|urllib|requests"
        severity: "error"
        message: "禁止网络访问"
      - regex: "__import__|eval\(|compile\("
        severity: "error"
        message: "禁止动态代码执行"
    action: "扫描不通过拒绝提交,提示学生修改"
```

**部署架构:**

```
                    ┌─────────────────┐
                    │   API Gateway   │
                    │   (Rate Limit)  │
                    └────────┬─────────┘
                             │
                    ┌────────▼─────────┐
                    │  Campus Service  │
                    │  (权限校验)       │
                    └────────┬─────────┘
                             │
                    ┌────────▼─────────┐
                    │ Judge Dispatcher │
                    │ (任务分发,优先级) │
                    └────────┬─────────┘
                             │
                    ┌────────▼─────────┐
                    │    RabbitMQ      │
                    │  (持久化队列)     │
                    └────────┬─────────┘
                             │
         ┌───────────────────┼───────────────────┐
         │                   │                   │
    ┌────▼─────┐       ┌─────▼────┐       ┌─────▼────┐
    │  Judge   │       │  Judge   │       │  Judge   │
    │ Worker 1 │       │ Worker 2 │       │ Worker N │
    │          │       │          │       │          │
    │ ┌──────┐ │       │ ┌──────┐ │       │ ┌──────┐ │
    │ │gVisor│ │       │ │gVisor│ │       │ │gVisor│ │
    │ │ 容器 │ │       │ │ 容器 │ │       │ │ 容器 │ │
    │ └──────┘ │       │ └──────┘ │       │ └──────┘ │
    └────┬─────┘       └─────┬────┘       └─────┬────┘
         │                   │                   │
         └───────────────────┼───────────────────┘
                             │
                    ┌────────▼─────────┐
                    │  Result Storage  │
                    │   (PostgreSQL)   │
                    └──────────────────┘

网络隔离:
├─ Judge Workers 在独立 K8s namespace: "judge-system"
├─ NetworkPolicy: 只允许从 RabbitMQ 拉取任务
├─ 禁止访问: Internet, Campus DB, Redis, 其他服务
└─ gVisor 容器内: 完全禁止所有网络
```

**实施步骤:**

```bash
# Step 1: 安装 gVisor (在判题节点)
curl -fsSL https://gvisor.dev/archive.key | sudo gpg --dearmor -o /usr/share/keyrings/gvisor-archive-keyring.gpg
echo "deb [signed-by=/usr/share/keyrings/gvisor-archive-keyring.gpg] https://storage.googleapis.com/gvisor/releases release main" | sudo tee /etc/apt/sources.list.d/gvisor.list
sudo apt-get update && sudo apt-get install -y runsc

# Step 2: 配置 Docker 使用 runsc runtime
sudo tee /etc/docker/daemon.json <<EOF
{
  "runtimes": {
    "runsc": {
      "path": "/usr/bin/runsc",
      "runtimeArgs": [
        "--network=none",
        "--file-access=exclusive"
      ]
    }
  }
}
EOF
sudo systemctl restart docker

# Step 3: 部署 RabbitMQ
kubectl apply -f infra/rabbitmq-deployment.yaml

# Step 4: 部署 Judge Worker (示例 K8s manifest)
cat > judge-worker-deployment.yaml <<EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: judge-worker
  namespace: judge-system
spec:
  replicas: 2
  selector:
    matchLabels:
      app: judge-worker
  template:
    metadata:
      labels:
        app: judge-worker
    spec:
      securityContext:
        runAsNonRoot: true
        runAsUser: 1000
        fsGroup: 1000
      containers:
      - name: judge-worker
        image: knoworder/judge-worker:latest
        resources:
          requests:
            memory: "1Gi"
            cpu: "1"
          limits:
            memory: "2Gi"
            cpu: "2"
        env:
        - name: RABBITMQ_URL
          valueFrom:
            secretKeyRef:
              name: judge-secrets
              key: rabbitmq-url
        - name: DB_CONNECTION
          valueFrom:
            secretKeyRef:
              name: judge-secrets
              key: db-url
        volumeMounts:
        - name: docker-sock
          mountPath: /var/run/docker.sock
      volumes:
      - name: docker-sock
        hostPath:
          path: /var/run/docker.sock
---
apiVersion: v1
kind: Service
metadata:
  name: judge-worker-metrics
  namespace: judge-system
spec:
  selector:
    app: judge-worker
  ports:
  - port: 9090
    name: metrics
---
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: judge-worker-netpol
  namespace: judge-system
spec:
  podSelector:
    matchLabels:
      app: judge-worker
  policyTypes:
  - Ingress
  - Egress
  ingress:
  - from:
    - namespaceSelector:
        matchLabels:
          name: monitoring
    ports:
    - protocol: TCP
      port: 9090
  egress:
  - to:
    - namespaceSelector:
        matchLabels:
          name: infrastructure
    ports:
    - protocol: TCP
      port: 5672  # RabbitMQ
  - to:
    - namespaceSelector:
        matchLabels:
          name: data
    ports:
    - protocol: TCP
      port: 5432  # PostgreSQL (仅写入结果)
EOF

kubectl apply -f judge-worker-deployment.yaml

# Step 5: 编译 Judge Worker 代码 (Go 示例骨架)
cat > cmd/judge-worker/main.go <<'EOF'
package main

import (
    "context"
    "log"
    "os/exec"
    "time"
)

type JudgeTask struct {
    SubmissionID string
    Language     string
    Code         string
    TestCases    []TestCase
}

type TestCase struct {
    Input          string
    ExpectedOutput string
    TimeLimit      time.Duration
    MemoryLimit    int64 // bytes
}

func main() {
    // 连接 RabbitMQ
    conn := connectRabbitMQ()
    defer conn.Close()
    
    ch := conn.Channel()
    msgs := ch.Consume("judge-queue")
    
    for msg := range msgs {
        task := parseTask(msg.Body)
        result := executeTask(task)
        saveResult(result)
        msg.Ack(false)
    }
}

func executeTask(task JudgeTask) JudgeResult {
    ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
    defer cancel()
    
    // 创建隔离容器
    containerID := createIsolatedContainer(ctx, task.Language)
    defer destroyContainer(containerID)
    
    // 写入学生代码 (只读)
    writeCodeToContainer(containerID, task.Code)
    
    // 编译 (如果需要)
    if needsCompilation(task.Language) {
        compileResult := compile(ctx, containerID, task.Language)
        if !compileResult.Success {
            return JudgeResult{
                Status: "Compilation Error",
                Message: compileResult.Error,
            }
        }
    }
    
    // 运行测试用例
    results := []TestCaseResult{}
    for _, tc := range task.TestCases {
        result := runTestCase(ctx, containerID, tc)
        results = append(results, result)
        
        if result.Status != "Accepted" {
            break // 第一个失败就停止
        }
    }
    
    return JudgeResult{
        SubmissionID: task.SubmissionID,
        TestResults:  results,
    }
}

func createIsolatedContainer(ctx context.Context, language string) string {
    image := getJudgeImage(language) // "judge-python:3.11" etc.
    
    cmd := exec.CommandContext(ctx, "docker", "run",
        "-d",                              // 后台运行
        "--runtime=runsc",                 // 使用 gVisor
        "--network=none",                  // 无网络
        "--memory=512m",                   // 内存限制
        "--memory-swap=512m",              // 禁止 swap
        "--cpus=1",                        // CPU 限制
        "--pids-limit=32",                 // 进程数限制
        "--read-only",                     // 只读文件系统
        "--tmpfs=/tmp:size=50m,noexec",   // 临时目录
        "--security-opt=no-new-privileges", // 禁止权限提升
        "--cap-drop=ALL",                  // 移除所有 capabilities
        image,
        "sleep", "infinity",
    )
    
    output, err := cmd.Output()
    if err != nil {
        log.Fatal("Failed to create container:", err)
    }
    
    return string(output)
}

func runTestCase(ctx context.Context, containerID string, tc TestCase) TestCaseResult {
    // 创建临时输入文件
    exec.CommandContext(ctx, "docker", "exec", containerID,
        "sh", "-c", fmt.Sprintf("echo '%s' > /tmp/input.txt", tc.Input)).Run()
    
    // 运行学生程序,限制时间
    runCtx, cancel := context.WithTimeout(ctx, tc.TimeLimit)
    defer cancel()
    
    cmd := exec.CommandContext(runCtx, "docker", "exec", containerID,
        "sh", "-c", "python3 /code/solution.py < /tmp/input.txt")
    
    start := time.Now()
    output, err := cmd.Output()
    elapsed := time.Since(start)
    
    if runCtx.Err() == context.DeadlineExceeded {
        return TestCaseResult{Status: "Time Limit Exceeded"}
    }
    
    if err != nil {
        return TestCaseResult{
            Status: "Runtime Error",
            Message: err.Error(),
        }
    }
    
    // 比较输出
    if strings.TrimSpace(string(output)) == strings.TrimSpace(tc.ExpectedOutput) {
        return TestCaseResult{
            Status: "Accepted",
            Time:   elapsed,
        }
    } else {
        return TestCaseResult{
            Status: "Wrong Answer",
            Expected: tc.ExpectedOutput,
            Actual: string(output),
        }
    }
}

func destroyContainer(containerID string) {
    exec.Command("docker", "rm", "-f", containerID).Run()
}
EOF
```

**验收标准:**

```yaml
acceptance_criteria:
  security_tests:
    - name: "Fork 炸弹防御"
      test: |
        提交代码: while True: os.fork()
        预期: 进程数达到32后被kill,不影响宿主机
      
    - name: "网络隔离"
      test: |
        提交代码: import requests; requests.get('http://evil.com')
        预期: 网络请求失败,无法连接外网
      
    - name: "文件系统破坏"
      test: |
        提交代码: os.system('rm -rf /')
        预期: 只读文件系统,删除失败,不影响宿主机
      
    - name: "资源耗尽"
      test: |
        提交代码: data = [0] * (10**10)  # 申请 10GB 内存
        预期: 内存限制触发OOM,容器被kill,不影响其他服务
  
  performance_tests:
    - name: "并发能力"
      test: "100个学生同时提交代码"
      预期: "全部在2分钟内完成判题,无失败"
      
    - name: "队列优先级"
      test: "考试任务和练习任务混合提交"
      预期: "考试任务优先处理,练习任务可延迟"
  
  reliability_tests:
    - name: "Worker 崩溃恢复"
      test: "kill 一个 judge worker 进程"
      预期: "K8s 自动重启,队列中的任务被其他 worker 接管"
      
    - name: "长时间运行"
      test: "持续24小时,每分钟提交10个判题任务"
      预期: "无内存泄漏,无僵尸容器,CPU/内存稳定"
```

**工作量估算:** 2 周 (1人全职)
- 第1-3天: 搭建 gVisor + RabbitMQ + K8s 基础设施
- 第4-7天: 实现 Judge Worker (编译、运行、结果收集)
- 第8-10天: 实现安全扫描和资源限制
- 第11-12天: 压力测试和安全测试
- 第13-14天: 文档和部署脚本

---

### 问题 2: 零监控告警系统

**风险等级:** 🔴 Critical  
**影响范围:** 运维、可用性、事故响应  
**当前状态:** 未实现

#### 问题描述

```
考试期间如何得知:
❌ 服务异常?
❌ 判题队列堵塞?
❌ 数据库慢查询?
❌ 学生无法交卷?
❌ AI 模型调用失败?
❌ 磁盘空间不足?

答案: 完全不知道! 只能等学生投诉。
```

**真实场景:**
```
时间轴:
09:00 - 期末考试开始,100名学生同时登录
09:05 - 数据库连接池耗尽,新用户无法登录
09:10 - 20名学生提交答卷,但判题服务内存不足崩溃
09:15 - 学生发现无法看到成绩,开始投诉
09:20 - 教师联系运维,运维登录服务器才发现问题
09:30 - 紧急重启服务,但已有答卷数据不一致

问题: 整整延迟30分钟才发现故障!
```

#### 修复方案

**监控架构:**

```
                    ┌─────────────────┐
                    │   Prometheus    │
                    │  (指标采集存储)  │
                    └────────┬─────────┘
                             │
         ┌───────────────────┼───────────────────┐
         │                   │                   │
    ┌────▼─────┐       ┌─────▼────┐       ┌─────▼────┐
    │  Campus  │       │  Judge   │       │PostgreSQL│
    │ Exporter │       │ Exporter │       │ Exporter │
    │ (Go API) │       │ (Worker) │       │          │
    └──────────┘       └──────────┘       └──────────┘
         │                   │                   │
         │                   │                   │
    ┌────▼─────────────────────────────────────▼────┐
    │              Grafana Dashboard                │
    │  (实时大屏: 考试监控、系统健康、告警历史)      │
    └───────────────────────────────────────────────┘
         │
    ┌────▼─────┐
    │AlertManager│
    │  (告警)   │───► 钉钉/企业微信/短信/电话
    └───────────┘
```

**核心指标定义:**

```yaml
metrics:
  
  # 1. 业务指标 (最重要!)
  business:
    - name: exam_active_users
      type: gauge
      labels: [exam_id]
      description: "当前考试在线人数"
      alert:
        condition: "< expected_students * 0.8 for 2min"
        severity: warning
        message: "考试 {{$labels.exam_id}} 在线人数异常低"
        
    - name: exam_submission_rate
      type: counter
      labels: [exam_id]
      description: "交卷速率 (份/分钟)"
      alert:
        condition: "rate < 1 for 5min AND exam_active_users > 10"
        severity: critical
        message: "考试 {{$labels.exam_id}} 长时间无人交卷,疑似系统故障"
        
    - name: exam_save_errors
      type: counter
      labels: [exam_id, error_type]
      description: "答卷保存失败次数"
      alert:
        condition: "rate > 5 for 1min"
        severity: critical
        message: "答卷保存大量失败! 立即检查数据库和磁盘"
  
  # 2. API 性能指标
  api:
    - name: http_request_duration_seconds
      type: histogram
      labels: [method, endpoint, status]
      buckets: [0.01, 0.05, 0.1, 0.5, 1, 2, 5]
      
    - name: http_request_total
      type: counter
      labels: [method, endpoint, status]
      
    alert_rules:
      - name: "API 响应慢"
        condition: "P95 > 2s"
        severity: warning
        
      - name: "API 大量失败"
        condition: "rate(status=5xx) > 10/min"
        severity: critical
  
  # 3. 判题队列指标
  judge:
    - name: judge_queue_depth
      type: gauge
      labels: [priority]
      description: "队列中等待判题的任务数"
      alert:
        condition: "> 100 for 5min"
        severity: warning
        message: "判题队列堆积,考虑扩容 worker"
        
    - name: judge_execution_duration_seconds
      type: histogram
      labels: [language, result]
      
    - name: judge_worker_utilization
      type: gauge
      description: "判题 Worker 使用率 (0-1)"
      alert:
        condition: "> 0.9 for 10min"
        severity: warning
        
    - name: judge_timeout_total
      type: counter
      description: "判题超时次数"
      alert:
        condition: "rate > 5/min"
        severity: warning
  
  # 4. 数据库指标
  database:
    - name: pg_connections_active
      alert:
        condition: "> 45"  # max 50
        severity: critical
        message: "数据库连接池即将耗尽!"
        
    - name: pg_slow_queries_total
      threshold: "query_time > 500ms"
      alert:
        condition: "rate > 10/min"
        severity: warning
        
    - name: pg_lock_wait_seconds
      alert:
        condition: "max > 5s"
        severity: critical
        message: "检测到长时间数据库锁等待"
  
  # 5. 资源指标
  resources:
    - name: container_memory_usage_percent
      alert:
        condition: "> 85%"
        severity: warning
        
    - name: node_disk_free_bytes
      alert:
        condition: "< 5GB"
        severity: critical
        
    - name: node_cpu_utilization
      alert:
        condition: "> 90% for 10min"
        severity: warning
  
  # 6. AI 模型调用指标
  ai:
    - name: ai_request_total
      labels: [model, operation, status]
      
    - name: ai_request_duration_seconds
      type: histogram
      
    - name: ai_quota_remaining
      type: gauge
      labels: [model]
      alert:
        condition: "< 1000"
        severity: warning
        message: "AI 配额即将耗尽"
```

**Grafana 大屏配置:**

```yaml
grafana_dashboards:
  
  # 考试实时监控大屏
  - name: "Exam Live Monitor"
    refresh: 10s
    panels:
      - title: "当前活跃考试"
        query: "count(exam_active_users > 0)"
        type: stat
        
      - title: "在线考生人数"
        query: "sum(exam_active_users)"
        type: graph
        
      - title: "交卷速率 (份/分钟)"
        query: "rate(exam_submission_total[1m])"
        type: graph
        threshold: 
          warning: 1
          critical: 0
        
      - title: "答卷保存成功率"
        query: |
          sum(rate(exam_save_total{status="success"}[1m])) /
          sum(rate(exam_save_total[1m])) * 100
        type: gauge
        threshold:
          critical: 95
          warning: 98
        
      - title: "API P95 延迟"
        query: "histogram_quantile(0.95, http_request_duration_seconds)"
        type: graph
        threshold:
          warning: 1
          critical: 2
        
      - title: "判题队列深度"
        query: "judge_queue_depth"
        type: graph
        by: priority
        
      - title: "近10分钟错误日志"
        query: 'count_over_time({level="error"}[10m])'
        type: logs
        
      - title: "数据库连接使用率"
        query: "pg_connections_active / pg_max_connections * 100"
        type: gauge
        threshold:
          warning: 80
          critical: 90
  
  # 系统健康总览
  - name: "System Health"
    refresh: 30s
    panels:
      - title: "服务状态"
        query: "up{job=~'campus|judge|postgres'}"
        type: stat
        
      - title: "CPU 使用率"
        query: "100 - (avg(irate(node_cpu_seconds_total{mode='idle'}[5m])) * 100)"
        
      - title: "内存使用率"
        query: "(1 - node_memory_MemAvailable_bytes / node_memory_MemTotal_bytes) * 100"
        
      - title: "磁盘剩余空间"
        query: "node_filesystem_avail_bytes{mountpoint='/'} / 1024^3"
        unit: GB
```

**告警规则配置:**

```yaml
# prometheus/alerts/exam.rules.yml
groups:
  - name: exam_critical
    interval: 15s  # 考试期间高频检查
    rules:
      
      - alert: ExamSubmissionStalled
        expr: |
          rate(exam_submission_total[5m]) == 0
          AND exam_active_users > 10
        for: 3m
        labels:
          severity: critical
          category: exam
        annotations:
          summary: "考试 {{ $labels.exam_id }} 长时间无人交卷"
          description: |
            当前在线 {{ $value }} 人,但3分钟内无人成功交卷
            可能原因: 数据库故障、API崩溃、前端BUG
            立即检查: kubectl logs -f deployment/campus --tail=100
          runbook_url: "https://docs/runbook/exam-submission-stalled"
          dashboard_url: "https://grafana/d/exam-monitor"
      
      - alert: ExamSaveFailureSpike
        expr: rate(exam_save_errors_total[1m]) > 5
        for: 1m
        labels:
          severity: critical
          category: exam
        annotations:
          summary: "答卷保存大量失败"
          description: "失败率: {{ $value }}/分钟"
          action: |
            1. 检查数据库连接: SELECT count(*) FROM pg_stat_activity
            2. 检查磁盘空间: df -h
            3. 检查错误日志: journalctl -u campus -f
      
      - alert: DatabaseConnectionPoolExhausted
        expr: pg_connections_active >= 48  # 预留2个
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "数据库连接池即将耗尽"
          description: |
            当前活跃连接: {{ $value }}/50
            新请求将被拒绝!
          action: |
            紧急措施: 重启 campus 服务释放连接
            kubectl rollout restart deployment/campus
      
      - alert: JudgeQueueBlocked
        expr: judge_queue_depth > 200
        for: 10m
        labels:
          severity: critical
        annotations:
          summary: "判题队列严重堆积"
          description: "队列深度: {{ $value }}"
          action: |
            1. 检查 worker 状态: kubectl get pods -n judge-system
            2. 扩容 worker: kubectl scale deployment/judge-worker --replicas=10
            3. 检查是否有 worker 卡死: docker ps | grep judge
  
  - name: exam_warning
    interval: 30s
    rules:
      
      - alert: ExamAPISlowResponse
        expr: |
          histogram_quantile(0.95, 
            rate(http_request_duration_seconds_bucket{endpoint=~"/exam/.*"}[2m])
          ) > 2
        for: 5m
        labels:
          severity: warning
        
      - alert: AIModelCallFailure
        expr: |
          rate(ai_request_total{status="error"}[5m]) /
          rate(ai_request_total[5m]) > 0.1
        for: 3m
        labels:
          severity: warning
        annotations:
          summary: "AI 模型调用失败率过高"
          description: "失败率: {{ $value | humanizePercentage }}"
```

**AlertManager 路由配置:**

```yaml
# alertmanager/config.yml
global:
  resolve_timeout: 5m

route:
  group_by: ['alertname', 'severity']
  group_wait: 10s
  group_interval: 30s
  repeat_interval: 12h
  receiver: 'default'
  
  routes:
    # 考试期间的 critical 告警: 立即电话
    - match:
        severity: critical
        category: exam
      receiver: 'oncall-phone'
      group_wait: 0s
      repeat_interval: 5m
    
    # 其他 critical 告警: 钉钉群 + 短信
    - match:
        severity: critical
      receiver: 'dingding-critical'
      group_wait: 30s
      repeat_interval: 1h
    
    # warning 告警: 仅钉钉群
    - match:
        severity: warning
      receiver: 'dingding-warning'
      group_wait: 2m
      repeat_interval: 4h

receivers:
  - name: 'oncall-phone'
    webhook_configs:
      - url: 'https://oapi.dingtalk.com/robot/send?access_token=xxx'
        send_resolved: true
      - url: 'https://sms-gateway/send'  # 短信网关
      - url: 'https://call-gateway/urgent'  # 电话告警
  
  - name: 'dingding-critical'
    webhook_configs:
      - url: 'https://oapi.dingtalk.com/robot/send?access_token=xxx'
        send_resolved: true
  
  - name: 'dingding-warning'
    webhook_configs:
      - url: 'https://oapi.dingtalk.com/robot/send?access_token=yyy'
        send_resolved: true
  
  - name: 'default'
    webhook_configs:
      - url: 'https://oapi.dingtalk.com/robot/send?access_token=zzz'
```

**实施步骤:**

```bash
# Step 1: 部署 Prometheus + Grafana + AlertManager
kubectl create namespace monitoring

helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm install prometheus prometheus-community/kube-prometheus-stack \
  --namespace monitoring \
  --set prometheus.prometheusSpec.retention=30d \
  --set prometheus.prometheusSpec.resources.requests.memory=4Gi \
  --set grafana.adminPassword='admin123'

# Step 2: 配置 Prometheus 抓取 campus 指标
cat > prometheus-campus-scrape.yaml <<EOF
apiVersion: v1
kind: ConfigMap
metadata:
  name: prometheus-campus-scrape
  namespace: monitoring
data:
  campus-scrape.yml: |
    - job_name: 'campus'
      static_configs:
        - targets: ['campus-service.default.svc:9090']
      metric_relabel_configs:
        - source_labels: [__name__]
          regex: 'go_.*'
          action: drop  # 丢弃不需要的 go runtime 指标
EOF

kubectl apply -f prometheus-campus-scrape.yaml

# Step 3: 在 campus 服务中集成 Prometheus exporter
# 修改 campus/main.go
cat >> campus/internal/metrics/metrics.go <<'EOF'
package metrics

import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

var (
    ExamActiveUsers = promauto.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "exam_active_users",
            Help: "Number of active users in exam",
        },
        []string{"exam_id"},
    )
    
    ExamSubmissionTotal = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "exam_submission_total",
            Help: "Total exam submissions",
        },
        []string{"exam_id", "status"},
    )
    
    ExamSaveErrors = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "exam_save_errors_total",
            Help: "Total exam save errors",
        },
        []string{"exam_id", "error_type"},
    )
    
    HTTPRequestDuration = promauto.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "http_request_duration_seconds",
            Help:    "HTTP request latencies",
            Buckets: []float64{0.01, 0.05, 0.1, 0.5, 1, 2, 5},
        },
        []string{"method", "endpoint", "status"},
    )
)

// 在每个 handler 中埋点
func RecordExamSave(examID string, success bool) {
    status := "success"
    if !success {
        status = "error"
    }
    ExamSubmissionTotal.WithLabelValues(examID, status).Inc()
}
EOF

# Step 4: 导入 Grafana dashboard
curl -X POST http://admin:admin123@localhost:3000/api/dashboards/db \
  -H "Content-Type: application/json" \
  -d @grafana-dashboards/exam-monitor.json

# Step 5: 配置钉钉告警机器人
# 1. 在钉钉群创建自定义机器人
# 2. 获取 webhook URL
# 3. 配置到 AlertManager

# Step 6: 测试告警
# 模拟答卷保存失败
curl -X POST http://campus-api/api/v1/campus/test/trigger-save-error \
  -H "Authorization: Bearer admin-token"

# 检查是否收到钉钉告警 (应该在1分钟内收到)
```

**验收标准:**

```yaml
acceptance:
  - name: "考试监控大屏可用"
    test: "访问 Grafana dashboard,能看到实时数据"
    
  - name: "模拟答卷保存失败"
    test: "手动触发保存错误"
    expect: "1分钟内收到钉钉告警"
    
  - name: "模拟数据库连接池耗尽"
    test: "创建48个数据库连接"
    expect: "30秒内收到 critical 告警"
    
  - name: "模拟判题队列堆积"
    test: "向队列推送300个任务,但不启动 worker"
    expect: "10分钟后收到告警"
    
  - name: "考试期间告警静默"
    test: "非考试时间的 warning 告警不应该半夜打电话"
    expect: "仅发送钉钉消息,不发送短信/电话"
```

**工作量估算:** 1 周
- 第1-2天: 部署 Prometheus + Grafana + AlertManager
- 第3-4天: 在各服务中集成指标埋点
- 第5天: 配置告警规则和钉钉机器人
- 第6-7天: 编写 Grafana dashboard 和测试告警

---

### 问题 3: 无容灾备份方案

**风险等级:** 🔴 Critical  
**影响范围:** 数据安全、业务连续性  
**当前状态:** 仅提到"应该备份",无具体方案

#### 问题描述

```
文档说: "备份应同时覆盖数据库与原始附件"
实际缺失:
❌ 备份频率?
❌ 备份存储位置?
❌ 恢复演练?
❌ RPO/RTO 目标?
❌ 考试期间故障如何处理?
```

**灾难场景:**
```
场景 1: 数据库主机磁盘故障
- 09:00 考试开始
- 09:30 磁盘故障,数据库不可写
- 问题: 学生的答卷保存在哪? 丢失了多少数据?
- 恢复需要多久? 考试是否需要重新进行?

场景 2: 误操作删除表
- 运维执行 DROP TABLE exam_submissions;
- 1000份答卷瞬间消失
- 问题: 能恢复吗? 恢复到哪个时间点? 学生需要重考吗?

场景 3: 勒索病毒攻击
- 服务器被加密,要求支付比特币
- 数据库文件全部加密
- 问题: 有离线备份吗? 在哪? 多久之前的?
```

#### 修复方案

**容灾架构:**

```
┌─────────────────── 生产环境 ───────────────────┐
│                                                │
│  ┌──────────┐         ┌──────────┐            │
│  │PostgreSQL│────────►│PostgreSQL│            │
│  │  Primary │  流复制 │ Standby  │            │
│  │ (主库)   │         │ (热备)   │            │
│  └────┬─────┘         └──────────┘            │
│       │                                        │
│       │ WAL 归档                               │
│       ▼                                        │
│  ┌──────────────────┐                         │
│  │  对象存储 (S3)    │                         │
│  │ WAL Archives      │                         │
│  │ ├─ 2026-12-12/    │◄─────── 实时上传       │
│  │ ├─ 2026-12-11/    │                         │
│  │ └─ ...            │                         │
│  └──────────────────┘                         │
│       │                                        │
└───────┼────────────────────────────────────────┘
        │
        │ 异地复制
        ▼
┌─────────────── 异地备份 (灾备) ────────────────┐
│                                                │
│  ┌──────────────────┐    ┌──────────────────┐ │
│  │ 对象存储 (异地)   │    │  Glacier 冷存储  │ │
│  │ 全量备份 + WAL    │───►│  (长期归档)      │ │
│  │ 保留30天          │    │  保留7年         │ │
│  └──────────────────┘    └──────────────────┘ │
│                                                │
└────────────────────────────────────────────────┘

恢复能力:
├─ 主库故障 → 自动切换到 Standby (RTO: 30秒, RPO: 0)
├─ 误操作 → 从 WAL 恢复到任意时间点 (RTO: 10分钟, RPO: 1秒)
└─ 勒索病毒 → 从异地备份恢复 (RTO: 2小时, RPO: 1小时)
```

**备份策略:**

```yaml
backup_strategy:
  
  # 1. 数据库备份
  database:
    # 主从流复制 (实时)
    replication:
      type: "PostgreSQL Streaming Replication"
      standby_count: 1
      lag_monitoring: "< 10MB or alert"
      auto_failover: true
      tool: "Patroni + etcd"
      
    # WAL 归档 (实时)
    wal_archiving:
      enabled: true
      archive_command: |
        aws s3 cp %p s3://knoworder-wal-archive/%f \
          --storage-class STANDARD_IA
      archive_timeout: 60s
      max_wal_senders: 3
      wal_keep_size: "10GB"
      
    # 全量备份 (每天)
    full_backup:
      frequency: "daily at 02:00 AM"
      tool: "pg_basebackup"
      compression: "zstd"
      encryption: "AES-256"
      retention: 30 days
      storage: "S3 (同城)"
      
    # 增量备份 (每4小时)
    incremental_backup:
      frequency: "every 4 hours"
      tool: "pgBackRest"
      retention: 7 days
      
    # 逻辑备份 (每周)
    logical_backup:
      frequency: "weekly on Sunday"
      tool: "pg_dump"
      format: "custom"  # 支持并行恢复
      retention: 90 days
      use_case: "跨版本迁移,单表恢复"
  
  # 2. 文件备份
  files:
    # 课程资料 (增量,每天)
    course_materials:
      source: "/data/campus/files"
      frequency: "daily at 03:00 AM"
      tool: "rsync + rclone"
      destination: "S3 (同城)"
      encryption: true
      retention: 90 days
      
    # 考试答卷附件 (实时)
    exam_attachments:
      source: "/data/campus/exam-files"
      sync_mode: "realtime"  # inotify + rclone
      destination: "S3 (同城 + 异地)"
      versioning: true
      retention: 365 days  # 答卷保留1年
  
  # 3. 配置文件备份
  configs:
    items:
      - ".runtime/.env"
      - "k8s/*.yaml"
      - "nginx/conf.d/*"
      - "prometheus/alerts/*.yml"
    frequency: "on every change (git commit)"
    storage: "Git repository (private)"
  
  # 4. 异地灾备
  disaster_recovery:
    offsite_replication:
      primary_region: "cn-beijing"
      backup_region: "cn-shanghai"
      sync_frequency: "hourly"
      
    cold_storage:
      tier: "AWS Glacier / 阿里云归档存储"
      retention: "7 years"  # 学生成绩归档要求
      items:
        - "历年考试答卷"
        - "成绩发布记录"
        - "学分认定材料"
```

**RPO/RTO 定义:**

```yaml
recovery_objectives:
  
  scenarios:
    - name: "主库故障"
      impact: "数据库不可写,所有考试停止"
      rpo: "0 秒 (流复制无数据丢失)"
      rto: "30 秒 (Patroni 自动切换)"
      procedure: "自动切换到 Standby,无需人工介入"
      
    - name: "误操作 (DROP TABLE)"
      impact: "部分数据丢失"
      rpo: "< 1 分钟 (WAL 归档延迟)"
      rto: "10 分钟 (PITR 恢复)"
      procedure: |
        1. 停止应用写入
        2. 从 WAL 恢复到误操作前1秒
        3. 验证数据完整性
        4. 切换应用到恢复后的库
      
    - name: "机房断电"
      impact: "整个服务不可用"
      rpo: "< 1 小时 (异地备份延迟)"
      rto: "2 小时 (异地恢复)"
      procedure: |
        1. 在异地机房启动备用实例
        2. 从 S3 下载最新备份
        3. 应用 WAL 到最新时间点
        4. DNS 切换到异地IP
      
    - name: "勒索病毒"
      impact: "生产数据被加密"
      rpo: "< 24 小时 (每日全量备份)"
      rto: "4 小时 (重建环境+恢复数据)"
      procedure: |
        1. 隔离被感染服务器
        2. 在新服务器重建环境
        3. 从异地 S3 恢复昨天的全量备份
        4. 应用今天的 WAL 归档
        5. 验证无病毒后恢复服务
```

**实施脚本:**

```bash
#!/bin/bash
# backup-setup.sh - 配置完整备份系统

set -euo pipefail

echo "==> Step 1: 配置 PostgreSQL 流复制"

# 主库配置
cat >> /etc/postgresql/15/main/postgresql.conf <<EOF
# 流复制配置
wal_level = replica
max_wal_senders = 3
max_replication_slots = 3
hot_standby = on
archive_mode = on
archive_command = 'aws s3 cp %p s3://knoworder-wal-archive/\$(date +\\%Y-\\%m-\\%d)/%f'
archive_timeout = 60

# 性能优化
checkpoint_timeout = 10min
max_wal_size = 2GB
min_wal_size = 1GB
EOF

# 创建复制用户
sudo -u postgres psql <<EOF
CREATE USER replicator REPLICATION LOGIN ENCRYPTED PASSWORD 'secure_password';
EOF

# 配置 pg_hba.conf 允许复制
cat >> /etc/postgresql/15/main/pg_hba.conf <<EOF
# 流复制
host replication replicator standby_ip/32 md5
EOF

sudo systemctl restart postgresql

echo "==> Step 2: 部署 Patroni (自动failover)"

# 安装 Patroni
pip3 install patroni[etcd]

# Patroni 配置
cat > /etc/patroni/config.yml <<EOF
scope: knoworder-postgres
name: postgres-primary

restapi:
  listen: 0.0.0.0:8008
  connect_address: primary_ip:8008

etcd:
  hosts: etcd:2379

bootstrap:
  dcs:
    ttl: 30
    loop_wait: 10
    retry_timeout: 10
    maximum_lag_on_failover: 1048576
    postgresql:
      use_pg_rewind: true
      parameters:
        max_connections: 100
        shared_buffers: 2GB

postgresql:
  listen: 0.0.0.0:5432
  connect_address: primary_ip:5432
  data_dir: /var/lib/postgresql/15/main
  bin_dir: /usr/lib/postgresql/15/bin
  authentication:
    replication:
      username: replicator
      password: secure_password
    superuser:
      username: postgres
      password: postgres_password
      
  parameters:
    wal_level: replica
    hot_standby: on
    max_wal_senders: 5
    max_replication_slots: 5
    wal_keep_size: 10GB

tags:
  nofailover: false
  noloadbalance: false
  clonefrom: false
EOF

# 启动 Patroni
systemctl enable patroni
systemctl start patroni

# 检查集群状态
patronictl -c /etc/patroni/config.yml list

echo "==> Step 3: 配置 pgBackRest (全量+增量备份)"

# 安装 pgBackRest
apt-get install -y pgbackrest

# pgBackRest 配置
cat > /etc/pgbackrest/pgbackrest.conf <<EOF
[global]
repo1-path=/backup/pgbackrest
repo1-retention-full=4
repo1-retention-diff=4
repo1-cipher-type=aes-256-cbc
repo1-cipher-pass=encryption_key

# S3 配置
repo2-type=s3
repo2-s3-bucket=knoworder-db-backup
repo2-s3-region=cn-beijing
repo2-s3-endpoint=s3.cn-beijing.amazonaws.com.cn
repo2-s3-key=AWS_ACCESS_KEY
repo2-s3-key-secret=AWS_SECRET_KEY
repo2-retention-full=30
repo2-retention-diff=30
repo2-cipher-type=aes-256-cbc
repo2-cipher-pass=encryption_key

[knoworder]
pg1-path=/var/lib/postgresql/15/main
pg1-port=5432
pg1-socket-path=/var/run/postgresql
EOF

# 创建备份 stanza
pgbackrest --stanza=knoworder --log-level-console=info stanza-create

# 执行首次全量备份
pgbackrest --stanza=knoworder --type=full backup

# 配置定时备份
cat > /etc/cron.d/pgbackrest <<EOF
# 每天 02:00 全量备份
0 2 * * * postgres pgbackrest --stanza=knoworder --type=full backup

# 每4小时增量备份
0 */4 * * * postgres pgbackrest --stanza=knoworder --type=incr backup
EOF

echo "==> Step 4: 配置文件实时同步"

# 安装 rclone
curl https://rclone.org/install.sh | bash

# rclone 配置 (S3)
cat > ~/.config/rclone/rclone.conf <<EOF
[knoworder-s3]
type = s3
provider = AWS
access_key_id = AWS_ACCESS_KEY
secret_access_key = AWS_SECRET_KEY
region = cn-beijing
endpoint = s3.cn-beijing.amazonaws.com.cn
server_side_encryption = AES256
EOF

# 课程资料每日同步
cat > /usr/local/bin/backup-files.sh <<'EOF'
#!/bin/bash
set -euo pipefail

SOURCE="/data/campus/files"
DEST="knoworder-s3:knoworder-campus-files/$(date +%Y-%m-%d)"

echo "[$(date)] Starting file backup..."

rclone sync "$SOURCE" "$DEST" \
  --transfers 8 \
  --checkers 16 \
  --s3-chunk-size 32M \
  --s3-upload-concurrency 8 \
  --log-file /var/log/rclone-backup.log \
  --log-level INFO

echo "[$(date)] File backup completed"

# 保留检查
rclone cleanup "$DEST" --min-age 90d

EOF

chmod +x /usr/local/bin/backup-files.sh

# 定时任务
cat >> /etc/cron.d/file-backup <<EOF
0 3 * * * root /usr/local/bin/backup-files.sh
EOF

# 考试答卷实时同步 (inotify)
cat > /etc/systemd/system/exam-files-sync.service <<'EOF'
[Unit]
Description=Real-time sync of exam files to S3
After=network.target

[Service]
Type=simple
User=root
ExecStart=/usr/local/bin/exam-files-sync.sh
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
EOF

cat > /usr/local/bin/exam-files-sync.sh <<'EOF'
#!/bin/bash
set -euo pipefail

SOURCE="/data/campus/exam-files"
DEST="knoworder-s3:knoworder-exam-files"

# 实时监控并同步
inotifywait -m -r -e close_write,moved_to "$SOURCE" --format '%w%f' | while read FILE
do
    echo "[$(date)] Syncing $FILE"
    rclone copy "$FILE" "$DEST" --s3-storage-class STANDARD_IA
done
EOF

chmod +x /usr/local/bin/exam-files-sync.sh
systemctl enable exam-files-sync
systemctl start exam-files-sync

echo "==> Step 5: 配置备份监控"

# Prometheus exporter for backup status
cat > /usr/local/bin/backup-exporter.sh <<'EOF'
#!/bin/bash

# 检查最后一次全量备份时间
LAST_FULL_BACKUP=$(pgbackrest info --stanza=knoworder --output=json | \
  jq -r '.[] | .backup[] | select(.type=="full") | .timestamp.stop' | \
  sort -r | head -1)

LAST_FULL_AGE=$(($(date +%s) - $(date -d "$LAST_FULL_BACKUP" +%s)))

# 输出 Prometheus 格式指标
cat <<METRICS
# HELP backup_last_full_age_seconds Time since last full backup
# TYPE backup_last_full_age_seconds gauge
backup_last_full_age_seconds $LAST_FULL_AGE

# HELP backup_wal_archive_lag_seconds WAL archive lag
# TYPE backup_wal_archive_lag_seconds gauge
backup_wal_archive_lag_seconds $(sudo -u postgres psql -Atc \
  "SELECT EXTRACT(EPOCH FROM (now() - last_archived_time)) FROM pg_stat_archiver")
METRICS
EOF

chmod +x /usr/local/bin/backup-exporter.sh

# 定时更新指标文件 (Prometheus node exporter 读取)
cat >> /etc/cron.d/backup-metrics <<EOF
* * * * * root /usr/local/bin/backup-exporter.sh > /var/lib/node_exporter/textfile_collector/backup.prom
EOF

echo "==> Step 6: 恢复演练脚本"

cat > /usr/local/bin/disaster-recovery-drill.sh <<'EOF'
#!/bin/bash
# 灾难恢复演练 - 在测试环境执行

set -euo pipefail

echo "==> 灾难恢复演练开始"

# 1. 从 S3 下载最新全量备份
echo "[1/5] Downloading latest backup from S3..."
pgbackrest --stanza=knoworder restore \
  --delta \
  --type=default \
  --target-action=promote

# 2. 应用 WAL 到最新时间点
echo "[2/5] Applying WAL archives..."
# pgBackRest 自动应用 WAL

# 3. 启动 PostgreSQL
echo "[3/5] Starting PostgreSQL..."
systemctl start postgresql

# 4. 验证数据完整性
echo "[4/5] Verifying data integrity..."
psql -d knoworder_campus -c "
SELECT 
  'exams' as table_name, count(*) as row_count FROM exams
UNION ALL
SELECT 'exam_submissions', count(*) FROM exam_submissions
UNION ALL
SELECT 'courses', count(*) FROM courses;
"

# 5. 检查最新数据时间戳
echo "[5/5] Checking latest data timestamp..."
psql -d knoworder_campus -c "
SELECT 
  'Latest exam submission' as check_name,
  max(submitted_at) as latest_timestamp
FROM exam_submissions;
"

echo "==> 灾难恢复演练完成"
echo "请检查: 数据完整性、时间差距、应用连接"
EOF

chmod +x /usr/local/bin/disaster-recovery-drill.sh

echo "==> 备份系统配置完成!"
echo ""
echo "验证步骤:"
echo "1. patronictl -c /etc/patroni/config.yml list  # 检查主从状态"
echo "2. pgbackrest --stanza=knoworder info           # 检查备份列表"
echo "3. systemctl status exam-files-sync             # 检查实时同步"
echo "4. tail -f /var/log/rclone-backup.log           # 检查文件备份日志"
echo ""
echo "每季度必须执行: /usr/local/bin/disaster-recovery-drill.sh"
```

**恢复场景 Runbook:**

```markdown
## Runbook: 数据库故障恢复

### 场景 A: 主库宕机 (硬件故障)

**症状:**
- 应用报错: "could not connect to database"
- Patroni 日志: "Primary node is unreachable"

**恢复步骤:**

1. 确认主库状态
   ```bash
   patronictl -c /etc/patroni/config.yml list
   # 输出应显示 primary 状态为 "failed"
   ```

2. 触发自动 failover (Patroni 自动执行)
   ```bash
   # Patroni 会自动提升 standby 为新 primary
   # 预期时间: 30秒内完成
   ```

3. 验证新 primary
   ```bash
   psql -h new_primary_ip -U postgres -c "SELECT pg_is_in_recovery();"
   # 输出应为 "f" (false,表示是主库)
   ```

4. 更新应用配置 (如使用 HAProxy 则自动切换)
   ```bash
   # 检查 HAProxy 是否已指向新 primary
   curl http://haproxy:9000/stats
   ```

5. 修复旧主库 (非紧急)
   ```bash
   # 修复硬件后,重新加入为 standby
   patronictl -c /etc/patroni/config.yml reinit knoworder-postgres old-primary
   ```

**预期恢复时间:** 30秒 - 2分钟  
**数据丢失:** 0 (流复制同步)

---

### 场景 B: 误操作删除数据 (DROP TABLE / DELETE)

**症状:**
- 应用报错: "table does not exist"
- 或数据异常减少

**恢复步骤:**

1. **立即停止所有写入**
   ```bash
   # 修改 PostgreSQL 为只读模式
   psql -c "ALTER SYSTEM SET default_transaction_read_only TO on;"
   psql -c "SELECT pg_reload_conf();"
   ```

2. 确定误操作时间点
   ```bash
   # 查询 PostgreSQL 日志
   grep "DROP TABLE\|DELETE FROM" /var/log/postgresql/postgresql-*.log
   
   # 假设误操作发生在 2026-12-12 10:30:00
   RECOVERY_TIME="2026-12-12 10:29:59"
   ```

3. 在测试服务器执行 PITR (Point-In-Time Recovery)
   ```bash
   # 停止测试服务器的 PostgreSQL
   systemctl stop postgresql
   
   # 清空数据目录
   rm -rf /var/lib/postgresql/15/test/*
   
   # 从最近的全量备份恢复
   pgbackrest --stanza=knoworder restore \
     --type=time \
     --target="$RECOVERY_TIME" \
     --delta \
     --pg1-path=/var/lib/postgresql/15/test
   
   # 启动 PostgreSQL
   systemctl start postgresql-test
   ```

4. 验证恢复后的数据
   ```bash
   psql -h test-server -d knoworder_campus -c "
   SELECT count(*) FROM exam_submissions WHERE submitted_at < '$RECOVERY_TIME';
   "
   # 确认数据完整
   ```

5. 导出丢失的数据
   ```bash
   pg_dump -h test-server -d knoworder_campus \
     -t exam_submissions \
     --data-only \
     --inserts \
     > /tmp/recovered_data.sql
   ```

6. 在生产库中恢复数据
   ```bash
   # 切换生产库回读写模式
   psql -c "ALTER SYSTEM SET default_transaction_read_only TO off;"
   psql -c "SELECT pg_reload_conf();"
   
   # 导入恢复的数据
   psql -d knoworder_campus -f /tmp/recovered_data.sql
   ```

7. 验证生产数据
   ```bash
   # 检查数据一致性
   diff <(psql -h prod -Atc "SELECT id FROM exam_submissions ORDER BY id" | md5sum) \
        <(psql -h test -Atc "SELECT id FROM exam_submissions ORDER BY id" | md5sum)
   ```

**预期恢复时间:** 10分钟 - 1小时 (取决于数据量)  
**数据丢失:** < 1分钟 (WAL 归档延迟)

---

### 场景 C: 机房断电 / 整体故障

**症状:**
- 所有服务不可访问
- 监控显示所有节点离线

**恢复步骤:**

1. 评估故障范围
   ```bash
   # 尝试 ping 所有节点
   ping -c 3 primary_ip
   ping -c 3 standby_ip
   ping -c 3 app_server_ip
   
   # 如果全部不通,确认为机房级故障
   ```

2. 启动异地灾备环境
   ```bash
   # 在异地机房启动备用服务器
   # (提前准备好的备用实例)
   
   ssh dr-server "systemctl start docker"
   ```

3. 从 S3 恢复最新备份
   ```bash
   ssh dr-server <<'EOF'
   # 下载最新全量备份
   pgbackrest --stanza=knoworder restore \
     --type=immediate \
     --delta
   
   # 启动 PostgreSQL
   systemctl start postgresql
   
   # 启动应用服务
   docker-compose -f /opt/campus/docker-compose.yml up -d
   EOF
   ```

4. 更新 DNS 指向异地 IP
   ```bash
   # 假设使用 AWS Route53
   aws route53 change-resource-record-sets \
     --hosted-zone-id Z1234567890ABC \
     --change-batch '{
       "Changes": [{
         "Action": "UPSERT",
         "ResourceRecordSet": {
           "Name": "campus.example.com",
           "Type": "A",
           "TTL": 60,
           "ResourceRecords": [{"Value": "dr_server_ip"}]
         }
       }]
     }'
   ```

5. 验证异地服务
   ```bash
   # 等待 DNS 生效 (最多5分钟)
   curl -I https://campus.example.com
   
   # 测试登录
   curl -X POST https://campus.example.com/api/v1/auth/login \
     -d '{"email":"test@example.com","password":"test123"}'
   ```

6. 通知用户
   ```bash
   # 发送公告
   curl -X POST https://api.sms.com/send \
     -d "主机房故障,服务已切换到备用机房,可能丢失最近1小时内的数据,请知悉"
   ```

7. 主机房恢复后的数据同步
   ```bash
   # 1. 在异地机房导出最新数据
   pg_dump -h dr-server -Fc -f /tmp/latest_dr_data.dump knoworder_campus
   
   # 2. 修复主机房并启动数据库
   ssh primary-server "systemctl start postgresql"
   
   # 3. 合并数据 (谨慎操作,避免冲突)
   pg_restore -h primary-server -d knoworder_campus /tmp/latest_dr_data.dump
   
   # 4. 切换 DNS 回主机房
   # (执行步骤4的逆操作)
   ```

**预期恢复时间:** 2 - 4小时  
**数据丢失:** < 1小时 (取决于最后一次 S3 同步)

---

## 恢复演练计划

**频率:** 每季度一次  
**时间:** 周末非考试时间  
**参与人员:** 运维、DBA、开发负责人

**演练内容:**

| 演练项目 | 操作 | 预期结果 | 检查项 |
|---------|------|---------|--------|
| 主从切换 | 手动停止主库 | Patroni 自动提升 standby | 30秒内完成,数据无丢失 |
| PITR 恢复 | 删除测试表,恢复到5分钟前 | 表恢复,数据完整 | 恢复时间 < 10分钟 |
| 文件恢复 | 从 S3 恢复昨天的课程文件 | 文件下载成功 | MD5 校验一致 |
| 异地切换 | 模拟主机房断电 | 异地服务启动 | 2小时内恢复服务 |

**演练后检查清单:**
- [ ] 恢复时间是否符合 RTO 要求
- [ ] 数据丢失是否在 RPO 范围内
- [ ] 团队协作是否顺畅
- [ ] Runbook 是否需要更新
- [ ] 备份脚本是否正常工作
- [ ] 监控告警是否及时触发
```

**验收标准:**

```yaml
acceptance:
  - name: "流复制延迟 < 10MB"
    test: "SELECT pg_wal_lsn_diff(pg_current_wal_lsn(), replay_lsn) FROM pg_stat_replication;"
    expect: "< 10485760 bytes"
    
  - name: "WAL 归档延迟 < 2分钟"
    test: "SELECT now() - last_archived_time FROM pg_stat_archiver;"
    expect: "< 2 minutes"
    
  - name: "全量备份可恢复"
    test: "在测试环境执行 pgbackrest restore"
    expect: "恢复成功,数据完整"
    
  - name: "PITR 到任意时间点"
    test: "恢复到 2小时前"
    expect: "数据与时间点一致"
    
  - name: "文件同步延迟 < 5分钟"
    test: "上传文件后检查 S3"
    expect: "5分钟内出现在 S3"
    
  - name: "灾难恢复演练成功"
    test: "每季度执行完整恢复流程"
    expect: "2小时内恢复服务,RPO < 1小时"
```

**工作量估算:** 1 周
- 第1-2天: 配置 Patroni + 流复制
- 第3-4天: 配置 pgBackRest + S3 备份
- 第5天: 配置文件实时同步
- 第6天: 编写恢复脚本和 Runbook
- 第7天: 执行首次恢复演练

---

## 🔥 P0 级前端架构问题

### 问题 4: 前端架构存在重大缺陷

**风险等级:** 🔴 Critical  
**影响范围:** 考试稳定性、用户体验、数据一致性  
**当前状态:** 未充分设计

#### 问题描述

根据文档分析,前端架构存在以下严重问题:

```
前端关键缺陷:
❌ 无状态管理架构 (Pinia/Vuex 使用不明确)
❌ 考试倒计时依赖浏览器,服务端不控制
❌ 答卷自动保存机制不清晰
❌ 网络断线重连策略缺失
❌ 无乐观更新和冲突解决
❌ 文件上传无分片和断点续传
❌ 无 Service Worker 离线缓存
❌ 实时性需求未明确 (WebSocket?)
❌ 错误边界和降级方案不足
❌ 性能优化不足 (代码分割、懒加载)
```

**真实场景问题:**

```
场景 1: 考试中网络抖动
- 学生作答30分钟后,网络断开10秒
- 问题: 
  × 答案是否丢失?
  × 重连后如何同步?
  × 倒计时是否继续?
  × 如何提示学生?

场景 2: 考试倒计时不准确
- 学生浏览器时间快了5分钟
- 或学生打开开发者工具修改倒计时
- 问题:
  × 服务端如何强制截止?
  × 超时后的提交如何处理?

场景 3: 多选题冲突
- 学生在手机和电脑同时答题
- 两个设备选择了不同答案
- 问题:
  × 哪个答案生效?
  × 如何合并冲突?
  
场景 4: 文件上传失败
- 学生上传50MB的编程作业
- 上传到48MB时网络断开
- 问题:
  × 是否需要重新上传全部?
  × 有断点续传吗?
```

#### 修复方案

**前端架构重构:**

```
┌────────────────── 前端架构 ──────────────────┐
│                                              │
│  ┌─────────────────────────────────────┐    │
│  │         Vue 3 Components            │    │
│  │  ┌──────────┐  ┌──────────┐        │    │
│  │  │ExamPage  │  │AnswerCard│        │    │
│  │  └────┬─────┘  └────┬─────┘        │    │
│  └───────┼──────────────┼──────────────┘    │
│          │              │                    │
│  ┌───────▼──────────────▼──────────────┐    │
│  │      Pinia Store (状态管理)         │    │
│  │  ┌─────────┐  ┌──────────┐         │    │
│  │  │ExamStore│  │AnswerStore│        │    │
│  │  │·examInfo│  │·answers   │        │    │
│  │  │·timeLeft│  │·lastSave  │        │    │
│  │  └────┬────┘  └────┬──────┘        │    │
│  └───────┼─────────────┼───────────────┘    │
│          │             │                     │
│  ┌───────▼─────────────▼───────────────┐    │
│  │       API Service Layer             │    │
│  │  ┌────────────┐  ┌────────────┐    │    │
│  │  │ExamAPI     │  │RetryLogic  │    │    │
│  │  │·submit     │  │·backoff    │    │    │
│  │  │·autoSave   │  │·deduplicate│    │    │
│  │  └──────┬─────┘  └─────┬──────┘    │    │
│  └─────────┼────────────────┼──────────┘    │
│            │                │                │
│  ┌─────────▼────────────────▼──────────┐    │
│  │      Network Layer                  │    │
│  │  ┌──────────┐  ┌──────────────┐    │    │
│  │  │Axios     │  │OfflineQueue  │    │    │
│  │  │·intercept│  │·persistence  │    │    │
│  │  └────┬─────┘  └──────┬───────┘    │    │
│  └───────┼────────────────┼────────────┘    │
│          │                │                  │
│  ┌───────▼────────────────▼────────────┐    │
│  │   Persistence Layer                 │    │
│  │  ┌───────────┐  ┌────────────┐     │    │
│  │  │IndexedDB  │  │LocalStorage│     │    │
│  │  │·answers   │  │·examState  │     │    │
│  │  └───────────┘  └────────────┘     │    │
│  └─────────────────────────────────────┘    │
│                                              │
│  ┌─────────────────────────────────────┐    │
│  │   Service Worker (PWA)              │    │
│  │   · 离线缓存静态资源                 │    │
│  │   · 答案离线队列                     │    │
│  │   · 后台同步                         │    │
│  └─────────────────────────────────────┘    │
│                                              │
└──────────────────────────────────────────────┘
```

**核心问题修复:**

##### 4.1 考试状态管理 (Pinia Store)

```typescript
// stores/examStore.ts
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export const useExamStore = defineStore('exam', () => {
  // 状态
  const examId = ref<string>('')
  const examInfo = ref<ExamInfo | null>(null)
  const serverStartTime = ref<number>(0)  // 服务端返回的开始时间戳
  const serverDeadline = ref<number>(0)   // 服务端截止时间戳
  const localStartTime = ref<number>(0)   // 本地记录的开始时间
  const isSubmitting = ref(false)
  const networkStatus = ref<'online' | 'offline'>('online')
  
  // 计算剩余时间 (基于服务端时间)
  const timeRemaining = computed(() => {
    const now = Date.now()
    const elapsed = now - localStartTime.value
    const serverNow = serverStartTime.value + elapsed
    return Math.max(0, serverDeadline.value - serverNow)
  })
  
  // 是否超时 (服务端时间)
  const isTimeout = computed(() => timeRemaining.value <= 0)
  
  // Actions
  async function startExam(id: string) {
    try {
      const response = await examAPI.start(id)
      
      examId.value = id
      examInfo.value = response.examInfo
      serverStartTime.value = response.serverTime  // 服务端时间戳
      serverDeadline.value = response.deadline      // 服务端截止时间
      localStartTime.value = Date.now()             // 本地时间戳
      
      // 启动定时检查
      startTimeCheck()
      
    } catch (error) {
      console.error('Start exam failed:', error)
      throw error
    }
  }
  
  // 定期与服务端同步时间 (每30秒)
  function startTimeCheck() {
    setInterval(async () => {
      try {
        const serverTime = await examAPI.getServerTime(examId.value)
        
        // 检测本地时间是否被篡改
        const expectedServerTime = serverStartTime.value + (Date.now() - localStartTime.value)
        const timeDiff = Math.abs(serverTime - expectedServerTime)
        
        if (timeDiff > 60000) {  // 超过1分钟差异
          console.warn('Time manipulation detected, syncing with server')
          // 重新校准
          serverStartTime.value = serverTime
          localStartTime.value = Date.now()
        }
        
      } catch (error) {
        console.error('Time sync failed:', error)
      }
    }, 30000)
  }
  
  async function submitExam(force = false) {
    if (isSubmitting.value) return  // 防止重复提交
    
    isSubmitting.value = true
    
    try {
      // 收集所有答案
      const answers = useAnswerStore().getAllAnswers()
      
      // 提交到服务端 (带幂等键)
      const idempotencyKey = `${examId.value}-${Date.now()}`
      const result = await examAPI.submit(examId.value, answers, {
        idempotencyKey,
        serverTime: serverStartTime.value + (Date.now() - localStartTime.value),
        force  // 是否强制提交 (超时后)
      })
      
      // 清理本地缓存
      useAnswerStore().clearLocal()
      
      return result
      
    } finally {
      isSubmitting.value = false
    }
  }
  
  return {
    examId,
    examInfo,
    timeRemaining,
    isTimeout,
    isSubmitting,
    networkStatus,
    startExam,
    submitExam
  }
})
```

```typescript
// stores/answerStore.ts
import { defineStore } from 'pinia'
import { ref } from 'vue'
import { debounce } from 'lodash-es'
import { openDB, DBSchema, IDBPDatabase } from 'idb'

interface AnswersDB extends DBSchema {
  answers: {
    key: string  // questionId
    value: {
      questionId: string
      answer: any
      updatedAt: number
      synced: boolean
    }
  }
}

export const useAnswerStore = defineStore('answer', () => {
  const answers = ref<Map<string, any>>(new Map())
  const lastSaveTime = ref<number>(0)
  const isSaving = ref(false)
  const saveQueue = ref<string[]>([])  // 待保存的题目ID
  
  let db: IDBPDatabase<AnswersDB> | null = null
  
  // 初始化 IndexedDB
  async function initDB() {
    db = await openDB<AnswersDB>('exam-answers', 1, {
      upgrade(db) {
        db.createObjectStore('answers', { keyPath: 'questionId' })
      }
    })
    
    // 从 IndexedDB 恢复未同步的答案
    await restoreFromLocal()
  }
  
  // 从本地恢复答案
  async function restoreFromLocal() {
    if (!db) return
    
    const tx = db.transaction('answers', 'readonly')
    const store = tx.objectStore('answers')
    const allAnswers = await store.getAll()
    
    for (const item of allAnswers) {
      answers.value.set(item.questionId, item.answer)
      
      if (!item.synced) {
        saveQueue.value.push(item.questionId)
      }
    }
    
    console.log(`Restored ${allAnswers.length} answers from local storage`)
    
    // 如果有未同步的答案，尝试同步
    if (saveQueue.value.length > 0) {
      await syncToServer()
    }
  }
  
  // 更新答案 (立即保存到 IndexedDB + 防抖保存到服务器)
  async function updateAnswer(questionId: string, answer: any) {
    // 更新内存
    answers.value.set(questionId, answer)
    
    // 立即保存到 IndexedDB (离线也能保存)
    await saveToLocal(questionId, answer, false)
    
    // 加入保存队列
    if (!saveQueue.value.includes(questionId)) {
      saveQueue.value.push(questionId)
    }
    
    // 防抖保存到服务器 (500ms)
    debouncedSyncToServer()
  }
  
  // 保存到本地 IndexedDB
  async function saveToLocal(questionId: string, answer: any, synced: boolean) {
    if (!db) return
    
    const tx = db.transaction('answers', 'readwrite')
    await tx.store.put({
      questionId,
      answer,
      updatedAt: Date.now(),
      synced
    })
    await tx.done
  }
  
  // 同步到服务器 (带重试)
  async function syncToServer(retryCount = 0): Promise<boolean> {
    if (saveQueue.value.length === 0) return true
    if (isSaving.value) return false  // 正在保存中
    
    const examStore = useExamStore()
    if (examStore.networkStatus === 'offline') {
      console.log('Offline, skipping sync')
      return false
    }
    
    isSaving.value = true
    
    try {
      // 收集待保存的答案
      const toSave = saveQueue.value.map(qid => ({
        questionId: qid,
        answer: answers.value.get(qid)
      }))
      
      // 调用 API
      await examAPI.saveAnswers(examStore.examId, toSave)
      
      // 标记为已同步
      for (const qid of saveQueue.value) {
        await saveToLocal(qid, answers.value.get(qid), true)
      }
      
      saveQueue.value = []
      lastSaveTime.value = Date.now()
      
      return true
      
    } catch (error) {
      console.error('Save answers failed:', error)
      
      // 重试逻辑 (指数退避)
      if (retryCount < 3) {
        const delay = Math.pow(2, retryCount) * 1000  // 1s, 2s, 4s
        console.log(`Retrying in ${delay}ms...`)
        
        await new Promise(resolve => setTimeout(resolve, delay))
        return syncToServer(retryCount + 1)
      }
      
      return false
      
    } finally {
      isSaving.value = false
    }
  }
  
  // 防抖版同步 (500ms 内的多次更新合并为一次保存)
  const debouncedSyncToServer = debounce(syncToServer, 500, {
    maxWait: 2000  // 最多等待2秒就必须保存
  })
  
  // 手动保存 (立即执行)
  async function manualSave() {
    debouncedSyncToServer.cancel()  // 取消防抖
    return await syncToServer()
  }
  
  // 获取所有答案
  function getAllAnswers() {
    return Array.from(answers.value.entries()).map(([questionId, answer]) => ({
      questionId,
      answer
    }))
  }
  
  // 清理本地缓存 (交卷后)
  async function clearLocal() {
    if (!db) return
    
    const tx = db.transaction('answers', 'readwrite')
    await tx.store.clear()
    await tx.done
    
    answers.value.clear()
    saveQueue.value = []
  }
  
  // 初始化
  initDB()
  
  return {
    answers,
    lastSaveTime,
    isSaving,
    saveQueue,
    updateAnswer,
    manualSave,
    syncToServer,
    getAllAnswers,
    clearLocal
  }
})
```

##### 4.2 网络状态监控和离线处理

```typescript
// composables/useNetworkStatus.ts
import { ref, onMounted, onUnmounted } from 'vue'
import { useExamStore } from '@/stores/examStore'
import { useAnswerStore } from '@/stores/answerStore'

export function useNetworkStatus() {
  const isOnline = ref(navigator.onLine)
  const reconnecting = ref(false)
  
  const examStore = useExamStore()
  const answerStore = useAnswerStore()
  
  function handleOnline() {
    console.log('Network online')
    isOnline.value = true
    examStore.networkStatus = 'online'
    
    // 重连后同步未保存的答案
    reconnecting.value = true
    answerStore.syncToServer().finally(() => {
      reconnecting.value = false
    })
    
    // 显示通知
    showToast('网络已恢复，正在同步答案...', 'success')
  }
  
  function handleOffline() {
    console.log('Network offline')
    isOnline.value = false
    examStore.networkStatus = 'offline'
    
    // 显示警告
    showToast('网络已断开，答案将保存在本地，恢复后自动同步', 'warning', 5000)
  }
  
  onMounted(() => {
    window.addEventListener('online', handleOnline)
    window.addEventListener('offline', handleOffline)
  })
  
  onUnmounted(() => {
    window.removeEventListener('online', handleOnline)
    window.removeEventListener('offline', handleOffline)
  })
  
  return {
    isOnline,
    reconnecting
  }
}
```

```typescript
// utils/apiClient.ts
import axios, { AxiosError } from 'axios'
import { useExamStore } from '@/stores/examStore'

const apiClient = axios.create({
  baseURL: '/api/v1',
  timeout: 30000
})

// 请求拦截器
apiClient.interceptors.request.use(
  config => {
    // 添加认证 token
    const token = localStorage.getItem('auth_token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    
    // 添加请求 ID (用于追踪)
    config.headers['X-Request-ID'] = generateRequestId()
    
    return config
  },
  error => Promise.reject(error)
)

// 响应拦截器
apiClient.interceptors.response.use(
  response => response,
  async (error: AxiosError) => {
    const config = error.config
    
    // 网络错误 - 重试
    if (!error.response) {
      console.error('Network error:', error.message)
      
      // 自动重试 (最多3次)
      const retryCount = (config as any).__retryCount || 0
      if (retryCount < 3) {
        (config as any).__retryCount = retryCount + 1
        
        // 指数退避
        const delay = Math.pow(2, retryCount) * 1000
        await new Promise(resolve => setTimeout(resolve, delay))
        
        return apiClient.request(config!)
      }
      
      // 重试失败，标记为离线
      useExamStore().networkStatus = 'offline'
      showToast('网络连接失败，请检查网络', 'error')
      
      return Promise.reject(error)
    }
    
    // 401 未授权 - 跳转登录
    if (error.response.status === 401) {
      localStorage.removeItem('auth_token')
      window.location.href = '/login'
      return Promise.reject(error)
    }
    
    // 403 权限不足
    if (error.response.status === 403) {
      showToast('权限不足', 'error')
      return Promise.reject(error)
    }
    
    // 409 冲突 (幂等键重复)
    if (error.response.status === 409) {
      console.warn('Idempotent key conflict (duplicate submission)')
      // 不报错，视为成功
      return { data: error.response.data }
    }
    
    // 500 服务器错误
    if (error.response.status >= 500) {
      showToast('服务器错误，请稍后重试', 'error')
      return Promise.reject(error)
    }
    
    return Promise.reject(error)
  }
)

// 生成请求 ID
function generateRequestId(): string {
  return `${Date.now()}-${Math.random().toString(36).substr(2, 9)}`
}

export default apiClient
```

##### 4.3 文件上传 (分片 + 断点续传)

```typescript
// utils/uploadManager.ts
import axios from 'axios'
import SparkMD5 from 'spark-md5'

interface UploadOptions {
  file: File
  onProgress?: (percent: number) => void
  onSuccess?: (fileUrl: string) => void
  onError?: (error: Error) => void
}

const CHUNK_SIZE = 2 * 1024 * 1024  // 2MB per chunk

export class UploadManager {
  private file: File
  private fileHash: string = ''
  private chunks: Blob[] = []
  private uploadedChunks: Set<number> = new Set()
  private onProgress?: (percent: number) => void
  private onSuccess?: (fileUrl: string) => void
  private onError?: (error: Error) => void
  
  constructor(options: UploadOptions) {
    this.file = options.file
    this.onProgress = options.onProgress
    this.onSuccess = options.onSuccess
    this.onError = options.onError
  }
  
  // 计算文件 hash (用于断点续传)
  async calculateHash(): Promise<string> {
    return new Promise((resolve, reject) => {
      const spark = new SparkMD5.ArrayBuffer()
      const fileReader = new FileReader()
      
      fileReader.onload = (e) => {
        spark.append(e.target!.result as ArrayBuffer)
        this.fileHash = spark.end()
        resolve(this.fileHash)
      }
      
      fileReader.onerror = reject
      fileReader.readAsArrayBuffer(this.file)
    })
  }
  
  // 分片
  createChunks() {
    const count = Math.ceil(this.file.size / CHUNK_SIZE)
    for (let i = 0; i < count; i++) {
      const start = i * CHUNK_SIZE
      const end = Math.min(start + CHUNK_SIZE, this.file.size)
      this.chunks.push(this.file.slice(start, end))
    }
  }
  
  // 检查已上传的分片 (断点续传)
  async checkUploadedChunks(): Promise<void> {
    try {
      const response = await axios.get('/api/v1/campus/files/check-chunks', {
        params: {
          fileHash: this.fileHash,
          totalChunks: this.chunks.length
        }
      })
      
      this.uploadedChunks = new Set(response.data.uploadedChunks)
      
      console.log(`Resume upload: ${this.uploadedChunks.size}/${this.chunks.length} chunks already uploaded`)
      
    } catch (error) {
      console.warn('Check uploaded chunks failed, starting from scratch')
      this.uploadedChunks.clear()
    }
  }
  
  // 上传单个分片
  async uploadChunk(index: number): Promise<void> {
    if (this.uploadedChunks.has(index)) {
      return  // 已上传，跳过
    }
    
    const formData = new FormData()
    formData.append('file', this.chunks[index])
    formData.append('fileHash', this.fileHash)
    formData.append('chunkIndex', index.toString())
    formData.append('totalChunks', this.chunks.length.toString())
    formData.append('fileName', this.file.name)
    
    try {
      await axios.post('/api/v1/campus/files/upload-chunk', formData, {
        headers: { 'Content-Type': 'multipart/form-data' },
        timeout: 60000  // 60秒超时
      })
      
      this.uploadedChunks.add(index)
      
      // 保存进度到 localStorage (断点续传)
      this.saveProgress()
      
      // 更新进度
      const percent = Math.round((this.uploadedChunks.size / this.chunks.length) * 100)
      this.onProgress?.(percent)
      
    } catch (error) {
      console.error(`Upload chunk ${index} failed:`, error)
      throw error
    }
  }
  
  // 保存上传进度
  saveProgress() {
    const progress = {
      fileHash: this.fileHash,
      fileName: this.file.name,
      fileSize: this.file.size,
      uploadedChunks: Array.from(this.uploadedChunks),
      totalChunks: this.chunks.length
    }
    localStorage.setItem(`upload_${this.fileHash}`, JSON.stringify(progress))
  }
  
  // 恢复上传进度
  static restoreProgress(fileHash: string): any | null {
    const saved = localStorage.getItem(`upload_${fileHash}`)
    return saved ? JSON.parse(saved) : null
  }
  
  // 合并分片
  async mergeChunks(): Promise<string> {
    try {
      const response = await axios.post('/api/v1/campus/files/merge-chunks', {
        fileHash: this.fileHash,
        fileName: this.file.name,
        totalChunks: this.chunks.length
      })
      
      // 清理进度
      localStorage.removeItem(`upload_${this.fileHash}`)
      
      return response.data.fileUrl
      
    } catch (error) {
      console.error('Merge chunks failed:', error)
      throw error
    }
  }
  
  // 执行上传
  async upload(): Promise<void> {
    try {
      // 1. 计算文件 hash
      this.onProgress?.(0)
      await this.calculateHash()
      
      // 2. 分片
      this.createChunks()
      
      // 3. 检查已上传的分片
      await this.checkUploadedChunks()
      
      // 4. 并发上传分片 (同时上传3个)
      const concurrency = 3
      for (let i = 0; i < this.chunks.length; i += concurrency) {
        const batch = []
        for (let j = 0; j < concurrency && i + j < this.chunks.length; j++) {
          batch.push(this.uploadChunk(i + j))
        }
        await Promise.all(batch)
      }
      
      // 5. 合并分片
      this.onProgress?.(99)
      const fileUrl = await this.mergeChunks()
      
      this.onProgress?.(100)
      this.onSuccess?.(fileUrl)
      
    } catch (error) {
      this.onError?.(error as Error)
    }
  }
}

// 使用示例
export async function uploadFile(file: File, onProgress?: (percent: number) => void): Promise<string> {
  return new Promise((resolve, reject) => {
    const manager = new UploadManager({
      file,
      onProgress,
      onSuccess: resolve,
      onError: reject
    })
    
    manager.upload()
  })
}
```

##### 4.4 Service Worker (PWA 离线支持)

```typescript
// public/service-worker.js
const CACHE_NAME = 'knoworder-campus-v1'
const OFFLINE_CACHE_NAME = 'knoworder-offline-v1'

// 需要缓存的静态资源
const STATIC_ASSETS = [
  '/',
  '/platform/campus',
  '/assets/app.js',
  '/assets/app.css',
  '/assets/vendor.js',
  '/assets/logo.png'
]

// 安装 Service Worker
self.addEventListener('install', (event) => {
  console.log('Service Worker installing...')
  
  event.waitUntil(
    caches.open(CACHE_NAME).then((cache) => {
      return cache.addAll(STATIC_ASSETS)
    })
  )
  
  self.skipWaiting()
})

// 激活 Service Worker
self.addEventListener('activate', (event) => {
  console.log('Service Worker activating...')
  
  event.waitUntil(
    caches.keys().then((cacheNames) => {
      return Promise.all(
        cacheNames.map((cacheName) => {
          if (cacheName !== CACHE_NAME && cacheName !== OFFLINE_CACHE_NAME) {
            console.log('Deleting old cache:', cacheName)
            return caches.delete(cacheName)
          }
        })
      )
    })
  )
  
  self.clients.claim()
})

// 拦截网络请求
self.addEventListener('fetch', (event) => {
  const { request } = event
  const url = new URL(request.url)
  
  // API 请求: 网络优先，失败则排队
  if (url.pathname.startsWith('/api/')) {
    event.respondWith(
      fetch(request)
        .then((response) => {
          // 保存答案的请求成功，清理离线队列
          if (url.pathname.includes('/save-answers')) {
            clearOfflineQueue()
          }
          return response
        })
        .catch((error) => {
          console.error('API request failed:', error)
          
          // 保存答案的请求失败，加入离线队列
          if (url.pathname.includes('/save-answers') && request.method === 'POST') {
            return queueOfflineRequest(request)
          }
          
          // 其他 API 请求失败，返回错误
          return new Response(
            JSON.stringify({ error: 'Network unavailable' }),
            {
              status: 503,
              headers: { 'Content-Type': 'application/json' }
            }
          )
        })
    )
    return
  }
  
  // 静态资源: 缓存优先
  event.respondWith(
    caches.match(request).then((cachedResponse) => {
      if (cachedResponse) {
        return cachedResponse
      }
      
      return fetch(request).then((response) => {
        // 缓存新的静态资源
        if (request.method === 'GET' && response.status === 200) {
          const responseToCache = response.clone()
          caches.open(CACHE_NAME).then((cache) => {
            cache.put(request, responseToCache)
          })
        }
        return response
      })
    })
  )
})

// 离线请求队列
async function queueOfflineRequest(request) {
  const cache = await caches.open(OFFLINE_CACHE_NAME)
  
  // 读取请求体
  const body = await request.clone().text()
  
  // 保存到缓存
  const queueItem = {
    url: request.url,
    method: request.method,
    headers: Object.fromEntries(request.headers.entries()),
    body: body,
    timestamp: Date.now()
  }
  
  await cache.put(
    new Request(`offline-queue-${Date.now()}`),
    new Response(JSON.stringify(queueItem))
  )
  
  console.log('Queued offline request:', queueItem)
  
  // 返回"已排队"响应
  return new Response(
    JSON.stringify({ queued: true, message: '答案已保存到本地，网络恢复后自动同步' }),
    {
      status: 202,
      headers: { 'Content-Type': 'application/json' }
    }
  )
}

// 清理离线队列
async function clearOfflineQueue() {
  const cache = await caches.open(OFFLINE_CACHE_NAME)
  const requests = await cache.keys()
  
  for (const request of requests) {
    await cache.delete(request)
  }
  
  console.log('Offline queue cleared')
}

// 后台同步 (网络恢复时自动重试)
self.addEventListener('sync', (event) => {
  if (event.tag === 'sync-answers') {
    event.waitUntil(syncOfflineQueue())
  }
})

async function syncOfflineQueue() {
  const cache = await caches.open(OFFLINE_CACHE_NAME)
  const requests = await cache.keys()
  
  for (const request of requests) {
    try {
      const response = await cache.match(request)
      const queueItem = await response.json()
      
      // 重新发送请求
      await fetch(queueItem.url, {
        method: queueItem.method,
        headers: queueItem.headers,
        body: queueItem.body
      })
      
      // 成功后删除
      await cache.delete(request)
      console.log('Synced offline request:', queueItem)
      
    } catch (error) {
      console.error('Failed to sync offline request:', error)
      // 保留在队列中，下次继续重试
    }
  }
}
```

```typescript
// 注册 Service Worker (在 main.ts)
if ('serviceWorker' in navigator) {
  window.addEventListener('load', () => {
    navigator.serviceWorker
      .register('/service-worker.js')
      .then((registration) => {
        console.log('Service Worker registered:', registration.scope)
        
        // 监听更新
        registration.addEventListener('updatefound', () => {
          const newWorker = registration.installing
          newWorker?.addEventListener('statechange', () => {
            if (newWorker.state === 'installed' && navigator.serviceWorker.controller) {
              // 有新版本，提示用户刷新
              showToast('发现新版本，请刷新页面', 'info', 0, {
                action: {
                  text: '刷新',
                  onClick: () => window.location.reload()
                }
              })
            }
          })
        })
      })
      .catch((error) => {
        console.error('Service Worker registration failed:', error)
      })
  })
}
```

##### 4.5 实时通信 (WebSocket 考试状态同步)

```typescript
// utils/examWebSocket.ts
import { useExamStore } from '@/stores/examStore'
import { useAnswerStore } from '@/stores/answerStore'

class ExamWebSocket {
  private ws: WebSocket | null = null
  private examId: string = ''
  private reconnectAttempts = 0
  private maxReconnectAttempts = 5
  private reconnectDelay = 1000
  private heartbeatInterval: number | null = null
  
  connect(examId: string) {
    this.examId = examId
    
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const wsUrl = `${protocol}//${window.location.host}/api/v1/campus/exam/${examId}/ws`
    
    this.ws = new WebSocket(wsUrl)
    
    this.ws.onopen = () => {
      console.log('WebSocket connected')
      this.reconnectAttempts = 0
      this.startHeartbeat()
    }
    
    this.ws.onmessage = (event) => {
      const message = JSON.parse(event.data)
      this.handleMessage(message)
    }
    
    this.ws.onerror = (error) => {
      console.error('WebSocket error:', error)
    }
    
    this.ws.onclose = () => {
      console.log('WebSocket closed')
      this.stopHeartbeat()
      this.reconnect()
    }
  }
  
  handleMessage(message: any) {
    const examStore = useExamStore()
    
    switch (message.type) {
      case 'TIME_SYNC':
        // 服务端时间同步
        examStore.serverStartTime = message.serverTime
        break
        
      case 'EXAM_END':
        // 考试强制结束
        showToast('考试时间已到，系统将自动交卷', 'warning', 5000)
        setTimeout(() => {
          examStore.submitExam(true)  // 强制交卷
        }, 5000)
        break
        
      case 'FORCE_REFRESH':
        // 教师强制刷新 (试卷更新)
        showToast('试卷已更新，页面将刷新', 'info', 3000)
        setTimeout(() => {
          window.location.reload()
        }, 3000)
        break
        
      case 'ANSWER_CONFLICT':
        // 答案冲突 (多设备同时作答)
        showToast(
          '检测到其他设备正在答题，请确保只在一个设备上作答',
          'error',
          10000
        )
        break
        
      default:
        console.warn('Unknown WebSocket message type:', message.type)
    }
  }
  
  startHeartbeat() {
    this.heartbeatInterval = window.setInterval(() => {
      if (this.ws?.readyState === WebSocket.OPEN) {
        this.ws.send(JSON.stringify({ type: 'PING' }))
      }
    }, 30000)  // 每30秒一次心跳
  }
  
  stopHeartbeat() {
    if (this.heartbeatInterval) {
      clearInterval(this.heartbeatInterval)
      this.heartbeatInterval = null
    }
  }
  
  reconnect() {
    if (this.reconnectAttempts >= this.maxReconnectAttempts) {
      console.error('Max reconnect attempts reached')
      showToast('实时连接断开，请刷新页面', 'error')
      return
    }
    
    this.reconnectAttempts++
    const delay = this.reconnectDelay * Math.pow(2, this.reconnectAttempts - 1)
    
    console.log(`Reconnecting in ${delay}ms (attempt ${this.reconnectAttempts})`)
    
    setTimeout(() => {
      this.connect(this.examId)
    }, delay)
  }
  
  disconnect() {
    this.stopHeartbeat()
    if (this.ws) {
      this.ws.close()
      this.ws = null
    }
  }
}

export const examWebSocket = new ExamWebSocket()
```

##### 4.6 错误边界和降级方案

```vue
<!-- components/ErrorBoundary.vue -->
<template>
  <div v-if="hasError" class="error-boundary">
    <div class="error-content">
      <h2>😔 页面出错了</h2>
      <p>{{ errorMessage }}</p>
      
      <div class="error-actions">
        <button @click="reload">刷新页面</button>
        <button @click="reportError">报告问题</button>
      </div>
      
      <details v-if="isDev">
        <summary>错误详情 (仅开发环境)</summary>
        <pre>{{ errorStack }}</pre>
      </details>
    </div>
  </div>
  
  <slot v-else />
</template>

<script setup lang="ts">
import { ref, onErrorCaptured } from 'vue'

const hasError = ref(false)
const errorMessage = ref('')
const errorStack = ref('')
const isDev = import.meta.env.DEV

onErrorCaptured((error, instance, info) => {
  console.error('Error boundary caught:', error)
  
  hasError.value = true
  errorMessage.value = error.message || '未知错误'
  errorStack.value = error.stack || ''
  
  // 上报错误
  reportErrorToServer({
    message: error.message,
    stack: error.stack,
    componentName: instance?.$options.name,
    info
  })
  
  // 阻止错误继续传播
  return false
})

function reload() {
  window.location.reload()
}

function reportError() {
  // 打开反馈表单
  window.open('/feedback?type=error', '_blank')
}

async function reportErrorToServer(error: any) {
  try {
    await fetch('/api/v1/campus/errors/report', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        ...error,
        userAgent: navigator.userAgent,
        url: window.location.href,
        timestamp: Date.now()
      })
    })
  } catch (e) {
    console.error('Failed to report error:', e)
  }
}
</script>
```

```typescript
// 全局错误处理 (在 main.ts)
import { createApp } from 'vue'

const app = createApp(App)

// Vue 错误处理
app.config.errorHandler = (error, instance, info) => {
  console.error('Vue error:', error)
  
  // 关键错误: 考试相关
  if (info.includes('exam') || info.includes('answer')) {
    showToast('答题过程中出现错误，答案已自动保存', 'error', 10000)
    
    // 触发手动保存
    useAnswerStore().manualSave()
  }
  
  // 上报错误
  reportErrorToMonitoring(error, info)
}

// 未捕获的 Promise 拒绝
window.addEventListener('unhandledrejection', (event) => {
  console.error('Unhandled promise rejection:', event.reason)
  
  // 阻止默认行为 (控制台红色错误)
  event.preventDefault()
  
  // 上报
  reportErrorToMonitoring(event.reason, 'unhandledRejection')
})

// 全局错误
window.addEventListener('error', (event) => {
  console.error('Global error:', event.error)
  
  // 资源加载错误
  if (event.target !== window) {
    console.error('Resource load error:', event.target)
  }
  
  reportErrorToMonitoring(event.error, 'globalError')
})

function reportErrorToMonitoring(error: any, context: string) {
  // 发送到监控系统
  if (window.fetch) {
    fetch('/api/v1/monitoring/errors', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        message: error?.message || String(error),
        stack: error?.stack,
        context,
        userAgent: navigator.userAgent,
        url: window.location.href,
        timestamp: Date.now()
      })
    }).catch(() => {
      // 静默失败
    })
  }
}
```

##### 4.7 性能优化

```typescript
// vite.config.ts
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { visualizer } from 'rollup-plugin-visualizer'

export default defineConfig({
  plugins: [
    vue(),
    visualizer({
      filename: 'dist/stats.html',
      open: true
    })
  ],
  
  build: {
    // 代码分割
    rollupOptions: {
      output: {
        manualChunks: {
          // 第三方库单独打包
          'vue-vendor': ['vue', 'vue-router', 'pinia'],
          'ui-vendor': ['element-plus'],
          'utils': ['lodash-es', 'dayjs', 'axios']
        }
      }
    },
    
    // 压缩
    minify: 'terser',
    terserOptions: {
      compress: {
        drop_console: true,  // 生产环境移除 console
        drop_debugger: true
      }
    },
    
    // 警告大小
    chunkSizeWarningLimit: 1000  // KB
  },
  
  // 优化
  optimizeDeps: {
    include: ['vue', 'vue-router', 'pinia', 'axios']
  }
})
```

```vue
<!-- 路由懒加载 -->
<script setup lang="ts">
import { defineAsyncComponent } from 'vue'

// 懒加载组件
const ExamPage = defineAsyncComponent(() =>
  import('./pages/ExamPage.vue')
)

const ExamResults = defineAsyncComponent(() =>
  import('./pages/ExamResults.vue')
)
</script>
```

```typescript
// router/index.ts
import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/platform/campus/exam/:id',
      name: 'Exam',
      // 路由级代码分割
      component: () => import('@/pages/ExamPage.vue'),
      meta: { requiresAuth: true }
    },
    {
      path: '/platform/campus/results/:id',
      name: 'ExamResults',
      component: () => import('@/pages/ExamResults.vue'),
      meta: { requiresAuth: true }
    }
  ]
})

// 路由守卫 - 预加载下一个页面
router.beforeEach((to, from, next) => {
  // 预加载考试页面 (用户在首页时)
  if (from.name === 'Home' && to.name === 'Exam') {
    // 预加载组件
    const component = to.matched[0]?.components?.default
    if (component && typeof component === 'function') {
      component()  // 触发懒加载
    }
  }
  
  next()
})

export default router
```

**验收标准:**

```yaml
frontend_acceptance:
  
  state_management:
    - name: "答案自动保存"
      test: "填写答案后500ms内保存到 IndexedDB"
      expect: "IndexedDB 中有数据"
      
    - name: "网络断线恢复"
      test: "断网10秒后恢复"
      expect: "自动同步未保存的答案,无数据丢失"
      
    - name: "防止重复提交"
      test: "快速点击交卷按钮5次"
      expect: "只提交一次,其他请求被忽略"
  
  time_control:
    - name: "服务端时间控制"
      test: "修改浏览器时间快10分钟"
      expect: "倒计时不受影响,服务端准确截止"
      
    - name: "超时自动交卷"
      test: "时间到后不点交卷"
      expect: "5秒后自动提交最后保存的答案"
  
  file_upload:
    - name: "分片上传"
      test: "上传50MB文件"
      expect: "分25个分片上传,显示进度"
      
    - name: "断点续传"
      test: "上传到50%时断网,恢复后继续"
      expect: "从51%继续,不重新上传"
  
  offline_support:
    - name: "Service Worker 缓存"
      test: "断网后访问考试页面"
      expect: "页面正常显示,提示离线模式"
      
    - name: "离线答题"
      test: "断网状态下答题"
      expect: "答案保存到本地,网络恢复后自动同步"
  
  performance:
    - name: "首屏加载时间"
      test: "清空缓存后访问"
      expect: "< 2秒 (3G 网络)"
      
    - name: "答题流畅度"
      test: "快速切换题目"
      expect: "无卡顿,< 100ms 响应"
      
    - name: "Bundle 大小"
      test: "npm run build"
      expect: "主包 < 500KB (gzip)"
```

**工作量估算:** 2 周 (2人)
- 第1-3天: 状态管理重构 (Pinia stores)
- 第4-5天: 网络层优化 (重试、离线处理)
- 第6-7天: 文件上传 (分片、断点续传)
- 第8-9天: Service Worker 和 PWA
- 第10-11天: WebSocket 实时通信
- 第12-14天: 错误处理和性能优化

---

### 问题 5: AI 检索与课程权限未打通

**风险等级:** 🔴 Critical  
**影响范围:** 核心功能、用户体验  
**当前状态:** 已识别但未实现

#### 问题描述

```
文档明确提到:
"新增校园库暂未接入旧版 AI 对话检索,
避免让拥有所有资料的服务账号进入无限制 Agent"

这导致:
❌ 学生无法用 AI 搜索课程资料 (核心卖点!)
❌ 教师 AI 出题无法引用课程库知识点
❌ 错题巩固练习如何生成"基于课程内容"的新题?
```

**架构安全漏洞:**

```
当前错误架构:
服务账号 (service@internal)
  ├─ 拥有所有课程库的读写权限
  └─ 被用于 AI 检索
      └─ 学生 A 请求 → 使用 service账号检索
          └─ 返回所有课程内容 (包括学生 A 没权限的!)
          
结果: 权限绕过!
```

#### 修复方案

**正确的权限架构:**

```
┌──────────────── 安全的 AI 检索架构 ─────────────────┐
│                                                     │
│  学生请求: "解释一下操作系统中的进程调度"             │
│      ↓                                              │
│  ┌─────────────────────────────────────────┐       │
│  │  Campus API (/api/v1/campus/ai/query)  │       │
│  │  - 验证 JWT token                       │       │
│  │  - 提取 user_id                         │       │
│  └──────────┬──────────────────────────────┘       │
│             ↓                                       │
│  ┌─────────────────────────────────────────┐       │
│  │  Permission Service                     │       │
│  │  查询 user_id 的课程权限:                │       │
│  │  SELECT course_id                       │       │
│  │  FROM course_members                    │       │
│  │  WHERE user_id = ? AND status = 'active'│       │
│  │                                         │       │
│  │  结果: [course_1, course_3, course_5]   │       │
│  └──────────┬──────────────────────────────┘       │
│             ↓                                       │
│  ┌─────────────────────────────────────────┐       │
│  │  Knowledge Space Mapper                 │       │
│  │  查询课程对应的知识空间:                 │       │
│  │  SELECT knowledge_space_id              │       │
│  │  FROM course_knowledge_spaces           │       │
│  │  WHERE course_id IN (...)               │       │
│  │                                         │       │
│  │  结果: [ks_a, ks_c, ks_e]               │       │
│  └──────────┬──────────────────────────────┘       │
│             ↓                                       │
│  ┌─────────────────────────────────────────┐       │
│  │  AI Retrieval Service (受限)            │       │
│  │  - 创建临时检索上下文                    │       │
│  │  - 限制范围: space_id IN [ks_a,ks_c,ks_e]│       │
│  │  - 调用知识引擎 (带 scope 参数)          │       │
│  └──────────┬──────────────────────────────┘       │
│             ↓                                       │
│  ┌─────────────────────────────────────────┐       │
│  │  WeKnora Knowledge Engine               │       │
│  │  执行检索:                               │       │
│  │  WHERE space_id IN ('ks_a','ks_c','ks_e')│       │
│  │  AND content MATCH '进程调度'            │       │
│  │                                         │       │
│  │  返回: [{doc_id, space_id, snippet}]    │       │
│  └──────────┬──────────────────────────────┘       │
│             ↓                                       │
│  ┌─────────────────────────────────────────┐       │
│  │  Result Filter (二次校验)               │       │
│  │  for each result:                       │       │
│  │    if result.space_id NOT IN allowed:   │       │
│  │      drop result                        │       │
│  │                                         │       │
│  │  防止知识引擎 bug 导致越权               │       │
│  └──────────┬──────────────────────────────┘       │
│             ↓                                       │
│  ┌─────────────────────────────────────────┐       │
│  │  AI 生成回答                             │       │
│  │  - 基于检索结果                          │       │
│  │  - 附带引用链接                          │       │
│  └──────────┬──────────────────────────────┘       │
│             ↓                                       │
│  返回给学生                                         │
│                                                     │
└─────────────────────────────────────────────────────┘

关键安全点:
1. 每次请求重新计算用户权限 (不长期缓存)
2. 知识引擎查询带 space_id 过滤
3. 结果二次校验 (防御引擎 bug)
4. 审计日志记录所有 AI 检索请求
```

**代码实现:**

```go
// campus/internal/ai/retrieval_service.go
package ai

import (
    "context"
    "fmt"
)

type RetrievalService struct {
    permissionService *PermissionService
    knowledgeClient   *WeKnoraClient
    auditLogger       *AuditLogger
}

// QueryWithPermission 带权限控制的 AI 检索
func (s *RetrievalService) QueryWithPermission(
    ctx context.Context,
    userID string,
    query string,
) (*AIResponse, error) {
    
    // 1. 查询用户的课程权限
    courses, err := s.permissionService.GetUserCourses(ctx, userID)
    if err != nil {
        return nil, fmt.Errorf("get user courses: %w", err)
    }
    
    if len(courses) == 0 {
        return &AIResponse{
            Answer: "您还没有加入任何课程，无法搜索课程资料",
        }, nil
    }
    
    // 2. 获取这些课程的知识空间 ID
    spaceIDs := []string{}
    for _, course := range courses {
        if course.KnowledgeSpaceID != "" {
            spaceIDs = append(spaceIDs, course.KnowledgeSpaceID)
        }
    }
    
    // 3. 调用知识引擎 (带 scope 限制)
    searchResults, err := s.knowledgeClient.Search(ctx, &SearchRequest{
        Query:          query,
        SpaceIDs:       spaceIDs,  // 限制检索范围
        MaxResults:     10,
        IncludeSnippet: true,
    })
    if err != nil {
        return nil, fmt.Errorf("knowledge search: %w", err)
    }
    
    // 4. 二次校验 (防御引擎 bug)
    allowedSpaceMap := make(map[string]bool)
    for _, sid := range spaceIDs {
        allowedSpaceMap[sid] = true
    }
    
    filteredResults := []SearchResult{}
    for _, result := range searchResults {
        if allowedSpaceMap[result.SpaceID] {
            filteredResults = append(filteredResults, result)
        } else {
            // 检测到越权，记录告警
            s.auditLogger.Warn(ctx, "knowledge_engine_returned_unauthorized_result", map[string]interface{}{
                "user_id":    userID,
                "space_id":   result.SpaceID,
                "doc_id":     result.DocID,
                "query":      query,
            })
        }
    }
    
    // 5. 调用 AI 生成回答
    aiResponse, err := s.callAIModel(ctx, query, filteredResults)
    if err != nil {
        return nil, fmt.Errorf("call AI model: %w", err)
    }
    
    // 6. 审计日志
    s.auditLogger.Info(ctx, "ai_retrieval", map[string]interface{}{
        "user_id":        userID,
        "query":          query,
        "courses_count":  len(courses),
        "results_count":  len(filteredResults),
        "ai_model":       aiResponse.Model,
    })
    
    return aiResponse, nil
}

// GetUserCourses 获取用户有权限的课程
func (s *PermissionService) GetUserCourses(
    ctx context.Context,
    userID string,
) ([]*Course, error) {
    
    var courses []*Course
    
    err := s.db.WithContext(ctx).
        Select("courses.*").
        Joins("JOIN course_members ON courses.id = course_members.course_id").
        Where("course_members.user_id = ?", userID).
        Where("course_members.status = ?", "active").
        Where("course_members.role = ?", "student").  // 学生身份
        Find(&courses).Error
    
    if err != nil {
        return nil, err
    }
    
    return courses, nil
}
```

```go
// WeKnora 客户端 (需要扩展 WeKnora API 支持 spaceIDs 过滤)
type WeKnoraClient struct {
    httpClient *http.Client
    baseURL    string
    apiKey     string  // 专用 API key (不是服务账号的全量权限)
}

type SearchRequest struct {
    Query          string   `json:"query"`
    SpaceIDs       []string `json:"space_ids"`  // 新增: 限制检索范围
    MaxResults     int      `json:"max_results"`
    IncludeSnippet bool     `json:"include_snippet"`
}

func (c *WeKnoraClient) Search(
    ctx context.Context,
    req *SearchRequest,
) ([]SearchResult, error) {
    
    // 构造请求
    body, _ := json.Marshal(req)
    
    httpReq, _ := http.NewRequestWithContext(
        ctx,
        "POST",
        c.baseURL+"/api/knowledge/search",
        bytes.NewReader(body),
    )
    
    httpReq.Header.Set("Content-Type", "application/json")
    httpReq.Header.Set("X-API-Key", c.apiKey)
    httpReq.Header.Set("X-Search-Scope", "campus-restricted")  // 标识受限检索
    
    resp, err := c.httpClient.Do(httpReq)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != 200 {
        return nil, fmt.Errorf("search API returned %d", resp.StatusCode)
    }
    
    var results []SearchResult
    if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
        return nil, err
    }
    
    return results, nil
}
```

**WeKnora 扩展 (需要修改上游代码):**

```go
// weknora/internal/knowledge/search_handler.go

// SearchDocuments 检索文档 (新增 spaceIDs 过滤)
func (h *SearchHandler) SearchDocuments(c *gin.Context) {
    var req struct {
        Query      string   `json:"query"`
        SpaceIDs   []string `json:"space_ids"`  // 新增
        MaxResults int      `json:"max_results"`
    }
    
    if err := c.BindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": "invalid request"})
        return
    }
    
    // 构造 Milvus 查询
    var filters []string
    
    // 重点: 限制 space_id 范围
    if len(req.SpaceIDs) > 0 {
        // 生成 IN 子句
        spaceFilter := fmt.Sprintf("space_id IN [%s]", joinStrings(req.SpaceIDs))
        filters = append(filters, spaceFilter)
    }
    
    // 执行向量检索
    results, err := h.vectorStore.Search(c.Request.Context(), &VectorSearchRequest{
        QueryText:  req.Query,
        Filters:    filters,  // 应用过滤器
        TopK:       req.MaxResults,
    })
    
    if err != nil {
        c.JSON(500, gin.H{"error": "search failed"})
        return
    }
    
    c.JSON(200, results)
}
```

**验收标准:**

```yaml
acceptance:
  - name: "学生只能检索已加入的课程资料"
    test: |
      学生 A 加入了"操作系统"课程
      学生 A 请求 AI 搜索"数据库索引"
    expect: |
      不返回"数据库系统"课程的资料
      (学生 A 没加入该课程)
      
  - name: "退课后立即失去检索权限"
    test: |
      学生 B 退出"编译原理"课程
      立即请求 AI 搜索"词法分析"
    expect: |
      不返回"编译原理"课程的资料
      (权限实时计算,不依赖缓存)
      
  - name: "防御知识引擎 bug"
    test: |
      模拟知识引擎返回未授权 space_id 的结果
    expect: |
      结果被过滤掉
      审计日志记录告警
      
  - name: "AI 出题引用课程知识点"
    test: |
      教师使用 AI 出题,指定"操作系统-进程调度"知识点
    expect: |
      生成的题目引用该课程库的具体内容
      答案解析包含原文链接
      
  - name: "错题巩固练习基于课程内容"
    test: |
      学生错题知识点: "二叉树遍历"
      请求 AI 生成巩固练习
    expect: |
      新题目基于"数据结构"课程库内容
      难度和风格与课程匹配
```

**工作量估算:** 2 周
- 第1-3天: 设计权限架构和 API 契约
- 第4-7天: 实现 campus 侧权限检查和检索服务
- 第8-10天: 扩展 WeKnora 支持 spaceIDs 过滤
- 第11-12天: AI 模型调用和结果二次校验
- 第13-14天: 集成测试和安全审计

---

## ⚠️ P1 级问题 - 重要缺陷 (1个月内修复)

### 问题 6: API 缺少限流和配额控制

**风险等级:** 🟠 High  
**影响范围:** 安全、成本、稳定性

#### 问题描述

```
无任何限流措施:
❌ 学生疯狂点击"AI 生成题目"
❌ 恶意用户暴力枚举试卷 ID
❌ 教师批量导入上千道题目
❌ 答卷自动保存无节流
```

#### 修复方案

**多层限流架构:**

```
┌─────────── 限流层次 ───────────┐
│                               │
│  1. Nginx 限流 (IP 级)        │
│     ├─ 全局: 100 req/s       │
│     └─ 登录: 5 req/min       │
│                               │
│  2. API Gateway 限流 (用户级) │
│     ├─ 普通 API: 60 req/min  │
│     ├─ AI API: 10 req/hour   │
│     └─ 文件上传: 20 files/hour│
│                               │
│  3. 业务限流 (资源级)          │
│     ├─ 每门课程每天最多出50题 │
│     ├─ 每个学生每次考试最多交5次│
│     └─ 每个用户每天上传500MB  │
│                               │
└───────────────────────────────┘
```

**实现 (使用 Redis + Token Bucket):**

```go
// campus/internal/middleware/rate_limiter.go
package middleware

import (
    "context"
    "fmt"
    "time"
    
    "github.com/gin-gonic/gin"
    "github.com/go-redis/redis/v8"
)

type RateLimiter struct {
    redisClient *redis.Client
}

// RateLimit 通用限流中间件
func (rl *RateLimiter) RateLimit(
    key string,           // 限流 key (user_id, ip, etc.)
    limit int,            // 请求数限制
    window time.Duration, // 时间窗口
) gin.HandlerFunc {
    
    return func(c *gin.Context) {
        ctx := c.Request.Context()
        
        // 构造 Redis key
        redisKey := fmt.Sprintf("rate_limit:%s:%s", key, c.GetString(key))
        
        // Token Bucket 算法
        allowed, err := rl.checkRateLimit(ctx, redisKey, limit, window)
        if err != nil {
            c.JSON(500, gin.H{"error": "rate limit check failed"})
            c.Abort()
            return
        }
        
        if !allowed {
            c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
            c.Header("X-RateLimit-Remaining", "0")
            c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", time.Now().Add(window).Unix()))
            
            c.JSON(429, gin.H{
                "error": "rate limit exceeded",
                "message": fmt.Sprintf("最多每%s请求%d次,请稍后重试", window, limit),
            })
            c.Abort()
            return
        }
        
        c.Next()
    }
}

// checkRateLimit Token Bucket 算法实现
func (rl *RateLimiter) checkRateLimit(
    ctx context.Context,
    key string,
    limit int,
    window time.Duration,
) (bool, error) {
    
    // Lua 脚本 (原子操作)
    script := `
local key = KEYS[1]
local limit = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local now = tonumber(ARGV[3])

local current = redis.call('GET', key)

if current == false then
    redis.call('SET', key, 1, 'EX', window)
    return 1
end

if tonumber(current) < limit then
    redis.call('INCR', key)
    return 1
else
    return 0
end
`
    
    result, err := rl.redisClient.Eval(
        ctx,
        script,
        []string{key},
        limit,
        int(window.Seconds()),
        time.Now().Unix(),
    ).Int()
    
    if err != nil {
        return false, err
    }
    
    return result == 1, nil
}

// 使用示例
func SetupRoutes(r *gin.Engine, rl *RateLimiter) {
    // AI 生成题目: 每用户每小时最多10次
    r.POST("/api/v1/campus/ai/generate-questions",
        rl.RateLimit("user_id", 10, 1*time.Hour),
        aiHandler.GenerateQuestions,
    )
    
    // 答卷保存: 每考试每学生每分钟最多20次 (防止恶意刷新)
    r.POST("/api/v1/campus/exam/:id/save",
        rl.RateLimit("exam_user", 20, 1*time.Minute),
        examHandler.SaveAnswers,
    )
    
    // 文件上传: 每用户每小时最多50个文件
    r.POST("/api/v1/campus/files/upload",
        rl.RateLimit("user_id", 50, 1*time.Hour),
        fileHandler.Upload,
    )
}
```

**Nginx 层限流:**

```nginx
# nginx/conf.d/campus.conf

# 定义限流 zone
limit_req_zone $binary_remote_addr zone=campus_global:10m rate=100r/s;
limit_req_zone $binary_remote_addr zone=campus_login:10m rate=5r/m;
limit_req_zone $binary_remote_addr zone=campus_api:10m rate=60r/m;

server {
    listen 18080;
    server_name _;
    
    # 全局限流
    limit_req zone=campus_global burst=20 nodelay;
    
    # 登录接口特别限流
    location /api/v1/auth/login {
        limit_req zone=campus_login burst=2 nodelay;
        proxy_pass http://campus-service:8080;
    }
    
    # API 限流
    location /api/v1/campus/ {
        limit_req zone=campus_api burst=10 nodelay;
        proxy_pass http://campus-service:8080;
    }
    
    # 文件下载限速 (1MB/s per connection)
    location /api/v1/campus/files/download/ {
        limit_rate 1m;
        proxy_pass http://campus-service:8080;
    }
}
```

**工作量估算:** 1 周

---

### 问题 7: 数据库性能优化缺失

**风险等级:** 🟠 High  
**影响范围:** 性能、稳定性

#### 问题描述

```
文档完全未提及:
❌ 索引设计
❌ 查询优化
❌ 连接池配置
❌ 慢查询监控
```

#### 修复方案

**关键索引:**

```sql
-- 考试相关索引
CREATE INDEX idx_exams_course_status 
  ON exams(course_id, status) 
  WHERE status IN ('published', 'ongoing');

CREATE INDEX idx_exam_submissions_exam_user 
  ON exam_submissions(exam_id, user_id, submitted_at DESC);

CREATE INDEX idx_exam_submissions_status 
  ON exam_submissions(exam_id, status) 
  WHERE status IN ('in_progress', 'submitted');

-- 课程成员索引
CREATE INDEX idx_course_members_user_active 
  ON course_members(user_id, course_id) 
  WHERE status = 'active';

CREATE INDEX idx_course_members_course_role 
  ON course_members(course_id, role, status);

-- 答案保存索引
CREATE INDEX idx_exam_answers_submission_question 
  ON exam_answers(submission_id, question_id);

-- 文件索引
CREATE INDEX idx_course_files_course_status 
  ON course_files(course_id, status, created_at DESC) 
  WHERE status = 'published';

-- 审计日志索引 (定期清理旧数据)
CREATE INDEX idx_audit_logs_created_at 
  ON audit_logs(created_at DESC) 
  WHERE created_at > NOW() - INTERVAL '90 days';
```

**查询优化:**

```go
// 优化前: N+1 查询
exams, _ := db.Find(&[]Exam{}, "course_id = ?", courseID)
for _, exam := range exams {
    submissions, _ := db.Find(&[]Submission{}, "exam_id = ?", exam.ID)
    // ... 每个考试都查一次数据库
}

// 优化后: JOIN + 预加载
var exams []Exam
db.Preload("Submissions", "status = ?", "submitted").
    Find(&exams, "course_id = ?", courseID)
```

**连接池配置:**

```go
// campus/internal/database/db.go
db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

sqlDB, _ := db.DB()

// 连接池配置
sqlDB.SetMaxOpenConns(50)         // 最大打开连接数
sqlDB.SetMaxIdleConns(10)         // 最大空闲连接数
sqlDB.SetConnMaxLifetime(30 * time.Minute)  // 连接最大生命周期
sqlDB.SetConnMaxIdleTime(10 * time.Minute)  // 连接最大空闲时间

// 启用慢查询日志
db = db.Debug()  // 开发环境
db.Logger = logger.New(
    log.New(os.Stdout, "\r\n", log.LstdFlags),
    logger.Config{
        SlowThreshold: 200 * time.Millisecond,  // 慢查询阈值
        LogLevel:      logger.Warn,
        Colorful:      true,
    },
)
```

**工作量估算:** 1 周

---

## 📅 修复时间线

### Phase 1: 紧急修复 (2 周,立即开始)

**目标:** 阻止生产部署的阻断性问题

| 任务 | 负责人 | 工期 | 依赖 |
|------|--------|------|------|
| 判题服务隔离架构设计 | 架构师 | 2天 | - |
| 判题服务实现 (gVisor+RabbitMQ) | 后端1 | 5天 | 架构设计 |
| 监控系统部署 (Prometheus+Grafana) | 运维 | 3天 | - |
| 监控指标埋点 (campus/judge) | 后端2 | 3天 | 监控系统 |
| 告警规则配置 | 运维 | 2天 | 监控指标 |
| 备份系统配置 (Patroni+pgBackRest) | DBA | 5天 | - |
| 资源限制重新评估 | 运维 | 2天 | - |

**验收标准:**
- [ ] 判题服务通过安全测试 (fork炸弹、网络隔离)
- [ ] 监控大屏显示实时数据
- [ ] 模拟故障触发告警 (1分钟内收到)
- [ ] 数据库主从切换演练成功 (RTO < 1分钟)

---

### Phase 2: 核心功能完善 (4 周)

**目标:** 修复核心功能缺陷，提升用户体验

| 任务 | 负责人 | 工期 | 依赖 |
|------|--------|------|------|
| 前端状态管理重构 (Pinia) | 前端1 | 4天 | - |
| 答卷自动保存 (IndexedDB) | 前端1 | 3天 | 状态管理 |
| 网络断线重连 | 前端2 | 3天 | - |
| 文件分片上传 | 前端2 | 4天 | - |
| Service Worker (PWA) | 前端1 | 3天 | - |
| WebSocket 实时通信 | 后端1 | 3天 | - |
| 错误边界和降级 | 前端2 | 2天 | - |
| AI 检索权限架构设计 | 架构师 | 2天 | - |
| 权限检查服务实现 | 后端2 | 4天 | 架构设计 |
| WeKnora spaceIDs 过滤扩展 | 后端3 | 5天 | - |
| AI 模型调用集成 | 后端2 | 3天 | 权限服务 |
| API 限流实现 | 后端1 | 3天 | - |
| 数据库索引优化 | DBA | 2天 | - |

**验收标准:**
- [ ] 前端离线答题测试通过
- [ ] 50MB 文件断点续传成功
- [ ] AI 检索权限隔离测试通过
- [ ] API 限流压力测试通过

---

### Phase 3: 生产就绪 (2 周)

**目标:** 压力测试、安全加固、文档完善

| 任务 | 负责人 | 工期 |
|------|--------|------|
| 压力测试 (100 并发考试) | 测试 | 3天 |
| 安全渗透测试 | 安全工程师 | 3天 |
| 灾难恢复演练 | DBA+运维 | 2天 |
| 运维文档编写 | 运维 | 3天 |
| 用户手册编写 | 产品 | 3天 |
| 上线 Checklist 确认 | 全员 | 1天 |

**验收标准:**
- [ ] 100 人同时考试无故障
- [ ] 安全测试无高危漏洞
- [ ] 灾难恢复演练成功
- [ ] 文档齐全 (Runbook, 用户手册)

---

## 🎯 最终建议

### 当前状态评估

| 维度 | 评分 | 说明 |
|------|------|------|
| 产品设计 | ⭐⭐⭐⭐ | 权限模型清晰，功能规划完善 |
| 后端架构 | ⭐⭐⭐ | 基础扎实，但缺失关键生产组件 |
| 前端架构 | ⭐⭐ | 存在重大缺陷，需大幅重构 |
| 安全性 | ⭐⭐ | 判题隔离缺失，AI 检索未打通 |
| 可观测性 | ⭐ | 零监控，无法生产运维 |
| 容灾能力 | ⭐ | 无备份方案，数据安全堪忧 |
| 文档完善度 | ⭐⭐⭐ | 设计文档完善，运维文档缺失 |

**总体评价:** 🟠 MVP 可用，生产不就绪

---

### 行动建议

**立即行动 (本周):**

1. **停止大规模推广** - 限制在 1-2 个试点班级 (< 100 用户)
2. **召开架构评审会** - 技术团队确认修复优先级
3. **分配资源** - 至少需要:
   - 2 名后端工程师 (全职 2 个月)
   - 2 名前端工程师 (全职 1 个月)
   - 1 名 DBA (兼职)
   - 1 名运维工程师 (兼职)

**2 周内 (Phase 1):**

1. 部署监控系统 (第一优先级)
2. 实现判题服务隔离
3. 配置数据库备份
4. 调整资源限制

**1 个月内 (Phase 2):**

1. 重构前端架构
2. 打通 AI 检索权限
3. 实现 API 限流
4. 优化数据库性能

**2 个月内 (Phase 3):**

1. 全面压力测试
2. 安全渗透测试
3. 灾难恢复演练
4. 生产环境上线

---

### 技术债务管理

**必须修复 (P0):**
- 判题隔离
- 监控告警
- 备份容灾
- 前端架构
- AI 检索权限

**应该修复 (P1):**
- API 限流
- 数据库优化
- 学分认证安全

**可以延后 (P2):**
- K8s 迁移
- 对象存储
- CDN 加速

---

### 成本估算

| 项目 | 成本 | 说明 |
|------|------|------|
| 人力成本 | 约 40 人天 | 2 个月开发周期 |
| 云资源 | +$500/月 | 监控、备份、判题节点 |
| 第三方服务 | $200/月 | 告警 (短信/电话)、CDN |
| **总计** | **~$50K** | 2 个月修复成本估算 |

**ROI 分析:**
- 避免数据丢失: 无价
- 避免安全事故: 无价
- 提升用户体验: 降低 50% 投诉率
- 支持规模扩展: 从 100 用户到 10,000 用户

---

## 📖 附录

### A. 参考资料

- [gVisor 官方文档](https://gvisor.dev/docs/)
- [Patroni HA PostgreSQL](https://github.com/patroni/patroni)
- [pgBackRest 备份](https://pgbackrest.org/)
- [Prometheus 监控](https://prometheus.io/docs/)
- [Service Worker API](https://developer.mozilla.org/en-US/docs/Web/API/Service_Worker_API)
- [IndexedDB 存储](https://developer.mozilla.org/en-US/docs/Web/API/IndexedDB_API)

### B. 团队培训清单

- [ ] gVisor 安全容器技术
- [ ] Patroni 自动 failover
- [ ] Prometheus + Grafana 监控
- [ ] Vue 3 Composition API + Pinia
- [ ] Service Worker 和 PWA
- [ ] PostgreSQL 性能优化
- [ ] 灾难恢复演练

### C. 工具和脚本

所有脚本已在文档中提供:
- `backup-setup.sh` - 备份系统配置
- `disaster-recovery-drill.sh` - 灾难恢复演练
- `backup-exporter.sh` - 备份监控指标

### D. 联系方式

**紧急联系 (Oncall):**
- 技术负责人: xxx
- DBA: xxx  
- 运维: xxx

---

**文档版本:** v1.0  
**最后更新:** 2026-12-12  
**下次评审:** 2027-01-12 (修复完成后)

