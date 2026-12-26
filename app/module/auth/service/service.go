package service

import (
	"errors"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/module/auth/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/auth/session"
	"gorm.io/gorm"
)

// Options configures the authentication service and its injected boundaries.
type Options struct {
	JWTSecret         string
	JWTIssuer         string
	AccessTokenTTL    time.Duration
	RefreshTokenTTL   time.Duration
	NodeEnv           string
	Admins            contract.AdminFinder
	Users             contract.UserStore
	Sessions          contract.SessionStore
	Wechat            contract.WechatProvider
	PasswordTransport contract.PasswordTransport
	DB                *gorm.DB
}

// Service implements administrator and user authentication flows.
type Service struct {
	jwtSecret         []byte
	jwtIssuer         string
	accessTokenTTL    time.Duration
	refreshTokenTTL   time.Duration
	nodeEnv           string
	admins            contract.AdminFinder
	users             contract.UserStore
	sessions          contract.SessionStore
	wechat            contract.WechatProvider
	passwordTransport contract.PasswordTransport
}

// PublicKey returns the configured RSA public key or an empty string when password transport is unavailable.
func (s *Service) PublicKey() string {
	if s == nil || s.passwordTransport == nil {
		return ""
	}
	return s.passwordTransport.PublicKey()
}

// NewService constructs an authentication service with an in-memory session store when none is injected.
func NewService(options Options) (*Service, error) {
	if len(options.JWTSecret) < 32 {
		return nil, errors.New("JWT 密钥长度不足")
	}
	if options.AccessTokenTTL <= 0 {
		options.AccessTokenTTL = 15 * time.Minute
	}
	if options.RefreshTokenTTL <= 0 {
		options.RefreshTokenTTL = 7 * 24 * time.Hour
	}
	if options.NodeEnv == "" {
		options.NodeEnv = "development"
	}
	if options.Sessions == nil {
		if options.DB != nil {
			options.Sessions = session.NewGormSessionStore(options.DB)
		} else {
			options.Sessions = session.NewMemorySessionStore()
		}
	}
	return &Service{jwtSecret: []byte(options.JWTSecret), jwtIssuer: options.JWTIssuer, accessTokenTTL: options.AccessTokenTTL, refreshTokenTTL: options.RefreshTokenTTL, nodeEnv: options.NodeEnv, admins: options.Admins, users: options.Users, sessions: options.Sessions, wechat: options.Wechat, passwordTransport: options.PasswordTransport}, nil
}
