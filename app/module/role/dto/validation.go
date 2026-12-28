package dto

import (
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// Validate checks role binding request requirements and duplicate IDs.
func (r BindingInput) Validate() error {
	if r.RoleID == "" {
		return badRequest("角色 ID 不能为空")
	}
	if len(r.PermissionIDs) == 0 {
		return badRequest("权限 ID 列表不能为空")
	}
	seen := map[string]struct{}{}
	for _, id := range r.PermissionIDs {
		if id == "" {
			return badRequest("权限 ID 不能为空")
		}
		if _, exists := seen[id]; exists {
			return badRequest("权限 ID 列表不能包含重复项")
		}
		seen[id] = struct{}{}
	}
	return nil
}

// Validate checks role list query lengths.
func (q ListQuery) Validate() error {
	if ginext.StringLength(q.Code) > 64 || ginext.StringLength(q.Name) > 128 {
		return badRequest("角色查询参数过长")
	}
	return nil
}

func badRequest(message string) *response.Error {
	return response.New(response.CodeBadRequest, message)
}
