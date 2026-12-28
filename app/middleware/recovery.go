package middleware

import (
	"errors"
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// Recovery converts panics into the standard internal-error envelope.
func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		slog.ErrorContext(c.Request.Context(), "HTTP handler panic", "method", c.Request.Method, "route", c.FullPath())
		response.Fail(c, errors.New("panic recovered"))
		c.Abort()
	})
}
