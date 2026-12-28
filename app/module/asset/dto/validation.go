package dto

import (
	"regexp"
	"strconv"

	"github.com/nixwai/xy-go-gin-server/app/response"
)

var assetIDPattern = regexp.MustCompile(`^[1-9][0-9]{0,19}$`)

func parseID(value string) (uint64, error) {
	if !assetIDPattern.MatchString(value) {
		return 0, badRequest("资源 ID 必须为正整数字符串")
	}
	parsed, err := strconv.ParseUint(value, 10, 64)
	if err != nil || parsed == 0 {
		return 0, badRequest("资源 ID 必须为正整数字符串")
	}
	return parsed, nil
}

// ParseID validates an asset resource identifier.
func ParseID(value string) (uint64, error) { return parseID(value) }

func badRequest(message string) error { return response.New(response.CodeBadRequest, message) }
