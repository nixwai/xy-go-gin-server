package dto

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

// Group groups permission records by their registered category.
type Group struct {
	Category     string               `json:"category"`
	CategoryName string               `json:"categoryName"`
	Permissions  []PermissionResponse `json:"permissions"`
}

// StatusRequest identifies one permission for activation or deactivation.
type StatusRequest struct {
	ID string `json:"id" binding:"required"`
}
