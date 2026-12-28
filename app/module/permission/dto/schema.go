package dto

import "github.com/nixwai/xy-go-gin-server/app/ginext"

// ValidationSchema 返回权限启用或停用请求的校验规则。
func (StatusRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("id", ginext.IsNotEmptyRule("权限 ID不能为空"), ginext.IsStringRule("权限 ID必须是字符串")),
	}}
}
