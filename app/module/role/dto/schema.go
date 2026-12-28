package dto

import (
	"regexp"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
)

var codePattern = regexp.MustCompile(`^[a-z][a-z0-9:_-]+$`)

// ValidationSchema 返回角色列表查询参数的校验规则。
func (ListQuery) ValidationSchema() ginext.Schema {
	fields := []ginext.Field{
		ginext.OptionalField("code", ginext.MaxLengthRule(64, "角色编码长度不能超过64个字符"), ginext.IsStringRule("角色编码必须是字符串")),
		ginext.OptionalField("name", ginext.MaxLengthRule(128, "角色名称长度不能超过128个字符"), ginext.IsStringRule("角色名称必须是字符串")),
		ginext.OptionalField("isActive", ginext.IsBooleanRule("启用状态必须是布尔值")).AsBooleanString(),
		ginext.OptionalField("isSystem", ginext.IsBooleanRule("系统角色标识必须是布尔值")).AsBooleanString(),
	}
	fields = append(fields, ginext.PageFields()...)
	return ginext.Schema{Fields: fields}
}

// ValidationSchema 返回角色权限绑定请求的校验规则。
func (BindingInput) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("roleId", ginext.IsNotEmptyRule("角色 ID不能为空"), ginext.IsStringRule("角色 ID必须是字符串")),
		ginext.RequiredField("permissionIds",
			ginext.IsNotEmptyEachRule("权限 ID不能为空"),
			ginext.IsStringEachRule("权限 ID必须是字符串"),
			ginext.ArrayUniqueRule("权限 ID 列表不能包含重复项"),
			ginext.ArrayNotEmptyRule("权限 ID 列表不能为空"),
			ginext.IsArrayRule("权限 ID 列表必须是数组"),
		),
	}}
}

// ValidationSchema 返回角色创建请求的校验规则。
func (CreateRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("code",
			ginext.MatchesRule(codePattern, "角色编码格式不正确"),
			ginext.MaxLengthRule(64, "角色编码长度不能超过64个字符"),
			ginext.IsNotEmptyRule("角色编码不能为空"),
			ginext.IsStringRule("角色编码必须是字符串"),
		),
		ginext.RequiredField("name",
			ginext.MaxLengthRule(128, "角色名称长度不能超过128个字符"),
			ginext.IsNotEmptyRule("角色名称不能为空"),
			ginext.IsStringRule("角色名称必须是字符串"),
		),
		ginext.OptionalField("description", ginext.MaxLengthRule(255, "角色描述长度不能超过255个字符"), ginext.IsStringRule("角色描述必须是字符串")),
	}}
}

// ValidationSchema 返回角色更新请求的校验规则。
func (UpdateRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("id", ginext.IsNotEmptyRule("ID不能为空"), ginext.IsStringRule("ID必须是字符串")),
		ginext.OptionalField("name",
			ginext.MaxLengthRule(128, "角色名称长度不能超过128个字符"),
			ginext.IsNotEmptyRule("角色名称不能为空"),
			ginext.IsStringRule("角色名称必须是字符串"),
		),
		ginext.OptionalField("description", ginext.MaxLengthRule(255, "角色描述长度不能超过255个字符"), ginext.IsStringRule("角色描述必须是字符串")),
		ginext.OptionalField("isActive", ginext.IsBooleanRule("启用状态必须是布尔值")),
	}}
}

// ValidationSchema 返回角色 ID 请求的校验规则。
func (IDRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("id", ginext.IsNotEmptyRule("ID不能为空"), ginext.IsStringRule("ID必须是字符串")),
	}}
}
