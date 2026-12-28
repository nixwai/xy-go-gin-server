package role_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	auditcontract "github.com/nixwai/xy-go-gin-server/app/module/audit/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/permission"
	"github.com/nixwai/xy-go-gin-server/app/module/role"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

var _ func() *role.MemoryRepositoryLocal = role.NewMemoryRepository

// TestRoleInvalidIDsReturnNotFound 验证角色非法 ID 返回未找到错误。
func TestRoleInvalidIDsReturnNotFound(t *testing.T) {
	service := role.NewService(nil, nil, nil)
	if _, err := service.CreateRole(context.Background(), "1", role.CreateInput{Code: "operator", Name: "运营人员"}); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	checks := []error{}
	_, err := service.UpdateRole(ctx, "1", role.UpdateInput{ID: "abc"})
	checks = append(checks, err)
	checks = append(checks, service.SoftDeleteRole(ctx, "1", "abc"))
	checks = append(checks, service.BindPermissions(ctx, "1", "abc", []string{"1"}))
	checks = append(checks, service.UnbindPermissions(ctx, "1", "abc", []string{"1"}))
	for _, check := range checks {
		var public *response.Error
		if !errors.As(check, &public) || public.Code != response.CodeNotFound {
			t.Fatalf("expected not-found business error, got %v", check)
		}
	}
	if err := (role.BindingInput{RoleID: " ", PermissionIDs: []string{" "}}).Validate(); err != nil {
		t.Fatalf("whitespace non-empty IDs must pass DTO validation: %v", err)
	}
}

type roleAuditStub struct {
	records []auditcontract.RecordInput
}

func (a *roleAuditStub) Record(_ context.Context, input auditcontract.RecordInput) error {
	a.records = append(a.records, input)
	return nil
}

func validAssignablePermissionID(t *testing.T, permissions *permission.Service) string {
	t.Helper()
	items, err := permissions.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if item.IsActive && item.IsAssignable && !item.IsProtected {
			return strconv.FormatUint(item.ID, 10)
		}
	}
	t.Fatal("no assignable permission")
	return ""
}

// TestRolePermissionBindPreservesRawIDsAndRejectsWhitespaceWithoutSideEffects 验证角色权限绑定保留原始 ID 并拒绝空白且无副作用。
func TestRolePermissionBindPreservesRawIDsAndRejectsWhitespaceWithoutSideEffects(t *testing.T) {
	ctx := context.Background()
	permissions := permission.NewService(nil, nil)
	if err := permissions.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	valid := validAssignablePermissionID(t, permissions)
	cases := []struct {
		name string
		ids  []string
	}{
		{"single space", []string{" "}},
		{"leading space", []string{" " + valid}},
		{"trailing space", []string{valid + " "}},
		{"space plus valid", []string{" ", valid}},
		{"trim duplicate", []string{" " + valid, valid + " "}},
		{"valid plus missing", []string{valid, "999999"}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			repo := role.NewMemoryRepository()
			audit := &roleAuditStub{}
			service := role.NewServiceWithRepository(repo, permissions, audit)
			created, err := service.CreateRole(ctx, "1", role.CreateInput{Code: "edge-bind", Name: "role"})
			if err != nil {
				t.Fatal(err)
			}
			audit.records = nil
			err = service.BindPermissions(ctx, "1", created.ID, test.ids)
			var public *response.Error
			if !errors.As(err, &public) || public.Code != response.CodeNotFound || public.Message != "权限不存在" {
				t.Fatalf("BindPermissions(%q) error=%v, want 40400 权限不存在", test.ids, err)
			}
			current, findErr := service.FindByID(ctx, created.ID)
			if findErr != nil || current == nil || len(current.PermissionIDs) != 0 {
				t.Fatalf("failed bind changed role permissions: %+v err=%v", current, findErr)
			}
			if len(audit.records) != 0 {
				t.Fatalf("failed bind wrote audit records: %+v", audit.records)
			}
		})
	}

	for _, test := range []struct {
		name   string
		roleID string
		ids    []string
	}{
		{"invalid role with valid permission", "abc", []string{valid}},
		{"invalid role with blank permission", "abc", []string{" "}},
		{"missing role with blank permission", "999999", []string{" "}},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo := role.NewMemoryRepository()
			audit := &roleAuditStub{}
			service := role.NewServiceWithRepository(repo, permissions, audit)
			err := service.BindPermissions(ctx, "1", test.roleID, test.ids)
			var public *response.Error
			if !errors.As(err, &public) || public.Code != response.CodeNotFound || public.Message != "角色不存在" {
				t.Fatalf("BindPermissions(role=%q ids=%q) error=%v, want 40400 角色不存在", test.roleID, test.ids, err)
			}
			if len(audit.records) != 0 {
				t.Fatalf("failed bind wrote audit records: %+v", audit.records)
			}
		})
	}

	repo := role.NewMemoryRepository()
	audit := &roleAuditStub{}
	service := role.NewServiceWithRepository(repo, permissions, audit)
	created, err := service.CreateRole(ctx, "1", role.CreateInput{Code: "edge-valid-bind", Name: "role"})
	if err != nil {
		t.Fatal(err)
	}
	audit.records = nil
	if err := service.BindPermissions(ctx, "1", created.ID, []string{valid}); err != nil {
		t.Fatal(err)
	}
	if current, _ := service.FindByID(ctx, created.ID); current == nil || len(current.PermissionIDs) != 1 || strconv.FormatUint(current.PermissionIDs[0], 10) != valid {
		t.Fatalf("valid bind permissions=%v", current)
	}
	if len(audit.records) != 1 || strings.Join(audit.records[0].Details["permissionIds"].([]string), ",") != valid {
		t.Fatalf("valid bind audit=%+v", audit.records)
	}
}

