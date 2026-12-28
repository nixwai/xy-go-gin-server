package transport

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/upload/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/upload/dto"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// Service 提供 HTTP 路由所需的上传能力。
type Service interface {
	// ParseMultipartValues 读取上传文件并保留重复文本字段。
	ParseMultipartValues(*gin.Context, string, int, ...string) ([]contract.File, map[string][]string, error)
	// MaxFiles 返回单批允许的最大文件数。
	MaxFiles() int
	// UploadImage 处理并存储单张图片。
	UploadImage(context.Context, contract.File, string, string, bool) (contract.Image, error)
	// BatchUploadImages 处理并存储一批图片。
	BatchUploadImages(context.Context, []contract.File, string) (contract.BatchUploadResult, error)
	// PublicURL 返回存储键对应的公开 URL。
	PublicURL(string) string
}

// RegisterRoutes 注册两个管理员上传端点。
func RegisterRoutes(router gin.IRouter, service Service, guard middleware.Guard) {
	access := middleware.Access{Role: middleware.Admin}
	router.POST("/upload/image", guard(access), func(c *gin.Context) {
		files, values, err := service.ParseMultipartValues(c, "file", 1, "category")
		if err != nil {
			response.Fail(c, err)
			return
		}
		category, categoryErr := uploadCategoryValues(values)
		if categoryErr != nil {
			response.Fail(c, categoryErr)
			return
		}
		if len(files) != 1 {
			response.Fail(c, response.New(response.CodeBadRequest, "请选择要上传的图片"))
			return
		}
		image, err := service.UploadImage(c.Request.Context(), files[0], category, "", true)
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.OK(c, publicImage(service, image))
	})
	router.POST("/upload/batch-images", guard(access), func(c *gin.Context) {
		files, values, err := service.ParseMultipartValues(c, "files", service.MaxFiles(), "category")
		if err != nil {
			response.Fail(c, err)
			return
		}
		category, categoryErr := uploadCategoryValues(values)
		if categoryErr != nil {
			response.Fail(c, categoryErr)
			return
		}
		if len(files) == 0 {
			response.Fail(c, response.New(response.CodeBadRequest, "请选择要上传的图片"))
			return
		}
		result, err := service.BatchUploadImages(c.Request.Context(), files, category)
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.OK(c, dto.PublicBatchResult{Success: publicImages(service, result.Success), Failed: result.Failed, TotalCount: result.TotalCount, SuccessCount: result.SuccessCount})
	})
}

func uploadCategoryValues(values map[string][]string) (string, error) {
	entries, exists := values["category"]
	if !exists {
		return contract.DefaultCategory, nil
	}
	if len(entries) != 1 {
		return "", response.New(response.CodeBadRequest, "分类只能包含字母、数字、下划线和短横线; 请求参数错误; 请求参数错误")
	}
	category := entries[0]
	invalidPattern := !contract.CategoryPattern.MatchString(category)
	length := ginext.StringLength(category)
	invalidLength := length < 1 || length > 64
	switch {
	case invalidPattern && invalidLength:
		return "", response.New(response.CodeBadRequest, "分类只能包含字母、数字、下划线和短横线; 请求参数错误")
	case invalidPattern:
		return "", response.New(response.CodeBadRequest, "分类只能包含字母、数字、下划线和短横线")
	case invalidLength:
		return "", response.New(response.CodeBadRequest, "请求参数错误")
	}
	return category, nil
}

func publicImage(service Service, image contract.Image) dto.PublicImage {
	return dto.PublicImage{URL: service.PublicURL(image.StorageKey), Category: image.Category, MIMEType: image.MIMEType, Size: image.Size, Width: image.Width, Height: image.Height}
}

func publicImages(service Service, images []contract.Image) []dto.PublicImage {
	result := make([]dto.PublicImage, 0, len(images))
	for _, image := range images {
		result = append(result, publicImage(service, image))
	}
	return result
}
