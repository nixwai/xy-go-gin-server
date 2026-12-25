// Package response writes the public API envelope and maps internal failures safely.
package response

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	mysqlDriver "github.com/go-sql-driver/mysql"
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

var duplicateKeyPattern = regexp.MustCompile(`(?i)\bfor key\s+(?:'([^']+)'|"([^"]+)"|` + "`" + `([^` + "`" + `]+)` + "`" + `|([^\s,;]+))`)

var duplicateKeyLabels = map[string]string{
	"uk_admin_username":                                   "用户名",
	"uk_admin_session_token_hash":                         "令牌",
	"uk_admin_role_assignment_admin_id_role_id":           "管理员角色关系",
	"uk_role_code":                                        "角色编码",
	"uk_permission_code":                                  "权限编码",
	"uk_role_permission_assignment_role_id_permission_id": "角色权限关系",
}

// Error carries a public business error. HTTP status is governed by the global Nest-compatible policy.
type Error struct {
	Status  int
	Code    int
	Message string
	Data    any
	Expose  bool
	Cause   error
}

// Error describes the public failure.
func (e *Error) Error() string { return e.Message }

// Unwrap preserves the underlying cause for controlled error classification.
func (e *Error) Unwrap() error { return e.Cause }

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

// Fail writes a Nest-compatible business error or a generic server error.
func Fail(c *gin.Context, err error) {
	if label, ok := duplicateKeyLabel(err); ok {
		write(c, http.StatusOK, Envelope{Code: CodeConflict, Message: label + "已存在", Data: nil})
		return
	}
	var client *Error
	if errors.As(err, &client) && client != nil && (client.Code != CodeInternal || client.Expose) {
		status := http.StatusOK
		if client.Code == CodeInternal {
			status = http.StatusInternalServerError
		}
		write(c, status, Envelope{Code: client.Code, Message: client.Message, Data: client.Data})
		return
	}
	slog.ErrorContext(c.Request.Context(), "HTTP request failed", "method", c.Request.Method, "route", c.FullPath(), "error_type", fmt.Sprintf("%T", err))
	internal(c)
}

// FailPublicNotFound writes the special HTTP 404 response used by the public article detail route.
func FailPublicNotFound(c *gin.Context, message string) {
	c.Header("Cache-Control", "no-store")
	write(c, http.StatusNotFound, Envelope{Code: CodeNotFound, Message: message, Data: nil})
}

func duplicateKeyLabel(err error) (string, bool) {
	var mysqlErr *mysqlDriver.MySQLError
	if !errors.As(err, &mysqlErr) || mysqlErr == nil || mysqlErr.Number != 1062 {
		return "", false
	}
	matches := duplicateKeyPattern.FindStringSubmatch(mysqlErr.Message)
	for index := 1; index < len(matches); index++ {
		if strings.TrimSpace(matches[index]) == "" {
			continue
		}
		key := strings.Trim(matches[index], "`'\"")
		if dot := strings.LastIndexByte(key, '.'); dot >= 0 {
			key = key[dot+1:]
		}
		if label, ok := duplicateKeyLabels[key]; ok {
			return label, true
		}
		return "唯一字段", true
	}
	return "唯一字段", true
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
