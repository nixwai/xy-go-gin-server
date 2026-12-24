package permission

import (
	"sort"

	"github.com/nixwai/xy-go-gin-server/app/model"
)

func group(items []model.Permission) []Group {
	byCategory := make(map[string][]model.Permission)
	for _, item := range items {
		byCategory[item.Category] = append(byCategory[item.Category], item)
	}
	categories := make([]string, 0, len(byCategory))
	for category := range byCategory {
		categories = append(categories, category)
	}
	sort.Strings(categories)
	groups := make([]Group, 0, len(categories))
	for _, category := range categories {
		items := byCategory[category]
		sort.Slice(items, func(i, j int) bool { return items[i].Code < items[j].Code })
		groups = append(groups, Group{Category: category, CategoryName: categoryName(category), Permissions: items})
	}
	return groups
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
