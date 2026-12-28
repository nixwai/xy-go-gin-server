package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type originalMethodKey struct{}

// HeadHandler 将 HEAD 请求分派到匹配的 GET 处理器，并暴露 Gin 路由元数据。
type HeadHandler struct {
	next                    *gin.Engine
	trailingRoutes          map[string]struct{}
	excludeTrailingPrefixes []string
}

// Routes 返回底层 Gin 路由信息，供契约测试和诊断使用。
func (h *HeadHandler) Routes() gin.RoutesInfo { return h.next.Routes() }

// HeadGET 将 HEAD 请求分派到匹配的 GET 处理器，且不写出响应体。
// 只有当去掉单个尾斜杠后的路径精确匹配已注册的 GET/POST 业务路由（HEAD 复用 GET）时，才会规范化路径，避免触发 Gin 重定向或 path.Clean 别名。
func HeadGET(next *gin.Engine, excludeTrailingPrefixes ...string) *HeadHandler {
	h := &HeadHandler{
		next:                    next,
		trailingRoutes:          make(map[string]struct{}),
		excludeTrailingPrefixes: append([]string(nil), excludeTrailingPrefixes...),
	}
	for _, route := range next.Routes() {
		if route.Method != http.MethodGet && route.Method != http.MethodPost {
			continue
		}
		if strings.Contains(route.Path, "*") {
			continue
		}
		h.trailingRoutes[route.Method+" "+route.Path] = struct{}{}
	}
	return h
}

// ServeHTTP 处理请求，并执行 HEAD 兼容分派及单尾斜杠规范化。
func (h *HeadHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	next := h.next
	if normalized, changed := h.normalizeSingleTrailingSlash(r); changed {
		r = normalized
	}
	if r.Method != http.MethodHead {
		next.ServeHTTP(w, r)
		return
	}
	ctx := context.WithValue(r.Context(), originalMethodKey{}, http.MethodHead)
	clone := r.Clone(ctx)
	clone.Method = http.MethodGet
	headWriter := &headResponseWriter{ResponseWriter: w}
	next.ServeHTTP(headWriter, clone)
	headWriter.finish()
}

func (h *HeadHandler) normalizeSingleTrailingSlash(r *http.Request) (*http.Request, bool) {
	if r == nil || r.URL == nil || r.URL.Opaque != "" {
		return r, false
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodPost {
		return r, false
	}
	pathValue := r.URL.Path
	if len(pathValue) <= 1 || !strings.HasSuffix(pathValue, "/") || strings.HasSuffix(pathValue, "//") {
		return r, false
	}
	rawPath := r.URL.RawPath
	if rawPath != "" && (!strings.HasSuffix(rawPath, "/") || strings.HasSuffix(rawPath, "//")) {
		return r, false
	}
	normalizedPath := strings.TrimSuffix(pathValue, "/")
	normalizedRawPath := ""
	if rawPath != "" {
		normalizedRawPath = strings.TrimSuffix(rawPath, "/")
	}
	for _, prefix := range h.excludeTrailingPrefixes {
		if prefixMatchesPath(pathValue, prefix) || prefixMatchesPath(normalizedPath, prefix) {
			return r, false
		}
	}
	method := r.Method
	if method == http.MethodHead {
		method = http.MethodGet
	}
	if _, exists := h.trailingRoutes[method+" "+normalizedPath]; !exists {
		return r, false
	}
	clone := r.Clone(r.Context())
	clone.URL.Path = normalizedPath
	if normalizedRawPath != "" {
		clone.URL.RawPath = normalizedRawPath
	}
	return clone, true
}

func prefixMatchesPath(pathValue, prefix string) bool {
	if prefix == "" {
		return false
	}
	trimmed := strings.TrimSuffix(prefix, "/")
	return pathValue == trimmed || strings.HasPrefix(pathValue, trimmed+"/")
}

// IsHead 判断当前 Gin 请求最初是否为 HEAD 请求。
func IsHead(c *gin.Context) bool {
	return c.Request.Context().Value(originalMethodKey{}) == http.MethodHead
}

type headResponseWriter struct {
	http.ResponseWriter
	status int
	size   int
}

func (w *headResponseWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
}

func (w *headResponseWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	w.size += len(p)
	return len(p), nil
}

func (w *headResponseWriter) finish() {
	header := w.ResponseWriter.Header()
	if w.status == 0 {
		w.status = http.StatusOK
	}
	if w.status != http.StatusNoContent && w.status != http.StatusNotModified && header.Get("Content-Length") == "" && w.size > 0 {
		header.Set("Content-Length", itoa(w.size))
	}
	w.ResponseWriter.WriteHeader(w.status)
}

func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	var buf [20]byte
	index := len(buf)
	for value > 0 {
		index--
		buf[index] = byte('0' + value%10)
		value /= 10
	}
	return string(buf[index:])
}
