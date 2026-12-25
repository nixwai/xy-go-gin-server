package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"github.com/nixwai/xy-go-gin-server/app/security"
	"gorm.io/gorm"
)

// AdminFinder is the narrow administrator lookup contract used by authentication.
type AdminFinder interface {
	FindByID(ctx context.Context, id string) (*model.Admin, error)
	FindByUsername(ctx context.Context, username string) (*model.Admin, error)
}

// UserCreateInput describes a user created by development login.
type UserCreateInput struct {
	OpenID      *string
	UnionID     *string
	Nickname    *string
	AvatarURL   *string
	IsActive    bool
	LastLoginAt *time.Time
}

// WechatIdentityInput describes a user identity returned by WeChat login.
type WechatIdentityInput struct {
	OpenID      string
	UnionID     *string
	Nickname    *string
	AvatarURL   *string
	LastLoginAt *time.Time
}

// UserStore is the narrow user persistence contract used by authentication.
type UserStore interface {
	FindByID(ctx context.Context, id string) (*model.User, error)
	FindByOpenID(ctx context.Context, openID string) (*model.User, error)
	Create(ctx context.Context, input UserCreateInput) (*model.User, error)
	UpsertWechat(ctx context.Context, input WechatIdentityInput) (*model.User, error)
}

// WechatIdentity is the trusted identity returned by a WeChat code exchange.
type WechatIdentity struct {
	OpenID  string
	UnionID string
}

// WechatProvider exchanges a one-time WeChat login code for an identity.
type WechatProvider interface {
	ExchangeCode(ctx context.Context, code string) (WechatIdentity, error)
}

// PasswordTransport is the narrow RSA-OAEP transport contract used by admin login.
type PasswordTransport interface {
	PublicKey() string
	DecryptPassword(ciphertext string) (string, error)
}

// RotationStatus describes the outcome of an atomic refresh-token rotation.
type RotationStatus string

const (
	RotationRotated  RotationStatus = "rotated"
	RotationMissing  RotationStatus = "missing"
	RotationExpired  RotationStatus = "expired"
	RotationReplayed RotationStatus = "replayed"
)

// SessionStore is the persistence contract for refresh-token sessions.
type SessionStore interface {
	Create(ctx context.Context, session *model.Session) (*model.Session, error)
	FindByTokenHash(ctx context.Context, role, tokenHash string) (*model.Session, error)
	Rotate(ctx context.Context, role string, sessionID uint64, replacement *model.Session, now time.Time) (RotationStatus, error)
	RevokeByTokenHash(ctx context.Context, role, tokenHash string, now time.Time) (bool, error)
	RevokeByFamily(ctx context.Context, role, familyID string, now time.Time) error
	RevokeBySubject(ctx context.Context, role string, subjectID uint64, now time.Time) error
	DeleteExpiredFamilies(ctx context.Context, now, cutoff time.Time, limit int) (int, error)
}

// Options configures the authentication service and its injected boundaries.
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
type Service struct {
	jwtSecret         []byte
	jwtIssuer         string
	accessTokenTTL    time.Duration
	refreshTokenTTL   time.Duration
	nodeEnv           string
	admins            AdminFinder
	users             UserStore
	sessions          SessionStore
	wechat            WechatProvider
	passwordTransport PasswordTransport
}

// RefreshKind identifies the account type expected by a refresh endpoint.
type RefreshKind string

const (
	RefreshKindAdmin RefreshKind = "admin"
	RefreshKindUser  RefreshKind = "user"
)

// TokenResponse is returned by login and refresh endpoints.
type TokenResponse struct {
	AccessToken           string         `json:"accessToken"`
	RefreshToken          string         `json:"refreshToken"`
	TokenType             string         `json:"tokenType"`
	AccessTokenExpiresIn  int64          `json:"accessTokenExpiresIn"`
	RefreshTokenExpiresIn int64          `json:"refreshTokenExpiresIn"`
	Admin                 *AdminResponse `json:"admin,omitempty"`
	User                  *UserResponse  `json:"user,omitempty"`
}