// TestRolePermissionUnbindUsesExactRawIDsAndRecordsAudit 验证角色权限解绑使用精确原始 ID 并记录审计。
func TestRolePermissionUnbindUsesExactRawIDsAndRecordsAudit(t *testing.T) {
	ctx := context.Background()
	permissions := permission.NewService(nil, nil)
	if err := permissions.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	valid := validAssignablePermissionID(t, permissions)
	cases := []struct {
		name     string
		ids      []string
		wantLeft []string
	}{
		{"single space", []string{" "}, []string{valid}},
		{"leading space", []string{" " + valid}, []string{valid}},
		{"trailing space", []string{valid + " "}, []string{valid}},
		{"space plus valid", []string{" ", valid}, []string{}},
		{"valid plus missing", []string{valid, "999999"}, []string{}},
		{"valid", []string{valid}, []string{}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			repo := role.NewMemoryRepository()
			audit := &roleAuditStub{}
			service := role.NewServiceWithRepository(repo, permissions, audit)
			created, err := service.CreateRole(ctx, "1", role.CreateInput{Code: "edge-unbind", Name: "role"})
			if err != nil {
				t.Fatal(err)
			}
			if err := service.BindPermissions(ctx, "1", created.ID, []string{valid}); err != nil {
				t.Fatal(err)
			}
			audit.records = nil
			if err := service.UnbindPermissions(ctx, "1", created.ID, test.ids); err != nil {
				t.Fatalf("UnbindPermissions(%q): %v", test.ids, err)
			}
			current, findErr := service.FindByID(ctx, created.ID)
			if findErr != nil || current == nil {
				t.Fatalf("role lookup: %+v err=%v", current, findErr)
			}
			if got := current.PermissionIDs; len(got) != len(test.wantLeft) || (len(got) > 0 && strconv.FormatUint(got[0], 10) != test.wantLeft[0]) {
				t.Fatalf("permissions after unbind=%v, want %v", got, test.wantLeft)
			}
			if len(audit.records) != 1 || strings.Join(audit.records[0].Details["permissionIds"].([]string), "|") != strings.Join(test.ids, "|") {
				t.Fatalf("unbind audit=%+v, want raw ids %q", audit.records, test.ids)
			}
		})
	}
}

