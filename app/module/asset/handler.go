package asset

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// Handler exposes asset folder and image HTTP endpoints.
type Handler struct{ service *Service }

// NewHandler constructs an asset handler.
func NewHandler(service *Service) *Handler { return &Handler{service: service} }

// RegisterRoutes registers the eleven asset endpoints under /asset.
func RegisterRoutes(rg *gin.RouterGroup, handler *Handler, guard middleware.Guard) {
	folders := rg.Group("/asset/folder")
	folders.GET("/tree/all", guard(middleware.Access{Role: middleware.Admin, Permission: PermissionFolderAll}), ginext.Wrap(handler.GetAllTree))
	folders.GET("/tree", guard(middleware.Access{Role: middleware.Admin, Permission: PermissionFolderRead}), ginext.Wrap(handler.GetTree))
	folders.POST("/create", guard(middleware.Access{Role: middleware.Admin, Permission: PermissionFolderCreate}), ginext.WrapJSON(handler.CreateFolder))
	folders.POST("/update", guard(middleware.Access{Role: middleware.Admin, Permission: PermissionFolderUpdate}), ginext.WrapJSON(handler.UpdateFolder))
	folders.POST("/soft-delete", guard(middleware.Access{Role: middleware.Admin, Permission: PermissionFolderDelete}), ginext.WrapJSON(handler.SoftDeleteFolder))

	images := rg.Group("/asset/image")
	images.GET("/list", guard(middleware.Access{Role: middleware.Admin, Permission: PermissionImageRead}), ginext.WrapQuery(handler.ListImages))
	images.GET("/search", guard(middleware.Access{Role: middleware.Admin, Permission: PermissionImageRead}), ginext.WrapQuery(handler.SearchImages))
	images.POST("/update", guard(middleware.Access{Role: middleware.Admin, Permission: PermissionImageUpdate}), ginext.WrapJSON(handler.UpdateImage))
	images.POST("/soft-delete", guard(middleware.Access{Role: middleware.Admin, Permission: PermissionImageDelete}), ginext.WrapJSON(handler.SoftDeleteImage))
	images.POST("/move", guard(middleware.Access{Role: middleware.Admin, Permission: PermissionImageMove}), ginext.WrapJSON(handler.MoveImage))
	images.POST("/upload", guard(middleware.Access{Role: middleware.Admin, Permission: PermissionImageUpload}), handler.UploadImages)
}

// GetTree returns the current administrator's folder tree.
func (h *Handler) GetTree(c *gin.Context) (FolderTreeResponse, error) {
	actor := middleware.Current(c)
	return h.service.GetTree(c.Request.Context(), actor.ID, false)
}

// GetAllTree returns all folder trees within the global permission scope.
func (h *Handler) GetAllTree(c *gin.Context) (FolderTreeResponse, error) {
	actor := middleware.Current(c)
	return h.service.GetTree(c.Request.Context(), actor.ID, true)
}

// CreateFolder handles folder creation.
func (h *Handler) CreateFolder(c *gin.Context, request CreateFolderRequest) (FolderResponse, error) {
	return h.service.CreateFolder(c.Request.Context(), middleware.Current(c).ID, request)
}

// UpdateFolder handles folder renaming.
func (h *Handler) UpdateFolder(c *gin.Context, request UpdateFolderRequest) (FolderResponse, error) {
	return h.service.UpdateFolder(c.Request.Context(), middleware.Current(c).ID, request)
}

// SoftDeleteFolder handles folder deletion.
func (h *Handler) SoftDeleteFolder(c *gin.Context, request IDRequest) (any, error) {
	return h.service.SoftDeleteFolder(c.Request.Context(), middleware.Current(c).ID, request)
}

// ListImages handles direct-folder image pagination.
func (h *Handler) ListImages(c *gin.Context, query ImageListQuery) (ImagePage, error) {
	return h.service.ListImages(c.Request.Context(), middleware.Current(c).ID, query)
}

// SearchImages handles recursive image name search.
func (h *Handler) SearchImages(c *gin.Context, query ImageSearchQuery) (ImagePage, error) {
	return h.service.SearchImages(c.Request.Context(), middleware.Current(c).ID, query)
}

// UpdateImage handles image renaming.
func (h *Handler) UpdateImage(c *gin.Context, request ImageUpdateRequest) (ImageResponse, error) {
	return h.service.UpdateImage(c.Request.Context(), middleware.Current(c).ID, request)
}

// SoftDeleteImage handles image deletion.
func (h *Handler) SoftDeleteImage(c *gin.Context, request ImageSoftDeleteRequest) (any, error) {
	return h.service.SoftDeleteImage(c.Request.Context(), middleware.Current(c).ID, IDRequest{ID: request.ID})
}

// MoveImage handles image moves between folders.
func (h *Handler) MoveImage(c *gin.Context, request ImageMoveRequest) (ImageResponse, error) {
	return h.service.MoveImage(c.Request.Context(), middleware.Current(c).ID, request)
}

// UploadImages parses and stores the files submitted to the files field.
func (h *Handler) UploadImages(c *gin.Context) {
	if h.service == nil || h.service.uploads == nil {
		ginext.Wrap(func(*gin.Context) (any, error) { return nil, uploadServiceUnavailable() })(c)
		return
	}
	files, values, err := h.service.uploads.ParseMultipartPartialValues(c, "files", "folderId")
	if err != nil {
		ginext.Wrap(func(*gin.Context) (any, error) { return nil, err })(c)
		return
	}
	folderID, err := validateImageUploadFolderID(values)
	if err != nil {
		ginext.Wrap(func(*gin.Context) (any, error) { return nil, err })(c)
		return
	}
	result, err := h.service.UploadImages(c.Request.Context(), middleware.Current(c).ID, folderID, files)
	if err != nil {
		ginext.Wrap(func(*gin.Context) (any, error) { return nil, err })(c)
		return
	}
	ginext.Wrap(func(*gin.Context) (ImageUploadResult, error) { return result, nil })(c)
}

func validateImageUploadFolderID(values map[string][]string) (string, error) {
	entries, exists := values["folderId"]
	if !exists || len(entries) != 1 {
		return "", response.New(response.CodeBadRequest, "文件夹 ID 必须为正整数字符串; 文件夹 ID 必须为字符串")
	}
	if !assetDTOIDPattern.MatchString(entries[0]) {
		return "", response.New(response.CodeBadRequest, "文件夹 ID 必须为正整数字符串")
	}
	return entries[0], nil
}

func uploadServiceUnavailable() error {
	return response.New(response.CodeInternal, "上传服务未配置")
}
