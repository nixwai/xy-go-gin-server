package admin_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/admin"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// TestAdminExplicitNullUpdateReturnsInternalEnvelopeAndPreservesRow 验证管理员显式 null 更新返回内部错误信封且保留数据库行。
func TestAdminExplicitNullUpdateReturnsInternalEnvelopeAndPreservesRow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := admin.NewService(nil, admin.Dependencies{Passwords: passwordStub{}})
	if _, err := service.CreateInitialAdmin(context.Background(), "root", "hash:cm9vdFBhc3Mx", "salt:cm9vdFBhc3Mx"); err != nil {
		t.Fatal(err)
	}
	target, err := service.CreateAdmin(context.Background(), "1", admin.CreateInput{Username: "target", Password: "targetPass1"})
	if err != nil {
		t.Fatal(err)
	}
	guard := middleware.NewGuard(
		func(context.Context, string) (middleware.Actor, error) {
			return middleware.Actor{ID: "1", Role: middleware.Admin, IsRoot: true}, nil
		},
		func(context.Context, string, string) (bool, error) { return true, nil },
	)
	router := gin.New()
	admin.RegisterRoutes(router, service, nil, guard)
	for _, body := range []string{
		`{"id":"` + target.ID + `","username":null}`,
		`{"id":"` + target.ID + `","username":null,"isRoot":true,"currentPassword":"cm9vdFBhc3Mx"}`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/admin/update", strings.NewReader(body))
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
	row, err := service.FindByUsername(context.Background(), "target")
	if err != nil || row == nil || row.Username != "target" || !row.IsActive || row.IsRoot {
		t.Fatalf("row changed after null update: %+v err=%v", row, err)
	}
	valid := `{"id":"` + target.ID + `","username":"renamed"}`
	req := httptest.NewRequest(http.MethodPost, "/admin/update", strings.NewReader(valid))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"code":0`) {
		t.Fatalf("valid update status=%d body=%s", rec.Code, rec.Body.String())
	}
}
