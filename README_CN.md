<div align="center">

<img src="assets/logo.svg" alt="Sub2API Logo" width="128" />

# Sub2API m37v7

[![基线版本](https://img.shields.io/badge/基线-Sub2API%20v0.1.184-5B6CFF.svg)](https://github.com/TheEarlyWinter/sub2api-m37/releases/tag/v0.1.184-m37v7)
[![Gemini](https://img.shields.io/badge/Gemini-3.7%20Flash-4285F4.svg)](https://github.com/TheEarlyWinter/sub2api-m37)
[![Go](https://img.shields.io/badge/Go-1.27.0-00ADD8.svg)](https://go.dev/)
[![Vue](https://img.shields.io/badge/Vue-3.4%2B-4FC08D.svg)](https://vuejs.org/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15%2B-336791.svg)](https://www.postgresql.org/)
[![Redis](https://img.shields.io/badge/Redis-7%2B-DC382D.svg)](https://redis.io/)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED.svg)](https://www.docker.com/)

**面向账号管理、配额分发、智能调度、计费和协议兼容访问的 AI API 网关。**

[English](README.md) | 中文

</div>

> 本仓库是基于官方 [Sub2API](https://github.com/Wei-Shaw/sub2api) 项目的定制版，基线为官方 **v0.1.184**，定制发布版本为 **m38v1**。

## 重要提醒

使用前请分别阅读所有上游服务商的服务条款，并只在符合所在地法律法规的前提下运行。本文档面向技术学习、研究和自托管网关运维；上游账号、凭据、流量、计费以及运行后果由使用者自行负责。本仓库不代表任何第三方服务授权，也不授权基于本项目开展商业运营。

## m38v1 定制内容

m38v1 保留 v0.1.184 的网关能力，并加入完备的 Gemini 3.8 Flash & 3.7 Flash 兼容支持与思考档位可观测性：

| 定制能力 | 行为 |
|---|---|
| 模型目录 | `gemini-3.8-flash*` 与 `gemini-3.7-flash*`（`high`、`low`、`medium`、`tiered`） |
| 基础名路由 | `gemini-3.8-flash` 自动解析到 `gemini-3.8-flash-medium`；`gemini-3.7-flash` 自动解析到 `gemini-3.7-flash-medium` |
| 原生思考档位观测 | 多路径提取原生 Gemini 请求中的 `thinkingConfig.thinkingLevel`（支持驼峰与蛇形），并在用量日志准确记录归一化强度（`High`、`Medium`、`Low`） |
| 后缀自动推导 | 客户端未显式提供 thinkingConfig 时，自动从模型后缀（`-high`, `-low`, `-medium`）推导推理强度 |
| 空 Parts 自动过滤 | 请求发送前自动清洗过滤空 `parts`，解决上游 Google API 严格 Schema 校验报错问题 |
| 模型命名 | 使用裸模型名如 `gemini-3.8-flash`；`gemini` 作为独立 provider 配置，不要拼成 `google/gemini-3.8-flash` |
| 发布标识 | `v0.1.184-m38v1` |

账号管理、API Key、分组、计费、调度、支付、管理后台及其他上游集成功能仍以 v0.1.184 基线为基础。m38v1 定制层主要处理 Gemini 3.8 / 3.7 核心模型全链路接入与思考强度精确观测。

## 核心能力

- 管理 OAuth 或 API Key 类型的多种上游账号。
- 创建用户 API Key，并将用户路由到指定分组。
- 按用量日志追踪 Token 使用量和成本。
- 提供粘性会话、并发限制、速率限制和故障切换等账号调度能力。
- 提供 OpenAI 兼容、Anthropic 兼容及上游专用网关端点。
- 通过管理后台管理账号、分组、用户、渠道、用量、配额和系统运行状态。
- 内置 EasyPay 易支付、支付宝、微信支付和 Stripe 等支付流程，见 [`docs/PAYMENT_CN.md`](docs/PAYMENT_CN.md)。
- 支持 Composite Groups，将请求模型名映射到具体的上游路由，见 [`docs/COMPOSITE_GROUPS.md`](docs/COMPOSITE_GROUPS.md)。
- 支持异步图片生成和编辑任务，见 [`docs/ASYNC_IMAGE_TASKS.md`](docs/ASYNC_IMAGE_TASKS.md)。
- 支持配置 Grok/xAI OAuth 和 API Key 账号。
- 支持 Antigravity 账号，用于 Claude 和 Gemini 流量转发。

## 我们的部署方式

m37v7 只推荐一条明确的部署路径：从本仓库构建 `sub2api:m37v7-0184-local` 镜像，再使用本地目录版 Docker Compose 启动。这样应用镜像、PostgreSQL 数据、Redis 数据和部署配置都处于运维者可控的部署目录中。

下面的命令全部针对本 m37v7 仓库，只使用从当前源码构建的带版本镜像。

## Docker Compose 部署

### 前置条件

- Docker Engine 20.10 或更高版本。
- Docker Compose v2 或更高版本。
- 足够保存 PostgreSQL、Redis、应用数据和日志的磁盘空间。
- 能够访问上游服务的出站网络。如果网络需要代理，请在私有部署配置中设置，不要把真实地址提交到仓库。

### 1. 构建 m37v7 镜像

在仓库根目录执行：

```bash
docker build -t sub2api:m37v7-0184-local \
  --build-arg GOPROXY=https://goproxy.cn,direct \
  --build-arg GOSUMDB=sum.golang.google.cn \
  -f Dockerfile .
```

这是一个多阶段构建：先编译 Vue 前端，再编译 Go 后端并将前端嵌入二进制。最终镜像以非 root 用户 `sub2api` 运行，容器端口为 `8080`。

Linux/macOS 或 Git Bash 也可以使用仓库内的构建辅助脚本：

```bash
./deploy/build_image.sh
docker tag sub2api:latest sub2api:m37v7-0184-local
```

Windows PowerShell 建议直接使用上面的 `docker build` 命令。后续部署始终使用带版本含义的 `sub2api:m37v7-0184-local`，不要依赖 `latest`。

### 2. 准备持久化部署目录

在仓库根目录执行：

```bash
mkdir sub2api-deploy
copy deploy\docker-compose.local.yml sub2api-deploy\docker-compose.yml
copy deploy\.env.example sub2api-deploy\.env.example
cd sub2api-deploy
copy .env.example .env
```

Linux/macOS 命令如下：

```bash
mkdir -p sub2api-deploy
cp deploy/docker-compose.local.yml sub2api-deploy/docker-compose.yml
cp deploy/.env.example sub2api-deploy/.env.example
cd sub2api-deploy
cp .env.example .env
chmod 600 .env
```

编辑 `.env`，至少设置以下内容：

```dotenv
POSTGRES_PASSWORD=替换为足够长的随机密码
JWT_SECRET=替换为随机的32字节密钥
TOTP_ENCRYPTION_KEY=替换为随机的32字节密钥
ADMIN_EMAIL=admin@example.com
ADMIN_PASSWORD=替换为强管理员密码
SERVER_PORT=8080
TZ=Asia/Shanghai
```

有 OpenSSL 时可以执行以下命令生成随机密钥：

```bash
openssl rand -hex 32
```

请保护 `.env`。其中可能包含数据库密码、JWT 签名密钥、TOTP 密钥、OAuth client secret、代理凭据等敏感内容。不要把 `.env` 粘贴到 Issue，也不要提交到 Git。

### 3. 指定 m37v7 镜像

在 `sub2api-deploy` 目录中创建 `docker-compose.override.yml`。这个覆盖文件同时指定 m37v7 镜像，并将部署所需的 Antigravity/代理配置传入容器：

```yaml
services:
  sub2api:
    image: sub2api:m37v7-0184-local
    environment:
      GATEWAY_ANTIGRAVITY_FORWARD_BASE_URL: ${GATEWAY_ANTIGRAVITY_FORWARD_BASE_URL:-daily}
      HTTP_PROXY: ${HTTP_PROXY:-}
      HTTPS_PROXY: ${HTTPS_PROXY:-}
      NO_PROXY: ${NO_PROXY:-localhost,127.0.0.1,postgres,redis}
```

基础 Compose 文件已经为 GitHub 更新和价格数据流量转发 `UPDATE_PROXY_URL`。覆盖文件必须和 `docker-compose.yml` 放在同一个目录，否则 Compose 不会自动加载它。

本地目录版 Compose 会把应用、PostgreSQL 和 Redis 数据分别保存在：

```text
data/
postgres_data/
redis_data/
```

这三个目录构成部署的主要持久化边界，应纳入备份策略。

### 4. 启动并验证

```bash
docker compose up -d
docker compose ps
docker compose logs -f sub2api
```

然后访问 `http://你的服务器IP:8080`。Compose 配置使用 `AUTO_SETUP=true`，首次启动会初始化数据库，并根据 `ADMIN_EMAIL` 与 `ADMIN_PASSWORD` 创建管理员账号。如果 `ADMIN_PASSWORD` 留空，请从首次启动日志中查看自动生成的密码。

健康检查：

```bash
curl -fsS http://127.0.0.1:8080/health
```

生产环境建议只将反向代理暴露到公网，让 PostgreSQL 和 Redis 保留在 Compose 内部网络中。首次生产启动前固定设置 `JWT_SECRET` 和 `TOTP_ENCRYPTION_KEY`，避免容器重建后登录会话失效或已有双因素认证密钥失效。

### 外部 PostgreSQL 和 Redis

如果 PostgreSQL 和 Redis 由外部服务提供，可使用仓库中的 standalone Compose 文件：

```bash
# 在仓库根目录执行
mkdir -p sub2api-deploy
cp deploy/docker-compose.standalone.yml sub2api-deploy/docker-compose.yml
cp deploy/.env.example sub2api-deploy/.env.example
cd sub2api-deploy
cp .env.example .env
```

在 `.env` 中设置外部连接：

```dotenv
DATABASE_HOST=你的PostgreSQL地址
DATABASE_PORT=5432
DATABASE_USER=sub2api
DATABASE_PASSWORD=你的数据库密码
DATABASE_DBNAME=sub2api
DATABASE_SSLMODE=require
REDIS_HOST=你的Redis地址
REDIS_PORT=6379
REDIS_USERNAME=
REDIS_PASSWORD=你的Redis密码
```

同时加入上面的 m37v7 镜像覆盖配置。外部服务必须能够从容器访问，并由独立的数据库和缓存备份策略负责保护。

## 网络、代理与 Antigravity 路由

m37v7 生产部署可以使用 Antigravity 的 daily 转发路径和出站代理。请将这些值放在私有部署目录的 `.env` 或持久化应用配置中，不要写入公开仓库：

```dotenv
# m37v7 使用的 Antigravity 转发基址选择
GATEWAY_ANTIGRAVITY_FORWARD_BASE_URL=daily

# 可选：仅用于 GitHub 更新检查和价格数据获取的代理
UPDATE_PROXY_URL=http://proxy.example.com:7890

# 如果部署 Compose 已将这些变量传入容器，可按网络情况配置出站代理
HTTP_PROXY=http://proxy.example.com:7890
HTTPS_PROXY=http://proxy.example.com:7890
NO_PROXY=localhost,127.0.0.1,postgres,redis
```

上面只是占位示例，不能直接替换成真实凭据后提交。使用前确认 Compose 文件确实将 `HTTP_PROXY`、`HTTPS_PROXY` 和 `NO_PROXY` 传入容器。`UPDATE_PROXY_URL` 是应用层的更新/价格数据代理配置，不会自动等同于 AI 网关出站代理。

如果通过 Nginx 反向代理并搭配 Codex CLI 或其他会发送下划线请求头的客户端，请在 Nginx 的 `http` 块中加入：

```nginx
underscores_in_headers on;
```

否则 `session_id` 等请求头可能被丢弃，导致粘性会话调度异常。

生产环境建议启用 URL 白名单，并将上游 URL 收紧为 HTTPS。完整配置模板见 [`deploy/config.example.yaml`](deploy/config.example.yaml)，边缘代理信任边界见 [`deploy/EDGE_SECURITY.md`](deploy/EDGE_SECURITY.md)。

## Gemini 3.8 Flash & Gemini 3.7 Flash

### 模型名

请严格使用以下模型名：

```text
gemini-3.8-flash
gemini-3.8-flash-high
gemini-3.8-flash-low
gemini-3.8-flash-medium
gemini-3.8-flash-tiered

gemini-3.7-flash
gemini-3.7-flash-high
gemini-3.7-flash-low
gemini-3.7-flash-medium
gemini-3.7-flash-tiered
```

基础名（`gemini-3.8-flash`, `gemini-3.7-flash`）会作为兼容别名路由到对应的 medium 档位。需要直接选择路由时使用显式的 `high`、`low`、`medium` 或 `tiered` 变体。配置本网关时不要写 `google/gemini-3.8-flash`，provider 和 model ID 是两个独立字段。

### 原生 Gemini 请求

为 Antigravity Gemini 分组配置时，原生兼容 Base URL 通常为：

```text
https://你的Sub2API域名/antigravity/v1beta
```

原生请求可以在以下位置携带思考档位：

```json
{
  "generationConfig": {
    "thinkingConfig": {
      "thinkingLevel": "HIGH"
    }
  }
}
```

也可以使用顶层形式：

```json
{
  "thinkingConfig": {
    "thinkingLevel": "MEDIUM"
  }
}
```

m37v7 会将实际收到的档位规范化并写入用量/审计日志。客户端没有发送档位时，网关不会自行伪造一个档位。

### HanakoAgent 接入

HanakoAgent 中请将 model ID 与 provider 分开配置：

```yaml
models:
  chat:
    id: gemini-3.7-flash
    provider: gemini
```

HanakoAgent 负责控制对话的思考强度，当前映射如下：

| Hanako 档位 | Gemini 原生档位 |
|---|---|
| `off` | 不发送 |
| `minimal` / `low` | `LOW` |
| `medium` | `MEDIUM` |
| `high` / `xhigh` | `HIGH` |

也就是说，Hanako 决定使用哪一档思考强度，Sub2API 负责记录实际到达网关的原生 `thinkingConfig.thinkingLevel`。Antigravity provider 的 Base URL 和 API Key 请保存在 Hanako 的私有 provider 配置中。

## Antigravity 支持

在管理后台创建并完成授权 Antigravity 账号后，可以使用以下专用端点：

| 端点 | 流量 |
|---|---|
| `/antigravity/v1/messages` | Claude 兼容 Messages 流量 |
| `/antigravity/v1beta/` | 原生 Gemini 流量 |

Claude Code 配置示例：

```bash
export ANTHROPIC_BASE_URL="https://你的Sub2API域名/antigravity"
export ANTHROPIC_AUTH_TOKEN="sk-你的Sub2API密钥"
```

Antigravity 账号还可以选择参与通用端点的混合调度。如果需要严格隔离上下文，请将 Anthropic Claude 与 Antigravity Claude 放在不同分组中；两种格式混用在同一上下文里可能产生状态不兼容。

## 其他功能

### Grok / xAI

网关支持通过 xAI OAuth 接入 Grok 订阅账号，也支持标准 xAI API Key 账号。请在管理后台创建账号，加入 Grok 分组，再创建分配给该分组的 Sub2API API Key。Responses、Chat Completions、Claude 兼容 Messages 转换以及支持的图片/视频端点以当前版本的实现和管理后台说明为准。

### 简易模式

个人或内部部署可以使用：

```dotenv
RUN_MODE=simple
SIMPLE_MODE_CONFIRM=true
```

简易模式会隐藏 SaaS 功能并跳过计费/余额校验。共享服务不要在未理解访问控制和计费差异的情况下启用它。

### 异步图片任务

长时间运行的图片生成和编辑请求可以使用：

```text
POST /v1/images/generations/async
POST /v1/images/edits/async
GET  /v1/images/tasks/{task_id}
```

请求体、轮询和返回结构见 [`docs/ASYNC_IMAGE_TASKS.md`](docs/ASYNC_IMAGE_TASKS.md)。

## 从源码构建

### 环境要求

- Go **1.27.0**。
- 与前端工具链兼容的 Node.js；Docker 构建使用 Node 24 和 pnpm 9。
- PostgreSQL 15 或更高版本。
- Redis 7 或更高版本。

### 构建步骤

```bash
git clone https://github.com/TheEarlyWinter/sub2api-m37.git
cd sub2api-m37

corepack enable
corepack prepare pnpm@9 --activate
pnpm --dir frontend install --frozen-lockfile
pnpm --dir frontend run build

cd backend
go build -tags embed -o sub2api ./cmd/server
```

`-tags embed` 不能省略，它会将已经编译好的前端嵌入 Go 二进制。首次启动时从 `backend/` 目录运行 `./sub2api`。如果还没有配置文件，请使用 setup 向导配置 PostgreSQL、Redis 和初始管理员。`deploy/config.example.yaml` 是完整参考模板，复制前请先理解 setup 行为；预先创建配置文件可能会跳过首次 setup 向导。

后续启动可按部署布局设置 `CONFIG_FILE` 或 `DATA_DIR`。不要提交包含密码、Token、OAuth 凭据或代理地址的完整 `config.yaml`。

### 开发模式

```bash
# 后端
cd backend
go run ./cmd/server

# 另开终端运行前端
cd frontend
pnpm run dev
```

修改 `backend/ent/schema` 后需要重新生成代码：

```bash
cd backend
go generate ./ent
go generate ./cmd/server
```

本版本的构建、部署和健康检查已经完成验证。当前 README 仅是文档修改，不需要重复运行完整项目测试套件。

## 升级、备份与回滚

升级同时涉及数据库迁移和应用镜像替换。替换运行中的容器前：

1. 记录当前应用镜像 tag/digest，并将正在使用的 Compose 文件和 `.env` 复制到私有备份目录。
2. 创建并验证 PostgreSQL dump，将校验和与 dump 放在一起保存。
3. 使用本地目录版 Compose 时，备份 `data/`、`postgres_data/` 和 `redis_data/`。
4. 新镜像完成健康检查和冒烟检查前，不要删除旧镜像。

替换应用镜像：

```bash
docker compose up -d --force-recreate sub2api
docker compose ps
curl -fsS http://127.0.0.1:8080/health
```

回滚应用镜像时，将 `docker-compose.override.yml` 中的镜像 tag 改回旧版本，再执行：

```bash
docker compose up -d --force-recreate sub2api
curl -fsS http://127.0.0.1:8080/health
```

如果新版本已经改变数据库结构，只有在停止应用并确认恢复方案后才恢复数据库 dump。不要把“回滚镜像”和“恢复数据库”混成一个无条件操作，数据库恢复可能覆盖升级后产生的新写入。

## 仓库结构

```text
backend/       Go 后端、网关、账号、调度和生成的 Ent 代码
frontend/      Vue 前端与管理后台
deploy/        Compose 文件、环境变量模板、Docker 构建辅助文件和配置模板
docs/          支付、网关、安全、异步任务和集成文档
assets/        Logo 与仓库资源
```

常用参考：

- [`deploy/docker-compose.local.yml`](deploy/docker-compose.local.yml)：本地目录版 PostgreSQL/Redis 部署。
- [`deploy/docker-compose.standalone.yml`](deploy/docker-compose.standalone.yml)：仅运行应用、连接外部数据库和缓存。
- [`deploy/.env.example`](deploy/.env.example)：环境变量参考。
- [`deploy/config.example.yaml`](deploy/config.example.yaml)：完整 YAML 配置参考。
- [`deploy/DOCKER.md`](deploy/DOCKER.md)：Docker 部署说明。
- [`DEV_GUIDE.md`](DEV_GUIDE.md)：开发约定。
- [`docs/PLUGIN_DEVELOPMENT.md`](docs/PLUGIN_DEVELOPMENT.md)：插件集成说明。

## 许可证

本项目基于 [GNU Lesser General Public License v3.0 或更高版本](LICENSE) 授权。

上游项目及其贡献者保留各自的版权和许可。此定制版不提供任何第三方服务、账号、凭据或付费功能的访问权。