// AdminResponse is the public administrator identity returned after authentication.
type AdminResponse struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	IsRoot   bool   `json:"isRoot"`
	Role     string `json:"role"`
}

// UserResponse is the public user identity returned after authentication.
type UserResponse struct {
	ID        string  `json:"id"`
	Nickname  *string `json:"nickname"`
	AvatarURL *string `json:"avatarUrl"`
	Role      string  `json:"role"`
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
			options.Sessions = NewGormSessionStore(options.DB)
		} else {
			options.Sessions = NewMemorySessionStore()
		}
	}
	return &Service{jwtSecret: []byte(options.JWTSecret), jwtIssuer: options.JWTIssuer, accessTokenTTL: options.AccessTokenTTL, refreshTokenTTL: options.RefreshTokenTTL, nodeEnv: options.NodeEnv, admins: options.Admins, users: options.Users, sessions: options.Sessions, wechat: options.Wechat, passwordTransport: options.PasswordTransport}, nil
}

// AdminLogin decrypts the RSA password, verifies the active administrator, and creates a session.
func (s *Service) AdminLogin(ctx context.Context, username, ciphertext string) (TokenResponse, error) {
	if s.passwordTransport == nil {
		return TokenResponse{}, response.New(response.CodeBadRequest, "密码解密失败")
	}
	password, err := s.passwordTransport.DecryptPassword(ciphertext)
	if err != nil {
		return TokenResponse{}, response.New(response.CodeBadRequest, "密码解密失败")
	}
	if err := validateLoginPassword(password); err != nil {
		return TokenResponse{}, err
	}
	if s.admins == nil {
		return TokenResponse{}, errors.New("管理员服务未配置")
	}
	admin, err := s.admins.FindByUsername(ctx, username)
	if err != nil {
		return TokenResponse{}, err
	}
	if admin == nil || !admin.IsActive || !security.VerifyPassword(password, admin.PasswordHash, admin.PasswordSalt) {
		return TokenResponse{}, response.New(response.CodeUnauthorized, "用户名或密码错误")
	}
	return s.issueAdmin(ctx, admin)
}

// DevelopmentLogin creates an unbound test user only in the development environment.
func (s *Service) DevelopmentLogin(ctx context.Context, nickname string) (TokenResponse, error) {
	if s.nodeEnv != "development" {
		return TokenResponse{}, response.New(response.CodeNotFound, "接口不存在")
	}
	if s.users == nil {
		return TokenResponse{}, errors.New("用户服务未配置")
	}
	user, err := s.users.Create(ctx, UserCreateInput{Nickname: normalizedText(nickname, "开发用户"), IsActive: true, LastLoginAt: timePointer(time.Now().UTC())})
	if err != nil {
		return TokenResponse{}, err
	}
	return s.issueUser(ctx, user)
}

// WechatLogin exchanges a WeChat code, upserts the user identity, and creates a session.
func (s *Service) WechatLogin(ctx context.Context, code, nickname, avatarURL string) (TokenResponse, error) {
	if s.wechat == nil {
		return TokenResponse{}, errors.New("微信登录未配置")
	}
	if s.users == nil {
		return TokenResponse{}, errors.New("用户服务未配置")
	}
	identity, err := s.wechat.ExchangeCode(ctx, strings.TrimSpace(code))
	if err != nil {
		return TokenResponse{}, err
	}
	if strings.TrimSpace(identity.OpenID) == "" {
		return TokenResponse{}, response.New(response.CodeUnauthorized, "微信登录凭证无效")
	}
	user, err := s.users.UpsertWechat(ctx, WechatIdentityInput{OpenID: strings.TrimSpace(identity.OpenID), UnionID: normalizedPointer(identity.UnionID), Nickname: normalizedText(nickname, ""), AvatarURL: normalizedText(avatarURL, ""), LastLoginAt: timePointer(time.Now().UTC())})
	if err != nil {
		return TokenResponse{}, err
	}
	if user == nil || !user.IsActive {
		return TokenResponse{}, response.New(response.CodeUnauthorized, "用户已被停用")
	}
	return s.issueUser(ctx, user)
}

