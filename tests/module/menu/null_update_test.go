package menu_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/menu"
	"github.com/nixwai/xy-go-gin-server/app/module/permission"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// TestMenuExplicitNullReturnsInternalEnvelopeAndPreservesRow 验证菜单显式 null 更新返回内部错误信封且保留数据库行。
func TestMenuExplicitNullReturnsInternalEnvelopeAndPreservesRow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	permissions := permission.NewService(nil, nil)
	if err := permissions.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	service := menu.NewService(nil, permissions, nil)
	if err := service.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	list, err := service.List(context.Background())
	if err != nil || len(list.Items) == 0 {
		t.Fatalf("menu list=%+v err=%v", list, err)
	}
	target := list.Items[0]
	guard := middleware.NewGuard(
		func(context.Context, string) (middleware.Actor, error) {
			return middleware.Actor{ID: "1", Role: middleware.Admin, IsRoot: true}, nil
		},
		func(context.Context, string, string) (bool, error) { return true, nil },
	)
	router := gin.New()
	menu.RegisterRoutes(router, service, guard)
	for _, body := range []string{
		`{"id":"` + target.ID + `","title":null}`,
		`{"id":"` + target.ID + `","title":"changed","order":null}`,
		`{"id":"` + target.ID + `","isActive":null}`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/menu/update", strings.NewReader(body))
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
	list, err = service.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if list.Items[0].Title != target.Title || list.Items[0].Order != target.Order || list.Items[0].IsActive != target.IsActive {
		t.Fatalf("menu changed after null update: before=%+v after=%+v", target, list.Items[0])
	}
	valid := `{"id":"` + target.ID + `","title":"updated"}`
	req := httptest.NewRequest(http.MethodPost, "/menu/update", strings.NewReader(valid))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"code":0`) {
		t.Fatalf("valid update status=%d body=%s", rec.Code, rec.Body.String())
	}
}
