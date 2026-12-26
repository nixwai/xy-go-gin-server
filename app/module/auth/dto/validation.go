package dto

import (
	"encoding/base64"
	"net/url"
	"strings"

	"github.com/nixwai/xy-go-gin-server/app/response"
)

// Validate checks the administrator login boundary.
func (r AdminLoginRequest) Validate() error {
	username := r.Username
	if len(username) < 3 || len(username) > 64 {
		return response.New(response.CodeBadRequest, "用户名格式不正确")
	}
	for _, char := range username {
		if !(char >= 'A' && char <= 'Z' || char >= 'a' && char <= 'z' || char >= '0' && char <= '9' || char == '.' || char == '_' || char == '-') {
			return response.New(response.CodeBadRequest, "用户名格式不正确")
		}
	}
	if len(r.Password) == 0 || len(r.Password) > 512 {
		return response.New(response.CodeBadRequest, "密码密文必须是 Base64 字符串")
	}
	if _, err := base64.StdEncoding.DecodeString(r.Password); err != nil {
		return response.New(response.CodeBadRequest, "密码密文必须是 Base64 字符串")
	}
	return nil
}

// Validate checks refresh token length.
func (r RefreshRequest) Validate() error {
	if len(r.RefreshToken) < 32 || len(r.RefreshToken) > 256 {
		return response.New(response.CodeBadRequest, "刷新令牌参数错误")
	}
	return nil
}

// Validate checks WeChat login input and safe optional URLs.
func (r WechatLoginRequest) Validate() error {
	if r.Code == "" || len(r.Code) > 256 {
		return response.New(response.CodeBadRequest, "微信登录凭证无效")
	}
	if len([]rune(r.Nickname)) > 128 || (r.AvatarURL != nil && len([]rune(*r.AvatarURL)) > 512) {
		return response.New(response.CodeBadRequest, "微信登录参数错误")
	}
	if r.AvatarURL != nil {
		value, err := url.Parse(*r.AvatarURL)
		if err != nil || strings.TrimSpace(*r.AvatarURL) != *r.AvatarURL || (value.Scheme != "http" && value.Scheme != "https") || value.Host == "" {
			return response.New(response.CodeBadRequest, "头像地址必须是合法的 HTTP(S) URL")
		}
	}
	return nil
}

// Validate checks optional development nickname length.
func (r DevelopmentLoginRequest) Validate() error {
	if len([]rune(r.Nickname)) > 128 {
		return response.New(response.CodeBadRequest, "昵称不能超过128个字符")
	}
	return nil
}
