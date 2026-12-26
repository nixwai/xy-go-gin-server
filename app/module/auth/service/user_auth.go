package service

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/auth/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/auth/dto"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// DevelopmentLogin creates an unbound test user only in the development environment.
func (s *Service) DevelopmentLogin(ctx context.Context, nickname string) (dto.TokenResponse, error) {
	if s.nodeEnv != "development" {
		return dto.TokenResponse{}, response.New(response.CodeNotFound, "接口不存在")
	}
	if s.users == nil {
		return dto.TokenResponse{}, errors.New("用户服务未配置")
	}
	user, err := s.users.Create(ctx, contract.UserCreateInput{Nickname: normalizedText(nickname, "开发用户"), IsActive: true, LastLoginAt: timePointer(time.Now().UTC())})
	if err != nil {
		return dto.TokenResponse{}, err
	}
	return s.issueUser(ctx, user)
}

// WechatLogin exchanges a WeChat code, upserts the user identity, and creates a session.
func (s *Service) WechatLogin(ctx context.Context, code, nickname, avatarURL string) (dto.TokenResponse, error) {
	if s.wechat == nil {
		return dto.TokenResponse{}, errors.New("微信登录未配置")
	}
	if s.users == nil {
		return dto.TokenResponse{}, errors.New("用户服务未配置")
	}
	identity, err := s.wechat.ExchangeCode(ctx, strings.TrimSpace(code))
	if err != nil {
		return dto.TokenResponse{}, err
	}
	if strings.TrimSpace(identity.OpenID) == "" {
		return dto.TokenResponse{}, response.New(response.CodeUnauthorized, "微信登录凭证无效")
	}
	user, err := s.users.UpsertWechat(ctx, contract.WechatIdentityInput{OpenID: strings.TrimSpace(identity.OpenID), UnionID: normalizedPointer(identity.UnionID), Nickname: normalizedText(nickname, ""), AvatarURL: normalizedText(avatarURL, ""), LastLoginAt: timePointer(time.Now().UTC())})
	if err != nil {
		return dto.TokenResponse{}, err
	}
	if user == nil || !user.IsActive {
		return dto.TokenResponse{}, response.New(response.CodeUnauthorized, "用户已被停用")
	}
	return s.issueUser(ctx, user)
}

func (s *Service) issueUser(ctx context.Context, user *model.User) (dto.TokenResponse, error) {
	refreshToken, tokenErr := newRefreshToken()
	if tokenErr != nil {
		return dto.TokenResponse{}, tokenErr
	}
	familyID, familyErr := uuid.NewRandom()
	if familyErr != nil {
		return dto.TokenResponse{}, familyErr
	}
	_, err := s.sessions.Create(ctx, &model.Session{SubjectID: user.ID, Role: middleware.User, SessionFamilyID: familyID.String(), TokenHash: hashRefreshToken(refreshToken), ExpiresAt: time.Now().UTC().Add(s.refreshTokenTTL)})
	if err != nil {
		return dto.TokenResponse{}, err
	}
	return s.buildUserResponse(user, refreshToken)
}

func (s *Service) buildUserResponse(user *model.User, refreshToken string) (dto.TokenResponse, error) {
	accessToken, err := s.signAccessToken(user.ID, middleware.User)
	if err != nil {
		return dto.TokenResponse{}, err
	}
	return dto.TokenResponse{AccessToken: accessToken, RefreshToken: refreshToken, TokenType: "Bearer", AccessTokenExpiresIn: int64(s.accessTokenTTL / time.Second), RefreshTokenExpiresIn: int64(s.refreshTokenTTL / time.Second), User: &dto.UserResponse{ID: strconv.FormatUint(user.ID, 10), Nickname: user.Nickname, AvatarURL: user.AvatarURL, Role: middleware.User}}, nil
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
