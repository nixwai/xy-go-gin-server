package asset

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/asset/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/asset/dto"
	"github.com/nixwai/xy-go-gin-server/app/module/asset/repository"
	assetservice "github.com/nixwai/xy-go-gin-server/app/module/asset/service"
	"github.com/nixwai/xy-go-gin-server/app/module/asset/transport"
	"github.com/nixwai/xy-go-gin-server/app/module/upload"
	"gorm.io/gorm"
)

const (
	PermissionFolderRead   = contract.PermissionFolderRead
	PermissionFolderAll    = contract.PermissionFolderAll
	PermissionFolderCreate = contract.PermissionFolderCreate
	PermissionFolderUpdate = contract.PermissionFolderUpdate
	PermissionFolderDelete = contract.PermissionFolderDelete
	PermissionImageRead    = contract.PermissionImageRead
	PermissionImageUpload  = contract.PermissionImageUpload
	PermissionImageUpdate  = contract.PermissionImageUpdate
	PermissionImageDelete  = contract.PermissionImageDelete
	PermissionImageMove    = contract.PermissionImageMove
)

// AdminConsumer exposes only administrator reads needed by asset ownership views.
type AdminConsumer = contract.AdminConsumer

// Authorization checks administrator permissions for asset data scopes.
type Authorization = contract.Authorization

// FolderStore persists active and soft-deleted asset folders.
type FolderStore = contract.FolderStore

// ImageStore persists active and soft-deleted asset images.
type ImageStore = contract.ImageStore

// Dependencies contains the legacy concrete upload entry and the narrow cross-module ports used by asset workflows.
type Dependencies struct {
	Folders       FolderStore
	Images        ImageStore
	Admins        AdminConsumer
	Authorization Authorization
	Uploads       *upload.Service
}

// Service manages folder trees, image metadata, and image object compensation.
type Service = assetservice.Service

// Handler exposes asset folder and image HTTP endpoints.
type Handler = transport.Handler

// CreateFolderRequest creates a folder.
type CreateFolderRequest = dto.CreateFolderRequest

// FolderRequest is retained as an alias for create callers.
type FolderRequest = dto.FolderRequest

// UpdateFolderRequest renames a folder.
type UpdateFolderRequest = dto.UpdateFolderRequest

// IDRequest identifies one asset resource.
type IDRequest = dto.IDRequest

// ImageMoveRequest moves one image to another folder.
type ImageMoveRequest = dto.ImageMoveRequest

// ImageUpdateRequest renames one image.
type ImageUpdateRequest = dto.ImageUpdateRequest

// ImageUploadRequest carries the target folder form field.
type ImageUploadRequest = dto.ImageUploadRequest

// ImageListQuery describes direct-folder pagination.
type ImageListQuery = dto.ImageListQuery

// ImageSearchQuery describes recursive image search scope.
type ImageSearchQuery = dto.ImageSearchQuery

// ImageSoftDeleteRequest identifies an asset image for soft deletion.
type ImageSoftDeleteRequest = dto.ImageSoftDeleteRequest

// FolderResponse is the public folder representation.
type FolderResponse = dto.FolderResponse

// OwnerResponse identifies one tree root account.
type OwnerResponse = dto.OwnerResponse

// FolderTreeNode is a flat folder node with ownership snapshots and children.
type FolderTreeNode = dto.FolderTreeNode

// FolderOwnerTree groups folders under one owner account.
type FolderOwnerTree = dto.FolderOwnerTree

// FolderTreeResponse is the public asset folder tree.
type FolderTreeResponse = dto.FolderTreeResponse

// ImageResponse is the public asset image representation.
type ImageResponse = dto.ImageResponse

// ImagePage is the public paginated image result.
type ImagePage = dto.ImagePage

// ImageUploadFailure describes one failed asset file.
type ImageUploadFailure = dto.ImageUploadFailure

// ImageUploadResult is the public asset batch result.
type ImageUploadResult = dto.ImageUploadResult

// GormFolderStore persists asset folders with GORM.
type GormFolderStore = repository.GormFolderStore

// GormImageStore persists asset images with GORM.
type GormImageStore = repository.GormImageStore

// NewGormFolderStore constructs a folder store.
func NewGormFolderStore(db *gorm.DB) *GormFolderStore { return repository.NewGormFolderStore(db) }

// NewGormImageStore constructs an image store.
func NewGormImageStore(db *gorm.DB) *GormImageStore { return repository.NewGormImageStore(db) }

// NewService constructs the asset service from the legacy concrete upload entry and narrow persistence/consumer ports.
func NewService(dependencies Dependencies) *Service {
	var uploader contract.Uploader
	if dependencies.Uploads != nil {
		uploader = dependencies.Uploads
	}
	return assetservice.NewService(assetservice.Dependencies{
		Folders:       dependencies.Folders,
		Images:        dependencies.Images,
		Admins:        dependencies.Admins,
		Authorization: dependencies.Authorization,
		Uploads:       uploader,
	})
}

// NewHandler constructs an asset handler and uses the upload service as its multipart boundary when available.
func NewHandler(svc *Service) *Handler {
	var parser transport.MultipartParser
	if svc != nil {
		uploader := svc.Uploads()
		if uploader != nil {
			if candidate, ok := uploader.(transport.MultipartParser); ok {
				parser = candidate
			}
		}
	}
	return transport.NewHandler(svc, parser)
}

// RegisterRoutes registers the eleven asset endpoints under /asset.
func RegisterRoutes(rg *gin.RouterGroup, handler *Handler, guard middleware.Guard) {
	transport.RegisterRoutes(rg, handler, guard)
}
