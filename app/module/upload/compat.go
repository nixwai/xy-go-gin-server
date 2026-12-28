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
	DefaultCategory        = contract.DefaultCategory
	DefaultQuality         = contract.DefaultQuality
	DefaultMaxWidth        = contract.DefaultMaxWidth
	DefaultMaxHeight       = contract.DefaultMaxHeight
	DefaultMaxFileSize     = contract.DefaultMaxFileSize
	DefaultMaxFiles        = contract.DefaultMaxFiles
	DefaultMemoryBudget    = contract.DefaultMemoryBudget
	DefaultConcurrency     = contract.DefaultConcurrency
	DefaultGIFInputPixels  = contract.DefaultGIFInputPixels
	DefaultLocalStorageDir = storage.DefaultLocalStorageDir
)

// ErrLibvipsUnavailable indicates that image processing requires the libvips build.
var ErrLibvipsUnavailable = contract.ErrLibvipsUnavailable

// Options configures image validation, processing, and public resource URLs.
type Options = contract.Options

// OSSConfig contains the credentials and endpoint settings used by OSSStorage.
type OSSConfig = contract.OSSConfig

// File is an in-memory multipart file accepted by upload and article services.
type File = contract.File

// Image is the processed image metadata returned to business modules.
type Image = contract.Image

// StoredObject identifies an object successfully written to object storage.
type StoredObject = contract.StoredObject

// ObjectStorage stores and removes processed image objects.
type ObjectStorage = contract.ObjectStorage

// ProcessOptions controls one image processing operation.
type ProcessOptions = contract.ProcessOptions

// ProcessedImage contains the encoded image and the metadata required for storage.
type ProcessedImage = contract.ProcessedImage

// ImageProcessor validates, decodes, resizes, and encodes one image.
type ImageProcessor = contract.ImageProcessor

// BatchUploadFailure describes a file that was not stored.
type BatchUploadFailure = contract.BatchUploadFailure

// BatchUploadResult preserves input order for successful and failed files.
type BatchUploadResult = contract.BatchUploadResult

// PublicImage is the public upload response without an internal storage key.
type PublicImage = dto.PublicImage

// PublicBatchResult is the public batch upload response.
type PublicBatchResult = dto.PublicBatchResult

// AliOSSStorage stores objects through the official Alibaba Cloud OSS SDK.
type AliOSSStorage = storage.AliOSSStorage

// MemoryStorage stores uploaded objects in process memory for tests and DB-disabled development.
type MemoryStorage = storage.MemoryStorage

// UnavailableStorage rejects writes when object storage is not configured.
type UnavailableStorage = storage.UnavailableStorage

// LocalStorage stores processed objects under a local filesystem root.
type LocalStorage = storage.LocalStorage

// Service validates, processes, stores, and publishes image resources.
type Service struct {
	core    *service.Service
	parser  *transport.Parser
	storage contract.ObjectStorage
}

// NewService constructs an upload service with explicit storage and processing dependencies.
// A nil processor selects the build-tagged default adapter at the module boundary.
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

// DefaultOptions returns the NestJS-compatible image defaults.
func DefaultOptions() Options { return service.DefaultOptions() }

// CleanFilename removes path components, control characters, and excessive length.
func CleanFilename(filename string) string { return contract.CleanFilename(filename) }

// GetMemoryBudget returns the maximum processed bytes retained for one batch.
func (s *Service) GetMemoryBudget() int64 { return s.core.GetMemoryBudget() }

// MaxFiles returns the maximum number of multipart files accepted by one request.
func (s *Service) MaxFiles() int { return s.core.MaxFiles() }

// UploadImage processes and stores one image.
func (s *Service) UploadImage(ctx context.Context, file File, category, keyPrefix string, allowGIF bool) (Image, error) {
	return s.core.UploadImage(ctx, file, category, keyPrefix, allowGIF)
}

// ValidateBatch validates every input before any image is processed or stored.
func (s *Service) ValidateBatch(files []File) error { return s.core.ValidateBatch(files) }

// BatchUploadImages processes all inputs and stores successful files in input order.
func (s *Service) BatchUploadImages(ctx context.Context, files []File, category string) (BatchUploadResult, error) {
	return s.core.BatchUploadImages(ctx, files, category)
}

// DeleteObject removes an object after a metadata transaction rolls back.
func (s *Service) DeleteObject(ctx context.Context, storageKey string) error {
	return s.core.DeleteObject(ctx, storageKey)
}

// PublicURL converts a storage key into a public resource URL.
func (s *Service) PublicURL(storageKey string) string { return s.core.PublicURL(storageKey) }

// ParseMultipart reads one file field and whitelisted text fields into memory.
func (s *Service) ParseMultipart(c *gin.Context, field string, maxFiles int, allowedFields ...string) ([]File, map[string]string, error) {
	return s.parser.ParseMultipart(c, field, maxFiles, allowedFields...)
}

// ParseMultipartValues reads multipart values while preserving duplicate text fields for DTO validation.
func (s *Service) ParseMultipartValues(c *gin.Context, field string, maxFiles int, allowedFields ...string) ([]File, map[string][]string, error) {
	return s.parser.ParseMultipartValues(c, field, maxFiles, allowedFields...)
}

// ParseMultipartPartial reads an asset batch using the configured file-count and size limits.
func (s *Service) ParseMultipartPartial(c *gin.Context, field string, allowedFields ...string) ([]File, map[string]string, error) {
	return s.parser.ParseMultipartPartial(c, field, allowedFields...)
}

// ParseMultipartPartialValues reads an asset batch while preserving duplicate text fields for DTO validation.
func (s *Service) ParseMultipartPartialValues(c *gin.Context, field string, allowedFields ...string) ([]File, map[string][]string, error) {
	return s.parser.ParseMultipartPartialValues(c, field, allowedFields...)
}

// MultipartBodyLimit returns a middleware limit suitable for the configured file boundary.
func (s *Service) MultipartBodyLimit() int64 { return s.parser.MultipartBodyLimit() }

// LocalFileServer returns a local file handler when local storage is active.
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

// NewAliOSSStorage constructs an OSS storage client without making a network request.
func NewAliOSSStorage(cfg OSSConfig) (*AliOSSStorage, error) { return storage.NewAliOSSStorage(cfg) }

// NewMemoryStorage creates an empty object store.
func NewMemoryStorage() *MemoryStorage { return storage.NewMemoryStorage() }

// NewLocalStorage creates a local object store rooted at dir.
func NewLocalStorage(dir string) (*LocalStorage, error) { return storage.NewLocalStorage(dir) }

// ShutdownLibvips releases the optional image processor runtime.
func ShutdownLibvips() { processor.ShutdownLibvips() }

// RegisterRoutes registers the two administrator upload endpoints.
func RegisterRoutes(router gin.IRouter, svc *Service, guard middleware.Guard) {
	transport.RegisterRoutes(router, svc, guard)
}
