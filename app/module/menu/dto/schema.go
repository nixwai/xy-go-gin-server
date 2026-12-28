package dto

import "github.com/nixwai/xy-go-gin-server/app/ginext"

// ValidationSchema 返回菜单更新请求的校验规则。
func (Request) ValidationSchema() ginext.Schema { return menuUpdateSchema() }

// ValidationSchema 返回支持大整数排序值的菜单更新请求校验规则。
func (UpdateRequest) ValidationSchema() ginext.Schema { return menuUpdateSchema() }

func menuUpdateSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("id", ginext.IsNotEmptyRule("菜单 ID不能为空"), ginext.IsStringRule("菜单 ID必须是字符串")),
		ginext.OptionalField("title",
			ginext.MaxLengthRule(128, "菜单标题长度不能超过128个字符"),
			ginext.IsNotEmptyRule("菜单标题不能为空"),
			ginext.IsStringRule("菜单标题必须是字符串"),
		),
		ginext.OptionalField("order", ginext.MinRule(0, "菜单排序不能小于0"), ginext.IsIntRule("菜单排序必须是整数")),
		ginext.OptionalField("isActive", ginext.IsBooleanRule("启用状态必须是布尔值")),
	}}
}

// ValidationSchema 返回菜单启用或停用请求的校验规则。
func (StatusRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("id", ginext.IsNotEmptyRule("菜单 ID不能为空"), ginext.IsStringRule("菜单 ID必须是字符串")),
	}}
}
