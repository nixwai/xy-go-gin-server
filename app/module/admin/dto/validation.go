package dto

import (
	"encoding/base64"
	"regexp"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9._-]{3,64}$`)

// Validate 检查管理员列表筛选项长度。
func (q ListQuery) Validate() error {
	if len([]rune(q.ID)) > 64 || len([]rune(q.Username)) > 64 {
		return badRequest("管理员查询参数过长")
	}
	return nil
}

// Validate 检查管理员创建输入。
func (r CreateRequest) Validate() error {
	if err := ValidateUsername(r.Username); err != nil {
		return err
	}
	if r.Password == "" {
		return badRequest("密码不能为空")
	}
	if err := validateEncodedPassword(r.Password, "密码密文必须是 Base64 字符串"); err != nil {
		return err
	}
	return validateOptionalEncodedPassword(r.CurrentPassword, "当前密码密文必须是 Base64 字符串")
}

// Validate 检查管理员更新输入。
func (r UpdateRequest) Validate() error {
	if r.ID == "" {
		return badRequest("ID 不能为空")
	}
	if r.Username.Set && r.Username.Value != nil {
		if err := ValidateUsername(*r.Username.Value); err != nil {
			return err
		}
	}
	if err := validateOptionalEncodedPassword(r.Password, "密码密文必须是 Base64 字符串"); err != nil {
		return err
	}
	return validateOptionalEncodedPassword(r.CurrentPassword, "当前密码密文必须是 Base64 字符串")
}

// Validate 检查管理员密码重置输入。
func (r ResetPasswordRequest) Validate() error {
	if r.ID == "" {
		return badRequest("ID 不能为空")
	}
	if r.Password == "" || r.CurrentPassword == "" {
		return badRequest("密码不能为空")
	}
	if err := validateEncodedPassword(r.Password, "密码密文必须是 Base64 字符串"); err != nil {
		return err
	}
	return validateEncodedPassword(r.CurrentPassword, "当前密码密文必须是 Base64 字符串")
}

// Validate 检查管理员软删除输入；DTO 边界允许 currentPassword 省略。
func (r SoftDeleteRequest) Validate() error {
	if r.ID == "" {
		return badRequest("ID 不能为空")
	}
	return validateOptionalEncodedPassword(r.CurrentPassword, "当前密码密文必须是 Base64 字符串")
}

// Validate 检查管理员角色绑定输入。
func (r RoleBindingRequest) Validate() error {
	if r.AdminID == "" || r.RoleID == "" {
		return badRequest("管理员 ID 和角色 ID 不能为空")
	}
	return nil
}

func validateEncodedPassword(value, message string) error {
	if value == "" {
		return nil
	}
	if len(value) > 512 {
		return badRequest("密码密文过长")
	}
	if _, err := base64.StdEncoding.DecodeString(value); err != nil {
		return badRequest(message)
	}
	return nil
}

func validateOptionalEncodedPassword(value ginext.NullableString, message string) error {
	if !value.Set || value.Value == nil {
		return nil
	}
	return validateEncodedPassword(*value.Value, message)
}

func badRequest(message string) *response.Error {
	return response.New(response.CodeBadRequest, message)
}

// ValidateUsername 检查管理员用户名是否为 3 到 64 位字母、数字、点、下划线或短横线。
func ValidateUsername(value string) error {
	if !usernamePattern.MatchString(value) {
		return response.New(response.CodeBadRequest, "用户名格式不正确")
	}
	return nil
}

// ValidatePassword 检查密码的 UTF-16 长度是否为 8 到 72，且同时包含 ASCII 字母和数字。
func ValidatePassword(value, label string) error {
	length := ginext.UTF16Length(value)
	if length < 8 {
		return response.New(response.CodeBadRequest, label+"长度不能少于8个字符")
	}
	if length > 72 {
		return response.New(response.CodeBadRequest, label+"长度不能超过72个字符")
	}
	hasLetter, hasDigit := false, false
	for _, char := range value {
		if (char >= 'A' && char <= 'Z') || (char >= 'a' && char <= 'z') {
			hasLetter = true
		}
		if char >= '0' && char <= '9' {
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return response.New(response.CodeBadRequest, label+"必须同时包含字母和数字")
	}
	return nil
}
