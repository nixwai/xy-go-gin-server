package dto

import (
	"regexp"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
)

// AssetDTOIDPattern 校验资源库 DTO 中正整数字符串 ID 的格式。
var AssetDTOIDPattern = regexp.MustCompile(`^[1-9][0-9]*$`)

// ImageSoftDeleteRequest 标识要软删除的资源图片。
type ImageSoftDeleteRequest struct {
	ID string `json:"id"`
}

// ValidationSchema 返回创建文件夹请求的校验规则。
func (CreateFolderRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("name",
			ginext.LengthRule(1, 128, "文件夹名称长度必须为 1 到 128 个字符"),
			ginext.IsNotEmptyRule("文件夹名称不能为空"),
			ginext.IsStringRule("文件夹名称必须为字符串"),
		),
		ginext.OptionalField("ownerId", ginext.MatchesRule(AssetDTOIDPattern, "拥有者 ID 必须为正整数字符串"), ginext.IsStringRule("拥有者 ID 必须为字符串")),
		ginext.OptionalField("parentId", ginext.MatchesRule(AssetDTOIDPattern, "父文件夹 ID 必须为正整数字符串"), ginext.IsStringRule("父文件夹 ID 必须为字符串")),
	}}
}

// ValidationSchema 返回更新文件夹请求的校验规则。
func (UpdateFolderRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("id", ginext.MatchesRule(AssetDTOIDPattern, "文件夹 ID 必须为正整数字符串"), ginext.IsStringRule("文件夹 ID 必须为字符串")),
		ginext.RequiredField("name",
			ginext.LengthRule(1, 128, "文件夹名称长度必须为 1 到 128 个字符"),
			ginext.IsNotEmptyRule("文件夹名称不能为空"),
			ginext.IsStringRule("文件夹名称必须为字符串"),
		),
	}}
}

// ValidationSchema 返回文件夹 ID 请求的校验规则。
func (IDRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("id", ginext.MatchesRule(AssetDTOIDPattern, "文件夹 ID 必须为正整数字符串"), ginext.IsStringRule("文件夹 ID 必须为字符串")),
	}}
}

// ValidationSchema 返回图片软删除请求的校验规则。
func (ImageSoftDeleteRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("id", ginext.MatchesRule(AssetDTOIDPattern, "图片 ID 必须为正整数字符串"), ginext.IsStringRule("图片 ID 必须为字符串")),
	}}
}

// ValidationSchema 返回图片移动请求的校验规则。
func (ImageMoveRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("id", ginext.MatchesRule(AssetDTOIDPattern, "图片 ID 必须为正整数字符串"), ginext.IsStringRule("图片 ID 必须为字符串")),
		ginext.RequiredField("folderId", ginext.MatchesRule(AssetDTOIDPattern, "文件夹 ID 必须为正整数字符串"), ginext.IsStringRule("文件夹 ID 必须为字符串")),
	}}
}

// ValidationSchema 返回图片更新请求的校验规则。
func (ImageUpdateRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("id", ginext.MatchesRule(AssetDTOIDPattern, "图片 ID 必须为正整数字符串"), ginext.IsStringRule("图片 ID 必须为字符串")),
		ginext.RequiredField("originalName",
			ginext.MaxLengthRule(255, "图片名称长度不能超过255个字符"),
			ginext.IsNotEmptyRule("请输入图片名称"),
			ginext.IsStringRule("图片名称必须为字符串"),
		),
	}}
}

// ValidationSchema 返回图片列表查询的校验规则。
func (ImageListQuery) ValidationSchema() ginext.Schema {
	fields := []ginext.Field{
		ginext.RequiredField("folderId", ginext.MatchesRule(AssetDTOIDPattern, "文件夹 ID 必须为正整数字符串"), ginext.IsStringRule("文件夹 ID 必须为字符串")),
	}
	fields = append(fields, ginext.PageFields()...)
	return ginext.Schema{Fields: fields}
}

// ValidationSchema 返回图片搜索查询的校验规则。
func (ImageSearchQuery) ValidationSchema() ginext.Schema {
	fields := []ginext.Field{
		ginext.RequiredField("keyword",
			ginext.MaxLengthRule(64, "关键词长度不能超过64个字符"),
			ginext.IsNotEmptyRule("请输入搜索关键词"),
			ginext.IsStringRule("关键词必须为字符串"),
		),
		ginext.OptionalField("folderId", ginext.MatchesRule(AssetDTOIDPattern, "文件夹 ID 必须为正整数字符串"), ginext.IsStringRule("文件夹 ID 必须为字符串")),
		ginext.OptionalField("ownerId", ginext.MatchesRule(AssetDTOIDPattern, "账号 ID 必须为正整数字符串"), ginext.IsStringRule("账号 ID 必须为字符串")),
		ginext.OptionalField("all", ginext.IsBooleanRule("全部范围标识必须为布尔值")).AsBooleanString(),
	}
	fields = append(fields, ginext.PageFields()...)
	return ginext.Schema{Fields: fields}
}
