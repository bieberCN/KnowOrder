# KnowOrder 会话交接

更新日期：2026-12-06。此文件不含密钥，可供新 Codex 会话读取。先读取本文件和项目 README，再按实际环境检查继续工作。

## 用户目标

高校方向知识库 Web 应用，名称 KnowOrder（知序），基于 Tencent/WeKnora 深度改造。2026-12-11 用户明确改为高校优先，覆盖此前“先不做高校场景”的限制。核心是降低上手与配置难度：文件夹导入、自动逻辑分类、可编辑层级标签、根据批准的分类体系生成专属打标签 skill。支持多模型（DeepSeek/Kimi/Claude/GPT）、本地存储和团队账号、定时网络来源同步、Harness 约束的知识维护，以及类似 Obsidian 的全局/局部笔记关系图谱与 [[链接]]。

保留上游 Go/Gin/GORM、Vue/TDesign 技术栈。附件存本地/对象存储；元数据、标签、关系、版本进数据库；索引可重建。不要误称所有原文件都存数据库。

## 项目与 Git

- 本地目录：`/home/ec2-user/imaagent/KnowOrder`。
- GitHub：`https://github.com/bieberCN/KnowOrder`。
- 当前本地分支：`setup/runtime-environment`，最近提交 `449fd5b`（运行环境配置）；尚未确认推送此分支。
- 初始 main 提交：`4f1ae78d8a5adc71e6c59fd327b9f2843dba4f38`。
- GitHub Actions 已把上游源码导入远程分支 `bootstrap/weknora-v0.9.1`，提交 `49ae83756b0c0c01ffbc132d43ae382ae195ff6c`。自动 PR 被仓库 Actions 设置拒绝，分支仍保留，未合并 main。
- 上游固定 v0.9.1，源码提交 `71c32af9273482e0dad013d0e3bea2f4d719516c`，目录 `weknora/`。
- 最近工作区状态：`deploy/README.md`、`deploy/compose.local.yml`、`weknora-custom/upstream.lock.json` 已修改，`weknora/` 为未跟踪目录。源码由用户在普通终端运行安装脚本导入，提交前检查其 marker、忽略项和差异，不要覆盖用户改动。

## 已完成与验证范围

- `weknora-custom/`：产品、架构、存储/图谱、Harness 维护 API、知识库包 schema、实施计划、上游分析等文档。
- `weknora-custom/tools/generate_tagger_skill.py`：将审核过的分类体系编译为 SKILL.md、taxonomy 和输出 schema；不调用模型、不直接给文档写标签、不自动安装 skill。生成器 7 项测试通过。
- `scripts/prepare-runtime.py`：生成私有配置，权限 0600，重复运行保留密钥，拒绝覆盖已有独立上游 .env；7 项测试通过。
- `scripts/setup-runtime.sh`：普通终端一键导入源码、安装 Docker/校验 Compose 插件、启动固定版本基础服务并检查就绪。
- `deploy/compose.local.yml`：仅映射网页端口，数据库、Redis、API 和解析器不映射公网。Redis 有持久卷。
- 最后通过：14 项单元测试、21 项设计检查、shell 语法和 git diff --check。
- 尚未完成 KnowOrder 新功能开发、Go/Vue 源码构建、浏览器业务验证或真实模型调用。当前运行镜像是上游基线，不包含 KnowOrder 定制。

## 用户已在普通 SSH 终端成功启动

用户贴出的日志确认 Docker、Compose v5.8.1 安装完成，五个服务启动、健康检查通过，前端 HTTP 200：

- KnowOrder-frontend：wechatopenai/weknora-ui:v0.9.1
- KnowOrder-app：wechatopenai/weknora-app:v0.9.1
- KnowOrder-docreader：wechatopenai/weknora-docreader:v0.9.1
- KnowOrder-postgres：paradedb/paradedb:v0.25.11-pg17
- KnowOrder-redis：redis:7.0-alpine

最初网页绑定 `127.0.0.1:18080`。用户希望直接公网访问，已将 overlay 改为 `${FRONTEND_BIND:-127.0.0.1}:${FRONTEND_PORT:-18080}:80`，并写入部署文档。已给用户指令：在 `.runtime/.env` 增加 `FRONTEND_BIND=0.0.0.0`，重跑启动脚本，再在 EC2 安全组放行 TCP 18080。尚未确认用户执行、端口重建或安全组开放；不可宣称公网已可访问。长期公网入口需要 HTTPS。

