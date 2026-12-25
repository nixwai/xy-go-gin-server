package permission

import (
	"sort"

	"github.com/nixwai/xy-go-gin-server/app/model"
)

// PermissionResponse is the public permission catalog item without persistence timestamps.
type PermissionResponse struct {
	ID           string  `json:"id"`
	Code         string  `json:"code"`
	Name         string  `json:"name"`
	Description  *string `json:"description"`
	Category     string  `json:"category"`
	IsAssignable bool    `json:"isAssignable"`
	IsProtected  bool    `json:"isProtected"`
	IsActive     bool    `json:"isActive"`
}

func toResponse(item model.Permission) PermissionResponse {
	return PermissionResponse{ID: itoa(item.ID), Code: item.Code, Name: item.Name, Description: item.Description, Category: item.Category, IsAssignable: item.IsAssignable, IsProtected: item.IsProtected, IsActive: item.IsActive}
}

func group(items []model.Permission) []Group {
	byCategory := make(map[string][]model.Permission)
	for _, item := range items {
		byCategory[item.Category] = append(byCategory[item.Category], item)
	}
	categories := make([]string, 0, len(byCategory))
	for category := range byCategory {
		categories = append(categories, category)
	}
	order := categoryOrder()
	sort.Slice(categories, func(i, j int) bool {
		left, leftOK := order[categories[i]]
		right, rightOK := order[categories[j]]
		if leftOK && rightOK && left != right {
			return left < right
		}
		if leftOK != rightOK {
			return leftOK
		}
		return categories[i] < categories[j]
	})
	groups := make([]Group, 0, len(categories))
	for _, category := range categories {
		entries := byCategory[category]
		sort.SliceStable(entries, func(i, j int) bool {
			if entries[i].Code != entries[j].Code {
				return entries[i].Code < entries[j].Code
			}
			return entries[i].ID < entries[j].ID
		})
		public := make([]PermissionResponse, 0, len(entries))
		for _, item := range entries {
			public = append(public, toResponse(item))
		}
		groups = append(groups, Group{Category: category, CategoryName: categoryName(category), Permissions: public})
	}
	return groups
}

func categoryOrder() map[string]int {
	order := map[string]int{}
	for _, item := range RegisteredDefinitions() {
		if _, exists := order[item.Category]; !exists {
			order[item.Category] = len(order)
		}
	}
	return order
}

func countGroups(groups []Group) int {
	total := 0
	for _, group := range groups {
		total += len(group.Permissions)
	}
	return total
}

func categoryName(category string) string {
	names := map[string]string{"system.user": "用户管理", "system.audit": "审计日志", "asset": "素材管理", "article.category": "文章分类", "article": "文章管理"}
	if value, ok := names[category]; ok {
		return value
	}
	return category
}

func activeAction(active bool) string {
	if active {
		return "permission.enable"
	}
	return "permission.disable"
}

func itoa(value uint64) string {
	if value == 0 {
		return "0"
	}
	buf := make([]byte, 0, 20)
	for value > 0 {
		buf = append([]byte{byte('0' + value%10)}, buf...)
		value /= 10
	}
	return string(buf)
}
