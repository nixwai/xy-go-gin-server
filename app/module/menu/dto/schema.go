package dto

import "github.com/nixwai/xy-go-gin-server/app/ginext"

// ValidationSchema mirrors MenuUpdateRequestDto.
func (Request) ValidationSchema() ginext.Schema { return menuUpdateSchema() }

// ValidationSchema mirrors MenuUpdateRequestDto for the menu HTTP adapter.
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

// ValidationSchema mirrors MenuStatusRequestDto.
func (StatusRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("id", ginext.IsNotEmptyRule("菜单 ID不能为空"), ginext.IsStringRule("菜单 ID必须是字符串")),
	}}
}
