# xy-go-gin-server

基于 Go 的后端服务，使用 Gin 提供 HTTP API，GORM 访问 MySQL，JWT 完成身份认证，Argon2id 完成密码哈希。当前包含管理员与 RBAC、用户与登录会话、文章与审核、资源库、图片处理与上传、审计日志等能力。

## 技术栈

| 组件 | 说明 |
|------|------|
| Go 1.26 | 编程语言 |
| Gin | HTTP 框架 |
| GORM | ORM（单数表名策略） |
| MySQL 8.4 | 数据库 |
| golang-migrate | 版本化 SQL 迁移 |
| JWT (HS256) | 访问令牌与刷新令牌 |
| Argon2id | 密码哈希 |
| RSA-OAEP-SHA256 | 管理员登录密码传输 |
| govips / libvips | 图片解码、缩放与编码 |
| 阿里云 OSS SDK v2 | 可选对象存储 |
| Docker Compose | 本地 MySQL、迁移、应用与管理员工具编排 |
| OpenAPI 3.0 | 接口契约文档 |

## 简介与目标

`xy-go-gin-server` 是将 NestJS 服务迁移到 Go/Gin 的后端实现。目标是保留既有 `/api` 前缀、统一响应结构、业务错误码和鉴权语义，同时提供可复现的本地开发与容器化启动链路：

1. 一条 Compose 命令完成 MySQL 健康检查、数据库迁移和应用启动。
2. 默认使用真实 libvips 处理上传图片，默认写入本地存储；未配置 OSS 时不访问 OSS。
3. 管理员初始化与迁移解耦，默认启动不创建管理员。
4. 保持非 Docker 开发方式，并明确配置加载差异。

## 核心能力

- 健康检查：`GET /api/health`、`GET /api/health/ready`。
- 管理员与权限：管理员登录、刷新、注销、创建/更新/停用、角色与权限绑定。
- 用户与会话：用户查询、更新、开发环境登录、微信登录入口、刷新令牌轮换与失效控制。
- 文章与审核：文章分类、草稿、版本、提交审核、发布、驳回与公开文章查询。
- 资源库：文件夹树、图片列表/搜索、移动、重命名与批量上传。
- 图片上传：JPEG、PNG、WebP、AVIF、TIFF、GIF 校验、缩放与重新编码；文章封面禁止 GIF。
- 数据迁移：4 个版本化 SQL 迁移，应用启动不自动改表。
- OpenAPI：`/api/docs` 与 `/api/docs-json`（默认启用）。
- 审计：管理员关键操作写入审计日志。

## 快速开始

### 本地环境要求

- Go 1.26 或更高版本。
- Docker Engine 与 Docker Compose v2（推荐 Docker Desktop）。
- 非 Docker 运行需要可访问的 MySQL 8.4；完整图片处理还需要系统安装 libvips 开发库与 C 编译器。
- Windows 可使用 PowerShell；Linux/macOS 使用兼容 POSIX 的 shell。

### 1. 准备环境变量

Windows PowerShell：

```powershell
copy .env.example .env
```

Linux/macOS：

```bash
cp .env.example .env
```

编辑 `.env`，至少替换以下关键配置：

- `DB_DATABASE`、`DB_USERNAME`、`DB_PASSWORD`：Compose 用它们初始化 MySQL。`DB_USERNAME=root` 时使用 `DB_PASSWORD` 作为 root 密码，并在调用官方 `mysql:8.4` entrypoint 前移除 `MYSQL_USER`/`MYSQL_PASSWORD`，不会触发 `MYSQL_USER=root` 限制；`DB_USERNAME` 为非 root 用户（例如 `xy_app`）时仍创建普通用户并授予 `DB_DATABASE` 访问权限，root 密码同样使用 `DB_PASSWORD`。应用、迁移和管理员工具始终使用 `DB_USERNAME` + `DB_PASSWORD` 连接目标数据库。
- `DB_PORT`：Compose 中映射到宿主机 `127.0.0.1:${DB_PORT:-3306}`；容器内固定连接 `mysql:3306`。
- `APP_PORT`：Compose 中映射到宿主机 `127.0.0.1:${APP_PORT:-3000}`；应用容器内固定监听 3000。
- `JWT_SECRET`：不少于 32 个字符的高熵随机密钥。
- `AUTH_RSA_PRIVATE_KEY`：Base64 编码的 2048 位 PKCS#8 RSA 私钥 DER。可用 OpenSSL 生成：

