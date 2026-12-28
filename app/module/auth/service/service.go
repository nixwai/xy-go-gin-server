package service

import (
	"errors"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/module/auth/contract"
)

// Options 配置认证服务及其注入依赖。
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
}

// Service 实现管理员和用户认证流程。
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

// PublicKey 返回配置的 RSA 公钥；密码传输不可用时返回空字符串。
func (s *Service) PublicKey() string {
	if s == nil || s.passwordTransport == nil {
		return ""
	}
	return s.passwordTransport.PublicKey()
}

// New 使用注入的依赖创建认证服务。
func New(options Options) (*Service, error) {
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
		return nil, errors.New("authentication session store is required")
	}
	return &Service{jwtSecret: []byte(options.JWTSecret), jwtIssuer: options.JWTIssuer, accessTokenTTL: options.AccessTokenTTL, refreshTokenTTL: options.RefreshTokenTTL, nodeEnv: options.NodeEnv, admins: options.Admins, users: options.Users, sessions: options.Sessions, wechat: options.Wechat, passwordTransport: options.PasswordTransport}, nil
}
