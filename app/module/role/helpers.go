package role

import (
	"errors"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

var codePattern = regexp.MustCompile(`^[a-z][a-z0-9:_-]+$`)

func parseIDLocal(value string) (uint64, error) {
	id, err := strconv.ParseUint(strings.TrimSpace(value), 10, 64)
	if err != nil || id == 0 {
		return 0, errors.New("invalid id")
	}
	return id, nil
}
func parseCanonicalIDLocal(value string) (uint64, error) {
	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil || id == 0 || strconv.FormatUint(id, 10) != value {
		return 0, errors.New("invalid id")
	}
	return id, nil
}
func parseIDsLocal(values []string) []uint64 {
	result := make([]uint64, 0, len(values))
	for _, value := range values {
		if id, err := parseIDLocal(value); err == nil {
			result = append(result, id)
		}
	}
	return result
}
func parseCanonicalIDsLocal(values []string) []uint64 {
	result := make([]uint64, 0, len(values))
	for _, value := range values {
		if id, err := parseCanonicalIDLocal(value); err == nil {
			result = append(result, id)
		}
	}
	return result
}
func uniqueIDsLocal(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}
func validateCodeLocal(value string) error {
	if !codePattern.MatchString(value) || len(value) > 64 {
		return response.New(response.CodeBadRequest, "角色编码格式不正确")
	}
	return nil
}
func validateNameLocal(value string) error {
	if len(value) == 0 || ginext.StringLength(value) > 128 {
		return response.New(response.CodeBadRequest, "角色名称无效")
	}
	return nil
}
func normalizeLocal(query *ListQuery) error {
	if query.Page == 0 {
		query.Page = 1
	} else if query.Page < 1 {
		return badRequestLocal("分页参数错误")
	}
	if query.PageSize == 0 {
		query.PageSize = 20
	} else if query.PageSize < 1 || query.PageSize > 100 {
		return badRequestLocal("分页参数错误")
	}
	return nil
}
func toResponseLocal(item model.Role) Response {
	ids := make([]string, 0, len(item.PermissionIDs))
	for _, id := range item.PermissionIDs {
		ids = append(ids, strconv.FormatUint(id, 10))
	}
	var deletedAt *string
	if item.DeletedAt != nil {
		value := ginext.Time(*item.DeletedAt)
		deletedAt = &value
	}
	return Response{ID: strconv.FormatUint(item.ID, 10), Code: item.Code, Name: item.Name, Description: item.Description, IsActive: item.IsActive, IsSystem: item.IsSystem, IsProtected: item.IsProtected, DeletedAt: deletedAt, PermissionIDs: ids}
}
func stringPtrLocal(value string) *string { return &value }
func badRequestLocal(message string) *response.Error {
	return response.New(response.CodeBadRequest, message)
}
func notFoundLocal(resource string) *response.Error {
	return &response.Error{Status: 404, Code: response.CodeNotFound, Message: resource + "不存在"}
}
func forbiddenLocal(message string) *response.Error {
	return &response.Error{Status: 403, Code: response.CodeForbidden, Message: message}
}

var _ = sort.Strings
