package upload

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// PublicImage is the public upload response without an internal storage key.
type PublicImage struct {
	URL      string `json:"url"`
	Category string `json:"category"`
	MIMEType string `json:"mimeType"`
	Size     int64  `json:"size"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
}

// PublicBatchResult is the public batch upload response.
type PublicBatchResult struct {
	Success      []PublicImage        `json:"success"`
	Failed       []BatchUploadFailure `json:"failed"`
	TotalCount   int                  `json:"totalCount"`
	SuccessCount int                  `json:"successCount"`
}

// RegisterRoutes registers the two administrator upload endpoints.
func RegisterRoutes(router gin.IRouter, service *Service, guard middleware.Guard) {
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
		response.OK(c, PublicBatchResult{Success: publicImages(service, result.Success), Failed: result.Failed, TotalCount: result.TotalCount, SuccessCount: result.SuccessCount})
	})
}

func uploadCategoryValues(values map[string][]string) (string, error) {
	entries, exists := values["category"]
	if !exists {
		return DefaultCategory, nil
	}
	if len(entries) != 1 {
		return "", response.New(response.CodeBadRequest, "分类只能包含字母、数字、下划线和短横线; 请求参数错误; 请求参数错误")
	}
	category := entries[0]
	invalidPattern := !categoryPattern.MatchString(category)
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

func publicImage(service *Service, image Image) PublicImage {
	return PublicImage{URL: service.PublicURL(image.StorageKey), Category: image.Category, MIMEType: image.MIMEType, Size: image.Size, Width: image.Width, Height: image.Height}
}

func publicImages(service *Service, images []Image) []PublicImage {
	result := make([]PublicImage, 0, len(images))
	for _, image := range images {
		result = append(result, publicImage(service, image))
	}
	return result
}