Linux/macOS：

```bash
openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -outform DER | base64 | tr -d '\n'
```

Windows PowerShell（需可用 OpenSSL，Git for Windows 自带；DER 直接写入系统临时目录，读取后清理）：

```powershell
$keyFile = Join-Path ([System.IO.Path]::GetTempPath()) ("xy-go-rsa-" + [guid]::NewGuid().ToString("N") + ".der")
try {
    & openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -outform DER -out $keyFile
    if ($LASTEXITCODE -ne 0) { throw "openssl genpkey failed" }
    [Convert]::ToBase64String([System.IO.File]::ReadAllBytes($keyFile))
} finally {
    Remove-Item -LiteralPath $keyFile -Force -ErrorAction SilentlyContinue
}
```

- `WECHAT_LOGIN_ENABLED`：默认 `false`，Compose 不提供微信服务。
- `OSS_*`：默认留空，使用本地 `uploads/` 存储；四项凭据齐全时启用真实 OSS。

> 禁止将真实密钥、密码或连接串提交到代码仓库。`.env` 已在 `.gitignore` 中忽略，镜像构建也会通过 `.dockerignore` 排除；当前 `.gitignore` 未忽略 `.env.development` 与 `.env.test`，如创建这些文件请避免提交。
>
> Compose 会展开 `.env` 中的 `$` 变量；密码或密钥包含 `$` 时，请用单引号包裹该值，或按 Compose 规则写成 `$$`。

### 2. Docker 快启

先校验 Compose 展开结果（输出可能包含本地密钥，请勿分享）：

```bash
docker compose config
```

构建并启动：

```bash
docker compose up --build
```

需要后台运行时使用：

```bash
docker compose up --build -d
```

Compose 使用 `.env` 中的变量，构建本地镜像 `xy-go-gin-server:local`，并按依赖顺序启动：

1. `mysql`：`mysql:8.4`，`utf8mb4` / `utf8mb4_unicode_ci`，仅绑定 `127.0.0.1:${DB_PORT:-3306}`，容器内端口固定 3306。
2. `migrate`：与 `app` 使用同一镜像，等待 MySQL 健康后执行 `./migrate up`，退出后不再重启。
3. `app`：等待迁移成功退出后执行 `./server`，容器内端口固定 3000，宿主机默认 `127.0.0.1:3000`。
4. `admin-init`：位于 `tools` Profile，默认 `up` 不启动。

Compose 在容器内强制设置 `DB_ENABLED=true`、`DB_HOST=mysql`、`DB_PORT=3306`，并复用 `.env` 中现有 JWT、RSA、图片、限流、CORS、微信和 OSS 配置名，不要求额外填写数据库 DSN 或新增 `MYSQL_*` 变量。

`DB_USERNAME=root` 时，MySQL 容器入口会在调用官方 entrypoint 前移除 `MYSQL_USER` 和 `MYSQL_PASSWORD`，仅使用 `MYSQL_ROOT_PASSWORD=DB_PASSWORD` 初始化 root；非 root 时保持 `MYSQL_USER=DB_USERNAME`、`MYSQL_PASSWORD=DB_PASSWORD`、`MYSQL_ROOT_PASSWORD=DB_PASSWORD`。健康检查会按当前模式使用 root 或普通用户，通过 TCP 连接 `127.0.0.1:3306` 并查询 `DB_DATABASE`。

### 3. 服务依赖顺序

```text
mysql (service_healthy)
  └─> migrate (./migrate up, service_completed_successfully)
        └─> app (./server)
        └─> admin-init (tools profile, 手动执行)
```

迁移失败时退出码非 0，`app` 不会启动。第一版 Compose 仅为 `mysql` 配置健康检查。

### 4. 数据库迁移

`docker compose up --build` 会自动执行迁移。查看迁移日志：

```bash
docker compose logs -f migrate
```

查看 MySQL 日志：

```bash
docker compose logs -f mysql
```

单独重跑迁移：

```bash
docker compose run --rm migrate
```

回滚最近一次迁移：

```bash
docker compose run --rm migrate down
```

迁移文件位于 `migrations/`，容器内路径为 `/app/migrations`。`./migrate up` 在无待执行迁移时以 0 退出；任何迁移错误均以非 0 退出。

