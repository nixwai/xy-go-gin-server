package dto

import (
	"net/url"
	"strings"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// Validate checks user list pagination and filter values.
func (q ListQuery) Validate() error {
	if q.Page < 0 || q.PageSize < 0 || q.PageSize > 100 {
		return response.New(response.CodeBadRequest, "分页参数错误")
	}
	if len([]rune(q.ID)) > 64 || len([]rune(q.OpenID)) > 128 || len([]rune(q.UnionID)) > 128 || len([]rune(q.Nickname)) > 128 {
		return response.New(response.CodeBadRequest, "用户查询参数过长")
	}
	return nil
}

// Validate checks the update identifier and editable profile fields.
func (r UpdateRequest) Validate() error {
	if r.ID == "" {
		return response.New(response.CodeBadRequest, "用户 ID 无效")
	}
	if r.Nickname.Set && r.Nickname.Value != nil && len([]rune(*r.Nickname.Value)) > 128 {
		return response.New(response.CodeBadRequest, "昵称不能超过128个字符")
	}
	if r.AvatarURL.Set && r.AvatarURL.Value != nil {
		raw := *r.AvatarURL.Value
		if len([]rune(raw)) > 512 {
			return response.New(response.CodeBadRequest, "头像地址不能超过512个字符")
		}
		parsed, err := url.Parse(raw)
		if err != nil || strings.TrimSpace(raw) != raw || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return response.New(response.CodeBadRequest, "头像地址必须是合法的 HTTP(S) URL")
		}
	}
	return nil
}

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
