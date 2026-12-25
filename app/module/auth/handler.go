package auth

import (
	"encoding/base64"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// PublicKeyResponse contains the RSA public key used by administrator login.
type PublicKeyResponse struct {
	PublicKey string `json:"publicKey"`
}

// AdminLoginRequest contains administrator credentials.
type AdminLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// RefreshRequest contains a refresh token.
type RefreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

// WechatLoginRequest contains a WeChat login code and optional profile fields.
type WechatLoginRequest struct {
	Code      string  `json:"code"`
	Nickname  string  `json:"nickname"`
	AvatarURL *string `json:"avatarUrl"`
}

// DevelopmentLoginRequest contains an optional development nickname.
type DevelopmentLoginRequest struct {
	Nickname string `json:"nickname"`
}

// Register adds all authentication routes under the /auth prefix.
func Register(router gin.IRouter, service *Service) {
	group := router.Group("/auth")
	group.GET("/admin/public-key", ginext.Wrap(func(_ *gin.Context) (PublicKeyResponse, error) {
		if service == nil || service.passwordTransport == nil {
			return PublicKeyResponse{}, nil
		}
		return PublicKeyResponse{PublicKey: service.passwordTransport.PublicKey()}, nil
	}))
	group.POST("/admin/login", ginext.WrapJSON(func(c *gin.Context, input AdminLoginRequest) (TokenResponse, error) {
		if err := input.Validate(); err != nil {
			return TokenResponse{}, err
		}
		return service.AdminLogin(c.Request.Context(), input.Username, input.Password)
	}))
	group.POST("/refresh", ginext.WrapJSON(func(c *gin.Context, input RefreshRequest) (TokenResponse, error) {
		if err := input.Validate(); err != nil {
			return TokenResponse{}, err
		}
		return service.Refresh(c.Request.Context(), input.RefreshToken, RefreshKindAdmin)
	}))
	group.POST("/logout", ginext.WrapJSON(func(c *gin.Context, input RefreshRequest) (any, error) {
		if err := input.Validate(); err != nil {
			return nil, err
		}
		return nil, service.Logout(c.Request.Context(), input.RefreshToken, RefreshKindAdmin)
	}))
	group.POST("/wechat/login", ginext.WrapJSON(func(c *gin.Context, input WechatLoginRequest) (TokenResponse, error) {
		if err := input.Validate(); err != nil {
			return TokenResponse{}, err
		}
		avatarURL := ""
		if input.AvatarURL != nil {
			avatarURL = *input.AvatarURL
		}
		return service.WechatLogin(c.Request.Context(), input.Code, input.Nickname, avatarURL)
	}))
	group.POST("/dev/login", ginext.WrapJSON(func(c *gin.Context, input DevelopmentLoginRequest) (TokenResponse, error) {
		if err := input.Validate(); err != nil {
			return TokenResponse{}, err
		}
		return service.DevelopmentLogin(c.Request.Context(), input.Nickname)
	}))
	group.POST("/user/refresh", ginext.WrapJSON(func(c *gin.Context, input RefreshRequest) (TokenResponse, error) {
		if err := input.Validate(); err != nil {
			return TokenResponse{}, err
		}
		return service.Refresh(c.Request.Context(), input.RefreshToken, RefreshKindUser)
	}))
	group.POST("/user/logout", ginext.WrapJSON(func(c *gin.Context, input RefreshRequest) (any, error) {
		if err := input.Validate(); err != nil {
			return nil, err
		}
		return nil, service.Logout(c.Request.Context(), input.RefreshToken, RefreshKindUser)
	}))
}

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