### 5. 初始化管理员

```bash
docker compose --profile tools run --rm admin-init
```

命令会交互式读取管理员用户名、密码和确认密码；在交互终端中密码输入不回显。管理员不存在时创建根管理员，已存在时更新密码并恢复为启用、根管理员和未删除状态。

`admin-init`、`migrate`、`app` 共享同一构建配置；本地不存在 `xy-go-gin-server:local` 时，`docker compose --profile tools run --rm admin-init` 会先构建镜像、启动 MySQL 并等待迁移成功，再进入交互终端。已有镜像时不会自动重建；代码变更后先执行 `docker compose build` 或 `docker compose up --build`。默认 `docker compose up` 不会启动它。

### 6. 非 Docker 启动

先准备 MySQL（可直接启动 Compose 数据库）：

```bash
docker compose up -d mysql
```

在项目根目录启动 HTTP 服务：

```bash
go run ./cmd/server
```

默认监听 `:3000`（由 `PORT` 控制，`APP_PORT` 仅作为回退）。非 Docker 下 `PORT` 优先于 `APP_PORT`；服务监听所有网卡，不限于回环地址。

完整图片处理需要带 libvips 构建：

```bash
go run -tags=libvips ./cmd/server
```

未安装 libvips 或未带构建标签时，上传会返回明确的 libvips 不可用错误，不会伪造上传成功。

在项目根目录执行数据库迁移：

```bash
go run ./cmd/migrate up
```

在项目根目录执行管理员初始化：

```bash
go run ./cmd/admin-init
```

`cmd/migrate` 和 `cmd/admin-init` 启动时会自动读取当前工作目录的 `.env`，不需要手动导出 `DB_*`；进程环境变量优先于 `.env`。`.env` 缺失时加载本身不报错，解析错误会明确失败；若最终缺少所需数据库变量，命令仍会按现有错误提示失败。请在项目根目录执行，以使用当前目录的 `.env` 和 `migrations/`。

#### 非 Docker 的 dotenv 加载规则

- `cmd/server` 通过 `app/config` 加载配置：进程环境变量 > `.env` / `.env.development` / `.env.development.local` > `config/config.yaml` 默认值；`NODE_ENV=test` 时读取 `.env.test` / `.env.test.local`。`NODE_ENV=production` 时不读取 `.env`，且必须通过进程环境提供 `DB_*`。
- `cmd/migrate` 和 `cmd/admin-init` 启动时调用 `config.LoadDotEnv`，只读取当前工作目录 `.env`，不读取 `.env.development` 等其他 dotenv 文件；已存在的进程环境变量不会被覆盖。
- `cmd/migrate` 直接由 `DB_HOST`、`DB_PORT`、`DB_USERNAME`、`DB_PASSWORD`、`DB_DATABASE` 内部组装迁移连接，并对 URL 中的用户名和密码做一次编码，使 `%`、`+` 等特殊字符保持原始口令语义；不读取 `MYSQL_MIGRATE_URL`。
- `cmd/admin-init` 优先使用 `MYSQL_DSN`；未设置时由现有 `DB_*` 内部生成 go-sql-driver DSN，不需要新增数据库变量。`MYSQL_DSN` 中的密码是原始值，不要再做 URL 编码。

若显式设置 `MYSQL_DSN`，请从已有 `DB_*` 构造，避免在双引号中直接写入口令而被 shell 展开（含 `$` 的口令尤其注意）；手写 DSN 字面量时应使用单引号。`MYSQL_DSN` 可来自进程环境变量或当前目录 `.env`，进程环境变量优先。

- Production deployment must set `NODE_ENV=production` explicitly and provide complete startup configuration through the process environment (`DB_*`, `JWT_SECRET`, `AUTH_RSA_PRIVATE_KEY`, and all four production OSS fields); production mode does not load `.env`. The Compose default `NODE_ENV=development` remains for local quick-start only.

## 项目目录

