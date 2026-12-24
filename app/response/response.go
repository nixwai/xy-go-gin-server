// Package response writes the public API envelope and maps internal failures safely.
package response

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	CodeSuccess                = 0
	CodeBadRequest             = 40001
	CodeUnauthorized           = 40100
	CodeRefreshInvalid         = 40101
	CodeForbidden              = 40300
	CodeNotFound               = 40400
	CodeConflict               = 40900
	CodeArticleVersionConflict = 40901
	CodeDraftRevisionConflict  = 40902
	CodeReviewPending          = 40903
	CodeReviewStateConflict    = 40904
	CodeUnprocessable          = 42200
	CodeTooManyRequests        = 42900
	CodeInternal               = 50000
)

// Error carries a public message and optional safe details for a request failure.
type Error struct {
	Status  int
	Code    int
	Message string
	Data    any
}

// Error describes the public failure.
func (e *Error) Error() string { return e.Message }

// New creates a business error reported through the HTTP 200 envelope.
func New(code int, message string) *Error { return &Error{Code: code, Message: message} }

// Envelope is the JSON representation of an API response.
type Envelope struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// OK writes successful data, including a null value when no data is returned.
func OK(c *gin.Context, data any) {
	write(c, http.StatusOK, Envelope{Code: CodeSuccess, Message: "success", Data: data})
}

// Fail writes an allowed client failure or a generic server error.
func Fail(c *gin.Context, err error) {
	var client *Error
	if errors.As(err, &client) && client != nil && client.Code != CodeInternal {
		status := client.Status
		if status == 0 {
			status = http.StatusOK
		}
		write(c, status, Envelope{Code: client.Code, Message: client.Message, Data: client.Data})
		return
	}
	slog.ErrorContext(c.Request.Context(), "HTTP request failed", "method", c.Request.Method, "route", c.FullPath(), "error_type", fmt.Sprintf("%T", err))
	internal(c)
}

func internal(c *gin.Context) {
	send(c, http.StatusInternalServerError, []byte(`{"code":50000,"message":"服务器内部错误","data":null}`))
}

func write(c *gin.Context, status int, body Envelope) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(body); err != nil {
		slog.ErrorContext(c.Request.Context(), "encode HTTP response", "route", c.FullPath())
		internal(c)
		return
	}
	send(c, status, bytes.TrimSuffix(buf.Bytes(), []byte{'\n'}))
}

func send(c *gin.Context, status int, body []byte) {
	const contentType = "application/json; charset=utf-8"
	if c.Request.Method == http.MethodHead {
		c.Header("Content-Type", contentType)
		c.Header("Content-Length", strconv.Itoa(len(body)))
		c.Status(status)
		return
	}
	c.Data(status, contentType, body)
}
