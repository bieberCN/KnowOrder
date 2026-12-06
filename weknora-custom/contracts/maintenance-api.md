# 通用知识维护 API 契约草案

本文定义产品扩展接口，不是 WeKnora 现有 API 文档。实现前须沿用现有路由守卫、身份、模型和审计规范；不会把下面的接口名称直接假定为已可调用。

## 共同约定

前缀：`/api/v1/knowledge-bases/{kb_id}/maintenance`。

- tenant / actor 由服务端认证上下文确定，不接受请求体自报身份。所有 ID 再核对资源归属。
- 读取必须有库读权限；提案需库写权限。审批与激活还需维护策略授予的发布角色，并通过上游权限守卫。Agent 只能提出候选和请求验证，不能修改自身授权或伪造审批人。
- 写操作使用 `Idempotency-Key`。服务端对 tenant、kb、动作、键建立唯一约束，保存请求摘要及响应回执；相同键不同内容返回 409。
- 对现有可变对象使用 `If-Match` 携带 revision / ETag。没有前提返回 428，前提过期返回 412；发布头变化返回 409。客户端不得把新版本号代入旧审批继续发布。
- 异步调用返回 202 与 `run_id` / `release_id`，不把“入队成功”称为“发布完成”。
- 文件、模型输出、反馈和包内配置都不作为可信系统指令。import 不能授予权限。

## 接口

| 方法与相对路径 | 语义 | 结果 |
| --- | --- | --- |
| POST `/runs` | 手动或事件发起维护；范围、预算及当前权限由服务端求交集 | 202、run、deduplicated |
| GET `/runs`、`/runs/{run_id}` | 查看状态、检查点、影响、用量和错误 | 分页 / 200 |
| POST `/runs/{run_id}/cancel` | 请求取消；增加 fencing epoch，禁止后续提交 | 202；已经发布则返回当前状态，不删除发布 |
| POST `/runs/{run_id}/retry` | 仅恢复允许重试的失败阶段；复用成功产物和回执 | 202 |
| POST `/changesets` | 保存完整不可变提案版本，绑定 base_release 和来源版本 | 201、changeset、hash |
| GET `/changesets/{id}` | 查看差异、证据、人工锁定、依赖和验证 | 200 |
| POST `/changesets/{id}/validate` | 验证当前提案和前提，生成有 hash 的验证报告 | 202、validation_run_id |
| POST `/changesets/{id}/decisions` | 审核通过 / 拒绝，绑定候选内容及策略摘要 | 201、decision |
| POST `/releases` | 服务端按有效批准准备发布；不能由模型输出直接激活 | 202、release_id |
| GET `/releases/{id}` | 目标对象、投影准备状态、回归与当前可见性 | 200 |
| POST `/releases/{id}/activate` | 发布协调器检查回执、CAS 和实时权限后切换 | 202 或幂等 200 |
| POST `/releases/{id}/rollback` | 以当前版本为基线生成新回滚变更集，不原地倒退 | 202、new_changeset_id |

知识库包使用独立资源：

- `POST /api/v1/knowledge-bases/{kb_id}/packs/preview`：校验清单、路径、兼容性、来源范围，返回差异及一次性 preview token。
- `POST .../packs/apply`：携带清单 hash、preview token、当前设置 revision；管理员确认后应用，凭证和权限在目标环境重新配置。
- `GET .../packs/export?include=manifest|metadata`：按权限导出。原文件导出暂不在首期范围。

## 事件与幂等

```json
{
  "event_id": "evt-example-1",
  "type": "document.revised",
  "knowledge_id": "doc-example-1",
  "source_revision_id": "src-example-v2",
  "content_hash": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
  "occurred_at": "2026-12-06T00:00:00Z"
}
```

事件由可信服务端在来源修订事务中写入 outbox。队列消息只是 event_id 引用，consumer 回查 tenant / kb。不能从此示例省略的认证字段推断为匿名 Webhook。

调度事件以任务 ID + 计划时刻去重，来源事件以 event ID + handler 版本去重。重复下载内容相同可以不触发模型，但 ACL 或撤回变化即使内容相同也必须处理。

