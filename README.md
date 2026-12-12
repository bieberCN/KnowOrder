# KnowOrder · 知序

**让课程、科研与校园资料，成为有来源、可检索的知识。**

本项目以 [Tencent/WeKnora](https://github.com/Tencent/WeKnora) 为底座，优先降低知识库的上手与配置难度。当前优先面向高校学习、科研与校园知识服务，保留通用知识库底座。

## 核心功能

- 文件夹一键建库：扫描资料、整理预览、采用默认配置后开始使用。
- 自动目录分类与可编辑 tag：记住已确认的分类规则，保护人工锁定结果。
- 知识库专用打标 skill：从确认词表生成可版本化、可迁移的技能。
- 关联笔记图谱：双链、全局 / 局部视图与来源追溯。
- 带依据的检索问答：结合关键词、语义与 Wiki，保留原文引用。
- 持续维护与多部署：受控采集和修订、本地存储、团队独立账号共享。

## 当前交付

已包含产品设计、WeKnora 源码、架构与维护接口契约、知识库包 schema、打标技能生成器及测试。宿主机已启动上游基线容器；KnowOrder 三步入门卡片已接入源码中的知识库首页，尚未完成前端构建与部署验证。文件夹自动分类、图谱改造与模型业务验证仍待实现。

| 入口 | 内容 |
| --- | --- |
| [产品设计](weknora-custom/PRODUCT.md) | 三步建库与六大功能 |
| [总体架构](weknora-custom/ARCHITECTURE.md) | 原生能力复用、分类、Harness 与发布 |
| [存储与图谱](weknora-custom/GRAPH-AND-STORAGE.md) | 原文件、数据库、笔记双链与图谱 |
| [实施计划](weknora-custom/IMPLEMENTATION.md) | 按上游代码结构拆分的任务 |
| [源码调研](weknora-custom/UPSTREAM-REVIEW.md) | 参考来源、版本与能力边界 |
| [技能生成器](weknora-custom/tools/generate_tagger_skill.py) | 从标准知识库包生成专用 skill |

## 获取 WeKnora 源码

在有 GitHub 网络访问的 Linux / macOS 终端，从本仓库根目录执行：

```bash
bash scripts/import-weknora.sh
```

脚本将锁定的公开提交下载到 `weknora/`，校验 commit，并保留上游许可文件。它不需要 GitHub 密钥，不构建、不执行上游应用，也不会覆盖已有未标记目录。目录独立，方便在同仓中逐步改造。

仓库也提供 **Import WeKnora source** GitHub Actions：首次提交该工作流时自动运行，或在 Actions 中手动运行。它只将源码写入 `bootstrap/weknora-v0.9.1` 分支并尝试创建草稿 PR，不自动合并到 main。可从分支或 PR 的 Code 页面下载源码 ZIP。

候选基线：`v0.9.1` → `71c32af9273482e0dad013d0e3bea2f4d719516c`。编译所需 Go / Node 版本按该基线的上游文件准备，不能把“源码下载成功”视为“应用已经能运行”。

## 验证现有生成器

```bash
python3 -m pip install -r weknora-custom/requirements-design.txt
python3 weknora-custom/tools/check_design.py
python3 -m unittest discover -s weknora-custom/tests -v
python3 weknora-custom/tools/generate_tagger_skill.py weknora-custom/examples/knowledge-pack.json --output weknora-custom/examples/generated-skills
```

生成器不调用模型，不上传文件，不安装技能，也不写入知识库。

## 配置运行环境

在可联网且允许 sudo 的 Amazon Linux 2023 服务器普通终端执行：

```bash
bash scripts/setup-runtime.sh
```

脚本下载固定源码、安装 Docker / Compose、生成不入库的私有配置，并启动上游基线容器。默认仅本机 `127.0.0.1:18080` 访问；完整数据位置、SSH 隧道、首次模型设置及检查方式见 [运行环境说明](deploy/README.md)。此启动不包含尚未实现的 KnowOrder 产品改造。

只在本地准备配置：`bash scripts/setup-runtime.sh --prepare-only`。配置和密钥位于 `.runtime/.env`，重复运行不轮换已有密钥。

## 数据与许可

原始附件由本地磁盘或对象存储保存；笔记、目录、tag、版本、关系和权限由数据库保存；检索索引可以重建。备份应同时覆盖数据库与原始附件。

WeKnora 的许可和第三方声明保留于导入的上游目录。本项目自有部分的许可证尚待维护者选择，不将上游 MIT 自动视为整个仓库的新授权。
