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
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/user"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"github.com/nixwai/xy-go-gin-server/tests/testdb"
)

// TestMySQLExplicitNullUserUpdateReturnsInternalEnvelope 验证 MySQL 用户显式 null 更新返回内部错误信封。
func TestMySQLExplicitNullUserUpdateReturnsInternalEnvelope(t *testing.T) {
	db := testdb.Open(t)
	if err := db.Create(&model.User{ID: 1, IsActive: true}).Error; err != nil {
		t.Fatal(err)
	}
	service := user.NewService(db, nil)
	guard := middleware.NewGuard(
		func(context.Context, string) (middleware.Actor, error) {
			return middleware.Actor{ID: "1", Role: middleware.Admin, IsRoot: true}, nil
		},
		func(context.Context, string, string) (bool, error) { return true, nil },
	)
	gin.SetMode(gin.TestMode)
	router := gin.New()
	user.Register(router, service, guard)
	for _, body := range []string{`{"id":"1","isActive":null}`, `{"id":"1","nickname":"changed","isActive":null}`} {
		req := httptest.NewRequest(http.MethodPost, "/user/update", strings.NewReader(body))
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
	var stored model.User
	if err := db.Where("id = ?", 1).First(&stored).Error; err != nil {
		t.Fatal(err)
	}
	if !stored.IsActive || stored.Nickname != nil {
		t.Fatalf("user changed after null update: %+v", stored)
	}
}
