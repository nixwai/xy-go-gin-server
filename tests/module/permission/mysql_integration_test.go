package permission_test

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
	"github.com/nixwai/xy-go-gin-server/app/module/permission"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"github.com/nixwai/xy-go-gin-server/tests/testdb"
)

// TestMySQLPermissionSingleIDsUseBaselineTrimAndLeadingZeroParsing 验证 MySQL 权限单 ID 保留空白裁剪和前导零解析。
func TestMySQLPermissionSingleIDsUseBaselineTrimAndLeadingZeroParsing(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	description := "unchanged"
	if err := db.Create(&model.Permission{
		ID: 19, Code: "edge.permission", Name: "permission", Description: &description,
		Category: "edge", IsAssignable: true, IsProtected: false, IsActive: true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	service := permission.NewService(db, audit.NewService(db))
	for _, raw := range []string{" 19", "019", "19 "} {
		found, err := service.FindByID(ctx, raw)
		if err != nil || found == nil || found.ID != 19 {
			t.Fatalf("FindByID(%q)=%+v err=%v", raw, found, err)
		}
	}
	found, err := service.FindByIDs(ctx, []string{" 19", "019", "19"})
	if err != nil || len(found) != 1 || found[0].ID != 19 {
		t.Fatalf("FindByIDs strict result=%+v err=%v", found, err)
	}
	guard := middleware.NewGuard(
		func(context.Context, string) (middleware.Actor, error) {
			return middleware.Actor{ID: "1", Role: middleware.Admin, IsRoot: true}, nil
		},
		func(context.Context, string, string) (bool, error) { return true, nil },
	)
	router := gin.New()
	permission.RegisterRoutes(router, service, guard)
	post := func(r *gin.Engine, path, body string) (int, int, string, string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer test")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		var envelope struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
			t.Fatalf("body=%s err=%v", rec.Body.String(), err)
		}
		return rec.Code, envelope.Code, envelope.Message, rec.Body.String()
	}
	assertUnchanged := func(t *testing.T, wantActive bool) {
		t.Helper()
		var stored model.Permission
		if err := db.Where("id = ?", 19).First(&stored).Error; err != nil {
			t.Fatal(err)
		}
		if stored.IsActive != wantActive || stored.Code != "edge.permission" || stored.Name != "permission" || stored.Description == nil || *stored.Description != description || stored.Category != "edge" || !stored.IsAssignable || stored.IsProtected {
			t.Fatalf("permission row changed unexpectedly active=%v: %+v", wantActive, stored)
		}
	}
	status, code, message, body := post(router, "/permission/disable", `{"id":" 19"}`)
	if status != http.StatusOK || code != 0 || message != "success" {
		t.Fatalf("disable padded status=%d code=%d message=%q body=%s", status, code, message, body)
	}
	assertUnchanged(t, false)
	var logs []model.AuditLog
	if err := db.Where("resource_type = ?", "permission").Order("id ASC").Find(&logs).Error; err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 || logs[0].Action != "permission.disable" || logs[0].TargetID == nil || *logs[0].TargetID != "19" {
		t.Fatalf("disable audits=%+v", logs)
	}
	status, code, message, body = post(router, "/permission/enable", `{"id":"019"}`)
	if status != http.StatusOK || code != 0 || message != "success" {
		t.Fatalf("enable leading-zero status=%d code=%d message=%q body=%s", status, code, message, body)
	}
	assertUnchanged(t, true)
	if err := db.Where("resource_type = ?", "permission").Order("id ASC").Find(&logs).Error; err != nil {
		t.Fatal(err)
	}
	if len(logs) != 2 || logs[1].Action != "permission.enable" || logs[1].TargetID == nil || *logs[1].TargetID != "019" {
		t.Fatalf("enable audits=%+v", logs)
	}
	for _, test := range []struct {
		name        string
		body        string
		wantCode    int
		wantMessage string
	}{
		{"invalid abc", `{"id":"abc"}`, response.CodeNotFound, "权限不存在"},
		{"invalid zero", `{"id":"0"}`, response.CodeNotFound, "权限不存在"},
		{"blank", `{"id":"   "}`, response.CodeNotFound, "权限不存在"},
		{"empty", `{"id":""}`, response.CodeBadRequest, "权限 ID不能为空"},
	} {
		t.Run(test.name, func(t *testing.T) {
			status, code, message, body := post(router, "/permission/disable", test.body)
			if status != http.StatusOK || code != test.wantCode || message != test.wantMessage {
				t.Fatalf("status=%d code=%d message=%q body=%s", status, code, message, body)
			}
			assertUnchanged(t, true)
			var count int64
			if err := db.Model(&model.AuditLog{}).Where("resource_type = ?", "permission").Count(&count).Error; err != nil || count != 2 {
				t.Fatalf("invalid request wrote audit: count=%d err=%v", count, err)
			}
		})
	}
	denied := middleware.NewGuard(
		func(context.Context, string) (middleware.Actor, error) {
			return middleware.Actor{ID: "2", Role: middleware.User}, nil
		},
		func(context.Context, string, string) (bool, error) { return false, nil },
	)
	deniedRouter := gin.New()
	permission.RegisterRoutes(deniedRouter, service, denied)
	status, code, _, body = post(deniedRouter, "/permission/disable", `{"id":" 19"}`)
	if status != http.StatusOK || code != response.CodeForbidden {
		t.Fatalf("non-root guard status=%d code=%d body=%s", status, code, body)
	}
	assertUnchanged(t, true)
}
