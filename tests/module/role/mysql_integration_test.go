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
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/audit"
	"github.com/nixwai/xy-go-gin-server/app/module/permission"
	"github.com/nixwai/xy-go-gin-server/app/module/role"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"github.com/nixwai/xy-go-gin-server/tests/testdb"
)

// TestMySQLRoleSingleIDsAndBindMessagesRestoreBaseline 验证 MySQL 角色单 ID 与绑定消息恢复基线。
func TestMySQLRoleSingleIDsAndBindMessagesRestoreBaseline(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	if err := db.Create(&model.Role{ID: 1, Code: "operator", Name: "operator", IsActive: true}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Role{ID: 2, Code: "temporary", Name: "temporary", IsActive: true}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Permission{ID: 19, Code: "edge.permission", Name: "permission", Category: "edge", IsAssignable: true, IsActive: true}).Error; err != nil {
		t.Fatal(err)
	}
	permissions := permission.NewService(db, nil)
	audits := audit.NewService(db)
	service := role.NewService(db, permissions, audits)
	for _, raw := range []string{" 1", "01", "1 "} {
		found, err := service.FindByID(ctx, raw)
		if err != nil || found == nil || found.ID != 1 {
			t.Fatalf("FindByID(%q)=%+v err=%v", raw, found, err)
		}
	}
	name := "renamed"
	if _, err := service.UpdateRole(ctx, "1", role.UpdateInput{ID: " 1", Name: ginext.NullableString{Set: true, Value: &name}}); err != nil {
		t.Fatalf("update padded role id: %v", err)
	}
	if err := service.SoftDeleteRole(ctx, "1", "02"); err != nil {
		t.Fatalf("soft-delete leading-zero role id: %v", err)
	}
	if err := service.BindPermissions(ctx, "1", " 1", []string{"19"}); err != nil {
		t.Fatalf("bind with padded role id: %v", err)
	}
	if err := service.UnbindPermissions(ctx, "1", "01", []string{"19"}); err != nil {
		t.Fatalf("unbind with leading-zero role id: %v", err)
	}
	var storedRole model.Role
	if err := db.Where("id = ?", 1).First(&storedRole).Error; err != nil || storedRole.Name != name {
		t.Fatalf("updated role=%+v err=%v", storedRole, err)
	}
	var deletedRole model.Role
	if err := db.Where("id = ?", 2).First(&deletedRole).Error; err != nil || deletedRole.DeletedAt == nil || deletedRole.IsActive {
		t.Fatalf("soft-deleted role=%+v err=%v", deletedRole, err)
	}
	var relations int64
	if err := db.Model(&model.RolePermissionAssignment{}).Where("role_id = ?", 1).Count(&relations).Error; err != nil || relations != 0 {
		t.Fatalf("relations=%d err=%v", relations, err)
	}
	var logs []model.AuditLog
	if err := db.Where("resource_type = ?", "role").Order("id ASC").Find(&logs).Error; err != nil {
		t.Fatal(err)
	}
	wantActions := []string{"role.update", "role.soft-delete", "role.permission-bind", "role.permission-unbind"}
	wantTargets := []string{"1", "02", "1", "01"}
	if len(logs) != len(wantActions) {
		t.Fatalf("audit count=%d, want %d: %+v", len(logs), len(wantActions), logs)
	}
	for i := range wantActions {
		if logs[i].Action != wantActions[i] || logs[i].TargetID == nil || *logs[i].TargetID != wantTargets[i] {
			t.Fatalf("audit[%d]=%+v, want action=%s target=%q", i, logs[i], wantActions[i], wantTargets[i])
		}
	}
	beforeAudit := len(logs)
	for _, test := range []struct {
		name    string
		roleID  string
		ids     []string
		message string
	}{
		{"invalid role valid permission", "abc", []string{"19"}, "角色不存在"},
		{"invalid role blank permission", "abc", []string{" "}, "角色不存在"},
		{"valid role missing permission", "1", []string{"999999"}, "权限不存在"},
		{"valid role blank permission", "1", []string{" "}, "权限不存在"},
		{"both invalid prioritizes role", "abc", []string{" "}, "角色不存在"},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := service.BindPermissions(ctx, "1", test.roleID, test.ids)
			var public *response.Error
			if !errors.As(err, &public) || public.Code != response.CodeNotFound || public.Message != test.message {
				t.Fatalf("BindPermissions(role=%q ids=%q)=%v, want 40400 %s", test.roleID, test.ids, err, test.message)
			}
		})
	}
	var afterRelations int64
	if err := db.Model(&model.RolePermissionAssignment{}).Where("role_id = ?", 1).Count(&afterRelations).Error; err != nil || afterRelations != 0 {
		t.Fatalf("failed binds changed relations=%d err=%v", afterRelations, err)
	}
	var afterAudit int64
	if err := db.Model(&model.AuditLog{}).Where("resource_type = ?", "role").Count(&afterAudit).Error; err != nil || afterAudit != int64(beforeAudit) {
		t.Fatalf("failed binds changed audit count=%d want=%d err=%v", afterAudit, beforeAudit, err)
	}
}

// TestMySQLExplicitNullRoleUpdateReturnsInternalEnvelope 验证 MySQL 角色显式 null 更新返回内部错误信封。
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

// TestMySQLRolePermissionBindAndUnbindPreserveRawIDBoundaries 验证 MySQL 角色权限绑定与解绑保留原始 ID 边界。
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
		if !errors.As(err, &public) || public.Code != response.CodeNotFound || public.Message != "权限不存在" {
			t.Fatalf("bind %q error=%v, want 40400 权限不存在", ids, err)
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