// Refresh rotates a refresh token and invalidates its family after a replay.
func (s *Service) Refresh(ctx context.Context, refreshToken string, expected RefreshKind) (TokenResponse, error) {
	if expected != RefreshKindAdmin && expected != RefreshKindUser {
		return TokenResponse{}, refreshInvalid()
	}
	current, err := s.sessions.FindByTokenHash(ctx, string(expected), hashRefreshToken(refreshToken))
	if err != nil {
		return TokenResponse{}, err
	}
	if current == nil || current.Role != string(expected) {
		return TokenResponse{}, refreshInvalid()
	}
	now := time.Now().UTC()
	if current.Role == middleware.Admin {
		admin, lookupErr := s.findActiveAdmin(ctx, current.SubjectID)
		if lookupErr != nil {
			return TokenResponse{}, lookupErr
		}
		if admin == nil {
			_ = s.sessions.RevokeByFamily(ctx, current.Role, current.SessionFamilyID, now)
			return TokenResponse{}, refreshInvalid()
		}
		nextToken, tokenErr := newRefreshToken()
		if tokenErr != nil {
			return TokenResponse{}, tokenErr
		}
		status, rotateErr := s.sessions.Rotate(ctx, current.Role, current.ID, &model.Session{SubjectID: current.SubjectID, Role: current.Role, SessionFamilyID: current.SessionFamilyID, TokenHash: hashRefreshToken(nextToken), ExpiresAt: now.Add(s.refreshTokenTTL)}, now)
		if rotateErr != nil {
			return TokenResponse{}, rotateErr
		}
		if status == RotationRotated {
			return s.buildAdminResponse(admin, nextToken)
		}
		if status == RotationReplayed {
			_ = s.sessions.RevokeByFamily(ctx, current.Role, current.SessionFamilyID, now)
		}
		return TokenResponse{}, refreshInvalid()
	}
	if current.Role == middleware.User {
		user, lookupErr := s.findActiveUser(ctx, current.SubjectID)
		if lookupErr != nil {
			return TokenResponse{}, lookupErr
		}
		if user == nil {
			_ = s.sessions.RevokeByFamily(ctx, current.Role, current.SessionFamilyID, now)
			return TokenResponse{}, refreshInvalid()
		}
		nextToken, tokenErr := newRefreshToken()
		if tokenErr != nil {
			return TokenResponse{}, tokenErr
		}
		status, rotateErr := s.sessions.Rotate(ctx, current.Role, current.ID, &model.Session{SubjectID: current.SubjectID, Role: current.Role, SessionFamilyID: current.SessionFamilyID, TokenHash: hashRefreshToken(nextToken), ExpiresAt: now.Add(s.refreshTokenTTL)}, now)
		if rotateErr != nil {
			return TokenResponse{}, rotateErr
		}
		if status == RotationRotated {
			return s.buildUserResponse(user, nextToken)
		}
		if status == RotationReplayed {
			_ = s.sessions.RevokeByFamily(ctx, current.Role, current.SessionFamilyID, now)
		}
		return TokenResponse{}, refreshInvalid()
	}
	return TokenResponse{}, refreshInvalid()
}

// Logout revokes a refresh token and is idempotent for unknown or already revoked tokens.
func (s *Service) Logout(ctx context.Context, refreshToken string, expected RefreshKind) error {
	if expected != RefreshKindAdmin && expected != RefreshKindUser {
		return nil
	}
	_, err := s.sessions.RevokeByTokenHash(ctx, string(expected), hashRefreshToken(refreshToken), time.Now().UTC())
	return err
}