```text
cmd/
  server/          HTTP 服务入口
  migrate/         数据库迁移入口（up / down）
  admin-init/      交互式创建或更新根管理员
app/
  bootstrap/       组合根、依赖组装、数据库打开、HTTP 生命周期
  config/          配置加载、校验与 dotenv 读取
  database/        MySQL 连接与事务上下文
  ginext/          Gin 请求绑定与响应包装
  middleware/      请求 ID、鉴权、权限与限流
  model/           持久化模型
  module/          按业务域划分的模块
  response/        统一响应体与业务错误码
  router/          HTTP 内核、全局中间件、文档与静态文件服务
  security/        Argon2id、JWT、RSA 密码传输
config/config.yaml 应用默认配置（globalPrefix、端口、数据库、图片等）
docs/openapi.yaml  OpenAPI 3.0 契约文件（内容为 JSON）
migrations/        版本化 SQL 迁移
tests/             配置、模块、路由与安全测试
Dockerfile         多阶段 Go/libvips 镜像构建
docker-compose.yml MySQL、migrate、app、admin-init 编排
.dockerignore      构建上下文排除规则
.env.example       环境变量示例
AGENTS.md          项目开发规范
```

### 模块结构与依赖方向

- `app/router/router.go` 只保留 HTTP 内核、全局中间件、API 前缀、文档/静态资源、404/405 与 HEAD 语义，不直接构造或注册业务模块。
- `app/bootstrap/` 是唯一组合根，按账号/RBAC、内容、媒体等领域分文件编排跨模块依赖、模块顺序和进程生命周期；不保留与模块根并行的 repository/service/handler 构造或路由注册路径。
- `app/module/` 按业务域划分。每个有路由的模块通过自己的 `module.go`（单 package 的 `health` 模块同样提供 `module.go`）暴露 `NewModule` 与 `RegisterRoutes`；模块根负责本模块 repository/service/transport 装配、路由注册和生命周期，根包保留现有公开构造器、DTO 与导出别名以兼容既有调用方。
- `auth.Module` owns the session cleanup worker `Start/Stop`; the production composition root binds both auth cleanup and `article.Module` read-recorder lifecycle. `articlecategory.Module.SetReferences(article.Module.Store)` 显式完成两阶段引用检查回接；`article` 消费 `articlecategory.Service` 和分类查询能力，不再把业务查询/引用检查放回 Handler。`authorization` 是无路由的跨模块能力服务，由组合根构造后注入账号/权限模块。
- 复杂模块按真实职责使用子包：`dto/` 放 DTO 与 Validate/ValidationSchema；`contract/` 只放跨子包/跨模块必要窄接口与稳定类型；`repository/` 放 GORM/memory 适配器；`service/` 放业务能力；`transport/` 放 HTTP 绑定与路由；`storage/`、`processor/`、`session/`、`wechat/` 放外部能力适配器。简单模块（如 `user`、`health`、`authorization`）不强行按类型拆目录。
- 模块根负责适配器选择：`admin` 选择 memory/GORM repository，`auth` 选择 memory/GORM session store，`upload` 选择 build-tagged processor 与 memory/OSS/local storage，`article`/`asset` 在兼容入口归一化 typed-nil 上传能力；其中 `asset.Dependencies.Uploads` 保留基线 `*upload.Service` 公开字段类型，模块根显式转换为内部 `service.Dependencies.Uploads`（`contract.Uploader`），fake/窄接口用例走内部 `service.Dependencies` 注入边界。内部 `service/` 只接受注入的窄接口，不直接 import 本模块的 `repository`、`processor`、`session`、`storage`、`wechat` 或 `transport`；保留的根包 `NewService`/`NewModule` 作为兼容 wrapper。
- `article/contract` 保持 HTTP 框架无关；`MultipartParser` 定义在 `article/transport`，根包 `article.MultipartParser` 仅保留兼容别名。导入方向固定为：`router` -> `bootstrap` -> 模块根 -> 模块子包；`transport` -> `service`/`dto`/`contract`；`service` -> `contract`/`dto`；`repository` -> `contract`/`dto`/`model`；`contract` 保持 leaf，只依赖 `dto`、其他模块的 `contract` 或共享 `model`，不得依赖 Gin/`net/http`。子包不得反向 import 模块根，`repository` 不得 import `service`/`transport`，跨模块能力通过窄接口注入。
- 新增业务模块时：在 `app/module/<name>/` 增加 `module.go` 与需要的 `dto/`、`contract/`、`repository/`、`service/`、`transport/`，在 `app/bootstrap/` 按依赖顺序显式装配并加入路由清单；不要在 `router.go` 中逐模块注册，不要引入运行时 DI 生成器或新的 Web 框架。
- `tests/architecture/` 会检查 `router` 不依赖业务模块、包导入无环、子包导入方向（含 `service` 禁止依赖具体适配器、`contract` 禁止依赖 HTTP 框架）及路由/菜单权限码与 `permission` 注册表一致；调整结构后运行 `go test ./tests/architecture`。

