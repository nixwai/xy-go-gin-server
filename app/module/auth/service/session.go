package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/auth/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/auth/dto"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// Refresh rotates a refresh token and invalidates its family after a replay.
func (s *Service) Refresh(ctx context.Context, refreshToken string, expected dto.RefreshKind) (dto.TokenResponse, error) {
	if expected != dto.RefreshKindAdmin && expected != dto.RefreshKindUser {
		return dto.TokenResponse{}, refreshInvalid()
	}
	current, err := s.sessions.FindByTokenHash(ctx, string(expected), hashRefreshToken(refreshToken))
	if err != nil {
		return dto.TokenResponse{}, err
	}
	if current == nil || current.Role != string(expected) {
		return dto.TokenResponse{}, refreshInvalid()
	}
	now := time.Now().UTC()
	if current.Role == middleware.Admin {
		admin, lookupErr := s.findActiveAdmin(ctx, current.SubjectID)
		if lookupErr != nil {
			return dto.TokenResponse{}, lookupErr
		}
		if admin == nil {
			if revokeErr := s.revokeRefreshFamily(ctx, current, "inactive", now); revokeErr != nil {
				return dto.TokenResponse{}, revokeErr
			}
			return dto.TokenResponse{}, refreshInvalid()
		}
		nextToken, tokenErr := newRefreshToken()
		if tokenErr != nil {
			return dto.TokenResponse{}, tokenErr
		}
		status, rotateErr := s.sessions.Rotate(ctx, current.Role, current.ID, &model.Session{SubjectID: current.SubjectID, Role: current.Role, SessionFamilyID: current.SessionFamilyID, TokenHash: hashRefreshToken(nextToken), ExpiresAt: now.Add(s.refreshTokenTTL)}, now)
		if rotateErr != nil {
			return dto.TokenResponse{}, rotateErr
		}
		if status == contract.RotationRotated {
			return s.buildAdminResponse(admin, nextToken)
		}
		if status == contract.RotationReplayed {
			if revokeErr := s.revokeRefreshFamily(ctx, current, "replayed", now); revokeErr != nil {
				return dto.TokenResponse{}, revokeErr
			}
		}
		return dto.TokenResponse{}, refreshInvalid()
	}
	if current.Role == middleware.User {
		user, lookupErr := s.findActiveUser(ctx, current.SubjectID)
		if lookupErr != nil {
			return dto.TokenResponse{}, lookupErr
		}
		if user == nil {
			if revokeErr := s.revokeRefreshFamily(ctx, current, "inactive", now); revokeErr != nil {
				return dto.TokenResponse{}, revokeErr
			}
			return dto.TokenResponse{}, refreshInvalid()
		}
		nextToken, tokenErr := newRefreshToken()
		if tokenErr != nil {
			return dto.TokenResponse{}, tokenErr
		}
		status, rotateErr := s.sessions.Rotate(ctx, current.Role, current.ID, &model.Session{SubjectID: current.SubjectID, Role: current.Role, SessionFamilyID: current.SessionFamilyID, TokenHash: hashRefreshToken(nextToken), ExpiresAt: now.Add(s.refreshTokenTTL)}, now)
		if rotateErr != nil {
			return dto.TokenResponse{}, rotateErr
		}
		if status == contract.RotationRotated {
			return s.buildUserResponse(user, nextToken)
		}
		if status == contract.RotationReplayed {
			if revokeErr := s.revokeRefreshFamily(ctx, current, "replayed", now); revokeErr != nil {
				return dto.TokenResponse{}, revokeErr
			}
		}
		return dto.TokenResponse{}, refreshInvalid()
	}
	return dto.TokenResponse{}, refreshInvalid()
}

func (s *Service) revokeRefreshFamily(ctx context.Context, current *model.Session, reason string, now time.Time) error {
	err := s.sessions.RevokeByFamily(ctx, current.Role, current.SessionFamilyID, now)
	if err != nil {
		slog.ErrorContext(ctx, "refresh family revocation failed", "operation", "refresh.revoke_family", "role", current.Role, "subject_id", current.SubjectID, "reason", reason, "error_type", fmt.Sprintf("%T", err))
	}
	return err
}

// Logout revokes a refresh token and is idempotent for unknown or already revoked tokens.
func (s *Service) Logout(ctx context.Context, refreshToken string, expected dto.RefreshKind) error {
	if expected != dto.RefreshKindAdmin && expected != dto.RefreshKindUser {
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
