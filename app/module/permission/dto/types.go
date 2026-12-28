package dto

// PermissionResponse 是不含持久化时间字段的公开权限目录项。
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

// Group 按注册分类归组权限记录。
type Group struct {
	Category     string               `json:"category"`
	CategoryName string               `json:"categoryName"`
	Permissions  []PermissionResponse `json:"permissions"`
}

// StatusRequest 标识要启用或停用的权限。
type StatusRequest struct {
	ID string `json:"id" binding:"required"`
}
