package contract

import (
	"context"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	uploadcontract "github.com/nixwai/xy-go-gin-server/app/module/upload/contract"
)

const (
	// PermissionFolderRead 是资源文件夹读取权限编码。
	PermissionFolderRead = "asset.folder.read"
	// PermissionFolderAll 是资源文件夹全局访问权限编码。
	PermissionFolderAll = "asset.folder.all"
	// PermissionFolderCreate 是资源文件夹创建权限编码。
	PermissionFolderCreate = "asset.folder.create"
	// PermissionFolderUpdate 是资源文件夹更新权限编码。
	PermissionFolderUpdate = "asset.folder.update"
	// PermissionFolderDelete 是资源文件夹删除权限编码。
	PermissionFolderDelete = "asset.folder.delete"
	// PermissionImageRead 是资源图片读取权限编码。
	PermissionImageRead = "asset.image.read"
	// PermissionImageUpload 是资源图片上传权限编码。
	PermissionImageUpload = "asset.image.upload"
	// PermissionImageUpdate 是资源图片更新权限编码。
	PermissionImageUpdate = "asset.image.update"
	// PermissionImageDelete 是资源图片删除权限编码。
	PermissionImageDelete = "asset.image.delete"
	// PermissionImageMove 是资源图片移动权限编码。
	PermissionImageMove = "asset.image.move"
)

// AdminConsumer 提供资源库归属视图所需的管理员查询。
type AdminConsumer interface {
	// FindByID 按 ID 查询管理员；不存在时返回 nil。
	FindByID(context.Context, string) (*model.Admin, error)
	// ListActive 返回启用管理员列表。
	ListActive(context.Context) ([]model.Admin, error)
}

// Authorization 检查管理员对资源库数据范围的权限。
type Authorization interface {
	// HasPermission 判断管理员是否拥有指定权限编码。
	HasPermission(context.Context, string, string) (bool, error)
}

// FolderStore 持久化有效和已软删除的资源文件夹。
type FolderStore interface {
	// List 返回有效文件夹；ownerID 为 nil 时返回全部所有者。
	List(context.Context, *uint64) ([]model.AssetFolder, error)
	// FindByID 返回有效文件夹；不存在时返回 nil。
	FindByID(context.Context, uint64) (*model.AssetFolder, error)
	// FindByName 按所有者、父级与名称查找有效文件夹，可排除指定 ID。
	FindByName(context.Context, uint64, *uint64, string, *uint64) (*model.AssetFolder, error)
	// ListChildren 返回指定父文件夹的有效直接子文件夹。
	ListChildren(context.Context, uint64) ([]model.AssetFolder, error)
	// Create 插入文件夹。
	Create(context.Context, *model.AssetFolder) error
	// UpdateName 修改有效文件夹名称。
	UpdateName(context.Context, uint64, string) error
	// SoftDelete 将文件夹标记为指定时间已删除。
	SoftDelete(context.Context, uint64, time.Time) error
}

// ImageStore 持久化有效和已软删除的资源图片。
type ImageStore interface {
	// List 按文件夹分页返回直属有效图片及总数。
	List(context.Context, uint64, int, int) ([]model.AssetImage, int64, error)
	// Search 在指定文件夹 ID 集合中按名称搜索有效图片并返回分页总数。
	Search(context.Context, []uint64, string, int, int) ([]model.AssetImage, int64, error)
	// FindByID 返回有效图片；不存在时返回 nil。
	FindByID(context.Context, uint64) (*model.AssetImage, error)
	// FindByName 按文件夹、原文件名和可选排除 ID 查找有效图片。
	FindByName(context.Context, uint64, string, *uint64) (*model.AssetImage, error)
	// Create 插入图片元数据。
	Create(context.Context, *model.AssetImage) error
	// UpdateName 修改有效图片名称。
	UpdateName(context.Context, uint64, string) error
	// SoftDelete 将图片标记为指定时间已删除。
	SoftDelete(context.Context, uint64, time.Time) error
	// Move 将图片移动到目标文件夹和新所有者。
	Move(context.Context, uint64, uint64, uint64) error
	// SoftDeleteByFolderID 将指定文件夹的直属有效图片标记为已删除。
	SoftDeleteByFolderID(context.Context, uint64, time.Time) error
}

// Uploader 提供资源图片流程所需的上传能力。
type Uploader interface {
	// UploadImage 处理并存储一张资源库图片。
	UploadImage(context.Context, uploadcontract.File, string, string, bool) (uploadcontract.Image, error)
	// DeleteObject 删除对象存储中的对象。
	DeleteObject(context.Context, string) error
	// PublicURL 返回存储键对应的公开 URL。
	PublicURL(string) string
	// GetMemoryBudget 返回单批允许占用的最大处理字节数。
	GetMemoryBudget() int64
}
