package permission_test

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
	auditcontract "github.com/nixwai/xy-go-gin-server/app/module/audit/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/permission"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// TestServiceSyncCreatesAndAlignsRegisteredPermissions 验证权限服务同步创建并对齐已注册权限。
func TestServiceSyncCreatesAndAlignsRegisteredPermissions(t *testing.T) {
	repository := permission.NewMemoryRepository()
	service := permission.NewServiceWithRepository(repository, nil)
	if err := service.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	items, err := service.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != len(permission.RegisteredDefinitions()) {
		t.Fatalf("got %d permissions, want %d", len(items), len(permission.RegisteredDefinitions()))
	}
	item, err := service.FindByCode(context.Background(), "system.audit.read")
	if err != nil || item == nil {
		t.Fatalf("audit permission missing: %+v %v", item, err)
	}
	if _, err := service.SetActive(context.Background(), "1", ""+itoa(item.ID), false); err != nil {
		t.Fatal(err)
	}
	if err := service.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	item, err = service.FindByCode(context.Background(), "system.audit.read")
	if err != nil || item == nil || item.IsActive {
		t.Fatalf("sync changed active state: %+v %v", item, err)
	}
}

// TestServiceInvalidIDReturnsNotFound 验证权限服务对非法 ID 返回未找到错误。
func TestServiceInvalidIDReturnsNotFound(t *testing.T) {
	service := permission.NewService(nil, nil)
	if err := service.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	_, err := service.SetActive(context.Background(), "1", "abc", false)
	var public *response.Error
	if !errors.As(err, &public) || public.Code != response.CodeNotFound {
		t.Fatalf("expected not-found business error, got %v", err)
	}
}

// TestServiceAssignableGroupsExcludeInactiveAndProtectedPermissions 验证可分配权限组排除停用和受保护权限。
func TestServiceAssignableGroupsExcludeInactiveAndProtectedPermissions(t *testing.T) {
	service := permission.NewService(nil, nil)
	if err := service.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	groups, err := service.ListAssignableGroups(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) == 0 {
		t.Fatal("expected assignable groups")
	}
	for _, group := range groups {
		for _, item := range group.Permissions {
			if !item.IsActive || !item.IsAssignable || item.IsProtected {
				t.Fatalf("invalid assignable item: %+v", item)
			}
		}
	}
}

type permissionAuditStub struct {
	records []auditcontract.RecordInput
}

func (a *permissionAuditStub) Record(_ context.Context, input auditcontract.RecordInput) error {
	a.records = append(a.records, input)
	return nil
}

// TestPermissionSingleIDParsingRestoresBaselineAndArraysStayCanonical 验证权限单 ID 解析恢复基线且数组保持规范格式。
func TestPermissionSingleIDParsingRestoresBaselineAndArraysStayCanonical(t *testing.T) {
	ctx := context.Background()
	audit := &permissionAuditStub{}
	service := permission.NewServiceWithRepository(permission.NewMemoryRepository(), audit)
	if err := service.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	item, err := service.FindByCode(ctx, "system.audit.read")
	if err != nil || item == nil {
		t.Fatalf("find permission: %+v err=%v", item, err)
	}
	id := itoa(item.ID)
	for _, raw := range []string{" " + id, id + " ", "0" + id} {
		found, findErr := service.FindByID(ctx, raw)
		if findErr != nil || found == nil || found.ID != item.ID {
			t.Fatalf("FindByID(%q) = %+v err=%v", raw, found, findErr)
		}
	}
	found, err := service.FindByIDs(ctx, []string{" " + id, "0" + id, id})
	if err != nil || len(found) != 1 || found[0].ID != item.ID {
		t.Fatalf("FindByIDs strict result=%+v err=%v", found, err)
	}
	if empty, emptyErr := service.FindByIDs(ctx, []string{}); emptyErr != nil || len(empty) != 0 {
		t.Fatalf("FindByIDs(empty)=%+v err=%v", empty, emptyErr)
	}
	updated, err := service.SetActive(ctx, "1", " "+id, false)
	if err != nil || updated.IsActive {
		t.Fatalf("SetActive padded disable=%+v err=%v", updated, err)
	}
	current, err := service.FindByID(ctx, id)
	if err != nil || current == nil || current.IsActive {
		t.Fatalf("permission was not disabled: %+v err=%v", current, err)
	}
	updated, err = service.SetActive(ctx, "1", "0"+id, true)
	if err != nil || !updated.IsActive {
		t.Fatalf("SetActive leading-zero enable=%+v err=%v", updated, err)
	}
	current, err = service.FindByID(ctx, id)
	if err != nil || current == nil || !current.IsActive {
		t.Fatalf("permission was not enabled: %+v err=%v", current, err)
	}
	if len(audit.records) != 2 {
		t.Fatalf("audit count=%d, want 2: %+v", len(audit.records), audit.records)
	}
	if audit.records[0].Action != "permission.disable" || audit.records[0].TargetID == nil || *audit.records[0].TargetID != " "+id {
		t.Fatalf("disable audit=%+v", audit.records[0])
	}
	if audit.records[1].Action != "permission.enable" || audit.records[1].TargetID == nil || *audit.records[1].TargetID != "0"+id {
		t.Fatalf("enable audit=%+v", audit.records[1])
	}
	for _, raw := range []string{"abc", "0", "", "   "} {
		_, setErr := service.SetActive(ctx, "1", raw, false)
		var public *response.Error
		if !errors.As(setErr, &public) || public.Code != response.CodeNotFound || public.Message != "权限不存在" {
			t.Fatalf("SetActive(%q) error=%v, want 40400 权限", raw, setErr)
		}
	}
	if current, err = service.FindByID(ctx, id); err != nil || current == nil || !current.IsActive || len(audit.records) != 2 {
		t.Fatalf("invalid SetActive changed state: permission=%+v audits=%+v err=%v", current, audit.records, err)
	}
}

