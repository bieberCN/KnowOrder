# 上游调研与取舍

调研日期：2026-12-06。阅读了官方文档、GitHub 目录和部分实现；没有执行这些项目，也没有完成全量源码或安全审计。下面的“已确认”指文档或源码存在，不代表部署和效果已验证。

## WeKnora 作为底座

用户已决定以 WeKnora 为原型深度改造。相比只接入外部知识引擎 API，采用同仓扩展可以统一目录、身份、文档、模型、Wiki、维护记录和部署形态。

| 项目 | 快照 |
| --- | --- |
| 源码仓库 | https://github.com/Tencent/WeKnora |
| 已检查 main 提交 | `2bb781eb6a25bc48c0d5b52d1d7ee259d8996a90` |
| 候选改造标签 | `v0.9.1` |
| 标签解析提交 | `71c32af9273482e0dad013d0e3bea2f4d719516c` |

两者不是同一提交。后续不把 main 新功能当成标签版已具备；例如本轮检查的 `internal/application/service/wiki_ingest_publication.go` 在 main 快照存在、候选标签树中不存在。相关发布恢复实现须比较提交与测试，再决定补入，不能直接套用路径。

### 原始需求与实际能力

| 能力 | 已检查证据 | 处理决定 |
| --- | --- | --- |
| 文档目录 | `Knowledge.FolderPath` 及路径归一化；是逻辑目录，不改变物理 FilePath | 直接复用，不再新建重复目录树 |
| 自动标签 | `AutoTagConfig` 及 post-process 排队；从现有标签选择，默认跳过已带标签文档 | 增加分类建议、人工确认与锁定，保留原默认行为 |
| 用户自定义属性 | `CustomMetadata` 与内部 `Metadata` 分开 | 可展示通用文件属性；内部任务字段不放入用户可编辑 metadata |
| 模型模块 | `internal/models`、模型服务、前端模型配置 | 在既有模块验证 DeepSeek / Kimi / Claude / GPT；不先增加第二个网关 |
| 资料同步 | Connector 接口、调度、同步服务及任务链路 | 复用框架，按实际缺口补网站附件 / 本地扫描连接器 |
| 执行权限 | 原生 policy 区分权限档位与风险 | 维护层只能进一步收紧；不得绕过原生鉴权 |
| 本地与团队 | Lite / 标准版能力文档 | 本地采用 Lite 或私有部署，团队采用标准版；不承诺两版所有能力相同 |

