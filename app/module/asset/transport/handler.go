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

// Service 是 HTTP 路由使用的资源库能力接口。
type Service interface {
	// GetTree 返回当前管理员或全局权限范围内的文件夹树。
	GetTree(context.Context, string, bool) (dto.FolderTreeResponse, error)
	// CreateFolder 创建资源文件夹。
	CreateFolder(context.Context, string, dto.FolderRequest) (dto.FolderResponse, error)
	// UpdateFolder 重命名资源文件夹。
	UpdateFolder(context.Context, string, dto.UpdateFolderRequest) (dto.FolderResponse, error)
	// SoftDeleteFolder 删除无子节点的资源文件夹及其直属图片。
	SoftDeleteFolder(context.Context, string, dto.IDRequest) (any, error)
	// ListImages 分页返回直属文件夹图片。
	ListImages(context.Context, string, dto.ImageListQuery) (dto.ImagePage, error)
	// SearchImages 在递归范围内搜索图片。
	SearchImages(context.Context, string, dto.ImageSearchQuery) (dto.ImagePage, error)
	// UpdateImage 重命名图片。
	UpdateImage(context.Context, string, dto.ImageUpdateRequest) (dto.ImageResponse, error)
	// SoftDeleteImage 软删除图片。
	SoftDeleteImage(context.Context, string, dto.IDRequest) (any, error)
	// MoveImage 将图片移动到其他文件夹。
	MoveImage(context.Context, string, dto.ImageMoveRequest) (dto.ImageResponse, error)
	// UploadImages 保存批量上传的资源图片。
	UploadImages(context.Context, string, string, []uploadcontract.File) (dto.ImageUploadResult, error)
}

// MultipartParser 从 HTTP 请求读取资源库批量上传文件。
type MultipartParser interface {
	// ParseMultipartPartialValues 读取资源库多部分文件及重复文本字段。
	ParseMultipartPartialValues(*gin.Context, string, ...string) ([]uploadcontract.File, map[string][]string, error)
}

// Handler 暴露资源库文件夹和图片 HTTP 端点。
type Handler struct {
	service Service
	parser  MultipartParser
}

// NewHandler 使用服务和多部分表单解析能力创建资源库处理器。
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

// GetTree 返回当前管理员的文件夹树。
func (h *Handler) GetTree(c *gin.Context) (dto.FolderTreeResponse, error) {
	actor := middleware.Current(c)
	return h.service.GetTree(c.Request.Context(), actor.ID, false)
}

// GetAllTree 返回全局权限范围内的全部文件夹树。
func (h *Handler) GetAllTree(c *gin.Context) (dto.FolderTreeResponse, error) {
	actor := middleware.Current(c)
	return h.service.GetTree(c.Request.Context(), actor.ID, true)
}

// CreateFolder 处理文件夹创建。
func (h *Handler) CreateFolder(c *gin.Context, request dto.CreateFolderRequest) (dto.FolderResponse, error) {
	return h.service.CreateFolder(c.Request.Context(), middleware.Current(c).ID, request)
}

// UpdateFolder 处理文件夹重命名。
func (h *Handler) UpdateFolder(c *gin.Context, request dto.UpdateFolderRequest) (dto.FolderResponse, error) {
	return h.service.UpdateFolder(c.Request.Context(), middleware.Current(c).ID, request)
}

// SoftDeleteFolder 处理文件夹删除。
func (h *Handler) SoftDeleteFolder(c *gin.Context, request dto.IDRequest) (any, error) {
	return h.service.SoftDeleteFolder(c.Request.Context(), middleware.Current(c).ID, request)
}

// ListImages 处理直属文件夹图片分页。
func (h *Handler) ListImages(c *gin.Context, query dto.ImageListQuery) (dto.ImagePage, error) {
	return h.service.ListImages(c.Request.Context(), middleware.Current(c).ID, query)
}

// SearchImages 处理递归图片名称搜索。
func (h *Handler) SearchImages(c *gin.Context, query dto.ImageSearchQuery) (dto.ImagePage, error) {
	return h.service.SearchImages(c.Request.Context(), middleware.Current(c).ID, query)
}

// UpdateImage 处理图片重命名。
func (h *Handler) UpdateImage(c *gin.Context, request dto.ImageUpdateRequest) (dto.ImageResponse, error) {
	return h.service.UpdateImage(c.Request.Context(), middleware.Current(c).ID, request)
}

// SoftDeleteImage 处理图片删除。
func (h *Handler) SoftDeleteImage(c *gin.Context, request dto.ImageSoftDeleteRequest) (any, error) {
	return h.service.SoftDeleteImage(c.Request.Context(), middleware.Current(c).ID, dto.IDRequest{ID: request.ID})
}

// MoveImage 处理图片跨文件夹移动。
func (h *Handler) MoveImage(c *gin.Context, request dto.ImageMoveRequest) (dto.ImageResponse, error) {
	return h.service.MoveImage(c.Request.Context(), middleware.Current(c).ID, request)
}

// UploadImages 解析并存储 files 字段提交的文件。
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
