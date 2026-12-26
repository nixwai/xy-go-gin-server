package service

import (
	"context"
	"strconv"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/asset/dto"
)

func (s *Service) ownerResponse(ctx context.Context, id uint64) dto.OwnerResponse {
	value := strconv.FormatUint(id, 10)
	if s.admins == nil {
		return dto.OwnerResponse{ID: value, Username: value}
	}
	admin, err := s.admins.FindByID(ctx, value)
	if err != nil || admin == nil {
		return dto.OwnerResponse{ID: value, Username: value}
	}
	return dto.OwnerResponse{ID: value, Username: admin.Username}
}

func (s *Service) folderResponse(ctx context.Context, item model.AssetFolder) dto.FolderResponse {
	owner := s.ownerResponse(ctx, item.OwnerAdminID)
	creator := s.ownerResponse(ctx, item.CreatorAdminID)
	var parent *string
	if item.ParentID != nil {
		value := strconv.FormatUint(*item.ParentID, 10)
		parent = &value
	}
	return dto.FolderResponse{ID: strconv.FormatUint(item.ID, 10), ParentID: parent, Name: item.Name, OwnerID: owner.ID, CreatorID: creator.ID, OwnerUsername: owner.Username, CreatorUsername: creator.Username, CreatedAt: ginext.Time(item.CreatedAt), UpdatedAt: ginext.Time(item.UpdatedAt)}
}

func (s *Service) imageResponse(item model.AssetImage) dto.ImageResponse {
	return dto.ImageResponse{ID: strconv.FormatUint(item.ID, 10), FolderID: strconv.FormatUint(item.FolderID, 10), OwnerID: strconv.FormatUint(item.OwnerAdminID, 10), CreatorID: strconv.FormatUint(item.CreatorAdminID, 10), OriginalName: item.OriginalName, URL: s.publicURL(item.StorageKey), MIMEType: item.MIMEType, Size: item.Size, Width: item.Width, Height: item.Height, CreatedAt: ginext.Time(item.CreatedAt), UpdatedAt: ginext.Time(item.UpdatedAt)}
}

func (s *Service) publicURL(storageKey string) string {
	if s.uploads == nil {
		return ""
	}
	return s.uploads.PublicURL(storageKey)
}

func (s *Service) imagePage(items []model.AssetImage, total int64, page, pageSize int) dto.ImagePage {
	result := dto.ImagePage{Items: make([]dto.ImageResponse, 0, len(items)), Total: total, Page: page, PageSize: pageSize}
	for _, item := range items {
		result.Items = append(result.Items, s.imageResponse(item))
	}
	if total > 0 {
		result.TotalPages = int((total + int64(pageSize) - 1) / int64(pageSize))
	}
	result.HasNextPage = page < result.TotalPages
	result.HasPreviousPage = page > 1 && total > 0
	return result
}
