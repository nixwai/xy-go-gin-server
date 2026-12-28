// Package response 写入统一的公共 API 响应信封，并安全映射内部错误。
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
	// CodeSuccess 表示请求成功。
	CodeSuccess = 0
	// CodeBadRequest 表示请求参数无效。
	CodeBadRequest = 40001
	// CodeUnauthorized 表示请求未认证或登录状态无效。
	CodeUnauthorized = 40100
	// CodeRefreshInvalid 表示刷新令牌无效。
	CodeRefreshInvalid = 40101
	// CodeForbidden 表示当前账号无权执行操作。
	CodeForbidden = 40300
	// CodeNotFound 表示请求的资源不存在。
	CodeNotFound = 40400
	// CodeConflict 表示资源冲突或唯一键冲突。
	CodeConflict = 40900
	// CodeArticleVersionConflict 表示文章版本发生冲突。
	CodeArticleVersionConflict = 40901
	// CodeDraftRevisionConflict 表示草稿修订号发生冲突。
	CodeDraftRevisionConflict = 40902
	// CodeReviewPending 表示文章仍处于待审核状态。
	CodeReviewPending = 40903
	// CodeReviewStateConflict 表示文章审核状态发生冲突。
	CodeReviewStateConflict = 40904
	// CodeUnprocessable 表示请求内容无法处理。
	CodeUnprocessable = 42200
	// CodeTooManyRequests 表示请求过于频繁。
	CodeTooManyRequests = 42900
	// CodeInternal 表示服务内部错误。
	CodeInternal = 50000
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

// Error 表示可返回给客户端的业务错误，包含业务码、消息、附加数据、暴露标记和底层原因；HTTP 状态由 Fail 按业务码选择。
type Error struct {
	// Status 保存调用方记录的 HTTP 状态码建议值；Fail 当前不读取该字段。
	Status int
	// Code 是返回给客户端的业务码。
	Code int
	// Message 是返回给客户端的错误消息。
	Message string
	// Data 是随错误返回的附加数据。
	Data any
	// Expose 为 true 时，Fail 为 CodeInternal 返回业务消息与附加数据；其他业务码不受该字段影响。
	Expose bool
	// Cause 是底层错误原因。
	Cause error
}

// Error 返回可展示给客户端的错误消息。
func (e *Error) Error() string { return e.Message }

// Unwrap 返回底层错误原因，供错误分类使用。
func (e *Error) Unwrap() error { return e.Cause }

// New 创建业务错误；非 CodeInternal 业务码经 Fail 返回 HTTP 200，CodeInternal 返回 HTTP 500。
func New(code int, message string) *Error { return &Error{Code: code, Message: message} }

// Envelope 表示 API 响应的 JSON 信封。
type Envelope struct {
	// Code 是业务状态码，0 表示成功。
	Code int `json:"code"`
	// Message 是响应说明。
	Message string `json:"message"`
	// Data 是响应载荷；无数据时为 null。
	Data any `json:"data"`
}

// OK 写入成功数据；没有返回数据时写入 null。
func OK(c *gin.Context, data any) {
	write(c, http.StatusOK, Envelope{Code: CodeSuccess, Message: "success", Data: data})
}

// Fail 写入业务错误或通用服务器错误响应：MySQL 唯一键冲突返回 HTTP 200 的 CodeConflict；其余非 CodeInternal 业务码返回 HTTP 200，CodeInternal 返回 HTTP 500，未暴露的 CodeInternal 与其他错误记录日志并返回通用 HTTP 500。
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

// FailPublicNotFound 写入公开文章详情路由使用的 HTTP 404 响应，并禁用缓存。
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
