package asset

import (
	"regexp"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
)

var assetDTOIDPattern = regexp.MustCompile(`^[1-9][0-9]*$`)

// ImageSoftDeleteRequest identifies an asset image for soft deletion.
type ImageSoftDeleteRequest struct {
	ID string `json:"id"`
}

// ValidationSchema mirrors CreateAssetFolderDto.
func (CreateFolderRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("name",
			ginext.LengthRule(1, 128, "文件夹名称长度必须为 1 到 128 个字符"),
			ginext.IsNotEmptyRule("文件夹名称不能为空"),
			ginext.IsStringRule("文件夹名称必须为字符串"),
		),
		ginext.OptionalField("ownerId", ginext.MatchesRule(assetDTOIDPattern, "拥有者 ID 必须为正整数字符串"), ginext.IsStringRule("拥有者 ID 必须为字符串")),
		ginext.OptionalField("parentId", ginext.MatchesRule(assetDTOIDPattern, "父文件夹 ID 必须为正整数字符串"), ginext.IsStringRule("父文件夹 ID 必须为字符串")),
	}}
}

// ValidationSchema mirrors UpdateAssetFolderDto.
func (UpdateFolderRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("id", ginext.MatchesRule(assetDTOIDPattern, "文件夹 ID 必须为正整数字符串"), ginext.IsStringRule("文件夹 ID 必须为字符串")),
		ginext.RequiredField("name",
			ginext.LengthRule(1, 128, "文件夹名称长度必须为 1 到 128 个字符"),
			ginext.IsNotEmptyRule("文件夹名称不能为空"),
			ginext.IsStringRule("文件夹名称必须为字符串"),
		),
	}}
}

// ValidationSchema mirrors SoftDeleteAssetFolderDto.
func (IDRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("id", ginext.MatchesRule(assetDTOIDPattern, "文件夹 ID 必须为正整数字符串"), ginext.IsStringRule("文件夹 ID 必须为字符串")),
	}}
}

// ValidationSchema mirrors AssetImageSoftDeleteDto.
func (ImageSoftDeleteRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("id", ginext.MatchesRule(assetDTOIDPattern, "图片 ID 必须为正整数字符串"), ginext.IsStringRule("图片 ID 必须为字符串")),
	}}
}

// ValidationSchema mirrors AssetImageMoveDto.
func (ImageMoveRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("id", ginext.MatchesRule(assetDTOIDPattern, "图片 ID 必须为正整数字符串"), ginext.IsStringRule("图片 ID 必须为字符串")),
		ginext.RequiredField("folderId", ginext.MatchesRule(assetDTOIDPattern, "文件夹 ID 必须为正整数字符串"), ginext.IsStringRule("文件夹 ID 必须为字符串")),
	}}
}

// ValidationSchema mirrors AssetImageUpdateDto.
func (ImageUpdateRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("id", ginext.MatchesRule(assetDTOIDPattern, "图片 ID 必须为正整数字符串"), ginext.IsStringRule("图片 ID 必须为字符串")),
		ginext.RequiredField("originalName",
			ginext.MaxLengthRule(255, "图片名称长度不能超过255个字符"),
			ginext.IsNotEmptyRule("请输入图片名称"),
			ginext.IsStringRule("图片名称必须为字符串"),
		),
	}}
}

// ValidationSchema mirrors AssetImageListQueryDto.
func (ImageListQuery) ValidationSchema() ginext.Schema {
	fields := []ginext.Field{
		ginext.RequiredField("folderId", ginext.MatchesRule(assetDTOIDPattern, "文件夹 ID 必须为正整数字符串"), ginext.IsStringRule("文件夹 ID 必须为字符串")),
	}
	fields = append(fields, ginext.PageFields()...)
	return ginext.Schema{Fields: fields}
}

// ValidationSchema mirrors AssetImageSearchQueryDto.
func (ImageSearchQuery) ValidationSchema() ginext.Schema {
	fields := []ginext.Field{
		ginext.RequiredField("keyword",
			ginext.MaxLengthRule(64, "关键词长度不能超过64个字符"),
			ginext.IsNotEmptyRule("请输入搜索关键词"),
			ginext.IsStringRule("关键词必须为字符串"),
		),
		ginext.OptionalField("folderId", ginext.MatchesRule(assetDTOIDPattern, "文件夹 ID 必须为正整数字符串"), ginext.IsStringRule("文件夹 ID 必须为字符串")),
		ginext.OptionalField("ownerId", ginext.MatchesRule(assetDTOIDPattern, "账号 ID 必须为正整数字符串"), ginext.IsStringRule("账号 ID 必须为字符串")),
		ginext.OptionalField("all", ginext.IsBooleanRule("全部范围标识必须为布尔值")).AsBooleanString(),
	}
	fields = append(fields, ginext.PageFields()...)
	return ginext.Schema{Fields: fields}
}
