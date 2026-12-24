package ginext

import (
	"bytes"
	"encoding/json"
	"io"
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// JSONBodyLimit bounds and validates the JSON body before the route runs its guards.
func JSONBodyLimit(limit int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		contentType, _, _ := mime.ParseMediaType(c.GetHeader("Content-Type"))
		if contentType != "application/json" || c.Request.Body == nil {
			c.Next()
			return
		}
		source := c.Request.Body
		body, err := io.ReadAll(http.MaxBytesReader(c.Writer, source, limit))
		_ = source.Close()
		if err != nil {
			response.Fail(c, bodyError(err))
			c.Abort()
			return
		}
		trimmed := bytes.TrimSpace(body)
		if len(body) != 0 && (len(trimmed) == 0 || (trimmed[0] != '{' && trimmed[0] != '[') || !json.Valid(trimmed)) {
			response.Fail(c, badRequest())
			c.Abort()
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewReader(body))
		c.Next()
	}
}
