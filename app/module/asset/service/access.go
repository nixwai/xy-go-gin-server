package service

import (
	"context"
	"strconv"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/asset/contract"
)

func (s *Service) requireFolderAccess(ctx context.Context, actorID string, ownerID uint64) error {
	actor, err := parseID(actorID)
	if err != nil {
		return err
	}
	if actor == ownerID {
		return s.requirePermission(ctx, actorID, contract.PermissionFolderRead)
	}
	return s.requirePermission(ctx, actorID, contract.PermissionFolderAll)
}

func (s *Service) requireFolderManageAccess(ctx context.Context, actorID string, ownerID uint64) error {
	actor, err := parseID(actorID)
	if err != nil {
		return err
	}
	if actor == ownerID {
		return nil
	}
	return s.requireGlobalFolderPermission(ctx, actorID)
}

func (s *Service) requireGlobalFolderPermission(ctx context.Context, actorID string) error {
	if s.authorization == nil {
		return nil
	}
	allowed, err := s.authorization.HasPermission(ctx, actorID, contract.PermissionFolderAll)
	if err != nil {
		return err
	}
	if !allowed {
		return forbidden("无权执行该素材文件夹操作")
	}
	return nil
}

func (s *Service) requireGlobalSearchPermission(ctx context.Context, actorID string) error {
	if s.authorization == nil {
		return nil
	}
	allowed, err := s.authorization.HasPermission(ctx, actorID, contract.PermissionFolderAll)
	if err != nil {
		return err
	}
	if !allowed {
		return forbidden("无权搜索全部账号素材")
	}
	return nil
}

func (s *Service) requirePermission(ctx context.Context, actorID, code string) error {
	if s.authorization == nil {
		return nil
	}
	allowed, err := s.authorization.HasPermission(ctx, actorID, code)
	if err != nil {
		return err
	}
	if !allowed {
		return forbidden("无权访问该素材文件夹")
	}
	return nil
}

func (s *Service) requireAdmin(ctx context.Context, id uint64) error {
	if s.admins == nil {
		return nil
	}
	admin, err := s.admins.FindByID(ctx, strconv.FormatUint(id, 10))
	if err != nil {
		return err
	}
	if admin == nil {
		return notFound("素材归属账号不存在")
	}
	return nil
}

func (s *Service) requireFolder(ctx context.Context, id uint64) (*model.AssetFolder, error) {
	item, err := s.folders.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, notFound("文件夹不存在")
	}
	return item, nil
}

func (s *Service) requireImage(ctx context.Context, id uint64) (*model.AssetImage, error) {
	item, err := s.images.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, notFound("素材图片不存在")
	}
	return item, nil
}
