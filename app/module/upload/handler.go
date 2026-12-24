package upload

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// RegisterRoutes registers the two administrator upload endpoints.
func RegisterRoutes(router gin.IRouter, service *Service, guard middleware.Guard) {
	access := middleware.Access{Role: middleware.Admin}
	router.POST("/upload/image", guard(access), func(c *gin.Context) {
		files, values, err := service.ParseMultipart(c, "file", 1, "category")
		if err != nil {
			response.Fail(c, err)
			return
		}
		if len(files) != 1 {
			response.Fail(c, response.New(response.CodeBadRequest, "请选择要上传的图片"))
			return
		}
		image, err := service.UploadImage(c.Request.Context(), files[0], values["category"], "", true)
		if err != nil {
			response.Fail(c, err)
			return
		}
		imageURL := image
		imageURL.StorageKey = service.PublicURL(image.StorageKey)
		response.OK(c, imageURL)
	})
	router.POST("/upload/batch-images", guard(access), func(c *gin.Context) {
		files, values, err := service.ParseMultipart(c, "files", service.MaxFiles(), "category")
		if err != nil {
			response.Fail(c, err)
			return
		}
		result, err := service.BatchUploadImages(c.Request.Context(), files, values["category"])
		if err != nil {
			response.Fail(c, err)
			return
		}
		result.Success = publicImages(service, result.Success)
		response.OK(c, result)
	})
}

func publicImages(service *Service, images []Image) []Image {
	result := make([]Image, len(images))
	for index, image := range images {
		result[index] = image
		result[index].StorageKey = service.PublicURL(image.StorageKey)
	}
	return result
}
