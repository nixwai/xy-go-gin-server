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
	// PermissionFolderRead 是资源文件夹读取权限编码。
	PermissionFolderRead = contract.PermissionFolderRead
	// PermissionFolderAll 是资源文件夹全局访问权限编码。
	PermissionFolderAll = contract.PermissionFolderAll
	// PermissionFolderCreate 是资源文件夹创建权限编码。
	PermissionFolderCreate = contract.PermissionFolderCreate
	// PermissionFolderUpdate 是资源文件夹更新权限编码。
	PermissionFolderUpdate = contract.PermissionFolderUpdate
	// PermissionFolderDelete 是资源文件夹删除权限编码。
	PermissionFolderDelete = contract.PermissionFolderDelete
	// PermissionImageRead 是资源图片读取权限编码。
	PermissionImageRead = contract.PermissionImageRead
	// PermissionImageUpload 是资源图片上传权限编码。
	PermissionImageUpload = contract.PermissionImageUpload
	// PermissionImageUpdate 是资源图片更新权限编码。
	PermissionImageUpdate = contract.PermissionImageUpdate
	// PermissionImageDelete 是资源图片删除权限编码。
	PermissionImageDelete = contract.PermissionImageDelete
	// PermissionImageMove 是资源图片移动权限编码。
	PermissionImageMove = contract.PermissionImageMove
)

// AdminConsumer 提供资源库归属视图所需的管理员查询。
type AdminConsumer = contract.AdminConsumer

// Authorization 检查管理员对资源库数据范围的权限。
type Authorization = contract.Authorization

// FolderStore 持久化有效和已软删除的资源文件夹。
type FolderStore = contract.FolderStore

// ImageStore 持久化有效和已软删除的资源图片。
type ImageStore = contract.ImageStore

// Dependencies 保存资源库服务所需的文件夹、图片、管理员、权限和上传能力。
type Dependencies struct {
	Folders       FolderStore
	Images        ImageStore
	Admins        AdminConsumer
	Authorization Authorization
	Uploads       *upload.Service
}

// Service 管理文件夹树、图片元数据及对象存储补偿。
type Service = assetservice.Service

// Handler 暴露资源库文件夹和图片 HTTP 端点。
type Handler = transport.Handler

// CreateFolderRequest 创建文件夹。
type CreateFolderRequest = dto.CreateFolderRequest

// FolderRequest 描述创建资源文件夹请求的名称、父文件夹 ID 与所有者 ID。
type FolderRequest = dto.FolderRequest

// UpdateFolderRequest 重命名文件夹。
type UpdateFolderRequest = dto.UpdateFolderRequest

// IDRequest 标识一个资源库对象。
type IDRequest = dto.IDRequest

// ImageMoveRequest 将图片移动到另一个文件夹。
type ImageMoveRequest = dto.ImageMoveRequest

// ImageUpdateRequest 重命名图片。
type ImageUpdateRequest = dto.ImageUpdateRequest

// ImageUploadRequest 携带上传目标文件夹表单字段。
type ImageUploadRequest = dto.ImageUploadRequest

// ImageListQuery 描述直属文件夹图片分页查询。
type ImageListQuery = dto.ImageListQuery

// ImageSearchQuery 描述递归图片搜索范围。
type ImageSearchQuery = dto.ImageSearchQuery

// ImageSoftDeleteRequest 标识要软删除的资源图片。
type ImageSoftDeleteRequest = dto.ImageSoftDeleteRequest

// FolderResponse 是公开文件夹表示。
type FolderResponse = dto.FolderResponse

// OwnerResponse 标识一个文件夹树根账号。
type OwnerResponse = dto.OwnerResponse

// FolderTreeNode 是带归属快照和子节点的扁平文件夹节点。
type FolderTreeNode = dto.FolderTreeNode

// FolderOwnerTree 按所有者账号组织文件夹。
type FolderOwnerTree = dto.FolderOwnerTree

// FolderTreeResponse 是公开资源文件夹树。
type FolderTreeResponse = dto.FolderTreeResponse

// ImageResponse 是公开资源图片表示。
type ImageResponse = dto.ImageResponse

// ImagePage 是公开图片分页结果。
type ImagePage = dto.ImagePage

// ImageUploadFailure 描述一个未能保存的资源文件。
type ImageUploadFailure = dto.ImageUploadFailure

// ImageUploadResult 是公开资源批量上传结果。
type ImageUploadResult = dto.ImageUploadResult

// GormFolderStore 使用 GORM 持久化资源文件夹。
type GormFolderStore = repository.GormFolderStore

// GormImageStore 使用 GORM 持久化资源图片。
type GormImageStore = repository.GormImageStore

// NewGormFolderStore 创建文件夹存储。
func NewGormFolderStore(db *gorm.DB) *GormFolderStore { return repository.NewGormFolderStore(db) }

// NewGormImageStore 创建图片存储。
func NewGormImageStore(db *gorm.DB) *GormImageStore { return repository.NewGormImageStore(db) }

// NewService 使用上传服务及持久化、管理员、权限依赖创建资源库服务。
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

// NewHandler 创建资源库处理器，并在上传服务支持时将其用作多部分表单解析器。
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

// RegisterRoutes 在 /asset 下注册十一个资源库端点。
func RegisterRoutes(rg *gin.RouterGroup, handler *Handler, guard middleware.Guard) {
	transport.RegisterRoutes(rg, handler, guard)
}
