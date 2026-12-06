# KnowOrder 运行环境

先运行固定版本 WeKnora 基线，再进入源码开发。此路线使用现成容器镜像，因此启动基线不要求宿主机先安装 Go / Node / PostgreSQL / Redis。前端与 Go 源码开发工具链另行配置。

## 启动

在可联网、可执行 sudo 的服务器普通终端中，从 KnowOrder 根目录执行：

```bash
bash scripts/setup-runtime.sh
```

脚本先准备私有配置，必要时下载固定源码、在 Amazon Linux 2023 安装 Docker，使用固定版本与 SHA256 校验安装 Compose，再启动 PostgreSQL、Redis、文档解析、应用和前端。不会构建或运行上游安装脚本，不启用 Docker socket 沙箱，不设置云模型密钥。

这会启动**上游基线应用**；KnowOrder 的新增界面与业务扩展尚未编译进镜像。

本地只准备配置、不安装和联网：

```bash
bash scripts/setup-runtime.sh --prepare-only
bash scripts/setup-runtime.sh --check
```

默认地址为 `http://127.0.0.1:18080`。从自己电脑访问 EC2，可在自己电脑建立 SSH 隧道：

```bash
ssh -L 18080:127.0.0.1:18080 ec2-user@你的服务器地址
```

然后浏览器打开 `http://127.0.0.1:18080`。不需要为数据库、Redis、解析器或 app API 开放公网端口。使用网站域名 / HTTPS 时另行配置入口代理。

## 配置与数据位置

- `.runtime/.env`：实际私有环境配置，权限 0600，已被 Git 忽略。
- `weknora/.env`：指向上述文件的本机符号链接，满足上游 app 的 env_file 要求；不会创建第二份独立密钥。
- `.runtime/docker/cli-plugins/`：需要时安装的 Compose 插件。
- 原始文件：Docker volume `knoworder_data-files`。
- 数据库：Docker volume `knoworder_postgres-data`。
- Redis 持久化：Docker volume `knoworder_knoworder-redis-data`。
- 解析临时文件：Docker volume `knoworder_docreader-tmp`，不作为原始资料备份来源。

卷位于当前 Docker daemon 管理的数据目录；安装后用 `docker volume inspect <卷名>` 查看实际 Mountpoint。不要把这些卷误认为仓库内普通文件夹。备份同时覆盖数据库、原附件和 `.runtime/.env`；AES 密钥丢失后无法解密已有模型凭据。

重复执行保留已有密钥；遇到源目录中已有独立 `.env` 时停止，要求显式迁移，避免用新密码连接旧数据库。脚本不打印配置值，不将密钥放进提交。

首次通过本机入口创建账号后，在 Web 设置中配置聊天模型与 embedding 模型。模型选择要分别测试，不能假定聊天模型兼容 embedding 接口。需要关闭注册时将 `.runtime/.env` 中 `DISABLE_REGISTRATION` 改为 `true` 后重新运行启动脚本。

## 验证与限制

脚本执行 Compose 配置校验、镜像拉取、带超时的容器就绪检查及前端 HTTP 检查；任何一步失败都会停止，之前生成的配置会保留。不要公开粘贴 `docker compose config` 的完整输出，使用 `config --quiet` 检查即可。

当前 Codex 执行环境缺少 Docker / Go，不能提权、不能解析外网地址，因此本轮只能验证脚本、配置生成和离线测试，尚不能宣称服务已启动。

安装依据：[AWS 的 Amazon Linux 2023 Docker 安装说明](https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/install-docker.html)、[Docker Compose 插件安装说明](https://docs.docker.com/compose/install/linux/)。上游配置依据固定源提交中的 `docker-compose.yml` 与 `.env.example`；Compose 插件固定为本轮核对的 `v5.8.1` 并校验发布资产 SHA256。