## 命令入口

| 命令 | 用途 |
|------|------|
| `go run ./cmd/server` | 启动 HTTP 服务 |
| `go run ./cmd/migrate up` | 执行数据库迁移 |
| `go run ./cmd/migrate down` | 回滚最近一次迁移 |
| `go run ./cmd/admin-init` | 交互式创建或更新根管理员 |
| `docker compose up --build` | 构建并启动 MySQL、迁移和应用 |
| `docker compose --profile tools run --rm admin-init` | 启动依赖并初始化管理员 |
| `go test ./...` | 执行全部测试 |

## 配置说明

`.env.example` 包含全部现有配置项及注释。配置优先级：

1. 进程环境变量（包括 Compose 注入的 `environment`），不会被 dotenv 文件覆盖。
2. dotenv 文件：`cmd/server` 在非生产环境读取 `.env`、`.env.development`、`.env.development.local`（`NODE_ENV=test` 时读取 `.env.test`、`.env.test.local`）；`cmd/migrate` 与 `cmd/admin-init` 只读取当前工作目录 `.env`。
3. `config/config.yaml` 默认值（仅 `cmd/server` 使用）。

主要配置分组：

| 分组 | 变量 | 说明 |
|------|------|------|
| 应用 | `NODE_ENV`、`PORT`、`APP_PORT`、`APP_JSON_BODY_LIMIT`、`CORS_ORIGINS` | 运行环境、监听端口、请求体上限与 CORS 来源 |
| 数据库 | `DB_ENABLED`、`DB_HOST`、`DB_PORT`、`DB_USERNAME`、`DB_PASSWORD`、`DB_DATABASE` | MySQL 连接；Compose 在容器内强制启用并指向 `mysql:3306` |
| JWT | `JWT_SECRET`、`JWT_ACCESS_TOKEN_EXPIRES_IN`、`JWT_REFRESH_TOKEN_EXPIRES_IN` | 访问令牌与刷新令牌 |
| 密码传输 | `AUTH_RSA_PRIVATE_KEY` | 2048 位 RSA PKCS#8 DER 的 Base64 编码 |
| 微信 | `WECHAT_LOGIN_ENABLED`、`WECHAT_APP_ID`、`WECHAT_APP_SECRET` | 默认关闭；启用时校验参数并调用真实微信接口 |
| 文档 | `SWAGGER_ENABLED` | 控制 `/api/docs` 与 `/api/docs-json`，默认开启 |
| 限流 | `THROTTLE_TTL`、`THROTTLE_LIMIT` | 时间窗口（毫秒）与窗口内最大请求数 |
| 对象存储 | `OSS_REGION`、`OSS_BUCKET`、`OSS_ACCESS_KEY_ID`、`OSS_ACCESS_KEY_SECRET`、`OSS_PUBLIC_BASE_URL` | 四项凭据齐全时启用 OSS，否则使用本地存储 |
| 图片 | `IMAGE_QUALITY`、`IMAGE_MAX_WIDTH`、`IMAGE_MAX_HEIGHT`、`IMAGE_MAX_FILE_SIZE`、`IMAGE_MAX_FILES` | 质量、最大宽高、单文件上限与单次文件数 |

Compose 额外支持可选 `TZ`（默认 `Asia/Shanghai`）；Compose 会在容器内根据 `DB_*` 生成 `MYSQL_DSN`，不需要写入 `.env`。非 Docker 直接运行 `cmd/admin-init` 时会自动读取当前目录 `.env`，也可通过进程环境变量提供 `MYSQL_DSN` 或 `DB_*`。

## API 文档与健康检查

服务使用 `/api` 作为统一业务前缀（来自 `config/config.yaml` 的 `globalPrefix`）。

### 健康检查

```bash
curl http://localhost:3000/api/health
curl http://localhost:3000/api/health/ready
```

- `/api/health` 返回进程存活状态与当前环境。
- `/api/health/ready` 在数据库启用时执行 `SELECT 1`，返回 `status: ready` / `checks.database: up`；数据库不可用时返回 `not_ready` / `down`。

