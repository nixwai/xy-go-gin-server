package service

import (
	"context"

	"github.com/nixwai/xy-go-gin-server/app/module/article/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/article/dto"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// UploadImage stores one article image through the configured upload adapter.
func (s *Service) UploadImage(ctx context.Context, file contract.UploadFile, allowGIF bool) (dto.ImageResponse, error) {
	if len(file.Buffer) == 0 {
		return dto.ImageResponse{}, badRequest("请选择要上传的图片")
	}
	if s.uploads == nil {
		return dto.ImageResponse{}, response.New(response.CodeInternal, "上传服务未配置")
	}
	image, err := s.uploads.UploadImage(ctx, file, "article", "images", allowGIF)
	if err != nil {
		return dto.ImageResponse{}, err
	}
	return dto.ImageResponse{URL: s.uploads.PublicURL(image.StorageKey), Width: image.Width, Height: image.Height}, nil
}
