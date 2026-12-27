package permission

import (
	"errors"
	"sort"
	"strconv"
	"strings"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/permission/dto"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

func toResponse(item model.Permission) dto.PermissionResponse {
	return dto.PermissionResponse{ID: itoa(item.ID), Code: item.Code, Name: item.Name, Description: item.Description, Category: item.Category, IsAssignable: item.IsAssignable, IsProtected: item.IsProtected, IsActive: item.IsActive}
}

func group(items []model.Permission) []dto.Group {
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
	groups := make([]dto.Group, 0, len(categories))
	for _, category := range categories {
		entries := byCategory[category]
		sort.SliceStable(entries, func(i, j int) bool {
			if entries[i].Code != entries[j].Code {
				return entries[i].Code < entries[j].Code
			}
			return entries[i].ID < entries[j].ID
		})
		public := make([]dto.PermissionResponse, 0, len(entries))
		for _, item := range entries {
			public = append(public, toResponse(item))
		}
		groups = append(groups, dto.Group{Category: category, CategoryName: categoryName(category), Permissions: public})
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

func countGroups(groups []dto.Group) int {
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

func stringPointer(value string) *string { return &value }

func valueOf(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func parseID(value string) (uint64, error) {
	id, err := strconv.ParseUint(strings.TrimSpace(value), 10, 64)
	if err != nil || id == 0 {
		return 0, errors.New("invalid id")
	}
	return id, nil
}

func parseCanonicalID(value string) (uint64, error) {
	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil || id == 0 || strconv.FormatUint(id, 10) != value {
		return 0, errors.New("invalid id")
	}
	return id, nil
}

func parseIDs(values []string) []uint64 {
	result := make([]uint64, 0, len(values))
	for _, value := range values {
		if id, err := parseCanonicalID(value); err == nil {
			result = append(result, id)
		}
	}
	return result
}

func notFound(resource string) *response.Error {
	return &response.Error{Status: 404, Code: response.CodeNotFound, Message: resource + "不存在"}
}

func badRequest(message string) *response.Error {
	return response.New(response.CodeBadRequest, message)
}

func conflict(message string) *response.Error {
	return &response.Error{Status: 409, Code: response.CodeConflict, Message: message}
}
