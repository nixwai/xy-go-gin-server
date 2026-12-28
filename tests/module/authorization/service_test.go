package authorization_test

import (
	"context"
	"testing"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/admin"
	"github.com/nixwai/xy-go-gin-server/app/module/authorization"
)

type adminReader struct {
	item  *model.Admin
	roles []string
}

func (r adminReader) FindByID(context.Context, string) (*model.Admin, error) { return r.item, nil }
func (r adminReader) ListRoleIDs(context.Context, string) ([]string, error)  { return r.roles, nil }

type roleReader struct{ roles []model.Role }

func (r roleReader) FindByIDs(context.Context, []string) ([]model.Role, error) { return r.roles, nil }

type permissionReader struct{ items []model.Permission }

func (r permissionReader) List(context.Context) ([]model.Permission, error) { return r.items, nil }
func (r permissionReader) FindByIDs(_ context.Context, ids []string) ([]model.Permission, error) {
	wanted := map[string]struct{}{}
	for _, id := range ids {
		wanted[id] = struct{}{}
	}
	result := make([]model.Permission, 0)
	for _, item := range r.items {
		if _, ok := wanted[itoa(item.ID)]; ok {
			result = append(result, item)
		}
	}
	return result, nil
}

type menuReader struct{ items []model.Menu }

func (r menuReader) List(context.Context) ([]model.Menu, error) { return r.items, nil }

// TestRootAuthorizationUsesActiveCatalogAndRootMenus 验证根管理员授权使用有效权限目录和根菜单。
func TestRootAuthorizationUsesActiveCatalogAndRootMenus(t *testing.T) {
	now := time.Now().UTC()
	root := &model.Admin{ID: 1, IsActive: true, IsRoot: true, CreatedAt: now, UpdatedAt: now}
	menus := []model.Menu{{ID: 1, MenuKey: "home", Title: "工作台", Path: "/home", IsActive: true}, {ID: 2, MenuKey: "root", Title: "根目录", Path: "/root", IsRootOnly: true, IsActive: true}}
	permissions := permissionReader{items: []model.Permission{{ID: 1, Code: "system.audit.read", IsActive: true}, {ID: 2, Code: "disabled", IsActive: false}}}
	service := authorization.NewService(adminReader{item: root}, nil, permissions, menuReader{items: menus})
	view, err := service.GetAuthorization(context.Background(), "1")
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Permissions) != 1 || view.Permissions[0] != "system.audit.read" || len(view.Menus) != 2 {
		t.Fatalf("unexpected root view: %+v", view)
	}
	allowed, err := service.HasPermission(context.Background(), "1", "anything")
	if err != nil || !allowed {
		t.Fatalf("root permission result: %v %v", allowed, err)
	}
}

// TestOperatorAuthorizationFiltersRolePermissionsAndRootMenus 验证普通管理员授权过滤角色权限和根菜单。
func TestOperatorAuthorizationFiltersRolePermissionsAndRootMenus(t *testing.T) {
	now := time.Now().UTC()
	operator := &model.Admin{ID: 2, IsActive: true, IsRoot: false, CreatedAt: now, UpdatedAt: now}
	permissions := permissionReader{items: []model.Permission{{ID: 1, Code: "system.audit.read", IsActive: true, IsAssignable: true}, {ID: 2, Code: "protected", IsActive: true, IsAssignable: true, IsProtected: true}}}
	roles := roleReader{roles: []model.Role{{ID: 3, IsActive: true, PermissionIDs: []uint64{1, 2}}}}
	rootOnly := true
	menus := menuReader{items: []model.Menu{{ID: 1, MenuKey: "audit", Title: "审计", Path: "/audit", PermissionCode: stringPtr("system.audit.read"), IsActive: true}, {ID: 2, MenuKey: "root", Title: "根", Path: "/root", IsRootOnly: rootOnly, IsActive: true}}}
	service := authorization.NewService(adminReader{item: operator, roles: []string{"3"}}, roles, permissions, menus)
	view, err := service.GetAuthorization(context.Background(), "2")
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Permissions) != 1 || view.Permissions[0] != "system.audit.read" || len(view.Menus) != 1 {
		t.Fatalf("unexpected operator view: %+v", view)
	}
	allowed, err := service.HasPermission(context.Background(), "2", "system.audit.read")
	if err != nil || !allowed {
		t.Fatalf("expected permission: %v %v", allowed, err)
	}
	allowed, err = service.HasPermission(context.Background(), "2", "protected")
	if err != nil || allowed {
		t.Fatalf("protected permission leaked: %v %v", allowed, err)
	}
}

func stringPtr(value string) *string { return &value }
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

var _ admin.AuthorizationView

// TestDisabledRoleIsRejectedByAuthorizationService 验证停用角色会被授权服务拒绝。
func TestDisabledRoleIsRejectedByAuthorizationService(t *testing.T) {
	now := time.Now().UTC()
	operator := &model.Admin{ID: 2, IsActive: true, IsRoot: false, CreatedAt: now, UpdatedAt: now}
	permissions := permissionReader{items: []model.Permission{{ID: 1, Code: "article.read", IsActive: true, IsAssignable: true}}}
	roles := roleReader{roles: []model.Role{{ID: 3, IsActive: false, PermissionIDs: []uint64{1}}}}
	menus := menuReader{items: []model.Menu{{ID: 1, MenuKey: "article", Title: "Articles", Path: "/article", PermissionCode: stringPtr("article.read"), IsActive: true}}}
	service := authorization.NewService(adminReader{item: operator, roles: []string{"3"}}, roles, permissions, menus)
	view, err := service.GetAuthorization(context.Background(), "2")
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Permissions) != 0 || len(view.Menus) != 0 {
		t.Fatalf("disabled role leaked authorization: %+v", view)
	}
	allowed, err := service.HasPermission(context.Background(), "2", "article.read")
	if err != nil || allowed {
		t.Fatalf("disabled role business access allowed=%v err=%v", allowed, err)
	}
}
