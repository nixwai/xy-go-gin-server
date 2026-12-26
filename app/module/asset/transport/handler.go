package transport

import (
	"context"
	"reflect"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/asset/dto"
	uploadcontract "github.com/nixwai/xy-go-gin-server/app/module/upload/contract"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// Service is the narrow asset capability consumed by HTTP routes.
type Service interface {
	GetTree(context.Context, string, bool) (dto.FolderTreeResponse, error)
	CreateFolder(context.Context, string, dto.FolderRequest) (dto.FolderResponse, error)
	UpdateFolder(context.Context, string, dto.UpdateFolderRequest) (dto.FolderResponse, error)
	SoftDeleteFolder(context.Context, string, dto.IDRequest) (any, error)
	ListImages(context.Context, string, dto.ImageListQuery) (dto.ImagePage, error)
	SearchImages(context.Context, string, dto.ImageSearchQuery) (dto.ImagePage, error)
	UpdateImage(context.Context, string, dto.ImageUpdateRequest) (dto.ImageResponse, error)
	SoftDeleteImage(context.Context, string, dto.IDRequest) (any, error)
	MoveImage(context.Context, string, dto.ImageMoveRequest) (dto.ImageResponse, error)
	UploadImages(context.Context, string, string, []uploadcontract.File) (dto.ImageUploadResult, error)
}

// MultipartParser reads the asset upload batch from an HTTP request.
type MultipartParser interface {
	ParseMultipartPartialValues(*gin.Context, string, ...string) ([]uploadcontract.File, map[string][]string, error)
}

// Handler exposes asset folder and image HTTP endpoints.
type Handler struct {
	service Service
	parser  MultipartParser
}

// NewHandler constructs an asset handler from the service and multipart boundary.
func NewHandler(service Service, parser MultipartParser) *Handler {
	return &Handler{service: service, parser: normalizeMultipartParser(parser)}
}

func normalizeMultipartParser(parser MultipartParser) MultipartParser {
	if parser == nil {
		return nil
	}
	value := reflect.ValueOf(parser)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		if value.IsNil() {
			return nil
		}
	}
	return parser
}

// GetTree returns the current administrator's folder tree.
func (h *Handler) GetTree(c *gin.Context) (dto.FolderTreeResponse, error) {
	actor := middleware.Current(c)
	return h.service.GetTree(c.Request.Context(), actor.ID, false)
}

// GetAllTree returns all folder trees within the global permission scope.
func (h *Handler) GetAllTree(c *gin.Context) (dto.FolderTreeResponse, error) {
	actor := middleware.Current(c)
	return h.service.GetTree(c.Request.Context(), actor.ID, true)
}

// CreateFolder handles folder creation.
func (h *Handler) CreateFolder(c *gin.Context, request dto.CreateFolderRequest) (dto.FolderResponse, error) {
	return h.service.CreateFolder(c.Request.Context(), middleware.Current(c).ID, request)
}

// UpdateFolder handles folder renaming.
func (h *Handler) UpdateFolder(c *gin.Context, request dto.UpdateFolderRequest) (dto.FolderResponse, error) {
	return h.service.UpdateFolder(c.Request.Context(), middleware.Current(c).ID, request)
}

// SoftDeleteFolder handles folder deletion.
func (h *Handler) SoftDeleteFolder(c *gin.Context, request dto.IDRequest) (any, error) {
	return h.service.SoftDeleteFolder(c.Request.Context(), middleware.Current(c).ID, request)
}

// ListImages handles direct-folder image pagination.
func (h *Handler) ListImages(c *gin.Context, query dto.ImageListQuery) (dto.ImagePage, error) {
	return h.service.ListImages(c.Request.Context(), middleware.Current(c).ID, query)
}

// SearchImages handles recursive image name search.
func (h *Handler) SearchImages(c *gin.Context, query dto.ImageSearchQuery) (dto.ImagePage, error) {
	return h.service.SearchImages(c.Request.Context(), middleware.Current(c).ID, query)
}

// UpdateImage handles image renaming.
func (h *Handler) UpdateImage(c *gin.Context, request dto.ImageUpdateRequest) (dto.ImageResponse, error) {
	return h.service.UpdateImage(c.Request.Context(), middleware.Current(c).ID, request)
}

// SoftDeleteImage handles image deletion.
func (h *Handler) SoftDeleteImage(c *gin.Context, request dto.ImageSoftDeleteRequest) (any, error) {
	return h.service.SoftDeleteImage(c.Request.Context(), middleware.Current(c).ID, dto.IDRequest{ID: request.ID})
}

// MoveImage handles image moves between folders.
func (h *Handler) MoveImage(c *gin.Context, request dto.ImageMoveRequest) (dto.ImageResponse, error) {
	return h.service.MoveImage(c.Request.Context(), middleware.Current(c).ID, request)
}

// UploadImages parses and stores the files submitted to the files field.
func (h *Handler) UploadImages(c *gin.Context) {
	if h == nil || h.service == nil || h.parser == nil {
		ginext.Wrap(func(*gin.Context) (any, error) { return nil, uploadServiceUnavailable() })(c)
		return
	}
	files, values, err := h.parser.ParseMultipartPartialValues(c, "files", "folderId")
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
	ginext.Wrap(func(*gin.Context) (dto.ImageUploadResult, error) { return result, nil })(c)
}

func validateImageUploadFolderID(values map[string][]string) (string, error) {
	entries, exists := values["folderId"]
	if !exists || len(entries) != 1 {
		return "", response.New(response.CodeBadRequest, "文件夹 ID 必须为正整数字符串; 文件夹 ID 必须为字符串")
	}
	if !dto.AssetDTOIDPattern.MatchString(entries[0]) {
		return "", response.New(response.CodeBadRequest, "文件夹 ID 必须为正整数字符串")
	}
	return entries[0], nil
}

func uploadServiceUnavailable() error {
	return response.New(response.CodeInternal, "上传服务未配置")
}