// TestRolePermissionBindHTTPRejectsWhitespaceRawIDs 验证角色权限绑定 HTTP 接口拒绝带空白的原始 ID。
func TestRolePermissionBindHTTPRejectsWhitespaceRawIDs(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx := context.Background()
	permissions := permission.NewService(nil, nil)
	if err := permissions.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	valid := validAssignablePermissionID(t, permissions)
	repo := role.NewMemoryRepository()
	audit := &roleAuditStub{}
	service := role.NewServiceWithRepository(repo, permissions, audit)
	created, err := service.CreateRole(ctx, "1", role.CreateInput{Code: "edge-bind-http", Name: "role"})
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
	role.RegisterRoutes(router, service, guard)
	audit.records = nil
	for _, ids := range [][]string{{" "}, {" " + valid}, {valid + " "}, {" ", valid}, {" " + valid, valid + " "}, {valid, "999999"}} {
		body, _ := json.Marshal(map[string]any{"roleId": created.ID, "permissionIds": ids})
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/role/permission-bind", strings.NewReader(string(body)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer test")
		router.ServeHTTP(rec, req)
		var envelope struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
			t.Fatalf("ids=%q body=%s err=%v", ids, rec.Body.String(), err)
		}
		if rec.Code != http.StatusOK || envelope.Code != response.CodeNotFound || envelope.Message != "权限不存在" {
			t.Fatalf("ids=%q status=%d envelope=%+v body=%s", ids, rec.Code, envelope, rec.Body.String())
		}
		current, findErr := service.FindByID(ctx, created.ID)
		if findErr != nil || current == nil || len(current.PermissionIDs) != 0 || len(audit.records) != 0 {
			t.Fatalf("ids=%q changed state: role=%+v audit=%+v err=%v", ids, current, audit.records, findErr)
		}
	}
	for _, test := range []struct {
		name   string
		roleID string
		ids    []string
	}{
		{"invalid role valid permission", "abc", []string{valid}},
		{"missing role valid permission", "999999", []string{valid}},
		{"invalid role blank permission", "abc", []string{" "}},
	} {
		t.Run(test.name, func(t *testing.T) {
			body, _ := json.Marshal(map[string]any{"roleId": test.roleID, "permissionIds": test.ids})
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/role/permission-bind", strings.NewReader(string(body)))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer test")
			router.ServeHTTP(rec, req)
			var envelope struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
				t.Fatalf("body=%s err=%v", rec.Body.String(), err)
			}
			if rec.Code != http.StatusOK || envelope.Code != response.CodeNotFound || envelope.Message != "角色不存在" {
				t.Fatalf("status=%d envelope=%+v body=%s", rec.Code, envelope, rec.Body.String())
			}
			current, findErr := service.FindByID(ctx, created.ID)
			if findErr != nil || current == nil || len(current.PermissionIDs) != 0 || len(audit.records) != 0 {
				t.Fatalf("failed bind changed state: role=%+v audit=%+v err=%v", current, audit.records, findErr)
			}
		})
	}

	for _, payload := range []string{`{"roleId":"` + created.ID + `","permissionIds":[]}`, `{"roleId":"` + created.ID + `","permissionIds":["` + valid + `","` + valid + `"]}`} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/role/permission-bind", strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer test")
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"code":40001`) {
			t.Fatalf("payload=%s status=%d body=%s", payload, rec.Code, rec.Body.String())
		}
		if len(audit.records) != 0 {
			t.Fatalf("DTO-invalid payload wrote audit: %+v", audit.records)
		}
	}
	validBody, _ := json.Marshal(map[string]any{"roleId": created.ID, "permissionIds": []string{valid}})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/role/permission-bind", strings.NewReader(string(validBody)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"code":0`) || len(audit.records) != 1 {
		t.Fatalf("valid bind status=%d body=%s audit=%+v", rec.Code, rec.Body.String(), audit.records)
	}
}

