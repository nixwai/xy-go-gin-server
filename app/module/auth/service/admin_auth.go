package service

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/auth/dto"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"github.com/nixwai/xy-go-gin-server/app/security"
)

// AdminLogin decrypts the RSA password, verifies the active administrator, and creates a session.
func (s *Service) AdminLogin(ctx context.Context, username, ciphertext string) (dto.TokenResponse, error) {
	if s.passwordTransport == nil {
		return dto.TokenResponse{}, response.New(response.CodeBadRequest, "密码解密失败")
	}
	password, err := s.passwordTransport.DecryptPassword(ciphertext)
	if err != nil {
		return dto.TokenResponse{}, response.New(response.CodeBadRequest, "密码解密失败")
	}
	if err := validateLoginPassword(password); err != nil {
		return dto.TokenResponse{}, err
	}
	if s.admins == nil {
		return dto.TokenResponse{}, errors.New("管理员服务未配置")
	}
	admin, err := s.admins.FindByUsername(ctx, username)
	if err != nil {
		return dto.TokenResponse{}, err
	}
	if admin == nil || !admin.IsActive || !security.VerifyPassword(password, admin.PasswordHash, admin.PasswordSalt) {
		return dto.TokenResponse{}, response.New(response.CodeUnauthorized, "用户名或密码错误")
	}
	return s.issueAdmin(ctx, admin)
}

func (s *Service) issueAdmin(ctx context.Context, admin *model.Admin) (dto.TokenResponse, error) {
	refreshToken, tokenErr := newRefreshToken()
	if tokenErr != nil {
		return dto.TokenResponse{}, tokenErr
	}
	familyID, familyErr := uuid.NewRandom()
	if familyErr != nil {
		return dto.TokenResponse{}, familyErr
	}
	_, err := s.sessions.Create(ctx, &model.Session{SubjectID: admin.ID, Role: middleware.Admin, SessionFamilyID: familyID.String(), TokenHash: hashRefreshToken(refreshToken), ExpiresAt: time.Now().UTC().Add(s.refreshTokenTTL)})
	if err != nil {
		return dto.TokenResponse{}, err
	}
	return s.buildAdminResponse(admin, refreshToken)
}

func (s *Service) buildAdminResponse(admin *model.Admin, refreshToken string) (dto.TokenResponse, error) {
	accessToken, err := s.signAccessToken(admin.ID, middleware.Admin)
	if err != nil {
		return dto.TokenResponse{}, err
	}
	return dto.TokenResponse{AccessToken: accessToken, RefreshToken: refreshToken, TokenType: "Bearer", AccessTokenExpiresIn: int64(s.accessTokenTTL / time.Second), RefreshTokenExpiresIn: int64(s.refreshTokenTTL / time.Second), Admin: &dto.AdminResponse{ID: strconv.FormatUint(admin.ID, 10), Username: admin.Username, IsRoot: admin.IsRoot, Role: middleware.Admin}}, nil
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

func validateLoginPassword(password string) error {
	length := ginext.UTF16Length(password)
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
