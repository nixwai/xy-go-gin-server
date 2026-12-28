package upload

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/upload/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/upload/dto"
	"github.com/nixwai/xy-go-gin-server/app/module/upload/processor"
	"github.com/nixwai/xy-go-gin-server/app/module/upload/service"
	"github.com/nixwai/xy-go-gin-server/app/module/upload/storage"
	"github.com/nixwai/xy-go-gin-server/app/module/upload/transport"
)

const (
	// DefaultCategory 是未指定图片分类时使用的分类。
	DefaultCategory = contract.DefaultCategory
	// DefaultQuality 是图片编码的默认质量。
	DefaultQuality = contract.DefaultQuality
	// DefaultMaxWidth 是默认最大图片宽度（像素）。
	DefaultMaxWidth = contract.DefaultMaxWidth
	// DefaultMaxHeight 是默认最大图片高度（像素）。
	DefaultMaxHeight = contract.DefaultMaxHeight
	// DefaultMaxFileSize 是单文件默认最大字节数。
	DefaultMaxFileSize = contract.DefaultMaxFileSize
	// DefaultMaxFiles 是单批默认最大文件数。
	DefaultMaxFiles = contract.DefaultMaxFiles
	// DefaultMemoryBudget 是单批图片处理的默认内存预算（字节）。
	DefaultMemoryBudget = contract.DefaultMemoryBudget
	// DefaultConcurrency 是默认图片处理并发度。
	DefaultConcurrency = contract.DefaultConcurrency
	// DefaultGIFInputPixels 是 GIF 输入默认最大像素数。
	DefaultGIFInputPixels = contract.DefaultGIFInputPixels
	// DefaultLocalStorageDir 是未配置 OSS 时默认的本地存储目录。
	DefaultLocalStorageDir = storage.DefaultLocalStorageDir
)

// ErrLibvipsUnavailable 表示当前构建未启用 libvips 或未启用 CGO，图片处理不可用。
var ErrLibvipsUnavailable = contract.ErrLibvipsUnavailable

// Options 配置图片校验、处理和公开资源 URL。
type Options = contract.Options

// OSSConfig 保存 OSSStorage 使用的凭据和端点配置。
type OSSConfig = contract.OSSConfig

// File 是上传和文章服务接受的内存多部分文件。
type File = contract.File

// Image 是返回给业务模块的处理后图片元数据。
type Image = contract.Image

// StoredObject 标识已成功写入对象存储的对象。
type StoredObject = contract.StoredObject

// ObjectStorage 保存并删除处理后的图片对象。
type ObjectStorage = contract.ObjectStorage

// ProcessOptions 控制一次图片处理操作。
type ProcessOptions = contract.ProcessOptions

// ProcessedImage 保存编码后的图片及存储所需元数据。
type ProcessedImage = contract.ProcessedImage

// ImageProcessor 校验、解码、缩放并编码一张图片。
type ImageProcessor = contract.ImageProcessor

// BatchUploadFailure 描述一个未保存的文件。
type BatchUploadFailure = contract.BatchUploadFailure

// BatchUploadResult 按输入顺序保存成功和失败文件。
type BatchUploadResult = contract.BatchUploadResult

// PublicImage 是不含内部存储键的公开上传响应。
type PublicImage = dto.PublicImage

// PublicBatchResult 是公开批量上传响应。
type PublicBatchResult = dto.PublicBatchResult

// AliOSSStorage 使用阿里云 OSS SDK 存储对象。
type AliOSSStorage = storage.AliOSSStorage

// MemoryStorage 为测试和无数据库开发在进程内存中保存上传对象。
type MemoryStorage = storage.MemoryStorage

// UnavailableStorage 在未配置对象存储时拒绝写入。
type UnavailableStorage = storage.UnavailableStorage

// LocalStorage 在本地文件系统根目录下保存处理后的对象。
type LocalStorage = storage.LocalStorage

// Service 校验、处理、保存并发布图片资源。
type Service struct {
	core    *service.Service
	parser  *transport.Parser
	storage contract.ObjectStorage
}

// NewService 使用显式存储和处理器依赖创建上传服务；处理器为 nil 时使用当前构建标签对应的默认处理器。
func NewService(options Options, objectStorage ObjectStorage, imageProcessor ImageProcessor) (*Service, error) {
	if imageProcessor == nil {
		imageProcessor = processor.New()
	}
	core, err := service.New(options, objectStorage, imageProcessor)
	if err != nil {
		return nil, err
	}
	normalized := core.Options()
	return &Service{
		core:    core,
		parser:  transport.NewParser(normalized.MemoryBudget, normalized.MaxFileSize, normalized.MaxFiles),
		storage: objectStorage,
	}, nil
}

