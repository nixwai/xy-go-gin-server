package dto

import "github.com/nixwai/xy-go-gin-server/app/ginext"

// Request updates mutable menu display fields.
type Request struct {
	ID       string                `json:"id" binding:"required"`
	Title    ginext.NullableString `json:"title"`
	Order    ginext.NullableInt    `json:"order"`
	IsActive ginext.NullableBool   `json:"isActive"`
}

// OrderNumber returns the legacy Go integer value while preserving an explicit null.
func (r Request) OrderNumber() (float64, bool) {
	if r.Order.Value != nil {
		return float64(*r.Order.Value), true
	}
	return 0, false
}

// OrderNull reports an explicit JSON null rather than an omitted order field.
func (r Request) OrderNull() bool {
	return r.Order.Set && r.Order.Value == nil
}

// UpdateRequest is the HTTP-only menu update DTO that preserves JavaScript-number order values beyond Go int range.
type UpdateRequest struct {
	ID       string                `json:"id" binding:"required"`
	Title    ginext.NullableString `json:"title"`
	Order    OrderValue            `json:"order"`
	IsActive ginext.NullableBool   `json:"isActive"`
}

// StatusRequest is the menu enable/disable request DTO.
type StatusRequest struct {
	ID string `json:"id" binding:"required"`
}

// Response is the public menu item shape.
type Response struct {
	ID                  string  `json:"id"`
	MenuKey             string  `json:"menuKey"`
	ParentKey           *string `json:"parentKey"`
	Title               string  `json:"title"`
	Path                string  `json:"path"`
	Order               int     `json:"order"`
	PermissionCode      *string `json:"permissionCode"`
	IsRootOnly          bool    `json:"isRootOnly"`
	IsActive            bool    `json:"isActive"`
	PermissionAvailable bool    `json:"permissionAvailable"`
}

// ListResponse is the wrapped menu list response.
type ListResponse struct {
	Items []Response `json:"items"`
	Total int        `json:"total"`
}
