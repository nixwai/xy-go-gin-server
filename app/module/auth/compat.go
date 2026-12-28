package auth

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/module/auth/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/auth/dto"
	authservice "github.com/nixwai/xy-go-gin-server/app/module/auth/service"
	"github.com/nixwai/xy-go-gin-server/app/module/auth/session"
	"github.com/nixwai/xy-go-gin-server/app/module/auth/transport"
	"github.com/nixwai/xy-go-gin-server/app/module/auth/wechat"
	"gorm.io/gorm"
)

// AdminFinder 提供认证所需的管理员查询能力。
type AdminFinder = contract.AdminFinder

// UserCreateInput 是认证共用的用户创建输入。
type UserCreateInput = contract.UserCreateInput

// WechatIdentityInput 是认证共用的微信身份写入输入。
type WechatIdentityInput = contract.WechatIdentityInput

// UserStore 提供认证所需的用户持久化能力。
type UserStore = contract.UserStore

// WechatIdentity 是微信登录码交换后的可信身份。
type WechatIdentity = contract.WechatIdentity

// WechatProvider 用一次性微信登录码交换用户身份。
type WechatProvider = contract.WechatProvider

// PasswordTransport 提供管理员登录所需的 RSA-OAEP 密码传输能力。
type PasswordTransport = contract.PasswordTransport

// RotationStatus 描述刷新令牌原子轮换的结果。
type RotationStatus = contract.RotationStatus

const (
	// RotationRotated 表示旧令牌已被消费并生成替代会话。
	RotationRotated = contract.RotationRotated
	// RotationMissing 表示未找到待轮换会话。
	RotationMissing = contract.RotationMissing
	// RotationExpired 表示待轮换会话已过期，未生成替代会话。
	RotationExpired = contract.RotationExpired
	// RotationReplayed 表示检测到已撤销会话的令牌重放。
	RotationReplayed = contract.RotationReplayed
)

// SessionStore 提供刷新令牌会话的持久化能力。
type SessionStore = contract.SessionStore

// Options 配置认证服务及其注入依赖。
// DB 仅在未注入 Sessions 时用于选择 GORM 或内存会话存储。
type Options struct {
	JWTSecret         string
	JWTIssuer         string
	AccessTokenTTL    time.Duration
	RefreshTokenTTL   time.Duration
	NodeEnv           string
	Admins            AdminFinder
	Users             UserStore
	Sessions          SessionStore
	Wechat            WechatProvider
	PasswordTransport PasswordTransport
	// DB 仅在未注入 Sessions 时用于选择 GORM 或内存会话存储。
	DB *gorm.DB
}

// Service 实现管理员和用户认证流程。
type Service = authservice.Service

// RefreshKind 标识刷新接口期望的账号类型。
type RefreshKind = dto.RefreshKind

const (
	// RefreshKindAdmin 表示管理员刷新令牌。
	RefreshKindAdmin = dto.RefreshKindAdmin
	// RefreshKindUser 表示普通用户刷新令牌。
	RefreshKindUser = dto.RefreshKindUser
)

// TokenResponse 是登录和刷新接口返回的令牌响应。
type TokenResponse = dto.TokenResponse

// AdminResponse 是认证后返回的公开管理员身份。
type AdminResponse = dto.AdminResponse

// UserResponse 是认证后返回的公开用户身份。
type UserResponse = dto.UserResponse

// PublicKeyResponse 保存管理员登录使用的 RSA 公钥。
type PublicKeyResponse = dto.PublicKeyResponse

// AdminLoginRequest 保存管理员登录凭据。
type AdminLoginRequest = dto.AdminLoginRequest

// RefreshRequest 保存刷新令牌。
type RefreshRequest = dto.RefreshRequest

// WechatLoginRequest 保存微信登录码和可选资料字段。
type WechatLoginRequest = dto.WechatLoginRequest

// DevelopmentLoginRequest 保存可选的开发登录昵称。
type DevelopmentLoginRequest = dto.DevelopmentLoginRequest

// WechatOptions 配置微信 jscode2session 交换参数，不读取进程环境变量。
type WechatOptions = wechat.WechatOptions

// HTTPWechatProvider 通过注入的 HTTP 客户端交换微信小程序登录码。
type HTTPWechatProvider = wechat.HTTPWechatProvider

// CleanupService 定期删除超过保留期的刷新令牌族。
type CleanupService = authservice.CleanupService

// GormSessionStore 通过共享数据库上下文持久化刷新令牌会话。
type GormSessionStore = session.GormSessionStore

// MemorySessionStore 是用于测试和无数据库模式的并发安全刷新令牌存储。
type MemorySessionStore = session.MemorySessionStore

// NewService 创建认证服务；未注入 Sessions 时按 DB 是否为空选择 GORM 或内存会话存储。
func NewService(options Options) (*Service, error) {
	sessions := options.Sessions
	if sessions == nil {
		if options.DB != nil {
			sessions = NewGormSessionStore(options.DB)
		} else {
			sessions = NewMemorySessionStore()
		}
	}
	return authservice.New(authservice.Options{
		JWTSecret:         options.JWTSecret,
		JWTIssuer:         options.JWTIssuer,
		AccessTokenTTL:    options.AccessTokenTTL,
		RefreshTokenTTL:   options.RefreshTokenTTL,
		NodeEnv:           options.NodeEnv,
		Admins:            options.Admins,
		Users:             options.Users,
		Sessions:          sessions,
		Wechat:            options.Wechat,
		PasswordTransport: options.PasswordTransport,
	})
}

// HashRefreshToken 返回刷新令牌存储所需的不可逆 SHA-256 摘要。
func HashRefreshToken(value string) string { return authservice.HashRefreshToken(value) }

// NewHTTPWechatProvider 使用显式配置创建微信登录提供者。
func NewHTTPWechatProvider(options WechatOptions) (*HTTPWechatProvider, error) {
	return wechat.NewHTTPWechatProvider(options)
}

// NewCleanupService 创建可停止的会话清理任务。
func NewCleanupService(svc *Service, retention time.Duration, batchSize int, interval time.Duration) *CleanupService {
	return authservice.NewCleanupService(svc, retention, batchSize, interval)
}

// NewGormSessionStore 创建基于 GORM 的会话存储。
func NewGormSessionStore(db *gorm.DB) *GormSessionStore { return session.NewGormSessionStore(db) }

// NewMemorySessionStore 创建空的内存会话存储。
func NewMemorySessionStore() *MemorySessionStore { return session.NewMemorySessionStore() }

// Register 在 /auth 前缀下注册全部认证路由。
func Register(router gin.IRouter, svc *Service) { transport.Register(router, svc) }
