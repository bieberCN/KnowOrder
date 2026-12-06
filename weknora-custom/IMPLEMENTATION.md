# 实施任务与上游扩展位置

状态：待进入上游 checkout 的实施计划。路径依据锁定标签检查；新增路径为建议，不代表已有实现。没有生成可能与上游冲突的迁移序号。

## 工作方式

实际开发使用完整 WeKnora checkout，在固定基线建立产品分支；保留 upstream remote、MIT 及第三方声明。先跑上游原有检查，再增加模块。当前目录只保存设计资产，不伪装成可构建的 fork。

页面继续使用 Vue 3 / TDesign，服务继续使用 Go / Gin / GORM；不从静态校园 Demo 复制其浏览器存储模型进入生产。需要本地部署时复用 Lite 适配，不把标准版依赖硬塞给 Lite。

## 改造矩阵

| 阶段 | 现有位置 | 新增或修改 | 可验收结果 |
| --- | --- | --- | --- |
| 基线 | `go.mod`、`frontend/package.json`、`docs/LITE.md` | 环境与基线说明、稳定版 / main 差异复核 | 原版先可启动，模型和资料检索正常 |
| 目录分类 | `internal/types/knowledge.go`、`internal/types/knowledge_folder.go` | 复用 folder_path；新增分类方案、建议、确认和锁定模型 | 同一文件可改目录、改标签、锁定，后续自动任务不覆盖 |
| 自动整理 | `internal/application/service/knowledge_auto_tag.go`、`knowledge_post_process.go` | 正文证据提取与分类提案任务；接入人工确认策略 | 有引用位置，失败不阻塞原文检索，重复投递不重复写入 |
| 前端整理 | `frontend/src/views/knowledge/KnowledgeBase.vue`、`components/KbFolderTree.vue` | 建议新增 `ClassificationReview.vue`、批量差异预览 | 看懂为什么这样分类、可以批量确认和撤销 |
| 包导入导出 | `internal/router/routes_knowledge.go`、`frontend/src/api/knowledge-base/index.ts` | 建议新增 knowledge_pack handler/service/repository 与界面 | 缺版本、非法路径、凭证、脚本和不兼容清单被拒绝；先预览再应用 |
| 来源同步 | `internal/datasource/connector.go`、`scheduler.go` | 基于 Connector 新增网站附件等缺失源；来源修订与撤回事件 | 同一内容不重复下载处理；更改、删除和权限变更可追踪 |
| 维护控制 | `internal/agent/policy/policy.go`、`internal/agent/approval/gate.go` | 建议新增 `internal/application/service/knowledge_maintenance.go` 和对应 handler / repository / types | 范围、预算、工具和审批都由服务端校验 |
| Wiki 写路径 | `internal/application/service/wiki_page.go`、`wiki_ingest.go`、`internal/agent/tools/wiki_write_page.go` | 受控模式统一转变更集，覆盖人工、Agent 和入库管道路径 | 未发布版本不可被正常问答或引用访问 |
| 一致性 | 原生任务与数据库层 | outbox、幂等回执、release、投影状态、CAS 与 fencing token | 超时重试、重启和并发不重复发布，不覆盖新编辑 |
| 维护界面 | `frontend/src/views/automation/`、`frontend/src/api/automation.ts` | 建议新增 `frontend/src/views/maintenance/` 和对应 API | 差异、来源、预算、校验、审批、重试、回滚有独立入口 |
| 路由接线 | `internal/router/router.go`、`frontend/src/router/index.ts` | 新增维护及清单路由，沿用认证与资源授权 | 新路由不能绕过角色 / 知识库访问范围 |
| 数据迁移 | `migrations/versioned/`、`migrations/sqlite/` | 拿到完整 checkout 后分配新序号，分别编写上下迁移 | 标准版 / Lite 均验证升级、备份和回退 |

`upstream.lock.json` 保存现有路径及 Git blob SHA；检查脚本核对实施矩阵所用现有文件确实在候选基线树中。

