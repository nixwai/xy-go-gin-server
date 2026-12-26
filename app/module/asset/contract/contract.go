package contract

import (
	"context"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	uploadcontract "github.com/nixwai/xy-go-gin-server/app/module/upload/contract"
)

const (
	PermissionFolderRead   = "asset.folder.read"
	PermissionFolderAll    = "asset.folder.all"
	PermissionFolderCreate = "asset.folder.create"
	PermissionFolderUpdate = "asset.folder.update"
	PermissionFolderDelete = "asset.folder.delete"
	PermissionImageRead    = "asset.image.read"
	PermissionImageUpload  = "asset.image.upload"
	PermissionImageUpdate  = "asset.image.update"
	PermissionImageDelete  = "asset.image.delete"
	PermissionImageMove    = "asset.image.move"
)

// AdminConsumer exposes only administrator reads needed by asset ownership views.
type AdminConsumer interface {
	FindByID(context.Context, string) (*model.Admin, error)
	ListActive(context.Context) ([]model.Admin, error)
}

// Authorization checks administrator permissions for asset data scopes.
type Authorization interface {
	HasPermission(context.Context, string, string) (bool, error)
}

// FolderStore persists active and soft-deleted asset folders.
type FolderStore interface {
	List(context.Context, *uint64) ([]model.AssetFolder, error)
	FindByID(context.Context, uint64) (*model.AssetFolder, error)
	FindByName(context.Context, uint64, *uint64, string, *uint64) (*model.AssetFolder, error)
	ListChildren(context.Context, uint64) ([]model.AssetFolder, error)
	Create(context.Context, *model.AssetFolder) error
	UpdateName(context.Context, uint64, string) error
	SoftDelete(context.Context, uint64, time.Time) error
}

// ImageStore persists active and soft-deleted asset images.
type ImageStore interface {
	List(context.Context, uint64, int, int) ([]model.AssetImage, int64, error)
	Search(context.Context, []uint64, string, int, int) ([]model.AssetImage, int64, error)
	FindByID(context.Context, uint64) (*model.AssetImage, error)
	FindByName(context.Context, uint64, string, *uint64) (*model.AssetImage, error)
	Create(context.Context, *model.AssetImage) error
	UpdateName(context.Context, uint64, string) error
	SoftDelete(context.Context, uint64, time.Time) error
	Move(context.Context, uint64, uint64, uint64) error
	SoftDeleteByFolderID(context.Context, uint64, time.Time) error
}

// Uploader is the narrow upload capability consumed by asset image workflows.
type Uploader interface {
	UploadImage(context.Context, uploadcontract.File, string, string, bool) (uploadcontract.Image, error)
	DeleteObject(context.Context, string) error
	PublicURL(string) string
	GetMemoryBudget() int64
}
