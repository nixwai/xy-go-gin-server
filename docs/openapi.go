// Package docs embeds the OpenAPI contract and development Swagger UI assets.
package docs

import "embed"

// OpenAPIYAML is the repository OpenAPI document shared with NestJS contract checks.
//
//go:embed openapi.yaml
var OpenAPIYAML []byte

// SwaggerUI contains the local swagger-ui-dist assets used in development.
//
//go:embed swagger-ui/*
var SwaggerUI embed.FS
