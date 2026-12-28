package router

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"github.com/nixwai/xy-go-gin-server/docs"
	"go.yaml.in/yaml/v3"
)

func registerDocs(api *gin.RouterGroup, configuredPath string) error {
	pathPrefix := strings.Trim(configuredPath, "/")
	if pathPrefix == "" {
		pathPrefix = "docs"
	}
	var document any
	if err := yaml.Unmarshal(docs.OpenAPIYAML, &document); err != nil {
		return fmt.Errorf("parse OpenAPI document: %w", err)
	}
	jsonDocument, err := json.Marshal(document)
	if err != nil {
		return fmt.Errorf("encode OpenAPI JSON: %w", err)
	}
	api.GET("/"+pathPrefix+"-json", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/json; charset=utf-8", jsonDocument)
	})
	api.GET("/"+pathPrefix+"-yaml", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/yaml; charset=utf-8", docs.OpenAPIYAML)
	})
	api.GET("/"+pathPrefix, func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(swaggerHTML("./"+pathPrefix+"/")))
	})
	api.GET("/"+pathPrefix+"/*filepath", func(c *gin.Context) {
		serveSwaggerPath(c, pathPrefix, jsonDocument)
	})
	return nil
}

func serveSwaggerPath(c *gin.Context, pathPrefix string, jsonDocument []byte) {
	requestPath := c.Param("filepath")
	mountPrefix := "/" + pathPrefix
	if requestPath == mountPrefix {
		requestPath = "/"
	} else if strings.HasPrefix(requestPath, mountPrefix+"/") {
		requestPath = strings.TrimPrefix(requestPath, mountPrefix)
	}
	switch requestPath {
	case "/", "/index.html":
		baseURL := "./" + pathPrefix + "/"
		if strings.HasSuffix(c.Request.URL.Path, "/") {
			baseURL = "./"
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(swaggerHTML(baseURL)))
		return
	case "/swagger-ui-init.js":
		c.Data(http.StatusOK, "application/javascript; charset=utf-8", swaggerInitJS(jsonDocument))
		return
	}
	name := strings.TrimPrefix(requestPath, "/")
	cleaned := path.Clean("/" + name)
	if cleaned == "/" || strings.Contains(cleaned, "..") {
		response.Fail(c, response.New(response.CodeNotFound, "请求的资源不存在"))
		return
	}
	name = strings.TrimPrefix(cleaned, "/")
	content, err := docs.SwaggerUI.ReadFile("swagger-ui/" + name)
	if err != nil {
		response.Fail(c, response.New(response.CodeNotFound, "请求的资源不存在"))
		return
	}
	contentType := "application/octet-stream"
	switch path.Ext(name) {
	case ".css":
		contentType = "text/css; charset=utf-8"
	case ".js":
		contentType = "application/javascript; charset=utf-8"
	case ".html":
		contentType = "text/html; charset=utf-8"
	case ".png":
		contentType = "image/png"
	case ".txt", "":
		contentType = "text/plain; charset=utf-8"
	}
	c.Data(http.StatusOK, contentType, content)
}

func swaggerHTML(baseURL string) string {
	return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <title>Swagger UI</title>
  <link rel="stylesheet" type="text/css" href="` + baseURL + `swagger-ui.css">
  <link rel="icon" type="image/png" href="` + baseURL + `favicon-32x32.png" sizes="32x32">
  <link rel="icon" type="image/png" href="` + baseURL + `favicon-16x16.png" sizes="16x16">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="` + baseURL + `swagger-ui-bundle.js"></script>
  <script src="` + baseURL + `swagger-ui-standalone-preset.js"></script>
  <script src="` + baseURL + `swagger-ui-init.js"></script>
</body>
</html>`
}

func swaggerInitJS(document []byte) []byte {
	return []byte(`window.onload = function() {
  const spec1 = ` + string(document) + `;
  window.ui = SwaggerUIBundle({
    spec: spec1,
    dom_id: '#swagger-ui',
    deepLinking: true,
    presets: [SwaggerUIBundle.presets.apis, SwaggerUIStandalonePreset],
    plugins: [SwaggerUIBundle.plugins.DownloadUrl],
    layout: 'StandaloneLayout'
  });
};`)
}
