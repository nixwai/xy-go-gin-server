package role_test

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
	"github.com/nixwai/xy-go-gin-server/app/module/role"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"github.com/nixwai/xy-go-gin-server/tests/testdb"
)

func TestMySQLExplicitNullRoleUpdateReturnsInternalEnvelope(t *testing.T) {
	db := testdb.Open(t)
	description := "desc"
	if err := db.Create(&model.Role{ID: 1, Code: "operator", Name: "运营人员", Description: &description, IsActive: true}).Error; err != nil {
		t.Fatal(err)
	}
	service := role.NewService(db, nil, nil)
	guard := middleware.NewGuard(
		func(context.Context, string) (middleware.Actor, error) {
			return middleware.Actor{ID: "1", Role: middleware.Admin, IsRoot: true}, nil
		},
		func(context.Context, string, string) (bool, error) { return true, nil },
	)
	gin.SetMode(gin.TestMode)
	router := gin.New()
	role.RegisterRoutes(router, service, guard)
	for _, body := range []string{`{"id":"1","name":null}`, `{"id":"1","name":"changed","isActive":null}`} {
		req := httptest.NewRequest(http.MethodPost, "/role/update", strings.NewReader(body))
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
	var stored model.Role
	if err := db.Where("id = ?", 1).First(&stored).Error; err != nil {
		t.Fatal(err)
	}
	if stored.Name != "运营人员" || !stored.IsActive {
		t.Fatalf("role changed after null update: %+v", stored)
	}
	req := httptest.NewRequest(http.MethodPost, "/role/update", strings.NewReader(`{"id":"1","description":null}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"code":0`) {
		t.Fatalf("nullable description update status=%d body=%s", rec.Code, rec.Body.String())
	}
	if err := db.Where("id = ?", 1).First(&stored).Error; err != nil || stored.Description != nil {
		t.Fatalf("description was not cleared: %+v err=%v", stored, err)
	}
}