// Authenticate verifies an access token and confirms that its account remains active.
func (s *Service) Authenticate(ctx context.Context, token string) (middleware.Actor, error) {
	claims, err := s.parseAccessToken(token)
	if err != nil {
		return middleware.Actor{}, response.New(response.CodeUnauthorized, "登录状态无效")
	}
	subjectID, err := strconv.ParseUint(claims.Subject, 10, 64)
	if err != nil {
		return middleware.Actor{}, response.New(response.CodeUnauthorized, "登录状态无效")
	}
	if claims.Role == middleware.Admin {
		admin, lookupErr := s.findActiveAdmin(ctx, subjectID)
		if lookupErr != nil {
			return middleware.Actor{}, lookupErr
		}
		if admin == nil {
			return middleware.Actor{}, response.New(response.CodeUnauthorized, "登录状态无效")
		}
		return middleware.Actor{ID: claims.Subject, Role: middleware.Admin, IsRoot: admin.IsRoot}, nil
	}
	if claims.Role == middleware.User {
		user, lookupErr := s.findActiveUser(ctx, subjectID)
		if lookupErr != nil {
			return middleware.Actor{}, lookupErr
		}
		if user == nil {
			return middleware.Actor{}, response.New(response.CodeUnauthorized, "登录状态无效")
		}
		return middleware.Actor{ID: claims.Subject, Role: middleware.User}, nil
	}
	return middleware.Actor{}, response.New(response.CodeUnauthorized, "登录状态无效")
}

// RevokeAllAdminSessions revokes every refresh-token session belonging to an administrator.
func (s *Service) RevokeAllAdminSessions(ctx context.Context, adminID string) error {
	subjectID, err := strconv.ParseUint(adminID, 10, 64)
	if err != nil {
		return response.New(response.CodeBadRequest, "管理员 ID 无效")
	}
	return s.sessions.RevokeBySubject(ctx, middleware.Admin, subjectID, time.Now().UTC())
}

// CleanupExpiredSessions removes refresh-token families past their retention cutoff.
func (s *Service) CleanupExpiredSessions(ctx context.Context, now, cutoff time.Time, limit int) (int, error) {
	return s.sessions.DeleteExpiredFamilies(ctx, now.UTC(), cutoff.UTC(), limit)
}

func (s *Service) issueAdmin(ctx context.Context, admin *model.Admin) (TokenResponse, error) {
	refreshToken, tokenErr := newRefreshToken()
	if tokenErr != nil {
		return TokenResponse{}, tokenErr
	}
	familyID, familyErr := uuid.NewRandom()
	if familyErr != nil {
		return TokenResponse{}, familyErr
	}
	_, err := s.sessions.Create(ctx, &model.Session{SubjectID: admin.ID, Role: middleware.Admin, SessionFamilyID: familyID.String(), TokenHash: hashRefreshToken(refreshToken), ExpiresAt: time.Now().UTC().Add(s.refreshTokenTTL)})
	if err != nil {
		return TokenResponse{}, err
	}
	return s.buildAdminResponse(admin, refreshToken)
}
func (s *Service) issueUser(ctx context.Context, user *model.User) (TokenResponse, error) {
	refreshToken, tokenErr := newRefreshToken()
	if tokenErr != nil {
		return TokenResponse{}, tokenErr
	}
	familyID, familyErr := uuid.NewRandom()
	if familyErr != nil {
		return TokenResponse{}, familyErr
	}
	_, err := s.sessions.Create(ctx, &model.Session{SubjectID: user.ID, Role: middleware.User, SessionFamilyID: familyID.String(), TokenHash: hashRefreshToken(refreshToken), ExpiresAt: time.Now().UTC().Add(s.refreshTokenTTL)})
	if err != nil {
		return TokenResponse{}, err
	}
	return s.buildUserResponse(user, refreshToken)
}
func (s *Service) buildAdminResponse(admin *model.Admin, refreshToken string) (TokenResponse, error) {
	accessToken, err := s.signAccessToken(admin.ID, middleware.Admin)
	if err != nil {
		return TokenResponse{}, err
	}
	return TokenResponse{AccessToken: accessToken, RefreshToken: refreshToken, TokenType: "Bearer", AccessTokenExpiresIn: int64(s.accessTokenTTL / time.Second), RefreshTokenExpiresIn: int64(s.refreshTokenTTL / time.Second), Admin: &AdminResponse{ID: strconv.FormatUint(admin.ID, 10), Username: admin.Username, IsRoot: admin.IsRoot, Role: middleware.Admin}}, nil
}
func (s *Service) buildUserResponse(user *model.User, refreshToken string) (TokenResponse, error) {
	accessToken, err := s.signAccessToken(user.ID, middleware.User)
	if err != nil {
		return TokenResponse{}, err
	}
	return TokenResponse{AccessToken: accessToken, RefreshToken: refreshToken, TokenType: "Bearer", AccessTokenExpiresIn: int64(s.accessTokenTTL / time.Second), RefreshTokenExpiresIn: int64(s.refreshTokenTTL / time.Second), User: &UserResponse{ID: strconv.FormatUint(user.ID, 10), Nickname: user.Nickname, AvatarURL: user.AvatarURL, Role: middleware.User}}, nil
}

