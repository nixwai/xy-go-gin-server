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
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/audit"
	"github.com/nixwai/xy-go-gin-server/app/module/menu"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"github.com/nixwai/xy-go-gin-server/tests/testdb"
)

// TestMySQLExplicitNullMenuUpdateReturnsInternalEnvelope 验证 MySQL 菜单显式 null 更新返回内部错误信封。
func TestMySQLExplicitNullMenuUpdateReturnsInternalEnvelope(t *testing.T) {
	db := testdb.Open(t)
	if err := db.Create(&model.Menu{ID: 1, MenuKey: "home", Title: "工作台", Path: "/home", Order: 1, IsActive: true}).Error; err != nil {
		t.Fatal(err)
	}
	service := menu.NewService(db, nil, nil)
	guard := middleware.NewGuard(
		func(context.Context, string) (middleware.Actor, error) {
			return middleware.Actor{ID: "1", Role: middleware.Admin, IsRoot: true}, nil
		},
		func(context.Context, string, string) (bool, error) { return true, nil },
	)
	gin.SetMode(gin.TestMode)
	router := gin.New()
	menu.RegisterRoutes(router, service, guard)
	for _, body := range []string{`{"id":"1","title":null}`, `{"id":"1","order":null}`, `{"id":"1","isActive":null}`} {
		req := httptest.NewRequest(http.MethodPost, "/menu/update", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer test")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		var envelope struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
			t.Fatalf("body=%s err=%v", rec.Body.String(), err)
		}
		if rec.Code != http.StatusInternalServerError || envelope.Code != response.CodeInternal || envelope.Message != "服务器内部错误" {
			t.Fatalf("status=%d envelope=%+v body=%s", rec.Code, envelope, rec.Body.String())
		}
	}
	var stored model.Menu
	if err := db.Where("id = ?", 1).First(&stored).Error; err != nil {
		t.Fatal(err)
	}
	if stored.Title != "工作台" || stored.Order != 1 || !stored.IsActive {
		t.Fatalf("menu changed after null update: %+v", stored)
	}
	req := httptest.NewRequest(http.MethodPost, "/menu/update", strings.NewReader(`{"id":"1","title":"updated"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"code":0`) {
		t.Fatalf("valid update status=%d body=%s", rec.Code, rec.Body.String())
	}
}

// TestMySQLMenuOrderNumericMappingPreservesRowAndAudit 验证 MySQL 菜单排序数值映射保留记录与审计。
func TestMySQLMenuOrderNumericMappingPreservesRowAndAudit(t *testing.T) {
	db := testdb.Open(t)
	if err := db.Create(&model.Menu{ID: 1, MenuKey: "home", Title: "workspace", Path: "/home", Order: 7, IsActive: true}).Error; err != nil {
		t.Fatal(err)
	}
	service := menu.NewService(db, nil, audit.NewService(db))
	guard := middleware.NewGuard(
		func(context.Context, string) (middleware.Actor, error) {
			return middleware.Actor{ID: "1", Role: middleware.Admin, IsRoot: true}, nil
		},
		func(context.Context, string, string) (bool, error) { return true, nil },
	)
	gin.SetMode(gin.TestMode)
	router := gin.New()
	menu.RegisterRoutes(router, service, guard)
	cases := []struct {
		raw        string
		wantStatus int
		wantCode   int
		wantOrder  int
		wantAudit  int64
	}{
		{"0", http.StatusOK, 0, 0, 1},
		{"1.0", http.StatusOK, 0, 1, 1},
		{"1e2", http.StatusOK, 0, 100, 1},
		{"-1", http.StatusOK, response.CodeBadRequest, 7, 0},
		{"1.5", http.StatusOK, response.CodeBadRequest, 7, 0},
		{"2147483647", http.StatusOK, 0, 2147483647, 1},
		{"2147483648", http.StatusInternalServerError, response.CodeInternal, 7, 0},
		{"4294967295", http.StatusInternalServerError, response.CodeInternal, 7, 0},
		{"9007199254740992", http.StatusInternalServerError, response.CodeInternal, 7, 0},
		{"9007199254740993", http.StatusInternalServerError, response.CodeInternal, 7, 0},
		{"9223372036854775807", http.StatusInternalServerError, response.CodeInternal, 7, 0},
		{"1e20", http.StatusInternalServerError, response.CodeInternal, 7, 0},
		{"1e309", http.StatusOK, response.CodeBadRequest, 7, 0},
		{"null", http.StatusInternalServerError, response.CodeInternal, 7, 0},
	}
	for _, test := range cases {
		t.Run(test.raw, func(t *testing.T) {
			if err := db.Model(&model.Menu{}).Where("id = ?", 1).Update("order", 7).Error; err != nil {
				t.Fatal(err)
			}
			if err := db.Where("action = ?", "menu.update").Delete(&model.AuditLog{}).Error; err != nil {
				t.Fatal(err)
			}
			body := `{"id":"1","order":` + test.raw + `}`
			req := httptest.NewRequest(http.MethodPost, "/menu/update", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer test")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			var envelope struct {
				Code int `json:"code"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
				t.Fatalf("body=%s err=%v", rec.Body.String(), err)
			}
			if rec.Code != test.wantStatus || envelope.Code != test.wantCode {
				t.Fatalf("status=%d code=%d body=%s, want status=%d code=%d", rec.Code, envelope.Code, rec.Body.String(), test.wantStatus, test.wantCode)
			}
			var stored model.Menu
			if err := db.Where("id = ?", 1).First(&stored).Error; err != nil {
				t.Fatal(err)
			}
			if stored.Order != test.wantOrder {
				t.Fatalf("menu order=%d, want %d", stored.Order, test.wantOrder)
			}
			var audits int64
			if err := db.Model(&model.AuditLog{}).Where("action = ?", "menu.update").Count(&audits).Error; err != nil {
				t.Fatal(err)
			}
			if audits != test.wantAudit {
				t.Fatalf("audit count=%d, want %d", audits, test.wantAudit)
			}
		})
	}
}
