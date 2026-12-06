# 知序：通用知识工作台的 WeKnora 改造设计

本轮确定以 Tencent/WeKnora 为产品底座，第一阶段只做通用知识管理。高校、法律、财务等行业通过后续场景包扩展，不进入本期核心模型。

核心产品目标：**降低上手与配置难度，把一个文件夹自动整理成可检索、可关联的知识库。** 优先优化用户首次建库的流程，高级架构和配置留在后台。

当前交付为源码调研、技术决策、扩展位置、数据与接口契约、示例知识库包、打标技能生成器和验收计划；不是已经克隆、改造并运行的 WeKnora。当前环境已安装 Git，尚未安装 Go，命令行网络访问仍受限，尚未进行上游编译、部署和集成测试。

## 从这里阅读

- [PRODUCT.md](PRODUCT.md)：项目题目、六大功能及低配置上手流程。
- [GRAPH-AND-STORAGE.md](GRAPH-AND-STORAGE.md)：笔记关系图谱、全局 / 局部视图、数据库与原文件分别存什么。
- [ARCHITECTURE.md](ARCHITECTURE.md)：总体架构、Harness、权限、发布一致性与数据模型。
- [UPSTREAM-REVIEW.md](UPSTREAM-REVIEW.md)：三个参考来源的取舍、上游能力与证据、许可证说明。
- [IMPLEMENTATION.md](IMPLEMENTATION.md)：按上游实际路径拆分的实施任务、兼容策略与验收。
- [contracts/maintenance-api.md](contracts/maintenance-api.md)：维护 API、状态机、并发和错误约定。
- [contracts/knowledge-pack.schema.json](contracts/knowledge-pack.schema.json)：知识库包清单的 JSON Schema 草案。
- [examples/knowledge-pack.json](examples/knowledge-pack.json)：通用组织知识库示例。
- [upstream.lock.json](upstream.lock.json)：调研快照、拟采用基线与已检查文件。
- [tools/check_design.py](tools/check_design.py)：示例、路径、安全边界与上游扩展位置检查。
- [tools/generate_tagger_skill.py](tools/generate_tagger_skill.py)：将确认后的知识库分类规则编译成专用打标 skill。

## 技术决策

1. 保留上游 Go / Gin / GORM 与 Vue 3 / TypeScript / Vite / TDesign，不再并行建设 Next.js + FastAPI 主应用。
2. 采用 `v0.9.1` 标签解析到的固定提交作为改造候选基线；上线前还需核对届时稳定版、修复记录及兼容性。
3. 复用已有模型、文档处理、检索、Wiki、权限、自动化、数据源和技能体系，不在首期重复引入 LiteLLM、Celery 或 LangGraph。
4. 新增通用分类治理、知识库场景包及维护变更集。所有写入继续经过原生权限检查，Harness 不成为绕过权限的另一条入口。
5. 标准版优先验证完整流程，Lite 复用相同包格式与核心规则；本地文件正文不出机与调用云模型是两个独立配置。

## 第一条交付闭环

导入文件夹 → 解析正文 → 分类与标签建议 → 人工编辑及锁定 → 生成知识库清单 → 带原文引用检索 → 来源更新触发受影响 Wiki 修订 → 校验 / 按策略审批 → 发布 → 同步索引 → 可追溯回滚。

## 验证

```bash
python3 weknora-custom/tools/check_design.py
python3 -m unittest discover -s weknora-custom/tests -v
python3 weknora-custom/tools/generate_tagger_skill.py weknora-custom/examples/knowledge-pack.json --output weknora-custom/examples/generated-skills
```

检查验证设计契约、示例一致性和本地技能生成行为，不证明 WeKnora 运行正确或后端扩展已经实现。技能生成器不调用模型、不打标实际文件、不安装技能或修改系统配置。原校园交互原型保留在 `campus-demo/` 作为历史交互参考，不作为新系统底座。
