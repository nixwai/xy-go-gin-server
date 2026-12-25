package asset

import (
	"context"
	"strings"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/upload"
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

// CreateFolderRequest creates a folder.
type CreateFolderRequest struct {
	Name     string  `json:"name"`
	OwnerID  *string `json:"ownerId"`
	ParentID *string `json:"parentId"`
}

// FolderRequest is retained as an alias for create callers.
type FolderRequest = CreateFolderRequest

// Validate checks folder creation input.
func (r CreateFolderRequest) Validate() error {
	if len([]rune(r.Name)) > 128 || strings.TrimSpace(r.Name) == "" {
		return badRequest("文件夹名称长度必须为 1 到 128 个字符")
	}
	if r.OwnerID != nil {
		if _, err := parseID(*r.OwnerID); err != nil {
			return badRequest("拥有者 ID 必须为正整数字符串")
		}
	}
	if r.ParentID != nil {
		if _, err := parseID(*r.ParentID); err != nil {
			return badRequest("父文件夹 ID 必须为正整数字符串")
		}
	}
	return nil
}

// UpdateFolderRequest renames a folder.
type UpdateFolderRequest struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Validate checks folder update input.
func (r UpdateFolderRequest) Validate() error {
	if _, err := parseID(r.ID); err != nil {
		return err
	}
	if len([]rune(r.Name)) > 128 || strings.TrimSpace(r.Name) == "" {
		return badRequest("文件夹名称长度必须为 1 到 128 个字符")
	}
	return nil
}

// IDRequest identifies one asset resource.
type IDRequest struct {
	ID string `json:"id"`
}

// Validate checks an asset resource identifier.
func (r IDRequest) Validate() error {
	_, err := parseID(r.ID)
	return err
}

// ImageMoveRequest moves one image to another folder.
type ImageMoveRequest struct {
	ID       string `json:"id"`
	FolderID string `json:"folderId"`
}

// Validate checks image move input.
func (r ImageMoveRequest) Validate() error {
	if _, err := parseID(r.ID); err != nil {
		return err
	}
	_, err := parseID(r.FolderID)
	return err
}

// ImageUpdateRequest renames one image.
type ImageUpdateRequest struct {
	ID           string `json:"id"`
	OriginalName string `json:"originalName"`
}

// Validate checks image rename input.
func (r ImageUpdateRequest) Validate() error {
	if _, err := parseID(r.ID); err != nil {
		return err
	}
	if len([]rune(r.OriginalName)) > 255 {
		return badRequest("图片名称长度不能超过255个字符")
	}
	if strings.TrimSpace(r.OriginalName) == "" {
		return badRequest("请输入图片名称")
	}
	return nil
}

// ImageUploadRequest carries the target folder form field.
type ImageUploadRequest struct {
	FolderID string `form:"folderId" json:"folderId"`
}

// ImageListQuery describes direct-folder pagination.
type ImageListQuery struct {
	FolderID string `form:"folderId" query:"nonempty"`
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
}

// Validate checks direct-folder image list input.
func (q ImageListQuery) Validate() error {
	_, err := parseID(q.FolderID)
	return err
}

// ImageSearchQuery describes recursive image search scope.
type ImageSearchQuery struct {
	Keyword  string `form:"keyword"`
	FolderID string `form:"folderId" query:"nonempty"`
	OwnerID  string `form:"ownerId" query:"nonempty"`
	All      bool   `form:"all"`
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
}

// Validate checks image search input.
func (q ImageSearchQuery) Validate() error {
	keyword := strings.TrimSpace(q.Keyword)
	if len([]rune(q.Keyword)) > 64 {
		return badRequest("关键词长度不能超过64个字符")
	}
	if keyword == "" {
		return badRequest("请输入搜索关键词")
	}
	if q.FolderID != "" {
		if _, err := parseID(q.FolderID); err != nil {
			return err
		}
	}
	if q.OwnerID != "" {
		if _, err := parseID(q.OwnerID); err != nil {
			return err
		}
	}
	return nil
}

// FolderResponse is the public folder representation.
type FolderResponse struct {
	ID              string  `json:"id"`
	ParentID        *string `json:"parentId"`
	Name            string  `json:"name"`
	OwnerID         string  `json:"ownerId"`
	CreatorID       string  `json:"creatorId"`
	OwnerUsername   string  `json:"ownerUsername"`
	CreatorUsername string  `json:"creatorUsername"`
	CreatedAt       string  `json:"createdAt"`
	UpdatedAt       string  `json:"updatedAt"`
}

// OwnerResponse identifies one tree root account.
type OwnerResponse struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

// FolderTreeNode is a flat folder node with ownership snapshots and children.
type FolderTreeNode struct {
	ID        string           `json:"id"`
	ParentID  *string          `json:"parentId"`
	Name      string           `json:"name"`
	OwnerID   string           `json:"ownerId"`
	CreatorID string           `json:"creatorId"`
	CreatedAt string           `json:"createdAt"`
	UpdatedAt string           `json:"updatedAt"`
	Owner     OwnerResponse    `json:"owner"`
	Creator   OwnerResponse    `json:"creator"`
	Children  []FolderTreeNode `json:"children"`
}

// FolderOwnerTree groups folders under one owner account.
type FolderOwnerTree struct {
	Owner    OwnerResponse    `json:"owner"`
	Children []FolderTreeNode `json:"children"`
}

// FolderTreeResponse is the public asset folder tree.
type FolderTreeResponse struct {
	Owners []FolderOwnerTree `json:"owners"`
}

// ImageResponse is the public asset image representation.
type ImageResponse struct {
	ID           string `json:"id"`
	FolderID     string `json:"folderId"`
	OwnerID      string `json:"ownerId"`
	CreatorID    string `json:"creatorId"`
	OriginalName string `json:"originalName"`
	URL          string `json:"url"`
	MIMEType     string `json:"mimeType"`
	Size         int64  `json:"size"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
}

// ImagePage is the public paginated image result.
type ImagePage struct {
	Items           []ImageResponse `json:"items"`
	Total           int64           `json:"total"`
	Page            int             `json:"page"`
	PageSize        int             `json:"pageSize"`
	TotalPages      int             `json:"totalPages"`
	HasNextPage     bool            `json:"hasNextPage"`
	HasPreviousPage bool            `json:"hasPreviousPage"`
}

// ImageUploadFailure describes one failed asset file.
type ImageUploadFailure = upload.BatchUploadFailure

// ImageUploadResult is the public asset batch result.
type ImageUploadResult struct {
	Success      []ImageResponse      `json:"success"`
	Failed       []ImageUploadFailure `json:"failed"`
	TotalCount   int                  `json:"totalCount"`
	SuccessCount int                  `json:"successCount"`
}
