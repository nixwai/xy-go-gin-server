package role_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/permission"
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

func TestMySQLRolePermissionBindAndUnbindPreserveRawIDBoundaries(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	if err := db.Create(&model.Role{ID: 1, Code: "operator", Name: "operator", IsActive: true}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Permission{ID: 19, Code: "edge.permission", Name: "permission", Category: "edge", IsAssignable: true, IsActive: true}).Error; err != nil {
		t.Fatal(err)
	}
	permissions := permission.NewService(db, nil)
	audit := &roleAuditStub{}
	service := role.NewService(db, permissions, audit)
	reset := func(t *testing.T, withRelation bool) {
		t.Helper()
		if err := db.Where("role_id = ?", 1).Delete(&model.RolePermissionAssignment{}).Error; err != nil {
			t.Fatal(err)
		}
		if withRelation {
			if err := db.Create(&model.RolePermissionAssignment{RoleID: 1, PermissionID: 19}).Error; err != nil {
				t.Fatal(err)
			}
		}
		audit.records = nil
	}
	countRelations := func(t *testing.T) int64 {
		t.Helper()
		var count int64
		if err := db.Model(&model.RolePermissionAssignment{}).Where("role_id = ?", 1).Count(&count).Error; err != nil {
			t.Fatal(err)
		}
		return count
	}

	for _, ids := range [][]string{{" "}, {" 19"}, {"19 "}, {" ", "19"}, {" 19", "19 "}, {"19", "999999"}} {
		reset(t, false)
		err := service.BindPermissions(ctx, "1", "1", ids)
		var public *response.Error
		if !errors.As(err, &public) || public.Code != response.CodeNotFound {
			t.Fatalf("bind %q error=%v, want 40400", ids, err)
		}
		if got := countRelations(t); got != 0 || len(audit.records) != 0 {
			t.Fatalf("failed bind %q relations=%d audits=%d", ids, got, len(audit.records))
		}
	}
	reset(t, false)
	if err := service.BindPermissions(ctx, "1", "1", []string{"19"}); err != nil {
		t.Fatal(err)
	}
	if got := countRelations(t); got != 1 || len(audit.records) != 1 {
		t.Fatalf("valid bind relations=%d audits=%d", got, len(audit.records))
	}

	for _, ids := range [][]string{{" "}, {" 19"}, {"19 "}} {
		reset(t, true)
		if err := service.UnbindPermissions(ctx, "1", "1", ids); err != nil {
			t.Fatalf("unbind %q: %v", ids, err)
		}
		if got := countRelations(t); got != 1 {
			t.Fatalf("unbind %q removed relation through implicit DB coercion: count=%d", ids, got)
		}
		if len(audit.records) != 1 || audit.records[0].Details["permissionIds"].([]string)[0] != ids[0] {
			t.Fatalf("unbind %q audit=%+v", ids, audit.records)
		}
	}
	for _, ids := range [][]string{{"19"}, {" ", "19"}, {"19", "999999"}} {
		reset(t, true)
		if err := service.UnbindPermissions(ctx, "1", "1", ids); err != nil {
			t.Fatalf("unbind %q: %v", ids, err)
		}
		if got := countRelations(t); got != 0 {
			t.Fatalf("unbind %q left relation count=%d", ids, got)
		}
		if len(audit.records) != 1 || len(audit.records[0].Details["permissionIds"].([]string)) != len(ids) {
			t.Fatalf("unbind %q audit=%+v", ids, audit.records)
		}
	}
}
