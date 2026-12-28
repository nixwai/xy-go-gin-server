package user_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/auth"
	"github.com/nixwai/xy-go-gin-server/app/module/user"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// TestUserExplicitNullIsActiveReturnsInternalEnvelopeAndPreservesRow 验证用户显式 null 启用状态更新返回内部错误信封且保留数据库行。
func TestUserExplicitNullIsActiveReturnsInternalEnvelopeAndPreservesRow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := user.NewService(nil, nil)
	if _, err := service.Create(context.Background(), auth.UserCreateInput{OpenID: stringPointer("open-id"), IsActive: true}); err != nil {
		t.Fatal(err)
	}
	guard := middleware.NewGuard(
		func(context.Context, string) (middleware.Actor, error) {
			return middleware.Actor{ID: "1", Role: middleware.Admin, IsRoot: true}, nil
		},
		func(context.Context, string, string) (bool, error) { return true, nil },
	)
	router := gin.New()
	user.Register(router, service, guard)
	for _, body := range []string{
		`{"id":"1","isActive":null}`,
		`{"id":"1","nickname":"changed","isActive":null}`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/user/update", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer test")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		var envelope struct {
			Code    int             `json:"code"`
			Message string          `json:"message"`
			Data    json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
			t.Fatalf("body=%s err=%v", rec.Body.String(), err)
		}
		if rec.Code != http.StatusInternalServerError || envelope.Code != response.CodeInternal || envelope.Message != "服务器内部错误" || string(envelope.Data) != "null" {
			t.Fatalf("body=%s status=%d envelope=%+v", body, rec.Code, envelope)
		}
	}
	row, err := service.FindByID(context.Background(), "1")
	if err != nil || row == nil || !row.IsActive || row.Nickname != nil {
		t.Fatalf("row changed after null update: %+v err=%v", row, err)
	}
	valid := `{"id":"1","nickname":"updated","isActive":true}`
	req := httptest.NewRequest(http.MethodPost, "/user/update", strings.NewReader(valid))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"code":0`) {
		t.Fatalf("valid update status=%d body=%s", rec.Code, rec.Body.String())
	}
}
