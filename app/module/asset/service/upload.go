package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/asset/dto"
	uploadcontract "github.com/nixwai/xy-go-gin-server/app/module/upload/contract"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// UploadImages stores asset images and compensates object storage when metadata creation fails.
func (s *Service) UploadImages(ctx context.Context, actorID, folderID string, files []uploadcontract.File) (dto.ImageUploadResult, error) {
	if s == nil || s.uploads == nil {
		return dto.ImageUploadResult{}, errors.New("upload service is not configured")
	}
	owner, err := parseID(actorID)
	if err != nil {
		return dto.ImageUploadResult{}, err
	}
	parsedFolderID, parseErr := parseID(folderID)
	if parseErr != nil {
		return dto.ImageUploadResult{}, parseErr
	}
	folder, err := s.requireFolder(ctx, parsedFolderID)
	if err != nil {
		return dto.ImageUploadResult{}, err
	}
	if err := s.requireFolderAccess(ctx, actorID, folder.OwnerAdminID); err != nil {
		return dto.ImageUploadResult{}, err
	}
	if len(files) == 0 {
		return dto.ImageUploadResult{}, badRequest("请选择要上传的图片")
	}
	var totalBytes int64
	for _, file := range files {
		totalBytes += int64(len(file.Buffer))
		if totalBytes > s.uploads.GetMemoryBudget() {
			return dto.ImageUploadResult{}, badRequest(fmt.Sprintf("本次上传文件总大小不能超过 %d 字节", s.uploads.GetMemoryBudget()))
		}
	}

	result := dto.ImageUploadResult{Success: make([]dto.ImageResponse, 0, len(files)), Failed: make([]dto.ImageUploadFailure, 0), TotalCount: len(files)}
	prefix := fmt.Sprintf("assets/%d/%d", folder.OwnerAdminID, folder.ID)
	libvipsFailures := 0
	for _, file := range files {
		stored, uploadErr := s.uploads.UploadImage(ctx, file, "asset", prefix, true)
		if uploadErr != nil {
			if errors.Is(uploadErr, uploadcontract.ErrLibvipsUnavailable) {
				libvipsFailures++
			}
			result.Failed = append(result.Failed, dto.ImageUploadFailure{Filename: uploadcontract.CleanFilename(file.OriginalName), Reason: uploadFailureReason(uploadErr)})
			continue
		}
		item := &model.AssetImage{
			FolderID: folder.ID, OwnerAdminID: folder.OwnerAdminID, CreatorAdminID: owner,
			OriginalName: uploadcontract.CleanFilename(file.OriginalName), StorageKey: stored.StorageKey,
			MIMEType: stored.MIMEType, Size: stored.Size, Width: stored.Width, Height: stored.Height,
		}
		if err := s.images.Create(ctx, item); err != nil {
			_ = s.uploads.DeleteObject(ctx, stored.StorageKey)
			result.Failed = append(result.Failed, dto.ImageUploadFailure{Filename: uploadcontract.CleanFilename(file.OriginalName), Reason: "图片上传失败，请稍后重试"})
			continue
		}
		result.Success = append(result.Success, s.imageResponse(*item))
		result.SuccessCount++
	}
	if result.SuccessCount == 0 {
		if libvipsFailures > 0 && libvipsFailures == len(result.Failed) {
			return dto.ImageUploadResult{}, &response.Error{Status: 500, Code: response.CodeInternal, Message: "图片处理服务不可用，请使用带 libvips 的构建", Expose: true, Cause: uploadcontract.ErrLibvipsUnavailable}
		}
		allDefault := true
		for _, item := range result.Failed {
			if item.Reason != "图片上传失败，请稍后重试" {
				allDefault = false
				break
			}
		}
		if allDefault {
			return dto.ImageUploadResult{}, response.New(response.CodeInternal, "图片上传失败，请稍后重试")
		}
		failure := response.New(response.CodeBadRequest, "所有图片上传失败")
		failure.Data = result
		return dto.ImageUploadResult{}, failure
	}
	return result, nil
}
