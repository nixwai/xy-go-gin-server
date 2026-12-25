package middleware

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

type originalMethodKey struct{}

// HeadHandler dispatches HEAD requests to matching GET handlers while exposing Gin route metadata.
type HeadHandler struct {
	next *gin.Engine
}

// Routes returns the underlying Gin routes for contract tests and diagnostics.
func (h *HeadHandler) Routes() gin.RoutesInfo { return h.next.Routes() }

// HeadGET dispatches HEAD requests to the matching GET handler without writing a response body.
func HeadGET(next *gin.Engine) *HeadHandler {
	return &HeadHandler{next: next}
}

// ServeHTTP implements http.Handler.
func (h *HeadHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	next := h.next
	{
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
}

// IsHead reports whether the current Gin request originally arrived as HEAD.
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
