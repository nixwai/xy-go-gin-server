package dto

import (
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// Validate checks the audit list query boundary.
func (q ListQuery) Validate() error {
	if len(q.Cursor) > 0 && len(q.Cursor) > 2048 {
		return response.New(response.CodeBadRequest, "游标格式不正确")
	}
	if ginext.StringLength(q.ActorAdminID) > 64 || ginext.StringLength(q.TargetID) > 64 || ginext.StringLength(q.Action) > 64 || ginext.StringLength(q.ResourceType) > 64 {
		return response.New(response.CodeBadRequest, "查询参数过长")
	}
	if q.CreatedFrom != "" && !ginext.ValidateISO8601(q.CreatedFrom, false) {
		return response.New(response.CodeBadRequest, "时间必须为字符串，格式应为 ISO 时间")
	}
	if q.CreatedTo != "" && !ginext.ValidateISO8601(q.CreatedTo, false) {
		return response.New(response.CodeBadRequest, "时间必须为字符串，格式应为 ISO 时间")
	}
	return nil
}
