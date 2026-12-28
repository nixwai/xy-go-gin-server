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

// AdminFinder is the narrow administrator lookup contract used by authentication.
type AdminFinder = contract.AdminFinder

// UserCreateInput is the user creation input shared with authentication.
type UserCreateInput = contract.UserCreateInput

// WechatIdentityInput is the WeChat upsert input shared with authentication.
type WechatIdentityInput = contract.WechatIdentityInput

// UserStore is the narrow user persistence contract used by authentication.
type UserStore = contract.UserStore

// WechatIdentity is the trusted identity returned by a WeChat code exchange.
type WechatIdentity = contract.WechatIdentity

// WechatProvider exchanges a one-time WeChat login code for an identity.
type WechatProvider = contract.WechatProvider

// PasswordTransport is the narrow RSA-OAEP transport contract used by admin login.
type PasswordTransport = contract.PasswordTransport

// RotationStatus describes the outcome of an atomic refresh-token rotation.
type RotationStatus = contract.RotationStatus

const (
	RotationRotated  = contract.RotationRotated
	RotationMissing  = contract.RotationMissing
	RotationExpired  = contract.RotationExpired
	RotationReplayed = contract.RotationReplayed
)

// SessionStore is the persistence contract for refresh-token sessions.
type SessionStore = contract.SessionStore

// Options configures the authentication service and its injected boundaries.
// The DB field is retained for compatibility; the module root selects the
// concrete session store before calling the internal service constructor.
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
	DB                *gorm.DB
}

// Service implements administrator and user authentication flows.
type Service = authservice.Service

// RefreshKind identifies the account type expected by a refresh endpoint.
type RefreshKind = dto.RefreshKind

const (
	RefreshKindAdmin = dto.RefreshKindAdmin
	RefreshKindUser  = dto.RefreshKindUser
)

// TokenResponse is returned by login and refresh endpoints.
type TokenResponse = dto.TokenResponse

// AdminResponse is the public administrator identity returned after authentication.
type AdminResponse = dto.AdminResponse

// UserResponse is the public user identity returned after authentication.
type UserResponse = dto.UserResponse

// PublicKeyResponse contains the RSA public key used by administrator login.
type PublicKeyResponse = dto.PublicKeyResponse

// AdminLoginRequest contains administrator credentials.
type AdminLoginRequest = dto.AdminLoginRequest

// RefreshRequest contains a refresh token.
type RefreshRequest = dto.RefreshRequest

// WechatLoginRequest contains a WeChat login code and optional profile fields.
type WechatLoginRequest = dto.WechatLoginRequest

// DevelopmentLoginRequest contains an optional development nickname.
type DevelopmentLoginRequest = dto.DevelopmentLoginRequest

// WechatOptions configures the jscode2session exchange without reading process environment values.
type WechatOptions = wechat.WechatOptions

// HTTPWechatProvider exchanges a WeChat mini-program code through an injected HTTP client.
type HTTPWechatProvider = wechat.HTTPWechatProvider

// CleanupService periodically deletes refresh-token families beyond their retention window.
type CleanupService = authservice.CleanupService

// GormSessionStore persists refresh-token sessions through the shared database context.
type GormSessionStore = session.GormSessionStore

// MemorySessionStore is a concurrency-safe refresh-token store for tests and DB-disabled mode.
type MemorySessionStore = session.MemorySessionStore

// NewService constructs an authentication service, selecting the legacy GORM or memory session store when none is injected.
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

// HashRefreshToken returns the irreversible SHA-256 digest stored for a refresh token.
func HashRefreshToken(value string) string { return authservice.HashRefreshToken(value) }

// NewHTTPWechatProvider constructs a provider from explicit configuration.
func NewHTTPWechatProvider(options WechatOptions) (*HTTPWechatProvider, error) {
	return wechat.NewHTTPWechatProvider(options)
}

// NewCleanupService constructs a stoppable cleanup worker.
func NewCleanupService(svc *Service, retention time.Duration, batchSize int, interval time.Duration) *CleanupService {
	return authservice.NewCleanupService(svc, retention, batchSize, interval)
}

// NewGormSessionStore constructs a GORM-backed session store.
func NewGormSessionStore(db *gorm.DB) *GormSessionStore { return session.NewGormSessionStore(db) }

// NewMemorySessionStore constructs an empty in-memory session store.
func NewMemorySessionStore() *MemorySessionStore { return session.NewMemorySessionStore() }

// Register adds all authentication routes under the /auth prefix.
func Register(router gin.IRouter, svc *Service) { transport.Register(router, svc) }
