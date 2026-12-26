package service

import (
	"context"

	"github.com/nixwai/xy-go-gin-server/app/module/admin/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/admin/dto"
)

// SoftDeleteAdmin soft deletes an administrator after verifying the actor password.
func (s *Service) SoftDeleteAdmin(ctx context.Context, actorID, targetID, currentPassword string) error {
	id, err := parseID(targetID)
	if err != nil {
		return notFound("管理员")
	}
	target, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if target == nil {
		return notFound("管理员")
	}
	valid, err := s.verifyPassword(ctx, actorID, currentPassword)
	if err != nil {
		return err
	}
	if !valid {
		return forbidden("当前密码错误")
	}
	if target.IsRoot && target.IsActive {
		count, countErr := s.repository.CountActiveRoots(ctx)
		if countErr != nil {
			return countErr
		}
		if count <= 1 {
			return forbidden("系统必须至少保留一名启用的根管理员")
		}
	}
	if err := s.rootTransaction(ctx, func(txCtx context.Context, repository contract.Repository) error {
		current, findErr := repository.FindByID(txCtx, id)
		if findErr != nil {
			return findErr
		}
		if current == nil {
			return notFound("管理员")
		}
		if current.IsRoot && current.IsActive {
			count, countErr := repository.CountActiveRoots(txCtx)
			if countErr != nil {
				return countErr
			}
			if count <= 1 {
				return forbidden("系统必须至少保留一名启用的根管理员")
			}
		}
		if deleteErr := repository.SoftDelete(txCtx, id); deleteErr != nil {
			return deleteErr
		}
		return s.revokeSessions(txCtx, id)
	}); err != nil {
		return err
	}
	return s.record(ctx, actorID, "admin.soft-delete", "admin", targetID, nil)
}

type rootTransactionRunner interface {
	RootTransaction(context.Context, func(context.Context, contract.Repository) error) error
}

func (s *Service) rootTransaction(ctx context.Context, work func(context.Context, contract.Repository) error) error {
	if runner, ok := s.repository.(rootTransactionRunner); ok {
		return runner.RootTransaction(ctx, work)
	}
	return s.repository.Transaction(ctx, work)
}

func disablesActiveRoot(input dto.UpdateInput, isRootSet, isRootNull, isActiveSet, isActiveNull bool) bool {
	if isRootSet && !isRootNull && input.IsRoot != nil && !*input.IsRoot {
		return true
	}
	if isActiveSet && !isActiveNull && input.IsActive != nil && !*input.IsActive {
		return true
	}
	return false
}