### OpenAPI 与 Swagger UI

真实 OpenAPI 路由为：

- `http://localhost:3000/api/docs-json`：返回 `docs/openapi.yaml` 的原始内容（该文件内容为 OpenAPI JSON）。
- `http://localhost:3000/api/docs`：Swagger UI 页面，默认从 `/api/docs-json` 加载契约。

`SWAGGER_ENABLED=true` 时注册这两个路由；设为 `false` 并重启后关闭。仓库内契约源文件为 `docs/openapi.yaml`，接口变更必须同步更新。

### 响应格式

成功响应统一为：

```json
{
  "code": 0,
  "message": "success",
  "data": {}
}
```

普通业务错误返回 HTTP 200 和对应业务码；公开文章详情不存在返回 HTTP 404；未预期异常返回 HTTP 500 与 `code: 50000`。`X-Request-ID` 会写入响应头。主要业务码：`40001` 参数错误、`40100` 未认证、`40101` 刷新令牌失效、`40300` 权限不足、`40400` 资源不存在、`40900`-`40904` 冲突、`42200` 不可处理、`42900` 限流、`50000` 内部错误。

## 图片处理与 libvips

- Dockerfile 在 Debian `golang:1.26-bookworm` 构建阶段安装 `build-essential`、`pkg-config`、`libvips-dev`，使用 `CGO_ENABLED=1` 与 `-tags=libvips` 构建 `server`、`migrate`、`admin-init`。
- 运行阶段使用 `debian:bookworm-slim`，安装 `libvips42`、`ca-certificates`、`tzdata`，以非 root 用户 `app` 运行。
- 支持 JPEG、PNG、WebP、AVIF、TIFF、GIF；按 `IMAGE_MAX_WIDTH`、`IMAGE_MAX_HEIGHT` 等比缩放并按 `IMAGE_QUALITY` 重新编码。AVIF/TIFF 输出为 WebP；文章封面禁止 GIF。
- 默认限制：单文件 30 MiB、单次最多 50 个文件、批量处理后内存预算 64 MiB；可由现有图片变量调整文件与尺寸限制。
- 未启用 OSS 时，处理后的文件写入工作目录下 `uploads/`；Compose 中对应 `/app/uploads` 命名卷 `xy_go_gin_uploads`。文件通过 `/images/...` 与 `/assets/...` 静态路由读取；静态路由经过全局请求 ID、CORS、限流等中间件，但不需要登录鉴权。
- 未配置 OSS 时不创建 OSS 客户端，也不访问 OSS；OSS 存储失败会返回错误，不会伪装成功。

## 外部服务配置

- **MySQL**：由 Compose 提供 `mysql:8.4`，仅绑定宿主机回环地址；`migrate`、`app`、`admin-init` 通过服务名 `mysql:3306` 访问。
- **微信**：不纳入 Compose。`WECHAT_LOGIN_ENABLED=false` 时默认关闭；设为 `true` 时必须同时提供 `WECHAT_APP_ID` 和 `WECHAT_APP_SECRET`，服务会使用真实微信 `jscode2session` 接口。
- **阿里云 OSS**：不纳入 Compose。`OSS_REGION`、`OSS_BUCKET`、`OSS_ACCESS_KEY_ID`、`OSS_ACCESS_KEY_SECRET` 全部非空时启用真实 OSS SDK；否则回退本地存储。`OSS_PUBLIC_BASE_URL` 仅用于生成公开访问地址。
- 其他外部基础设施不在第一版 Compose 范围内。

## 数据库与迁移

- 数据库使用 MySQL 8.4、`utf8mb4` 字符集和 `utf8mb4_unicode_ci` 排序规则。
- 迁移文件：`000001` 管理员/RBAC/审计、`000002` 用户/会话、`000003` 文章、`000004` 资源库。
- Compose 使用固定命名卷 `xy_go_gin_mysql_data`，不引入 `MYSQL_DATA_PATH`。
- `DB_USERNAME`、`DB_PASSWORD`、`DB_DATABASE` 只在 MySQL 数据目录首次初始化时生效。已有卷修改这些值不会自动修改数据库中的用户、密码或库名；需要执行 SQL 变更，或使用 `docker compose down -v` 删除卷后重新初始化（会丢失全部数据库数据）。
- 应用启动不会自动迁移或修改表结构；`./migrate up` 必须成功后才允许 `app` 启动。

