package authorization

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/admin/contract"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// AdminReader 提供管理员身份和角色关联。
type AdminReader interface {
	// FindByID 按 ID 查询管理员；不存在时返回 nil。
	FindByID(context.Context, string) (*model.Admin, error)
	// ListRoleIDs 返回管理员绑定的角色 ID。
	ListRoleIDs(context.Context, string) ([]string, error)
}

// RoleReader 提供带权限投影的有效角色记录。
type RoleReader interface {
	// FindByIDs 按 ID 查询未删除的角色及其权限投影。
	FindByIDs(context.Context, []string) ([]model.Role, error)
}

// PermissionReader 提供动态权限记录。
type PermissionReader interface {
	// List 返回全部动态权限记录。
	List(context.Context) ([]model.Permission, error)
	// FindByIDs 按 ID 查询动态权限记录。
	FindByIDs(context.Context, []string) ([]model.Permission, error)
}

// MenuReader 提供菜单记录及其注册权限引用。
type MenuReader interface {
	// List 返回全部菜单记录。
	List(context.Context) ([]model.Menu, error)
}

// Service 解析管理员的运行时权限和菜单。
type Service struct {
	admins      AdminReader
	roles       RoleReader
	permissions PermissionReader
	menus       MenuReader
}

// NewService 使用只读能力创建授权服务。
func NewService(admins AdminReader, roles RoleReader, permissions PermissionReader, menus MenuReader) *Service {
	return &Service{admins: admins, roles: roles, permissions: permissions, menus: menus}
}

// HasPermission 判断启用的管理员是否拥有指定权限编码。
func (s *Service) HasPermission(ctx context.Context, adminID string, code string) (bool, error) {
	item, err := s.admins.FindByID(ctx, adminID)
	if err != nil {
		return false, err
	}
	if item == nil || !item.IsActive {
		return false, nil
	}
	if item.IsRoot {
		return true, nil
	}
	view, err := s.GetAuthorization(ctx, adminID)
	if err != nil {
		return false, err
	}
	for _, value := range view.Permissions {
		if value == code {
			return true, nil
		}
	}
	return false, nil
}

// GetAuthorization 返回有效的权限编码和可见菜单树。
func (s *Service) GetAuthorization(ctx context.Context, adminID string) (contract.AuthorizationView, error) {
	item, err := s.admins.FindByID(ctx, adminID)
	if err != nil {
		return contract.AuthorizationView{}, err
	}
	if item == nil {
		return contract.AuthorizationView{}, notFound("管理员")
	}
	permissionIDs := make([]string, 0)
	if !item.IsRoot {
		roleIDs, roleErr := s.admins.ListRoleIDs(ctx, adminID)
		if roleErr != nil {
			return contract.AuthorizationView{}, roleErr
		}
		if s.roles == nil {
			return contract.AuthorizationView{}, errors.New("角色查询未装配")
		}
		roles, roleErr := s.roles.FindByIDs(ctx, roleIDs)
		if roleErr != nil {
			return contract.AuthorizationView{}, roleErr
		}
		seen := make(map[uint64]struct{})
		for _, role := range roles {
			if !role.IsActive {
				continue
			}
			for _, permissionID := range role.PermissionIDs {
				if _, exists := seen[permissionID]; exists {
					continue
				}
				seen[permissionID] = struct{}{}
				permissionIDs = append(permissionIDs, strconv.FormatUint(permissionID, 10))
			}
		}
	}
	var permissions []model.Permission
	if item.IsRoot {
		permissions, err = s.permissions.List(ctx)
	} else {
		permissions, err = s.permissions.FindByIDs(ctx, permissionIDs)
	}
	if err != nil {
		return contract.AuthorizationView{}, err
	}
	permissionCodes := make([]string, 0, len(permissions))
	allowed := make(map[string]struct{})
	for _, permission := range permissions {
		if permission.IsActive && (item.IsRoot || (permission.IsAssignable && !permission.IsProtected)) {
			allowed[permission.Code] = struct{}{}
			permissionCodes = append(permissionCodes, permission.Code)
		}
	}
	menus, err := s.menus.List(ctx)
	if err != nil {
		return contract.AuthorizationView{}, err
	}
	return contract.AuthorizationView{Permissions: permissionCodes, Menus: buildMenuTree(menus, item.IsRoot, allowed)}, nil
}

func buildMenuTree(items []model.Menu, root bool, allowed map[string]struct{}) []contract.MenuNode {
	children := make(map[string][]model.Menu)
	roots := make([]model.Menu, 0)
	parentKeys := make(map[string]struct{})
	for _, item := range items {
		if item.ParentKey == nil {
			roots = append(roots, item)
		} else {
			children[*item.ParentKey] = append(children[*item.ParentKey], item)
			parentKeys[*item.ParentKey] = struct{}{}
		}
	}
	sortMenus(roots)
	for key := range children {
		sortMenus(children[key])
	}
	var build func([]model.Menu) []contract.MenuNode
	build = func(entries []model.Menu) []contract.MenuNode {
		result := make([]contract.MenuNode, 0, len(entries))
		for _, item := range entries {
			if !item.IsActive || (item.IsRootOnly && !root) || !menuAllowed(item, allowed) {
				continue
			}
			nodes := build(children[item.MenuKey])
			if _, isDirectory := parentKeys[item.MenuKey]; isDirectory && len(nodes) == 0 {
				continue
			}
			node := contract.MenuNode{ID: strconv.FormatUint(item.ID, 10), MenuKey: item.MenuKey, Title: item.Title, Path: item.Path, Order: item.Order, PermissionCode: item.PermissionCode, Children: nodes}
			result = append(result, node)
		}
		return result
	}
	return build(roots)
}

func menuAllowed(item model.Menu, allowed map[string]struct{}) bool {
	if item.PermissionCode == nil || strings.TrimSpace(*item.PermissionCode) == "" {
		return true
	}
	_, ok := allowed[*item.PermissionCode]
	return ok
}
func sortMenus(items []model.Menu) {
	sort.Slice(items, func(i, j int) bool {
		if items[i].Order == items[j].Order {
			return items[i].ID < items[j].ID
		}
		return items[i].Order < items[j].Order
	})
}
func notFound(resource string) *response.Error {
	return &response.Error{Status: 404, Code: response.CodeNotFound, Message: resource + "不存在"}
}

var _ = errors.New
