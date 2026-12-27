package service

import (
	"context"
	"errors"
	"strings"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/module/admin/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/admin/dto"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// ResetAdminPassword changes an administrator password after verifying the actor password.
func (s *Service) ResetAdminPassword(ctx context.Context, actorID, targetID, password, currentPassword string) (dto.PublicAdmin, error) {
	id, err := parseID(targetID)
	if err != nil {
		return dto.PublicAdmin{}, notFound("管理员")
	}
	target, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return dto.PublicAdmin{}, err
	}
	if target == nil {
		return dto.PublicAdmin{}, notFound("管理员")
	}
	valid, err := s.verifyPassword(ctx, actorID, currentPassword)
	if err != nil {
		return dto.PublicAdmin{}, err
	}
	if !valid {
		return dto.PublicAdmin{}, forbidden("当前密码错误")
	}
	if err := validatePassword(password, "密码"); err != nil {
		return dto.PublicAdmin{}, err
	}
	hash, salt, err := s.hashPassword(password)
	if err != nil {
		return dto.PublicAdmin{}, err
	}
	updated, err := s.repository.Update(ctx, id, contract.AdminPatch{PasswordHash: &hash, PasswordSalt: &salt})
	if err != nil {
		return dto.PublicAdmin{}, err
	}
	if err := s.record(ctx, actorID, "admin.reset-password", "admin", targetID, nil); err != nil {
		return dto.PublicAdmin{}, err
	}
	return s.publicByID(ctx, updated)
}

func (s *Service) decryptPassword(value string) (string, error) {
	if s.deps.Transport == nil {
		if value == "" {
			return "", response.New(response.CodeBadRequest, "密码解密失败")
		}
		return value, nil
	}
	plain, err := s.deps.Transport.DecryptPassword(value)
	if err != nil {
		return "", response.New(response.CodeBadRequest, "密码解密失败")
	}
	return plain, nil
}

func (s *Service) decryptRequiredPassword(value, label string) (string, error) {
	plain, err := s.decryptPassword(value)
	if err != nil {
		return "", err
	}
	if err := validatePassword(plain, label); err != nil {
		return "", err
	}
	return plain, nil
}

func (s *Service) decryptOptionalPassword(value ginext.NullableString, label string) (string, error) {
	if !value.Set {
		return "", nil
	}
	if value.Value == nil || *value.Value == "" {
		return "", response.New(response.CodeBadRequest, "密码解密失败")
	}
	return s.decryptRequiredPassword(*value.Value, label)
}
func (s *Service) hashPassword(password string) (string, string, error) {
	if s.deps.Passwords == nil {
		return "", "", errors.New("密码服务未装配")
	}
	hash, salt, err := s.deps.Passwords.Hash(password)
	if err != nil {
		return "", "", err
	}
	if strings.TrimSpace(hash) == "" || strings.TrimSpace(salt) == "" {
		return "", "", errors.New("密码服务返回空哈希")
	}
	return hash, salt, nil
}

func (s *Service) verifyPassword(ctx context.Context, adminID, password string) (bool, error) {
	if password == "" || s.deps.Passwords == nil {
		return false, nil
	}
	item, err := s.FindByID(ctx, adminID)
	if err != nil || item == nil {
		return false, err
	}
	return s.deps.Passwords.Verify(password, item.PasswordHash, item.PasswordSalt), nil
}

// DecryptRequiredPassword decrypts and validates a required password at the HTTP boundary.
func (s *Service) DecryptRequiredPassword(value, label string) (string, error) {
	return s.decryptRequiredPassword(value, label)
}

// DecryptOptionalPassword decrypts and validates an optional password at the HTTP boundary.
func (s *Service) DecryptOptionalPassword(value ginext.NullableString, label string) (string, error) {
	return s.decryptOptionalPassword(value, label)
}
