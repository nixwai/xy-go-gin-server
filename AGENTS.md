# xy-go-gin-server 开发规范

本项目将 xy-nestjs-server 的业务和 HTTP 契约迁移到 Go/Gin。go-game-server 仅作为 Go 工程结构参考。

## 结构

- 入口位于 cmd/server、cmd/migrate 和 cmd/admin-init。
- 核心代码位于 app，不使用 internal。
- 共享基础设施位于 bootstrap、config、database、ginext、middleware、response 和 security。
- 业务模块按领域位于 app/module，每个模块负责 Handler、Service、Repository、DTO 和路由注册。
- 持久化模型位于 app/model，数据库迁移位于 migrations。
- 测试统一位于 tests。

## 契约

- API 前缀默认是 /api，GET 只读，POST 承载变更操作。
- 成功响应为 {code:0,message:success,data:...}。
- 普通业务错误返回 HTTP 200 并使用 NestJS 业务码。公开文章详情不存在返回 HTTP 404，未预期异常返回 HTTP 500。
- 需要认证的路由使用 Authorization: Bearer <accessToken>。
- JSON 请求拒绝未知字段，业务 ID 按字符串返回。
- 请求追踪 ID 通过 X-Request-ID 响应头返回。

## 验证

执行 gofmt、go vet ./...、go test ./...、go test -race ./... 和 go test -cover ./...。

带 libvips 的完整图片处理验证使用 Linux 环境和 -tags=libvips。普通构建在没有 libvips 时返回明确的不可用错误，不得伪造上传成功。
