package auth

import (
	"regexp"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
)

var authUsernamePattern = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// ValidationSchema mirrors AdminLoginRequestDto.
func (AdminLoginRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("username",
			ginext.MatchesRule(authUsernamePattern, "用户名格式不正确"),
			ginext.MaxLengthRule(64, "用户名长度不能超过64个字符"),
			ginext.MinLengthRule(3, "用户名长度不能少于3个字符"),
			ginext.IsNotEmptyRule("用户名不能为空"),
			ginext.IsStringRule("用户名必须是字符串"),
		),
		ginext.RequiredField("password",
			ginext.IsBase64Rule("密码密文必须是 Base64 字符串"),
			ginext.MaxLengthRule(512, "密码长度不能超过512个字符"),
			ginext.IsNotEmptyRule("密码不能为空"),
			ginext.IsStringRule("密码必须是字符串"),
		),
	}}
}

// ValidationSchema mirrors RefreshTokenRequestDto.
func (RefreshRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("refreshToken",
			ginext.MaxLengthRule(256, "刷新令牌长度不能超过256个字符"),
			ginext.MinLengthRule(32, "刷新令牌长度不能少于32个字符"),
			ginext.IsNotEmptyRule("刷新令牌不能为空"),
			ginext.IsStringRule("刷新令牌必须是字符串"),
		),
	}}
}

// ValidationSchema mirrors WechatLoginRequestDto.
func (WechatLoginRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("code",
			ginext.MaxLengthRule(256, "微信登录凭证长度不能超过256个字符"),
			ginext.IsNotEmptyRule("微信登录凭证不能为空"),
			ginext.IsStringRule("微信登录凭证必须是字符串"),
		),
		ginext.OptionalField("nickname",
			ginext.MaxLengthRule(128, "昵称长度不能超过128个字符"),
			ginext.IsStringRule("昵称必须是字符串"),
		),
		ginext.OptionalField("avatarUrl",
			ginext.MaxLengthRule(512, "头像地址长度不能超过512个字符"),
			ginext.IsURLRule("头像地址必须是合法的 HTTP(S) URL"),
			ginext.IsStringRule("头像地址必须是字符串"),
		),
	}}
}

// ValidationSchema mirrors DevelopmentLoginRequestDto.
func (DevelopmentLoginRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.OptionalField("nickname",
			ginext.MaxLengthRule(128, "昵称长度不能超过128个字符"),
			ginext.IsStringRule("昵称必须是字符串"),
		),
	}}
}
