package dto

import (
	"strings"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
	uploadcontract "github.com/nixwai/xy-go-gin-server/app/module/upload/contract"
)

// CreateFolderRequest 创建文件夹。
type CreateFolderRequest struct {
	Name     string  `json:"name"`
	OwnerID  *string `json:"ownerId"`
	ParentID *string `json:"parentId"`
}

// FolderRequest 描述创建资源文件夹请求的名称、父文件夹 ID 与所有者 ID。
type FolderRequest = CreateFolderRequest

// Validate 检查文件夹创建输入。
func (r CreateFolderRequest) Validate() error {
	if ginext.StringLength(r.Name) > 128 {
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

// UpdateFolderRequest 重命名文件夹。
type UpdateFolderRequest struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Validate 检查文件夹更新输入。
func (r UpdateFolderRequest) Validate() error {
	if _, err := parseID(r.ID); err != nil {
		return err
	}
	if ginext.StringLength(r.Name) > 128 {
		return badRequest("文件夹名称长度必须为 1 到 128 个字符")
	}
	return nil
}

// IDRequest 标识一个资源库对象。
type IDRequest struct {
	ID string `json:"id"`
}

// Validate 检查资源库对象标识。
func (r IDRequest) Validate() error {
	_, err := parseID(r.ID)
	return err
}

// ImageMoveRequest 将图片移动到另一个文件夹。
type ImageMoveRequest struct {
	ID       string `json:"id"`
	FolderID string `json:"folderId"`
}

// Validate 检查图片移动输入。
func (r ImageMoveRequest) Validate() error {
	if _, err := parseID(r.ID); err != nil {
		return err
	}
	_, err := parseID(r.FolderID)
	return err
}

// ImageUpdateRequest 重命名图片。
type ImageUpdateRequest struct {
	ID           string `json:"id"`
	OriginalName string `json:"originalName"`
}

// Validate 检查图片重命名输入。
func (r ImageUpdateRequest) Validate() error {
	if _, err := parseID(r.ID); err != nil {
		return err
	}
	if ginext.StringLength(r.OriginalName) > 255 {
		return badRequest("图片名称长度不能超过255个字符")
	}
	return nil
}

// ImageUploadRequest 携带上传目标文件夹表单字段。
type ImageUploadRequest struct {
	FolderID string `form:"folderId" json:"folderId"`
}

// ImageListQuery 描述直属文件夹图片分页查询。
type ImageListQuery struct {
	FolderID string `form:"folderId" query:"nonempty"`
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
}

// Validate 检查直属文件夹图片列表输入。
func (q ImageListQuery) Validate() error {
	_, err := parseID(q.FolderID)
	return err
}

// ImageSearchQuery 描述递归图片搜索范围。
type ImageSearchQuery struct {
	Keyword  string `form:"keyword"`
	FolderID string `form:"folderId" query:"nonempty"`
	OwnerID  string `form:"ownerId" query:"nonempty"`
	All      bool   `form:"all"`
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
}

// Validate 检查图片搜索输入。
func (q ImageSearchQuery) Validate() error {
	keyword := strings.TrimSpace(q.Keyword)
	if ginext.StringLength(q.Keyword) > 64 {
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

// FolderResponse 是公开文件夹表示。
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

// OwnerResponse 标识一个文件夹树根账号。
type OwnerResponse struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

// FolderTreeNode 是带归属快照和子节点的扁平文件夹节点。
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

// FolderOwnerTree 按所有者账号组织文件夹。
type FolderOwnerTree struct {
	Owner    OwnerResponse    `json:"owner"`
	Children []FolderTreeNode `json:"children"`
}

// FolderTreeResponse 是公开资源文件夹树。
type FolderTreeResponse struct {
	Owners []FolderOwnerTree `json:"owners"`
}

// ImageResponse 是公开资源图片表示。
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

// ImagePage 是公开图片分页结果。
type ImagePage struct {
	Items           []ImageResponse `json:"items"`
	Total           int64           `json:"total"`
	Page            int             `json:"page"`
	PageSize        int             `json:"pageSize"`
	TotalPages      int             `json:"totalPages"`
	HasNextPage     bool            `json:"hasNextPage"`
	HasPreviousPage bool            `json:"hasPreviousPage"`
}

// ImageUploadFailure 描述一个未能保存的资源文件。
type ImageUploadFailure = uploadcontract.BatchUploadFailure

// ImageUploadResult 是公开资源批量上传结果。
type ImageUploadResult struct {
	Success      []ImageResponse      `json:"success"`
	Failed       []ImageUploadFailure `json:"failed"`
	TotalCount   int                  `json:"totalCount"`
	SuccessCount int                  `json:"successCount"`
}