// TestPermissionStatusHTTPMatchesNestForSingleIDsAndGuard 验证权限状态 HTTP 响应对单 ID 和守卫保持一致。
func TestPermissionStatusHTTPMatchesNestForSingleIDsAndGuard(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx := context.Background()
	audit := &permissionAuditStub{}
	service := permission.NewServiceWithRepository(permission.NewMemoryRepository(), audit)
	if err := service.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	item, err := service.FindByCode(ctx, "system.audit.read")
	if err != nil || item == nil {
		t.Fatalf("find permission: %+v err=%v", item, err)
	}
	id := itoa(item.ID)
	guard := middleware.NewGuard(
		func(context.Context, string) (middleware.Actor, error) {
			return middleware.Actor{ID: "1", Role: middleware.Admin, IsRoot: true}, nil
		},
		func(context.Context, string, string) (bool, error) { return true, nil },
	)
	router := gin.New()
	permission.RegisterRoutes(router, service, guard)
	do := func(methodPath, body string, r *gin.Engine) (int, int, string, string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, methodPath, strings.NewReader(body))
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
	status, code, message, body := do("/permission/disable", `{"id":" `+id+`"}`, router)
	if status != http.StatusOK || code != 0 || message != "success" {
		t.Fatalf("disable padded status=%d code=%d message=%q body=%s", status, code, message, body)
	}
	if current, findErr := service.FindByID(ctx, id); findErr != nil || current == nil || current.IsActive || len(audit.records) != 1 {
		t.Fatalf("padded disable state=%+v audit=%+v err=%v", current, audit.records, findErr)
	}
	status, code, message, body = do("/permission/enable", `{"id":"0`+id+`"}`, router)
	if status != http.StatusOK || code != 0 || message != "success" {
		t.Fatalf("enable leading-zero status=%d code=%d message=%q body=%s", status, code, message, body)
	}
	if current, findErr := service.FindByID(ctx, id); findErr != nil || current == nil || !current.IsActive || len(audit.records) != 2 {
		t.Fatalf("leading-zero enable state=%+v audit=%+v err=%v", current, audit.records, findErr)
	}
	for _, invalid := range []struct {
		id          string
		wantCode    int
		wantMessage string
	}{
		{"abc", response.CodeNotFound, "权限不存在"},
		{"0", response.CodeNotFound, "权限不存在"},
		{"   ", response.CodeNotFound, "权限不存在"},
		{"", response.CodeBadRequest, "权限 ID不能为空"},
	} {
		status, code, message, body = do("/permission/disable", `{"id":"`+invalid.id+`"}`, router)
		if status != http.StatusOK || code != invalid.wantCode || message != invalid.wantMessage {
			t.Fatalf("invalid id=%q status=%d code=%d message=%q body=%s", invalid.id, status, code, message, body)
		}
		if current, findErr := service.FindByID(ctx, id); findErr != nil || current == nil || !current.IsActive || len(audit.records) != 2 {
			t.Fatalf("invalid id=%q changed state=%+v audits=%+v err=%v", invalid.id, current, audit.records, findErr)
		}
	}
	denied := middleware.NewGuard(
		func(context.Context, string) (middleware.Actor, error) {
			return middleware.Actor{ID: "2", Role: middleware.User}, nil
		},
		func(context.Context, string, string) (bool, error) { return false, nil },
	)
	deniedRouter := gin.New()
	permission.RegisterRoutes(deniedRouter, service, denied)
	status, code, _, body = do("/permission/disable", `{"id":" `+id+`"}`, deniedRouter)
	if status != http.StatusOK || code != response.CodeForbidden {
		t.Fatalf("non-root guard status=%d code=%d body=%s", status, code, body)
	}
	if current, findErr := service.FindByID(ctx, id); findErr != nil || current == nil || !current.IsActive || len(audit.records) != 2 {
		t.Fatalf("guarded request changed state=%+v audits=%+v err=%v", current, audit.records, findErr)
	}
}

func itoa(value uint64) string {
	if value == 0 {
		return "0"
	}
	result := make([]byte, 0, 20)
	for value > 0 {
		result = append([]byte{byte('0' + value%10)}, result...)
		value /= 10
	}
	return string(result)
}
