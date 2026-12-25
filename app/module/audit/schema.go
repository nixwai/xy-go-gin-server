package audit

import "github.com/nixwai/xy-go-gin-server/app/ginext"

// ValidationSchema mirrors AuditLogListQueryDto.
func (ListQuery) ValidationSchema() ginext.Schema {
	fields := []ginext.Field{
		ginext.OptionalField("actorAdminId", ginext.MaxLengthRule(64, "标识长度不能超过64个字符"), ginext.IsStringRule("标识必须是字符串")),
		ginext.OptionalField("targetId", ginext.MaxLengthRule(64, "标识长度不能超过64个字符"), ginext.IsStringRule("标识必须是字符串")),
		ginext.OptionalField("action", ginext.MaxLengthRule(64, "操作编码长度不能超过64个字符"), ginext.IsStringRule("操作编码必须是字符串")),
		ginext.OptionalField("resourceType", ginext.MaxLengthRule(64, "资源类型长度不能超过64个字符"), ginext.IsStringRule("资源类型必须是字符串")),
		ginext.OptionalField("succeeded", ginext.IsBooleanRule("请求参数错误")).AsBooleanString(),
		ginext.OptionalField("createdFrom", ginext.IsISO8601Rule(false, "时间必须是字符串，格式应为 ISO 时间")),
		ginext.OptionalField("createdTo", ginext.IsISO8601Rule(false, "时间必须是字符串，格式应为 ISO 时间")),
	}
	fields = append(fields, ginext.CursorFields()...)
	return ginext.Schema{Fields: fields}
}