// TestRoleSingleResourceIDsRestoreBaselineTrimAndLeadingZeroParsing 验证角色单资源 ID 恢复空白裁剪和前导零解析。
func TestRoleSingleResourceIDsRestoreBaselineTrimAndLeadingZeroParsing(t *testing.T) {
	ctx := context.Background()
	permissions := permission.NewService(nil, nil)
	if err := permissions.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	validPermission := validAssignablePermissionID(t, permissions)

	repo := role.NewMemoryRepository()
	audit := &roleAuditStub{}
	service := role.NewServiceWithRepository(repo, permissions, audit)
	created, err := service.CreateRole(ctx, "1", role.CreateInput{Code: "edge-single-id", Name: "role"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.CreateRole(ctx, "1", role.CreateInput{Code: "edge-single-delete", Name: "role"})
	if err != nil {
		t.Fatal(err)
	}
	audit.records = nil
	for _, raw := range []string{" " + created.ID, created.ID + " ", "0" + created.ID} {
		found, findErr := service.FindByID(ctx, raw)
		if findErr != nil || found == nil || strconv.FormatUint(found.ID, 10) != created.ID {
			t.Fatalf("FindByID(%q) = %+v err=%v", raw, found, findErr)
		}
	}
	name := "updated"
	if _, err := service.UpdateRole(ctx, "1", role.UpdateInput{ID: " " + created.ID, Name: ginext.NullableString{Set: true, Value: &name}}); err != nil {
		t.Fatalf("update role with padded id: %v", err)
	}
	updated, err := service.FindByID(ctx, created.ID)
	if err != nil || updated == nil || updated.Name != name {
		t.Fatalf("role update did not apply: %+v err=%v", updated, err)
	}
	if err := service.SoftDeleteRole(ctx, "1", "0"+second.ID); err != nil {
		t.Fatalf("soft-delete role with leading-zero id: %v", err)
	}
	if deleted, findErr := service.FindByID(ctx, second.ID); findErr != nil || deleted != nil {
		t.Fatalf("soft-deleted role still visible: %+v err=%v", deleted, findErr)
	}
	if err := service.BindPermissions(ctx, "1", " "+created.ID, []string{validPermission}); err != nil {
		t.Fatalf("bind permissions with padded role id: %v", err)
	}
	bound, _ := service.FindByID(ctx, created.ID)
	if bound == nil || len(bound.PermissionIDs) != 1 || strconv.FormatUint(bound.PermissionIDs[0], 10) != validPermission {
		t.Fatalf("padded role bind did not persist: %+v", bound)
	}
	if err := service.UnbindPermissions(ctx, "1", "0"+created.ID, []string{validPermission}); err != nil {
		t.Fatalf("unbind permissions with leading-zero role id: %v", err)
	}
	unbound, _ := service.FindByID(ctx, created.ID)
	if unbound == nil || len(unbound.PermissionIDs) != 0 {
		t.Fatalf("leading-zero role unbind did not persist: %+v", unbound)
	}
	if len(audit.records) != 4 {
		t.Fatalf("audit count=%d, want 4: %+v", len(audit.records), audit.records)
	}
	if audit.records[0].Action != "role.update" || audit.records[0].TargetID == nil || *audit.records[0].TargetID != " "+created.ID {
		t.Fatalf("role update audit=%+v", audit.records[0])
	}
	if audit.records[2].Action != "role.permission-bind" || audit.records[2].TargetID == nil || *audit.records[2].TargetID != " "+created.ID {
		t.Fatalf("role bind audit=%+v", audit.records[2])
	}
	if audit.records[3].Action != "role.permission-unbind" || audit.records[3].TargetID == nil || *audit.records[3].TargetID != "0"+created.ID {
		t.Fatalf("role unbind audit=%+v", audit.records[3])
	}
}

// TestRoleNameAndDescriptionLengthsFollowNestBoundaries 验证角色创建按 StringLength 接受 128 字符名称和 255 字符描述并保留原值，拒绝 129 字符名称，且角色列表查询接受同一 128 字符名称。
func TestRoleNameAndDescriptionLengthsFollowNestBoundaries(t *testing.T) {
	ctx := context.Background()
	service := role.NewService(nil, nil, nil)
	name := strings.Repeat("a", 127) + "\u2764\uFE0F"
	description := strings.Repeat("a", 254) + "\u2764\uFE0F"
	created, err := service.CreateRole(ctx, "1", role.CreateInput{Code: "edge-length", Name: name, Description: &description})
	if err != nil {
		t.Fatalf("role create rejected validator.js boundary fields: %v", err)
	}
	if created.Name != name || created.Description == nil || *created.Description != description {
		t.Fatalf("role create changed boundary fields: %+v", created)
	}
	overName := strings.Repeat("a", 128) + "\u2764\uFE0F"
	if _, err := service.CreateRole(ctx, "1", role.CreateInput{Code: "edge-over", Name: overName}); err == nil {
		t.Fatal("role create accepted name over validator.js max length")
	}
	if err := (role.ListQuery{Name: name}).Validate(); err != nil {
		t.Fatalf("role list rejected validator.js boundary name: %v", err)
	}
}
