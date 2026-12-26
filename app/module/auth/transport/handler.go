package transport

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/module/auth/dto"
	"github.com/nixwai/xy-go-gin-server/app/module/auth/service"
)

// Handler exposes authentication HTTP endpoints.
type Handler struct {
	service *service.Service
}

// NewHandler constructs an authentication HTTP handler.
func NewHandler(service *service.Service) *Handler {
	return &Handler{service: service}
}

// Register installs all authentication routes under the /auth prefix.
func (h *Handler) Register(router gin.IRouter) {
	group := router.Group("/auth")
	group.GET("/admin/public-key", ginext.Wrap(func(_ *gin.Context) (dto.PublicKeyResponse, error) {
		if h == nil || h.service == nil {
			return dto.PublicKeyResponse{}, nil
		}
		return dto.PublicKeyResponse{PublicKey: h.service.PublicKey()}, nil
	}))
	group.POST("/admin/login", ginext.WrapJSON(func(c *gin.Context, input dto.AdminLoginRequest) (dto.TokenResponse, error) {
		return h.service.AdminLogin(c.Request.Context(), input.Username, input.Password)
	}))
	group.POST("/refresh", ginext.WrapJSON(func(c *gin.Context, input dto.RefreshRequest) (dto.TokenResponse, error) {
		return h.service.Refresh(c.Request.Context(), input.RefreshToken, dto.RefreshKindAdmin)
	}))
	group.POST("/logout", ginext.WrapJSON(func(c *gin.Context, input dto.RefreshRequest) (any, error) {
		return nil, h.service.Logout(c.Request.Context(), input.RefreshToken, dto.RefreshKindAdmin)
	}))
	group.POST("/wechat/login", ginext.WrapJSON(func(c *gin.Context, input dto.WechatLoginRequest) (dto.TokenResponse, error) {
		avatarURL := ""
		if input.AvatarURL != nil {
			avatarURL = *input.AvatarURL
		}
		return h.service.WechatLogin(c.Request.Context(), input.Code, input.Nickname, avatarURL)
	}))
	group.POST("/dev/login", ginext.WrapJSON(func(c *gin.Context, input dto.DevelopmentLoginRequest) (dto.TokenResponse, error) {
		return h.service.DevelopmentLogin(c.Request.Context(), input.Nickname)
	}))
	group.POST("/user/refresh", ginext.WrapJSON(func(c *gin.Context, input dto.RefreshRequest) (dto.TokenResponse, error) {
		return h.service.Refresh(c.Request.Context(), input.RefreshToken, dto.RefreshKindUser)
	}))
	group.POST("/user/logout", ginext.WrapJSON(func(c *gin.Context, input dto.RefreshRequest) (any, error) {
		return nil, h.service.Logout(c.Request.Context(), input.RefreshToken, dto.RefreshKindUser)
	}))
}