## 通用功能优先级

### 第一批：分类与知识库包

- 先完成“选文件夹 → 整理预览 → 开始使用”三步入口，使用默认配置、渐进展示高级选项。
- 文件、文件夹导入与原始相对路径保留。
- 规则 / 模型给出层级归属和标签建议；人工编辑、锁定及操作记录。
- 标准知识库清单、用途说明、模板化目录、导入预览与元数据导出。
- 将确认后的分类词表编译为知识库专用打标 skill，跟踪 taxonomy hash 和版本；不要求用户手动安装多个第三方技能。
- 复用 Wiki links / layout，实现全局与局部笔记关系图、反向链接、节点打开笔记；AI 推荐关联单独显示。
- 数据位置页面清楚显示原文件、数据库及备份位置；提供 Markdown / Obsidian 兼容导出设计。
- 模型任务配置与受控连接测试；不把密钥写入知识包。

验收：混合资料文件夹导入后形成可编辑的分类体系，导出后另一空知识库可以识别其用途及规则；原文件未被移动，原始来源仍可追溯。

### 第二批：来源增量

- 指定站点、RSS、现有连接器；预览来源范围、频率和预计下载量。
- 内容哈希、条件请求、版本变化、失败日志、重试和撤回。
- 对下载 URL、重定向、DNS 与目标地址作服务端校验，默认不访问私网、云元数据地址或本机服务；不会在“深度探索”时取消范围约束。

验收：新增、修改、失效、删除和权限撤回均有明确状态；旧版不会悄悄继续参与当前问答。

### 第三批：Harness 单页维护闭环

- 来源文档修订触发一篇已有 Wiki 的修订候选，显示证据和前后差异。
- 结构、来源、权限、版本、冲突、预算和核心问题验证。
- 默认人工审核，逐步开放普通低风险内容自动发布。
- 发布后所有必需投影就绪；失败恢复；回滚生成新版本并保留当前权限。

验收：人工在生成期间编辑同页时，旧候选不能覆盖；模型写完但投影失败时不展示半成品；重复任务不产生多次有效发布。

## 测试矩阵

| 分类 | 必测情形 |
| --- | --- |
| 目录与导入 | 中文路径、深度 / 长度上限、空文件、重复哈希、同名不同内容、路径穿越、符号链接和压缩包越界 |
| 分类治理 | 已锁定分类不覆盖；改分类方案必须预览；证据缺失退回；模型不可自建未经批准的标签体系 |
| 权限 | 跨空间 ID、共享只读库、API Key 白名单、运行中撤权、摘要继承最严格来源权限、引用直达和缓存 |
| 模型 | 无密钥、限流、流式断开、模型不支持结构化输出、预算耗尽、视觉不可用时降级到待处理 |
| 同步 | 站点同 URL 内容更改、附件替换、权限收回、404 与临时网络错误区分、重定向越界 |
| 发布 | 人工编辑冲突、重复请求、过期审批、过期 worker、数据库提交后消息丢失、未知写入结果核对 |
| 回滚 | 后续版本已存在、来源已撤回、权限已收回、必需索引缺失、重复回滚 |
| 质量 | 核心问题召回、引用正确、无依据拒答、旧版规则不混用、删除后不再召回 |
| 部署 | Lite 队列恢复、标准版多 worker、备份恢复、时区、机器休眠后的错过执行策略 |

检索指标和模型裁判只作为质量证据的一部分；跨空间泄漏、无来源重要事实和撤回后仍可访问属于阻断项，不能用平均分抵消。

## 暂不进入首期

不建设行业业务审批、无限制全网研究、模型自训练、自动提升权限、无审核安装技能、自动删除原文件或自动重排用户磁盘。场景包预留扩展点，不要求首期实现通用工作流设计器。

## 当前限制

已通过连接器读取固定提交的目录及部分源码；还没有完整源码 checkout、Go 编译、前端构建、数据库迁移或真实模型测试。设计检查只能证明契约和示例的一致性；不能当作系统功能已经上线。