// DefaultOptions 返回默认图片处理选项。
func DefaultOptions() Options { return service.DefaultOptions() }

// CleanFilename 移除路径部分、控制字符并截断过长文件名。
func CleanFilename(filename string) string { return contract.CleanFilename(filename) }

// GetMemoryBudget 返回单批处理保留的最大字节数。
func (s *Service) GetMemoryBudget() int64 { return s.core.GetMemoryBudget() }

// MaxFiles 返回单次请求接受的最大多部分文件数。
func (s *Service) MaxFiles() int { return s.core.MaxFiles() }

// UploadImage 处理并保存一张图片。
func (s *Service) UploadImage(ctx context.Context, file File, category, keyPrefix string, allowGIF bool) (Image, error) {
	return s.core.UploadImage(ctx, file, category, keyPrefix, allowGIF)
}

// ValidateBatch 在处理或存储任何图片之前校验全部输入。
func (s *Service) ValidateBatch(files []File) error { return s.core.ValidateBatch(files) }

// BatchUploadImages 处理全部输入，并按输入顺序保存成功文件。
func (s *Service) BatchUploadImages(ctx context.Context, files []File, category string) (BatchUploadResult, error) {
	return s.core.BatchUploadImages(ctx, files, category)
}

// DeleteObject 在元数据事务回滚后删除对象。
func (s *Service) DeleteObject(ctx context.Context, storageKey string) error {
	return s.core.DeleteObject(ctx, storageKey)
}

// PublicURL 将存储键转换为公开资源 URL。
func (s *Service) PublicURL(storageKey string) string { return s.core.PublicURL(storageKey) }

// ParseMultipart 将一个文件字段和白名单文本字段读入内存。
func (s *Service) ParseMultipart(c *gin.Context, field string, maxFiles int, allowedFields ...string) ([]File, map[string]string, error) {
	return s.parser.ParseMultipart(c, field, maxFiles, allowedFields...)
}

// ParseMultipartValues 读取多部分表单值，并保留重复文本字段供 DTO 校验。
func (s *Service) ParseMultipartValues(c *gin.Context, field string, maxFiles int, allowedFields ...string) ([]File, map[string][]string, error) {
	return s.parser.ParseMultipartValues(c, field, maxFiles, allowedFields...)
}

// ParseMultipartPartial 按配置的文件数和大小限制读取资源库批量上传。
func (s *Service) ParseMultipartPartial(c *gin.Context, field string, allowedFields ...string) ([]File, map[string]string, error) {
	return s.parser.ParseMultipartPartial(c, field, allowedFields...)
}

// ParseMultipartPartialValues 按配置限制读取资源库批量上传，并保留重复文本字段供 DTO 校验。
func (s *Service) ParseMultipartPartialValues(c *gin.Context, field string, allowedFields ...string) ([]File, map[string][]string, error) {
	return s.parser.ParseMultipartPartialValues(c, field, allowedFields...)
}

// MultipartBodyLimit 返回适用于已配置文件边界的中间件请求体限制。
func (s *Service) MultipartBodyLimit() int64 { return s.parser.MultipartBodyLimit() }

// LocalFileServer 在启用本地存储时返回本地文件处理器。
func (s *Service) LocalFileServer() http.Handler {
	if s == nil {
		return nil
	}
	local, ok := s.storage.(*storage.LocalStorage)
	if !ok {
		return nil
	}
	return local.FileServer()
}

// NewAliOSSStorage 创建 OSS 存储客户端，不发起网络请求。
func NewAliOSSStorage(cfg OSSConfig) (*AliOSSStorage, error) { return storage.NewAliOSSStorage(cfg) }

// NewMemoryStorage 创建空的对象存储。
func NewMemoryStorage() *MemoryStorage { return storage.NewMemoryStorage() }

// NewLocalStorage 创建以 dir 为根目录的本地对象存储。
func NewLocalStorage(dir string) (*LocalStorage, error) { return storage.NewLocalStorage(dir) }

// ShutdownLibvips 在启用 libvips 且启动无错误时释放运行时；未启用 libvips 或 CGO 时为空操作。
func ShutdownLibvips() { processor.ShutdownLibvips() }

// RegisterRoutes 注册两个管理员上传端点。
func RegisterRoutes(router gin.IRouter, svc *Service, guard middleware.Guard) {
	transport.RegisterRoutes(router, svc, guard)
}
