package contract

import (
	"context"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/article/dto"
	uploadcontract "github.com/nixwai/xy-go-gin-server/app/module/upload/contract"
)

// CategoryPort 提供文章流程所需的分类查询与锁定能力。
type CategoryPort interface {
	// FindByID 按 ID 读取分类名称及存在标记；lock 为 true 时获取行锁。
	FindByID(context.Context, uint64, bool) (string, bool, error)
	// FindMany 批量返回分类 ID 到名称的映射。
	FindMany(context.Context, []uint64) (map[uint64]string, error)
	// LockForReference 锁定并返回用于文章引用的分类名称及存在标记。
	LockForReference(context.Context, uint64) (string, bool, error)
}

// AdminNameResolver 解析用于审计快照的管理员显示名。
type AdminNameResolver func(context.Context, string) (string, error)

// UploadFile 是文章图片流程使用的上传文件数据。
type UploadFile = uploadcontract.File

// UploadImage 是上传适配器返回的图片元数据。
type UploadImage = uploadcontract.Image

// Uploader 提供文章流程所需的图片上传与地址生成能力。
type Uploader interface {
	// UploadImage 处理并存储一张文章图片。
	UploadImage(context.Context, UploadFile, string, string, bool) (UploadImage, error)
	// PublicURL 将存储键转换为公开图片 URL。
	PublicURL(string) string
}

// CategoryOptionsFunc 返回分类选择器分页数据。
type CategoryOptionsFunc func(context.Context, dto.CategoryOptionsQuery) (any, error)

// Store 定义文章、版本、草稿与阅读计数的持久化能力。
type Store interface {
	// ListArticles 按筛选条件分页返回当前文章投影及总数。
	ListArticles(context.Context, dto.ArticleQuery) ([]model.Article, int64, error)
	// ListPublicArticles 分页返回已上线文章卡片。
	ListPublicArticles(context.Context, dto.PageQuery) ([]model.Article, int64, error)
	// ListVersions 分页返回文章的不可变版本记录及总数。
	ListVersions(context.Context, uint64, dto.PageQuery) ([]model.ArticleVersion, int64, error)
	// ListReviewVersions 按筛选条件分页返回待审核版本及总数。
	ListReviewVersions(context.Context, dto.ReviewQuery) ([]model.ArticleVersion, int64, error)
	// ListDrafts 按所有者筛选分页返回私有草稿及总数。
	ListDrafts(context.Context, uint64, dto.DraftQuery) ([]model.ArticleDraft, int64, error)
	// HasCategoryReferences 检查文章、草稿或待审核版本是否引用分类。
	HasCategoryReferences(context.Context, uint64) (bool, error)
	// FindArticle 读取文章；lock 为 true 时获取行锁，不存在时返回 nil。
	FindArticle(context.Context, uint64, bool) (*model.Article, error)
	// CreateArticle 插入文章投影。
	CreateArticle(context.Context, *model.Article) error
	// UpdateArticle 更新文章投影的指定字段。
	UpdateArticle(context.Context, uint64, map[string]any) error
	// IncrementReadCount 增加已上线文章的阅读计数，并报告是否更新成功。
	IncrementReadCount(context.Context, uint64) (bool, error)
	// FindVersion 读取属于指定文章的版本；不存在时返回 nil。
	FindVersion(context.Context, uint64, uint64) (*model.ArticleVersion, error)
	// FindVersionByID 按版本 ID 读取版本；lock 为 true 时获取行锁。
	FindVersionByID(context.Context, uint64, bool) (*model.ArticleVersion, error)
	// FindVersionByDraft 按来源草稿和提交人查找版本。
	FindVersionByDraft(context.Context, uint64, uint64) (*model.ArticleVersion, error)
	// HasPendingVersion 判断文章是否存在待审核版本。
	HasPendingVersion(context.Context, uint64) (bool, error)
	// NextVersion 返回文章内下一个可用版本号。
	NextVersion(context.Context, uint64) (int, error)
	// CreateVersion 插入不可变版本快照。
	CreateVersion(context.Context, *model.ArticleVersion) error
	// UpdateVersion 更新版本审核状态字段。
	UpdateVersion(context.Context, uint64, map[string]any) error
	// FindDraft 读取指定管理员拥有的草稿；lock 为 true 时获取行锁。
	FindDraft(context.Context, uint64, uint64, bool) (*model.ArticleDraft, error)
	// FindArticleDraft 按文章和所有者查找草稿。
	FindArticleDraft(context.Context, uint64, uint64) (*model.ArticleDraft, error)
	// FindBlankNewDraft 查找可复用的空白新文章草稿。
	FindBlankNewDraft(context.Context, uint64) (*model.ArticleDraft, error)
	// CreateDraft 插入私有草稿。
	CreateDraft(context.Context, *model.ArticleDraft) error
	// UpdateDraft 用修订号执行草稿乐观锁更新。
	UpdateDraft(context.Context, uint64, uint64, int, map[string]any) error
	// DeleteDraft 删除私有草稿。
	DeleteDraft(context.Context, uint64) error
	// Run 在事务中执行文章仓储操作。
	Run(context.Context, func(context.Context, Store) error) error
}
