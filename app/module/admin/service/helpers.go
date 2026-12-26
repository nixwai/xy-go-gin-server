package service

import (
	"errors"
	"strconv"
	"strings"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/admin/dto"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

func toPublic(item model.Admin, roleIDs []uint64) dto.PublicAdmin {
	return dto.PublicAdmin{ID: strconv.FormatUint(item.ID, 10), Username: item.Username, IsActive: item.IsActive, IsRoot: item.IsRoot, RoleIDs: stringifyIDs(roleIDs), CreatedAt: ginext.Time(item.CreatedAt), UpdatedAt: ginext.Time(item.UpdatedAt)}
}

func parseStringIDs(ids []string) []uint64 {
	result := make([]uint64, 0, len(ids))
	for _, value := range ids {
		id, err := parseID(value)
		if err == nil {
			result = append(result, id)
		}
	}
	return result
}

func stringifyIDs(ids []uint64) []string {
	result := make([]string, 0, len(ids))
	for _, id := range ids {
		result = append(result, strconv.FormatUint(id, 10))
	}
	return result
}

func parseID(value string) (uint64, error) {
	id, err := strconv.ParseUint(strings.TrimSpace(value), 10, 64)
	if err != nil || id == 0 {
		return 0, errors.New("invalid id")
	}
	return id, nil
}

func validateUsername(value string) error {
	return dto.ValidateUsername(value)
}

func validatePassword(value, label string) error {
	return dto.ValidatePassword(value, label)
}

func normalizeListQuery(query *dto.ListQuery) error {
	if query.Page == 0 {
		query.Page = 1
	} else if query.Page < 1 {
		return badRequest("分页参数错误")
	}
	if query.PageSize == 0 {
		query.PageSize = 20
	} else if query.PageSize < 1 || query.PageSize > 100 {
		return badRequest("分页参数错误")
	}
	return nil
}

func notFound(resource string) *response.Error {
	return &response.Error{Status: 404, Code: response.CodeNotFound, Message: resource + "不存在"}
}

func forbidden(message string) *response.Error {
	return &response.Error{Status: 403, Code: response.CodeForbidden, Message: message}
}

func badRequest(message string) *response.Error {
	return response.New(response.CodeBadRequest, message)
}

func parseUint(value string) uint64 { id, _ := strconv.ParseUint(value, 10, 64); return id }

func isDuplicate(err error) bool {
	if err == nil {
		return false
	}
	var mysqlErr *mysqlDriver.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}

func conflict(message string) *response.Error {
	return &response.Error{Status: 409, Code: response.CodeConflict, Message: message}
}
