package admin

import (
	"regexp"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
)

var adminUsernamePattern = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// ValidationSchema mirrors AdminListQueryDto.
func (ListQuery) ValidationSchema() ginext.Schema {
	fields := []ginext.Field{
		ginext.OptionalField("id", ginext.MaxLengthRule(64, "ID长度不能超过64个字符"), ginext.IsStringRule("ID必须是字符串")),
		ginext.OptionalField("username", ginext.MaxLengthRule(64, "用户名长度不能超过64个字符"), ginext.IsStringRule("用户名必须是字符串")),
		ginext.OptionalField("isActive", ginext.IsBooleanRule("启用状态必须是布尔值")).AsBooleanString(),
		ginext.OptionalField("isRoot", ginext.IsBooleanRule("根管理员标识必须是布尔值")).AsBooleanString(),
	}
	fields = append(fields, ginext.PageFields()...)
	return ginext.Schema{Fields: fields}
}

// ValidationSchema mirrors AdminCreateRequestDto.
func (CreateRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("username",
			ginext.MatchesRule(adminUsernamePattern, "用户名格式不正确"),
			ginext.MaxLengthRule(64, "用户名长度不能超过64个字符"),
			ginext.MinLengthRule(3, "用户名长度不能少于3个字符"),
			ginext.IsNotEmptyRule("用户名不能为空"),
			ginext.IsStringRule("用户名必须是字符串"),
		),
		ginext.RequiredField("password",
			ginext.IsBase64Rule("密码密文必须是 Base64 字符串"),
			ginext.MaxLengthRule(512, "密码长度不能超过512个字符"),
			ginext.IsNotEmptyRule("密码不能为空"),
			ginext.IsStringRule("密码必须是字符串"),
		),
		ginext.OptionalField("isRoot", ginext.IsBooleanRule("根管理员标识必须是布尔值")),
		ginext.OptionalField("currentPassword",
			ginext.IsBase64Rule("当前密码密文必须是 Base64 字符串"),
			ginext.MaxLengthRule(512, "当前密码长度不能超过512个字符"),
			ginext.IsStringRule("当前密码必须是字符串"),
		),
	}}
}

// ValidationSchema mirrors AdminUpdateRequestDto.
func (UpdateRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("id", ginext.IsNotEmptyRule("ID不能为空"), ginext.IsStringRule("ID必须是字符串")),
		ginext.OptionalField("username",
			ginext.MatchesRule(adminUsernamePattern, "用户名格式不正确"),
			ginext.MaxLengthRule(64, "用户名长度不能超过64个字符"),
			ginext.MinLengthRule(3, "用户名长度不能少于3个字符"),
			ginext.IsStringRule("用户名必须是字符串"),
		),
		ginext.OptionalField("password",
			ginext.IsBase64Rule("密码密文必须是 Base64 字符串"),
			ginext.MaxLengthRule(512, "密码长度不能超过512个字符"),
			ginext.IsStringRule("密码必须是字符串"),
		),
		ginext.OptionalField("isActive", ginext.IsBooleanRule("启用状态必须是布尔值")),
		ginext.OptionalField("isRoot", ginext.IsBooleanRule("根管理员标识必须是布尔值")),
		ginext.OptionalField("currentPassword",
			ginext.IsBase64Rule("当前密码密文必须是 Base64 字符串"),
			ginext.MaxLengthRule(512, "当前密码长度不能超过512个字符"),
			ginext.IsStringRule("当前密码必须是字符串"),
		),
	}}
}

// ValidationSchema mirrors AdminResetPasswordRequestDto.
func (ResetPasswordRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("id", ginext.IsNotEmptyRule("ID不能为空"), ginext.IsStringRule("ID必须是字符串")),
		ginext.RequiredField("password",
			ginext.IsBase64Rule("密码密文必须是 Base64 字符串"),
			ginext.MaxLengthRule(512, "密码长度不能超过512个字符"),
			ginext.IsNotEmptyRule("密码不能为空"),
			ginext.IsStringRule("密码必须是字符串"),
		),
		ginext.RequiredField("currentPassword",
			ginext.IsBase64Rule("当前密码密文必须是 Base64 字符串"),
			ginext.MaxLengthRule(512, "当前密码长度不能超过512个字符"),
			ginext.IsNotEmptyRule("当前密码不能为空"),
			ginext.IsStringRule("当前密码必须是字符串"),
		),
	}}
}

// ValidationSchema mirrors AdminSoftDeleteRequestDto.
func (SoftDeleteRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("id", ginext.IsNotEmptyRule("ID不能为空"), ginext.IsStringRule("ID必须是字符串")),
		ginext.OptionalField("currentPassword",
			ginext.IsBase64Rule("当前密码密文必须是 Base64 字符串"),
			ginext.MaxLengthRule(512, "当前密码长度不能超过512个字符"),
			ginext.IsStringRule("当前密码必须是字符串"),
		),
	}}
}

// ValidationSchema mirrors AdminRoleBindingRequestDto.
func (RoleBindingRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("adminId", ginext.IsNotEmptyRule("管理员 ID不能为空"), ginext.IsStringRule("管理员 ID必须是字符串")),
		ginext.RequiredField("roleId", ginext.IsNotEmptyRule("角色 ID不能为空"), ginext.IsStringRule("角色 ID必须是字符串")),
	}}
}
