# xy-go-gin-server

将 xy-nestjs-server 迁移为 Go 1.26 + Gin + GORM 服务。

## 运行

复制 .env.example 为 .env，填写数据库、JWT 和 RSA 配置，然后执行：

    go run ./cmd/migrate up
    go run ./cmd/server

默认 API 地址为 http://localhost:3000/api。OpenAPI 文档入口为 /api/docs 和 /api/docs-json。

## 初始化根管理员

    go run ./cmd/admin-init

## 测试

    go test ./...
    go test -race ./...
    go test -cover ./...

图片处理的完整能力需要安装 libvips，并使用 -tags=libvips 构建。无 libvips 环境会返回明确错误。
