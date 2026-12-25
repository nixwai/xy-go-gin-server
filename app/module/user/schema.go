package user

import "github.com/nixwai/xy-go-gin-server/app/ginext"

// ValidationSchema mirrors UserListQueryDto.
func (ListQuery) ValidationSchema() ginext.Schema {
	fields := []ginext.Field{
		ginext.OptionalField("id", ginext.MaxLengthRule(64, "请求参数错误"), ginext.IsStringRule("请求参数错误")),
		ginext.OptionalField("openId", ginext.MaxLengthRule(128, "请求参数错误"), ginext.IsStringRule("请求参数错误")),
		ginext.OptionalField("unionId", ginext.MaxLengthRule(128, "请求参数错误"), ginext.IsStringRule("请求参数错误")),
		ginext.OptionalField("nickname", ginext.MaxLengthRule(128, "昵称长度不能超过128个字符"), ginext.IsStringRule("昵称必须是字符串")),
		ginext.OptionalField("isActive", ginext.IsBooleanRule("启用状态必须是布尔值")).AsBooleanString(),
	}
	fields = append(fields, ginext.PageFields()...)
	return ginext.Schema{Fields: fields}
}

// ValidationSchema mirrors UserUpdateRequestDto.
func (UpdateRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("id", ginext.IsNotEmptyRule("用户 ID不能为空"), ginext.IsStringRule("用户 ID必须是字符串")),
		ginext.OptionalField("nickname", ginext.MaxLengthRule(128, "昵称长度不能超过128个字符"), ginext.IsStringRule("昵称必须是字符串")),
		ginext.OptionalField("avatarUrl",
			ginext.MaxLengthRule(512, "头像地址长度不能超过512个字符"),
			ginext.IsURLRule("头像地址必须是合法的 HTTP(S) URL"),
			ginext.IsStringRule("头像地址必须是字符串"),
		),
		ginext.OptionalField("isActive", ginext.IsBooleanRule("启用状态必须是布尔值")),
	}}
}
