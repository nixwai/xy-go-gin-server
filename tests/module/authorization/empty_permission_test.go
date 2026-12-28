package authorization_test

import (
	"context"
	"testing"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/authorization"
)

// TestEmptyRolePermissionsDoNotFallBackToFullCatalog 验证角色权限为空时不会回退为完整权限目录。
func TestEmptyRolePermissionsDoNotFallBackToFullCatalog(t *testing.T) {
	operator := &model.Admin{ID: 9, IsActive: true, IsRoot: false}
	permissions := permissionReader{items: []model.Permission{
		{ID: 1, Code: "system.audit.read", IsActive: true, IsAssignable: true},
		{ID: 2, Code: "system.user.read", IsActive: true, IsAssignable: true},
	}}
	menus := menuReader{items: []model.Menu{
		{ID: 1, MenuKey: "home", Title: "工作台", Path: "/home", IsActive: true},
		{ID: 2, MenuKey: "audit", Title: "审计", Path: "/audit", PermissionCode: stringPtr("system.audit.read"), IsActive: true},
	}}
	service := authorization.NewService(adminReader{item: operator}, roleReader{}, permissions, menus)
	view, err := service.GetAuthorization(context.Background(), "9")
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Permissions) != 0 {
		t.Fatalf("empty permission set leaked catalog: %+v", view.Permissions)
	}
	if len(view.Menus) != 1 || view.Menus[0].MenuKey != "home" {
		t.Fatalf("unexpected menu visibility: %+v", view.Menus)
	}
	allowed, err := service.HasPermission(context.Background(), "9", "system.audit.read")
	if err != nil || allowed {
		t.Fatalf("empty permission set granted access: allowed=%v err=%v", allowed, err)
	}
}