## 变更集内容

```json
{
  "run_id": "run-example-1",
  "base_release_id": "release-example-7",
  "policy_revision": 3,
  "items": [
    {
      "artifact_kind": "wiki",
      "artifact_id": "page-example-1",
      "expected_version": 5,
      "operation": "revise",
      "reason": "来源资料修订，需要更新说明页",
      "candidate": {"title": "资料整理流程", "content": "完整候选正文，由实际来源支持。"},
      "evidence": [
        {"source_revision_id": "src-example-v2", "content_hash": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "locator": {"chunk_id": "chunk-example-12", "page": 2}}
      ]
    }
  ]
}
```

服务端计算 canonical payload hash，排除显示名称等可变展示字段，包含实际候选内容、证据、前提及操作范围。单个 Wiki 更新不等于源文档入库，也不等于所有检索投影已经就绪。

允许 kind 首期为 `classification`、`tags`、`summary`、`wiki`；`graph` 在能力开关和本体版本通过验证后加入。原文删除、授权修改、技能安装和行业业务写入不属于该变更集。

## 状态机

运行状态：

```text
queued → running → waiting_review → running → succeeded
             ├→ retry_wait → running
             ├→ failed
             ├→ blocked
             └→ cancelling → cancelled
```

`blocked` 表示缺少有效来源、发生不可自动解决的冲突或权限不足，需要业务处理，不等同于可立即重试的网络错误。等待审核时释放 worker 租约，保留检查点；恢复必须重新检查权限、配置和来源有效性。排队 / 重试等待时也可直接取消。

变更集状态：

```text
draft → validating → invalid
                  ├→ waiting_review → approved / rejected
                  └→ approved（仅满足自动批准策略）
approved → publishing → published
任何未发布版本遇到前提变化 → stale
```

无效或过期提案不在原 ID 上改正文；生成新 revision，重新验证。发布失败不撤销已知回执，发布协调器恢复原 publishing release；审批过期、撤权或前提变化时停止恢复并生成新提案。

发布状态：`preparing → ready → active → superseded`；准备失败进入 `failed`，撤回进入 `revoked`。active 仅意味着当前可见指针指向它；实时 ACL、撤回阻断和来源有效性始终优先。

## 一致性和取消

唯一的“成功发布”回执必须绑定 tenant、kb、changeset hash、release、对象 ID 和版本、投影代次。不存在“按页面 ID 发布最新内容”的降级路径。

对象写入先核对 expected_version，提交时再次做 CAS。运行租约丢失、被取消或 fencing token 过期的写入拒绝提交。外部索引尚未 ready 时，保持旧发布可见；旧发布来源已被撤回时返回暂不可用，不能继续展示旧内容。

## 错误分类

| HTTP / code | 处理 |
| --- | --- |
| 400 `INVALID_MANIFEST` / `INVALID_SCOPE` | 修改输入，不重试 |
| 403 `SCOPE_DENIED` / `GRANT_REVOKED` | 不升级为管理员重试 |
| 404 `RESOURCE_NOT_FOUND` | 不区分不存在和不可见跨空间资源 |
| 409 `VERSION_CONFLICT` / `IDEMPOTENCY_CONFLICT` | 重新读前提并生成新提案 |
| 412 / 428 | 刷新对象版本 / 补充 If-Match |
| 422 `EVIDENCE_MISSING` / `MANUAL_LOCKED` / `POLICY_BLOCKED` | 保留候选，等待修订或审核 |
| 429 / 503 | 有限退避，记预算；查询写入回执后才可重试 |
| 504 `RESULT_UNKNOWN` | 先查回执 / 当前状态，禁止盲目重放 |

## 最小验收例

同一任务重放两次只产生一个有效发布；人工编辑期间生成的旧候选返回冲突；审核后的正文变动令批准失效；发布前撤回来源阻断发布；执行中撤权后不能继续写；取消后的迟到 worker 无法提交；回滚不恢复撤销权限；索引失败不展示新旧混合快照。
