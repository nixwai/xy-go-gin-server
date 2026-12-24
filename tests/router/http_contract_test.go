package router_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

func TestErrorEnvelopeAndStatus(t *testing.T) {
	for _, test := range []struct {
		name         string
		err          error
		status, code int
	}{
		{"invalid", response.New(40001, "请求参数错误"), 200, 40001},
		{"refresh", response.New(40101, "刷新令牌已失效"), 200, 40101},
		{"not found", &response.Error{Status: 404, Code: 40400, Message: "文章不存在"}, 404, 40400},
		{"internal", context.DeadlineExceeded, 500, 50000},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := gin.New()
			r.GET("/", ginext.Wrap(func(*gin.Context) (any, error) { return nil, test.err }))
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
			var got struct {
				Code int
				Data json.RawMessage
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if rec.Code != test.status || got.Code != test.code || string(got.Data) != "null" {
				t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestStrictBindingAndUnescapedJSON(t *testing.T) {
	type input struct {
		Value string `json:"value" binding:"required"`
	}
	r := gin.New()
	r.POST("/", ginext.WrapJSON(func(_ *gin.Context, in input) (input, error) { return in, nil }))
	for _, test := range []struct{ body, contains string }{
		{`{"value":"<p>x</p>"}`, `"value":"<p>x</p>"`},
		{`{"value":"x","unknown":true}`, "不允许提交字段：unknown"},
		{`{"Value":"x"}`, "不允许提交字段：Value"},
		{`{"value":"x"}{}`, `"code":40001`},
	} {
		req := httptest.NewRequest("POST", "/", strings.NewReader(test.body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), test.contains) {
			t.Fatalf("request=%s status=%d body=%s", test.body, rec.Code, rec.Body.String())
		}
	}
	if got := ginext.Time(time.Date(2025, 1, 2, 3, 4, 5, 678990000, time.FixedZone("UTC+8", 8*3600))); got != "2025-01-01T19:04:05.678Z" {
		t.Fatal(got)
	}
}

func TestGuardSeparatesIdentityAndPermissionErrors(t *testing.T) {
	auth := func(_ context.Context, _ string) (middleware.Actor, error) {
		return middleware.Actor{ID: "42", Role: middleware.User}, nil
	}
	perms := func(_ context.Context, _, _ string) (bool, error) { return false, nil }
	guard := middleware.NewGuard(auth, perms)
	r := gin.New()
	r.GET("/", guard(middleware.Access{Role: middleware.Admin}), func(c *gin.Context) { response.OK(c, nil) })
	for _, test := range []struct{ authorization, code string }{{"", "40100"}, {"Bearer sample", "40300"}} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", test.authorization)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"code":`+test.code) {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
		}
	}
}