## 日志、停止、重启与清理

查看应用日志：

```bash
docker compose logs -f app
```

查看迁移日志：

```bash
docker compose logs -f migrate
```

查看 MySQL 日志：

```bash
docker compose logs -f mysql
```

服务日志输出到容器 stdout/stderr；服务端错误日志使用 `slog`，不会记录密码、JWT、RSA 私钥或数据库连接串。

停止、重启与清理：

```bash
docker compose stop
docker compose start
docker compose restart app
docker compose down
docker compose down -v
```

- `docker compose stop` / `start`：停止或恢复现有容器，保留命名卷。
- `docker compose down`：删除容器和网络，但保留 `xy_go_gin_mysql_data` 与 `xy_go_gin_uploads`，数据库和本地上传文件继续保留。
- `docker compose down -v`：同时删除上述命名卷，数据库数据和 Compose 本地上传文件全部清除，不可恢复。

## 安全要点

- 密码仅以 Argon2id 哈希存储，使用独立随机盐。
- JWT 强制校验 HS256 算法、签发方与过期时间；刷新令牌只保存哈希并支持轮换、重放失效与注销。
- 管理员登录密码通过 RSA-OAEP-SHA256 密文传输，服务端私钥来自 `AUTH_RSA_PRIVATE_KEY`。
- 密码、哈希、JWT、RSA 私钥、OSS 凭据和数据库连接串不写入日志，也不写入镜像。
- 数据库访问使用参数化查询；错误响应不暴露内部堆栈或敏感信息。
- 上传文件校验 MIME 与实际图片格式，限制文件大小、数量、尺寸和 GIF 像素，静态文件只提供存储根目录内的普通文件。
- 生产环境应通过 HTTPS 反向代理暴露服务，并在网关层补充安全响应头与访问控制。

## 测试、构建与验证

### Go 检查

```bash
gofmt -w app cmd tests
go vet ./...
go test ./...
# -race 需要 CGO 和 C 编译器；Windows 无 gcc 时请使用 Linux 容器
go test -race ./...
```

Linux 容器中执行 race：

```bash
docker run --rm -v "$PWD:/src" -w /src golang:1.26-bookworm go test -race ./...
```

项目测试位于外部 `tests/` 包，`go test -cover ./...` 对测试包会显示 `[no statements]`，不能作为代码覆盖率依据。按被测包指定 `-coverpkg`，并将 profile 写入系统临时目录（不在仓库根目录生成文件）：

Linux/macOS：

```bash
COVERAGE_PROFILE="$(mktemp "${TMPDIR:-/tmp}/xy-go-upload-cover.XXXXXX")"
go test -count=1 -cover -coverpkg=github.com/nixwai/xy-go-gin-server/app/module/upload -coverprofile="$COVERAGE_PROFILE" ./tests/module/upload
go tool cover -func="$COVERAGE_PROFILE"
rm -f "$COVERAGE_PROFILE"
```

Windows PowerShell：

```powershell
$cover = Join-Path ([System.IO.Path]::GetTempPath()) "xy-go-upload-cover-$([guid]::NewGuid().ToString('N')).out"
go test -count=1 -cover '-coverpkg=github.com/nixwai/xy-go-gin-server/app/module/upload' "-coverprofile=$cover" ./tests/module/upload
go tool cover "-func=$cover"
Remove-Item -LiteralPath $cover -Force -ErrorAction SilentlyContinue
```

项目目标覆盖率不低于 80%；需区分本次新增逻辑与既有包基线。无 libvips 的普通构建会使用明确的不可用处理器；完整图片处理验证应在 Linux 环境安装 libvips 并使用 `-tags=libvips`。

### Docker 验证

```bash
docker compose config
docker compose --profile tools config
docker compose build
docker compose up --build
```

验证容器用户、动态库链接与健康状态：

```bash
docker compose exec app id
docker compose exec app ldd /app/server
curl http://localhost:3000/api/health
curl http://localhost:3000/api/health/ready
curl http://localhost:3000/api/docs-json
```