定位证据：[文档字段](https://github.com/Tencent/WeKnora/blob/71c32af9273482e0dad013d0e3bea2f4d719516c/internal/types/knowledge.go)、[自动标签配置](https://github.com/Tencent/WeKnora/blob/71c32af9273482e0dad013d0e3bea2f4d719516c/internal/types/knowledgebase.go)、[目录规则](https://github.com/Tencent/WeKnora/blob/71c32af9273482e0dad013d0e3bea2f4d719516c/internal/types/knowledge_folder.go)、[后处理接线](https://github.com/Tencent/WeKnora/blob/71c32af9273482e0dad013d0e3bea2f4d719516c/internal/application/service/knowledge_post_process.go)。

同步及权限依据：[数据源框架](https://github.com/Tencent/WeKnora/blob/71c32af9273482e0dad013d0e3bea2f4d719516c/internal/datasource/README.md)、[权限决策实现](https://github.com/Tencent/WeKnora/blob/71c32af9273482e0dad013d0e3bea2f4d719516c/internal/agent/policy/policy.go)、[Lite 与标准版](https://github.com/Tencent/WeKnora/blob/71c32af9273482e0dad013d0e3bea2f4d719516c/docs/LITE.md)。

### Wiki 与自动维护

本轮阅读的 Wiki 文档明确区分“新资料入库”和“修订 Wiki”：Wiki 写工具不会自动创建源文档或分块；Wiki 页面关系图也不同于抽取实体关系的事实图谱。我们保留这种区分，避免把模型生成页当成原始证据。文档还说明了版本回滚及失败恢复，但这不等于整库多索引的原子发布能力。[Wiki 文档快照](https://github.com/Tencent/WeKnora/blob/2bb781eb6a25bc48c0d5b52d1d7ee259d8996a90/website-docs/03-features/14-wiki.md)。

已检查 main 中的 Wiki 发布代码将回执绑定到指定页面版本，并在最终发布前核对归属与版本。它是防止恢复任务发布后来人工修改内容的有用参考，不能替代我们对整个变更集的一致性设计。[发布实现](https://github.com/Tencent/WeKnora/blob/2bb781eb6a25bc48c0d5b52d1d7ee259d8996a90/internal/application/service/wiki_ingest_publication.go)。

自动化资料提供 cron、执行身份、等待审批、运行恢复和授权失效的设计；首版设计文档明确不包含数据变更事件触发。因此本方案新增的文档事件与 outbox 是扩展需求，不宣称上游已经完成。[自动化设计](https://github.com/Tencent/WeKnora/blob/2bb781eb6a25bc48c0d5b52d1d7ee259d8996a90/docs/design/agent-automation.md)、[权限设计](https://github.com/Tencent/WeKnora/blob/2bb781eb6a25bc48c0d5b52d1d7ee259d8996a90/docs/design/agent-permission-model.md)。

## Context0 的可借鉴部分

采用其“原始资料与衍生知识分离”的思路，把 RAG、Wiki、图谱作为不同访问路径。首次上线先验证 RAG 和带证据的 Wiki，复杂关系需求明确后再启用事实图谱。[企业知识库](https://help.aliyun.com/zh/polardb/polardb-for-xscale/context0-enterprise-knowledge-base)。

Ontology 的候选版本与活跃版本分开、实例带 evidence、Schema 改动不等于历史数据自动重建，对我们的场景包和本体治理有直接价值。我们据此设计“保存候选 → 验证 → 应用 → 显式重建”，不复用其云端接口作为本产品 API。[Ontology 文档](https://help.aliyun.com/zh/polardb/polardb-for-xscale/context0-build-ontology-knowledge-base)。

其权限文档将 API 身份与知识库授权分别判定。我们吸收分层授权原则，具体继续沿用 WeKnora 的身份与资源模型，而不把另一产品的角色和默认开放行为搬进来。[权限文档](https://help.aliyun.com/zh/polardb/polardb-for-xscale/permissions-and-access-control)。

本地 `参考架构图片/p1103376.png` 与 `p1103377.png` 分别展示知识引擎全景及 RAG / Wiki 组合检索；`a99ef5afd2f84da2a47873851cbff126.jpg` 强调治理、增量、权限和评测。图片未包含可核验的实现代码，作为设计输入，不作为功能已实现的证据。

## enterprise-ai 的可借鉴部分

保留“失败样本 → 根因定位 → 修订建议 → 回归”的反馈闭环。其 `kb_ops_employee.py` 当前巡检只把建议整理到人工复审清单；不应理解为可以自动修改全部业务事实。[巡检实现](https://github.com/lingluo1hao/enterprise-ai/blob/4705c95b0a7fa17ae47efc81c75807c724d5507f/kb_ops_employee.py)。

审批层以注册动作、角色和决定记录约束高影响操作。我们借鉴有语义的写入工具与审计，不搬入其采购、库存、ERP 数据表。[审批实现](https://github.com/lingluo1hao/enterprise-ai/blob/4705c95b0a7fa17ae47efc81c75807c724d5507f/approval.py)。

其自进化模块沉淀检索改写经验，不能等同于模型训练或来源事实更新。反馈可改善检索策略，但不能将点赞答案自动升级为权威知识。[经验模块](https://github.com/lingluo1hao/enterprise-ai/blob/4705c95b0a7fa17ae47efc81c75807c724d5507f/evolution.py)。

缓存版本化值得参考；本项目进一步要求按租户、知识库、发布版本和实时访问范围构造缓存键，不能照搬全局缓存粒度。[缓存版本模块](https://github.com/lingluo1hao/enterprise-ai/blob/4705c95b0a7fa17ae47efc81c75807c724d5507f/kb_version.py)。

## 技能与扩展

新增整理参考：[note-organizer](https://github.com/Renakoni/note-organizer) 的资料清点、索引、双链及增量继续；[TidyMyDesktop 源码](https://github.com/peterfei/ai-agent-team/blob/main/.claude/skills/tidymydesktop/SKILL.md) 的目录扫描、整理预览和报告。前者专用于课程笔记，后者包含物理移动与版本删除，均不原样作为通用产品自动执行流程。按产品职责独立实现“库内逻辑整理”，保留用户原文件；本轮未安装或执行两者。

图谱交互参考 [Obsidian Graph view](https://obsidian.md/help/plugins/graph) 与 [Internal links](https://obsidian.md/help/links)。默认做笔记关系图，区别于需要本体和事实证据的实体关系图。新增存储核对来源为锁定版本的 `.env.lite.example` 和 `internal/application/service/file/local.go`，已确认数据库与原文件根目录分离。详细设计见 [GRAPH-AND-STORAGE.md](GRAPH-AND-STORAGE.md)。

保留原生技能加载、目录与权限模型。分类、资料整理、Wiki 维护可以做成经过审核的技能，但服务端策略决定可用工具与写入权限，SKILL.md 不是授权文件。

上游 `cli/skills/weknora-rag-search/SKILL.md` 提供检索入口的选择方法，不过本轮读取的文件标注 `tested_against: v0.10`，与候选基线不同。正式复用时须逐命令验证，不把技能描述当成兼容承诺。本轮未安装或执行这些技能。

## 许可与工程边界

WeKnora 顶层许可主体为 MIT，并列出第三方组件的单独许可；enterprise-ai 为 MIT。直接复用代码时需保留对应许可、版权及第三方声明；模型、外部服务与组件另核对。[WeKnora LICENSE](https://github.com/Tencent/WeKnora/blob/main/LICENSE)、[enterprise-ai LICENSE](https://github.com/lingluo1hao/enterprise-ai/blob/master/LICENSE)。本轮交付没有复制上游实现源码，也没有宣称已经建立远程 fork。

候选基线 go.mod 要求 Go 1.26.0，前端依赖与工具链也应按上游锁文件准备；当前机器的 Node 18 不能直接视为满足前端构建条件。这些是后续搭建环境的明确前置工作，而不是通过修改依赖版本绕过。
