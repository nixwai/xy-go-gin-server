package dto

import (
	"strings"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
)

// CategoryQuery contains category list filters.
type CategoryQuery struct {
	Page          int    `form:"page"`
	PageSize      int    `form:"pageSize"`
	Name          string `form:"name"`
	CreatedByName string `form:"createdByName"`
	CreatedFrom   string `form:"createdFrom" query:"nonempty"`
	CreatedTo     string `form:"createdTo" query:"nonempty"`
}

// Validate checks category list filters and ISO date range semantics.
func (q CategoryQuery) Validate() error {
	if ginext.StringLength(q.Name) > 128 || ginext.StringLength(q.CreatedByName) > 128 {
		return badRequest("分类查询参数过长")
	}
	if q.CreatedFrom != "" && !ginext.ValidateISO8601(q.CreatedFrom, true) {
		return badRequest("创建开始时间格式无效")
	}
	if q.CreatedTo != "" && !ginext.ValidateISO8601(q.CreatedTo, true) {
		return badRequest("创建结束时间格式无效")
	}
	if err := ginext.AssertDateRange(q.CreatedFrom, q.CreatedTo); err != nil {
		return badRequest("开始时间不能晚于结束时间")
	}
	return nil
}

func (q CategoryQuery) Normalized() (CategoryQuery, error) {
	if err := q.Validate(); err != nil {
		return CategoryQuery{}, err
	}
	if q.Page == 0 {
		q.Page = 1
	}
	if q.PageSize == 0 {
		q.PageSize = 20
	}
	if q.Page < 1 || q.PageSize < 1 || q.PageSize > 100 {
		return CategoryQuery{}, badRequest("分页参数错误")
	}
	return q, nil
}

// CategoryOption is a category selector value.
type CategoryOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// CategoryPage is the category list response.
// OptionPage is the category selector page.
type OptionPage struct {
	Items           []CategoryOption `json:"items"`
	Total           int64            `json:"total"`
	Page            int              `json:"page"`
	PageSize        int              `json:"pageSize"`
	TotalPages      int              `json:"totalPages"`
	HasNextPage     bool             `json:"hasNextPage"`
	HasPreviousPage bool             `json:"hasPreviousPage"`
}

// CategoryPage is the category list response.
type CategoryPage struct {
	Items           []CategoryResponse `json:"items"`
	Total           int64              `json:"total"`
	Page            int                `json:"page"`
	PageSize        int                `json:"pageSize"`
	TotalPages      int                `json:"totalPages"`
	HasNextPage     bool               `json:"hasNextPage"`
	HasPreviousPage bool               `json:"hasPreviousPage"`
}

// CategoryResponse is the public category representation.
type CategoryResponse struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	SortOrder     int    `json:"sortOrder"`
	CreatedBy     string `json:"createdBy"`
	CreatedByName string `json:"createdByName"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
}

// IDRequest identifies a category.
type IDRequest struct {
	ID string `json:"id"`
}

// CreateRequest creates a category.
type CreateRequest struct {
	Name      string             `json:"name"`
	SortOrder ginext.NullableInt `json:"sortOrder"`
}

// Validate checks category creation input.
func (r CreateRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" || len([]rune(strings.TrimSpace(r.Name))) > 128 {
		return badRequest("分类名称必须为1至128个字符")
	}
	if r.SortOrder.Set {
		if r.SortOrder.Value == nil {
			return badRequest("排序必须为整数")
		}
		if *r.SortOrder.Value < -2147483648 || *r.SortOrder.Value > 2147483647 {
			return badRequest("排序超出允许范围")
		}
	}
	return nil
}

// UpdateRequest updates selected category fields.
type UpdateRequest struct {
	ID        string                `json:"id" binding:"required"`
	Name      ginext.NullableString `json:"name"`
	SortOrder ginext.NullableInt    `json:"sortOrder"`
}

// Validate checks category update input.
func (r UpdateRequest) Validate() error {
	if _, err := parseID(r.ID); err != nil {
		return err
	}
	if r.Name.Set {
		if r.Name.Value == nil {
			return badRequest("分类名称必须为字符串")
		}
		value := strings.TrimSpace(*r.Name.Value)
		if value == "" || len([]rune(value)) > 128 {
			return badRequest("分类名称必须为1至128个字符")
		}
	}
	if r.SortOrder.Set {
		if r.SortOrder.Value == nil {
			return badRequest("排序必须为整数")
		}
		if *r.SortOrder.Value < -2147483648 || *r.SortOrder.Value > 2147483647 {
			return badRequest("排序超出允许范围")
		}
	}
	return nil
}
