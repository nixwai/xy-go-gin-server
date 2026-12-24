package authorization

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/admin"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// AdminReader supplies administrator identity and role assignments.
type AdminReader interface {
	FindByID(context.Context, string) (*model.Admin, error)
	ListRoleIDs(context.Context, string) ([]string, error)
}

// RoleReader supplies active role records with permission projections.
type RoleReader interface {
	FindByIDs(context.Context, []string) ([]model.Role, error)
}

// PermissionReader supplies dynamic permission records.
type PermissionReader interface {
	List(context.Context) ([]model.Permission, error)
	FindByIDs(context.Context, []string) ([]model.Permission, error)
}

// MenuReader supplies menu records and their registered permission references.
type MenuReader interface {
	List(context.Context) ([]model.Menu, error)
}

// Service resolves runtime administrator permissions and menus.
type Service struct {
	admins      AdminReader
	roles       RoleReader
	permissions PermissionReader
	menus       MenuReader
}

// NewService creates an authorization service from narrow cross-domain readers.
func NewService(admins AdminReader, roles RoleReader, permissions PermissionReader, menus MenuReader) *Service {
	return &Service{admins: admins, roles: roles, permissions: permissions, menus: menus}
}

// HasPermission returns whether an active administrator can use a permission code.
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

// GetAuthorization returns active permission codes and the visible menu tree.
func (s *Service) GetAuthorization(ctx context.Context, adminID string) (admin.AuthorizationView, error) {
	item, err := s.admins.FindByID(ctx, adminID)
	if err != nil {
		return admin.AuthorizationView{}, err
	}
	if item == nil {
		return admin.AuthorizationView{}, notFound("管理员")
	}
	permissionIDs := make([]string, 0)
	if !item.IsRoot {
		roleIDs, roleErr := s.admins.ListRoleIDs(ctx, adminID)
		if roleErr != nil {
			return admin.AuthorizationView{}, roleErr
		}
		if s.roles == nil {
			return admin.AuthorizationView{}, errors.New("角色查询未装配")
		}
		roles, roleErr := s.roles.FindByIDs(ctx, roleIDs)
		if roleErr != nil {
			return admin.AuthorizationView{}, roleErr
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
	permissions, err := s.permissions.List(ctx)
	if err != nil {
		return admin.AuthorizationView{}, err
	}
	if !item.IsRoot && len(permissionIDs) > 0 {
		permissions, err = s.permissions.FindByIDs(ctx, permissionIDs)
		if err != nil {
			return admin.AuthorizationView{}, err
		}
	}
	allowed := make(map[string]struct{})
	for _, permission := range permissions {
		if permission.IsActive && (item.IsRoot || (permission.IsAssignable && !permission.IsProtected)) {
			allowed[permission.Code] = struct{}{}
		}
	}
	menus, err := s.menus.List(ctx)
	if err != nil {
		return admin.AuthorizationView{}, err
	}
	return admin.AuthorizationView{Permissions: sortedStrings(allowed), Menus: buildMenuTree(menus, item.IsRoot, allowed)}, nil
}

func buildMenuTree(items []model.Menu, root bool, allowed map[string]struct{}) []admin.MenuNode {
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
	var build func([]model.Menu) []admin.MenuNode
	build = func(entries []model.Menu) []admin.MenuNode {
		result := make([]admin.MenuNode, 0, len(entries))
		for _, item := range entries {
			if !item.IsActive || (item.IsRootOnly && !root) || !menuAllowed(item, allowed) {
				continue
			}
			nodes := build(children[item.MenuKey])
			if _, isDirectory := parentKeys[item.MenuKey]; isDirectory && len(nodes) == 0 {
				continue
			}
			node := admin.MenuNode{ID: strconv.FormatUint(item.ID, 10), MenuKey: item.MenuKey, Title: item.Title, Path: item.Path, Order: item.Order, PermissionCode: item.PermissionCode, Children: nodes}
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
func sortedStrings(values map[string]struct{}) []string {
	result := make([]string, 0, len(values))
	for value := range values {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}
func notFound(resource string) *response.Error {
	return &response.Error{Status: 404, Code: response.CodeNotFound, Message: resource + "不存在"}
}

var _ = errors.New
