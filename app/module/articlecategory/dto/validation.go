package dto

import (
	"regexp"
	"strconv"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

var idPattern = regexp.MustCompile(`^[1-9][0-9]{0,19}$`)

// ValidID reports whether value matches the public positive integer ID format.
func ValidID(value string) bool { return idPattern.MatchString(value) }

func parseID(value string) (uint64, error) {
	if !ValidID(value) {
		return 0, badRequest("分类 ID 必须为正整数字符串")
	}
	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil || id == 0 {
		return 0, badRequest("分类 ID 必须为正整数字符串")
	}
	return id, nil
}

func badRequest(message string) error { return response.New(response.CodeBadRequest, message) }

// ValidationSchema mirrors ArticleCategoryQueryDto.
func (CategoryQuery) ValidationSchema() ginext.Schema {
	fields := []ginext.Field{
		ginext.OptionalField("name", ginext.MaxLengthRule(128, "名称过长"), ginext.IsStringRule("名称必须为字符串")),
		ginext.OptionalField("createdByName", ginext.MaxLengthRule(128, "创建人过长"), ginext.IsStringRule("创建人必须为字符串")),
		ginext.OptionalField("createdFrom", ginext.IsISO8601Rule(true, "创建开始时间格式无效")),
		ginext.OptionalField("createdTo", ginext.IsISO8601Rule(true, "创建结束时间格式无效")),
	}
	fields = append(fields, ginext.PageFields()...)
	return ginext.Schema{Fields: fields}
}

// ValidationSchema mirrors ArticleCategoryIdDto.
func (IDRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("id", ginext.MatchesRule(idPattern, "分类 ID 必须为正整数字符串"), ginext.IsStringRule("分类 ID 必须为字符串")),
	}}
}

// ValidationSchema mirrors ArticleCategoryCreateDto.
func (CreateRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("name",
			ginext.MaxLengthRule(128, "分类名称不能超过128个字符"),
			ginext.IsNotEmptyRule("请输入分类名称"),
			ginext.IsStringRule("分类名称必须为字符串"),
		).Trim(),
		ginext.IfPresentField("sortOrder",
			ginext.MaxRule(2147483647, "排序超出允许范围"),
			ginext.MinRule(-2147483648, "排序超出允许范围"),
			ginext.IsIntRule("排序必须为整数"),
		),
	}}
}

// ValidationSchema mirrors ArticleCategoryUpdateDto.
func (UpdateRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.IfPresentField("name",
			ginext.MaxLengthRule(128, "分类名称不能超过128个字符"),
			ginext.IsNotEmptyRule("请输入分类名称"),
			ginext.IsStringRule("分类名称必须为字符串"),
		).Trim(),
		ginext.IfPresentField("sortOrder",
			ginext.MaxRule(2147483647, "排序超出允许范围"),
			ginext.MinRule(-2147483648, "排序超出允许范围"),
			ginext.IsIntRule("排序必须为整数"),
		),
		ginext.RequiredField("id", ginext.MatchesRule(idPattern, "分类 ID 必须为正整数字符串"), ginext.IsStringRule("分类 ID 必须为字符串")),
	}}
}