## 配置与数据

- `.runtime/.env` 已生成且 Git 忽略；不要打印、提交或发送其内容。`weknora/.env` 使用符号链接指向它。
- Compose 私有配置目录 `.runtime/docker/`，安装插件有固定 SHA256 校验。
- Docker volumes：`knoworder_data-files`、`knoworder_postgres-data`、`knoworder_knoworder-redis-data`、`knoworder_docreader-tmp`。
- 备份应包括原附件、数据库和环境密钥。不要轮换 AES 密钥或数据库密码来处理访问问题。
- 用户此前在聊天中贴过 GitHub PAT，已建议撤销。不要寻找、复用或复述该令牌。

## 旧会话限制与用户意图

旧聊天工具运行在受管沙箱：workspace-write、无外网 DNS、不能 sudo、不能访问 Docker socket，且无法申请沙箱外执行。最后实测 `NoNewPrivs=1`、`Seccomp=2`，`docker ps` 报 socket operation not permitted，curl localhost 失败。后者不能证明宿主机服务已停止。

用户要求解除沙箱和操作确认，已告知在普通 SSH 终端使用：

```bash
cd /home/ec2-user/imaagent/KnowOrder
codex resume --last --dangerously-bypass-approvals-and-sandbox
```

启动参数只作用于新会话，不会解除旧聊天限制；外部托管策略仍可能覆盖。新会话先实际验证权限，不要反复要求用户安装已经安装成功的 Docker，也不要自行寻找绕过沙箱的方法。

## 下一步

1. 检查新会话权限、`docker ps` 和本机 HTTP；需要时在宿主机通过 sudo 操作，避免输出环境密钥。
2. 确认 `.runtime/.env` 的 FRONTEND_BIND 是否已设置（只输出该非敏感项），重建前端使端口绑定生效，验证实际端口；EC2 安全组未授权配置时给出明确操作，不擅自开放其他端口。
3. 引导首次账号与聊天/Embedding 模型设置；密钥通过网页配置，不要让用户贴聊天中。
4. 检查源码工作区、保存改动并整理与远程源码分支的衔接，不强制覆盖/重置。
5. 核心开发顺序：简化首次配置向导 → 文件夹导入与自动分类 → 可编辑标签/分类专属 skill → 全局/局部图谱 → Harness 持续维护。

常用离线检查：

```bash
python3 -m unittest discover -s tests -v
python3 weknora-custom/tools/check_design.py
python3 -m unittest discover -s weknora-custom/tests -v
bash -n scripts/setup-runtime.sh
```


## 本次续接进展（2026-12-06）

- 再次实测 Docker 客户端 25.0.14 已安装，但 socket 连接报 `operation not permitted`；`NoNewPrivs=1`、`Seccomp=2`。本会话权限限制仍然存在，没有申请或尝试绕过沙箱。
- 仅检查非敏感项，确认 `.runtime/.env` 已含 `FRONTEND_BIND=0.0.0.0` 和 `FRONTEND_PORT=18080`。未修改密钥，也未操作容器、卷或安全组。当前会话 curl 本机 18080 失败不能证明宿主机容器停止。
- `deploy/README.md` 补充普通 SSH 终端中仅重建前端、检查 Docker 端口与本机 HTTP 的命令；安全组及外部浏览器验证尚未完成。
- 新增 `weknora/frontend/src/views/knowledge/components/KnowOrderQuickStart.vue`，接入 `KnowledgeBaseList.vue`：中英三步入门、模型设置跳转、复用原创建入口与贡献者权限门槛；空库默认展开，已有库默认折叠。没有模型就绪检测，也没有宣称文件夹自动整理已实现。
- 该源码修改尚未包含在运行镜像中。`npm run build` 报 `vite: command not found`，npm registry DNS 解析失败，依赖安装、前端编译及浏览器验证仍受阻。
- 重跑通过 14 项 Python 单元测试、21 项设计检查、启动脚本语法与已跟踪改动 diff 检查。这些检查不覆盖新增 Vue 组件。
- 保留原有未提交修改与未跟踪上游源码，未提交、推送或覆盖。下一步先在可访问 Docker/网络的环境完成端口验证和前端依赖安装、构建，再推进文件夹导入预览。