预期：`app` 以非 root 用户运行，`/app/server` 链接 `libvips.so.42`，健康检查返回 `code: 0`，OpenAPI 路由可读取契约。MySQL 健康检查在 root 模式使用 `root` + `MYSQL_ROOT_PASSWORD`，在非 root 模式使用 `MYSQL_USER` + `MYSQL_PASSWORD`，通过 TCP 验证目标数据库可查询。

## FAQ

### 为什么 `docker compose config` 提示缺少 `DB_*` 或密钥？

Compose 要求 `DB_DATABASE`、`DB_USERNAME`、`DB_PASSWORD`、`JWT_SECRET`、`AUTH_RSA_PRIVATE_KEY` 非空。先复制 `.env.example` 为 `.env` 并替换占位值；进程环境变量会覆盖 `.env` 中的同名配置。

### `DB_USERNAME=root` 时 MySQL 如何初始化？

官方 `mysql:8.4` 镜像不允许 `MYSQL_USER=root`，Compose 会在调用其 entrypoint 前移除 `MYSQL_USER` 和 `MYSQL_PASSWORD`，并继续将 `DB_PASSWORD` 作为 `MYSQL_ROOT_PASSWORD`；`MYSQL_DATABASE` 仍使用 `DB_DATABASE`。应用、迁移和管理员工具继续使用 `DB_USERNAME=root` 与 `DB_PASSWORD` 连接目标数据库。`DB_USERNAME` 为非 root 用户时，Compose 保持 `MYSQL_USER=DB_USERNAME`、`MYSQL_PASSWORD=DB_PASSWORD`、`MYSQL_ROOT_PASSWORD=DB_PASSWORD`，由官方 entrypoint 创建普通用户并授权目标数据库。

### 修改 `.env` 中的数据库密码后为什么不生效？

MySQL 官方镜像只在数据卷为空时初始化用户和密码。已有 `xy_go_gin_mysql_data` 卷时，修改 `.env` 不会更新已有账号；请通过 SQL 修改，或在确认可删除数据后执行 `docker compose down -v` 重新初始化。

### `go run ./cmd/migrate` 或 `go run ./cmd/admin-init` 如何使用 `.env`？

这两个命令启动时会自动读取当前工作目录的 `.env`，已存在的进程环境变量优先，不需要手动导出 `DB_*`；`.env` 缺失时加载本身不报错，解析错误会明确失败，缺少所需数据库变量时仍会按现有逻辑报错。`cmd/migrate` 使用 `DB_*` 内部构造连接并忽略 `MYSQL_MIGRATE_URL`；`cmd/admin-init` 优先读取 `MYSQL_DSN`，未设置时由 `DB_*` 构造 DSN。Compose 会在容器内注入对应连接配置。

### 上传返回 libvips 不可用或上传失败？

- 非 Docker 运行未安装 libvips 或未使用 `-tags=libvips`：使用 Compose 或安装 libvips 后重新构建。
- 本地存储不可写：检查 `uploads/` 或容器 `/app/uploads` 权限。
- 配置了 OSS：确认四项 OSS 凭据和桶配置有效；未配置 OSS 时不会访问 OSS。

### 为什么 `/api/docs` 返回 404？

检查 `.env` 中 `SWAGGER_ENABLED` 是否为 `true`，修改后重启 `app`。默认配置为启用。

### 修改端口后容器内仍监听 3000 或 3306？

容器内端口是固定的：应用监听 3000，MySQL 监听 3306。宿主机端口通过 `APP_PORT`（应用）和 `DB_PORT`（数据库）映射，且只绑定 `127.0.0.1`。非 Docker 运行时，`PORT` 优先于 `APP_PORT`。

## 开发流程

1. 明确接口契约、业务码、数据模型和安全边界。
2. 更新 `docs/openapi.yaml`。
3. 编写失败测试，再实现最小可行代码。
4. 执行 `gofmt`、`go vet ./...`、`go test ./...` 与 Linux 容器中的 `go test -race ./...`。
5. 涉及图片处理时在带 libvips 的 Linux 环境中验证真实上传。
6. 检查 `git diff`，确认没有密钥和敏感信息。
7. 使用 Conventional Commit 提交变更。

## 相关文档

- [AGENTS.md](AGENTS.md) — 项目开发规范与约定
- [docs/openapi.yaml](docs/openapi.yaml) — OpenAPI 3.0 接口契约
- [.env.example](.env.example) — 环境变量示例与说明
- [docker-compose.yml](docker-compose.yml) — 本地服务编排