type accessClaims struct {
	Role      string `json:"role"`
	TokenType string `json:"type"`
	jwt.RegisteredClaims
}

func (s *Service) signAccessToken(subjectID uint64, role string) (string, error) {
	now := time.Now().UTC()
	claims := accessClaims{Role: role, TokenType: "access", RegisteredClaims: jwt.RegisteredClaims{Subject: strconv.FormatUint(subjectID, 10), IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(s.accessTokenTTL))}}
	if s.jwtIssuer != "" {
		claims.Issuer = s.jwtIssuer
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.jwtSecret)
}
func (s *Service) parseAccessToken(value string) (*accessClaims, error) {
	options := []jwt.ParserOption{jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired()}
	if s.jwtIssuer != "" {
		options = append(options, jwt.WithIssuer(s.jwtIssuer))
	}
	claims := &accessClaims{}
	token, err := jwt.ParseWithClaims(value, claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("JWT 签名算法无效")
		}
		return s.jwtSecret, nil
	}, options...)
	if err != nil || token == nil || !token.Valid || token.Header["typ"] != "JWT" || claims.TokenType != "access" || (claims.Role != middleware.Admin && claims.Role != middleware.User) || claims.Subject == "" || claims.IssuedAt == nil {
		return nil, errors.New("JWT 无效")
	}
	return claims, nil
}
func (s *Service) findActiveAdmin(ctx context.Context, id uint64) (*model.Admin, error) {
	if s.admins == nil {
		return nil, errors.New("管理员服务未配置")
	}
	admin, err := s.admins.FindByID(ctx, strconv.FormatUint(id, 10))
	if err != nil {
		return nil, err
	}
	if admin == nil || !admin.IsActive {
		return nil, nil
	}
	return admin, nil
}
func (s *Service) findActiveUser(ctx context.Context, id uint64) (*model.User, error) {
	if s.users == nil {
		return nil, errors.New("用户服务未配置")
	}
	user, err := s.users.FindByID(ctx, strconv.FormatUint(id, 10))
	if err != nil {
		return nil, err
	}
	if user == nil || !user.IsActive {
		return nil, nil
	}
	return user, nil
}
func refreshInvalid() error { return response.New(response.CodeRefreshInvalid, "刷新令牌无效") }

// HashRefreshToken returns the irreversible SHA-256 digest stored for a refresh token.
func HashRefreshToken(value string) string {
	digest := sha256.Sum256([]byte(value))
	return fmt.Sprintf("%x", digest)
}
func hashRefreshToken(value string) string { return HashRefreshToken(value) }

func newRefreshToken() (string, error) {
	value := make([]byte, 48)
	if _, err := rand.Read(value); err != nil {
		return "", fmt.Errorf("生成刷新令牌失败: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}
func normalizedText(value, fallback string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		value = fallback
	}
	if value == "" {
		return nil
	}
	return &value
}
func normalizedPointer(value string) *string { return normalizedText(value, "") }
func timePointer(value time.Time) *time.Time { return &value }

func validateLoginPassword(password string) error {
	length := len([]rune(password))
	if length < 8 {
		return response.New(response.CodeBadRequest, "密码长度不能少于8个字符")
	}
	if length > 72 {
		return response.New(response.CodeBadRequest, "密码长度不能超过72个字符")
	}
	hasLetter, hasDigit := false, false
	for _, char := range password {
		if char >= 'A' && char <= 'Z' || char >= 'a' && char <= 'z' {
			hasLetter = true
		}
		if char >= '0' && char <= '9' {
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return response.New(response.CodeBadRequest, "密码必须同时包含字母和数字")
	}
	return nil
}
