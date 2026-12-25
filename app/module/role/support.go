package role

import (
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"regexp"
	"strconv"
	"strings"
)

var roleCodePattern = regexp.MustCompile(`^[A-Za-z0-9._-]{2,64}$`)

func normalize(query *ListQuery) {
	if query.Page == 0 {
		query.Page = 1
	}
	if query.PageSize == 0 {
		query.PageSize = 20
	}
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PageSize < 1 || query.PageSize > 100 {
		query.PageSize = 20
	}
}
func parseID(value string) (uint64, error) {
	id, err := strconv.ParseUint(strings.TrimSpace(value), 10, 64)
	if err != nil || id == 0 {
		return 0, badRequest("角色 ID 无效")
	}
	return id, nil
}
func parseIDs(values []string) []uint64 {
	result := make([]uint64, 0, len(values))
	for _, value := range values {
		if id, err := strconv.ParseUint(strings.TrimSpace(value), 10, 64); err == nil && id > 0 {
			result = append(result, id)
		}
	}
	return result
}
func uniqueIDs(values []string) []string {
	seen := map[string]struct{}{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}
func validateCode(value string) error {
	if !roleCodePattern.MatchString(strings.TrimSpace(value)) {
		return badRequest("角色编码格式无效")
	}
	return nil
}
func validateName(value string) error {
	if len(value) == 0 || len([]rune(value)) > 128 {
		return badRequest("角色名称长度必须为1到128个字符")
	}
	return nil
}
func stringPtr(value string) *string  { return &value }
func badRequest(message string) error { return response.New(response.CodeBadRequest, message) }
func notFound(message string) error {
	err := response.New(response.CodeNotFound, message)
	err.Status = 404
	return err
}
func forbidden(message string) error { return response.New(response.CodeForbidden, message) }
func toResponse(item model.Role) Response {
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
