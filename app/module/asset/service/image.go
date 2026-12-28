package service

import (
	"context"
	"strings"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/module/asset/dto"
)

// ListImages returns only images directly contained by one folder.
func (s *Service) ListImages(ctx context.Context, actorID string, query dto.ImageListQuery) (dto.ImagePage, error) {
	if err := query.Validate(); err != nil {
		return dto.ImagePage{}, err
	}
	folderID, err := parseID(query.FolderID)
	if err != nil {
		return dto.ImagePage{}, err
	}
	folder, err := s.requireFolder(ctx, folderID)
	if err != nil {
		return dto.ImagePage{}, err
	}
	if err := s.requireFolderAccess(ctx, actorID, folder.OwnerAdminID); err != nil {
		return dto.ImagePage{}, err
	}
	page, pageSize, err := normalizePage(query.Page, query.PageSize)
	if err != nil {
		return dto.ImagePage{}, err
	}
	items, total, err := s.images.List(ctx, folderID, page, pageSize)
	if err != nil {
		return dto.ImagePage{}, err
	}
	return s.imagePage(items, total, page, pageSize), nil
}

// SearchImages searches original names inside the selected recursive scope.
func (s *Service) SearchImages(ctx context.Context, actorID string, query dto.ImageSearchQuery) (dto.ImagePage, error) {
	if err := query.Validate(); err != nil {
		return dto.ImagePage{}, err
	}
	keyword := strings.TrimSpace(query.Keyword)
	if keyword == "" {
		return dto.ImagePage{}, badRequest("请输入搜索关键词")
	}
	page, pageSize, err := normalizePage(query.Page, query.PageSize)
	if err != nil {
		return dto.ImagePage{}, err
	}
	folderIDs, err := s.resolveSearchFolderIDs(ctx, actorID, query)
	if err != nil {
		return dto.ImagePage{}, err
	}
	if len(folderIDs) == 0 {
		return dto.ImagePage{Items: []dto.ImageResponse{}, Total: 0, Page: page, PageSize: pageSize}, nil
	}
	items, total, err := s.images.Search(ctx, folderIDs, keyword, page, pageSize)
	if err != nil {
		return dto.ImagePage{}, err
	}
	return s.imagePage(items, total, page, pageSize), nil
}

// UpdateImage renames an image while retaining its original extension.
func (s *Service) UpdateImage(ctx context.Context, actorID string, request dto.ImageUpdateRequest) (dto.ImageResponse, error) {
	if err := request.Validate(); err != nil {
		return dto.ImageResponse{}, err
	}
	if _, err := parseID(actorID); err != nil {
		return dto.ImageResponse{}, err
	}
	id, err := parseID(request.ID)
	if err != nil {
		return dto.ImageResponse{}, err
	}
	item, err := s.requireImage(ctx, id)
	if err != nil {
		return dto.ImageResponse{}, err
	}
	if err := s.requireFolderAccess(ctx, actorID, item.OwnerAdminID); err != nil {
		return dto.ImageResponse{}, err
	}
	name, err := normalizeImageName(item.OriginalName, request.OriginalName)
	if err != nil {
		return dto.ImageResponse{}, err
	}
	duplicate, err := s.images.FindByName(ctx, item.FolderID, name, &id)
	if err != nil {
		return dto.ImageResponse{}, err
	}
	if duplicate != nil {
		return dto.ImageResponse{}, badRequest("同一文件夹内图片名称不能重复")
	}
	if err := s.images.UpdateName(ctx, id, name); err != nil {
		return dto.ImageResponse{}, err
	}
	updated, err := s.requireImage(ctx, id)
	if err != nil {
		return dto.ImageResponse{}, err
	}
	return s.imageResponse(*updated), nil
}

// SoftDeleteImage removes one active image from asset queries.
func (s *Service) SoftDeleteImage(ctx context.Context, actorID string, request dto.IDRequest) (any, error) {
	id, err := parseID(request.ID)
	if err != nil {
		return nil, err
	}
	item, err := s.requireImage(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.requireFolderAccess(ctx, actorID, item.OwnerAdminID); err != nil {
		return nil, err
	}
	return nil, s.images.SoftDelete(ctx, id, time.Now().UTC())
}

// MoveImage moves one image across folders within the permitted owner scope.
func (s *Service) MoveImage(ctx context.Context, actorID string, request dto.ImageMoveRequest) (dto.ImageResponse, error) {
	if err := request.Validate(); err != nil {
		return dto.ImageResponse{}, err
	}
	id, err := parseID(request.ID)
	if err != nil {
		return dto.ImageResponse{}, err
	}
	targetID, err := parseID(request.FolderID)
	if err != nil {
		return dto.ImageResponse{}, err
	}
	item, err := s.requireImage(ctx, id)
	if err != nil {
		return dto.ImageResponse{}, err
	}
	target, err := s.requireFolder(ctx, targetID)
	if err != nil {
		return dto.ImageResponse{}, err
	}
	if err := s.requireFolderAccess(ctx, actorID, item.OwnerAdminID); err != nil {
		return dto.ImageResponse{}, err
	}
	if err := s.requireFolderAccess(ctx, actorID, target.OwnerAdminID); err != nil {
		return dto.ImageResponse{}, err
	}
	if item.FolderID == target.ID {
		return dto.ImageResponse{}, badRequest("图片已在目标文件夹中")
	}
	duplicate, err := s.images.FindByName(ctx, target.ID, item.OriginalName, &id)
	if err != nil {
		return dto.ImageResponse{}, err
	}
	if duplicate != nil {
		return dto.ImageResponse{}, badRequest("目标文件夹内已存在同名图片")
	}
	if err := s.images.Move(ctx, id, target.ID, target.OwnerAdminID); err != nil {
		return dto.ImageResponse{}, err
	}
	updated, err := s.requireImage(ctx, id)
	if err != nil {
		return dto.ImageResponse{}, err
	}
	return s.imageResponse(*updated), nil
}

func (s *Service) resolveSearchFolderIDs(ctx context.Context, actorID string, query dto.ImageSearchQuery) ([]uint64, error) {
	if query.FolderID != "" {
		id, err := parseID(query.FolderID)
		if err != nil {
			return nil, err
		}
		folder, err := s.requireFolder(ctx, id)
		if err != nil {
			return nil, err
		}
		if err := s.requireFolderAccess(ctx, actorID, folder.OwnerAdminID); err != nil {
			return nil, err
		}
		items, err := s.folders.List(ctx, &folder.OwnerAdminID)
		if err != nil {
			return nil, err
		}
		return collectSubtree(items, folder.ID), nil
	}
	if query.OwnerID != "" {
		owner, err := parseID(query.OwnerID)
		if err != nil {
			return nil, err
		}
		if err := s.requireFolderAccess(ctx, actorID, owner); err != nil {
			return nil, err
		}
		items, err := s.folders.List(ctx, &owner)
		if err != nil {
			return nil, err
		}
		return folderIDs(items), nil
	}
	if query.All {
		if err := s.requireGlobalSearchPermission(ctx, actorID); err != nil {
			return nil, err
		}
		items, err := s.folders.List(ctx, nil)
		if err != nil {
			return nil, err
		}
		return folderIDs(items), nil
	}
	owner, err := parseID(actorID)
	if err != nil {
		return nil, err
	}
	if err := s.requireFolderAccess(ctx, actorID, owner); err != nil {
		return nil, err
	}
	items, err := s.folders.List(ctx, &owner)
	if err != nil {
		return nil, err
	}
	return folderIDs(items), nil
}
