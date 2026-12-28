// Package docs 嵌入 OpenAPI 契约和开发用 Swagger UI 资源。
package docs

import "embed"

// OpenAPIYAML 保存与契约检查共用的仓库 OpenAPI 文档。
//
//go:embed openapi.yaml
var OpenAPIYAML []byte

// SwaggerUI 包含开发环境使用的本地 swagger-ui-dist 资源。
//
//go:embed swagger-ui/*
var SwaggerUI embed.FS
