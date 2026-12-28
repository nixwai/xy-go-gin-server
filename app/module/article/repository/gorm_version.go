package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/article/dto"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ListVersions 分页返回单篇文章的不可变版本记录及总数。
func (r *Repository) ListVersions(ctx context.Context, articleID uint64, query dto.PageQuery) ([]model.ArticleVersion, int64, error) {
	var err error
	query, err = query.Normalized()
	if err != nil {
		return nil, 0, err
	}
	db := r.query(ctx).Model(&model.ArticleVersion{}).Where("article_id = ?", articleID)
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.ArticleVersion
	err = db.Order("version DESC").Order("id DESC").Offset((query.Page - 1) * query.PageSize).Limit(query.PageSize).Find(&items).Error
	return items, total, err
}

// ListReviewVersions 返回待审核版本列表。
func (r *Repository) ListReviewVersions(ctx context.Context, query dto.ReviewQuery) ([]model.ArticleVersion, int64, error) {
	if err := query.Validate(); err != nil {
		return nil, 0, err
	}
	var err error
	query.PageQuery, err = query.PageQuery.Normalized()
	if err != nil {
		return nil, 0, err
	}
	db := r.query(ctx).Model(&model.ArticleVersion{}).Where("status = ?", model.ArticleVersionPending)
	db = filterContains(db, "title", query.Title)
	if query.CategoryID != "" {
		db = db.Where("category_id = ?", query.CategoryID)
	}
	db = filterContains(db, "submitted_by_name", query.SubmittedByName)
	if strings.TrimSpace(query.SubmittedFrom) != "" {
		if from, ok := parseQueryTime(query.SubmittedFrom); ok {
			db = db.Where("submitted_at >= ?", from)
		} else {
			db = db.Where("1 = 0")
		}
	}
	if strings.TrimSpace(query.SubmittedTo) != "" {
		if to, ok := parseQueryTime(query.SubmittedTo); ok {
			db = db.Where("submitted_at <= ?", to)
		} else {
			db = db.Where("1 = 0")
		}
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.ArticleVersion
	err = db.Order("submitted_at DESC").Order("id DESC").Offset((query.Page - 1) * query.PageSize).Limit(query.PageSize).Find(&items).Error
	return items, total, err
}

// FindVersion 读取属于指定文章的一个版本；不存在时返回 nil。
func (r *Repository) FindVersion(ctx context.Context, articleID, versionID uint64) (*model.ArticleVersion, error) {
	var item model.ArticleVersion
	err := r.query(ctx).Where("id = ? AND article_id = ?", versionID, articleID).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &item, err
}

// FindVersionByID 读取版本，并可在请求时获取行锁。
func (r *Repository) FindVersionByID(ctx context.Context, id uint64, lock bool) (*model.ArticleVersion, error) {
	var item model.ArticleVersion
	db := r.query(ctx)
	if lock {
		db = db.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	err := db.Where("id = ?", id).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &item, err
}

// FindVersionByDraft 按来源草稿和提交人查找版本，使提交审核可重复调用。
func (r *Repository) FindVersionByDraft(ctx context.Context, draftID, ownerID uint64) (*model.ArticleVersion, error) {
	var item model.ArticleVersion
	err := r.query(ctx).Where("submitted_from_draft_id = ? AND submitted_by = ?", draftID, ownerID).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &item, err
}

// HasPendingVersion 判断文章是否已有待审核版本。
func (r *Repository) HasPendingVersion(ctx context.Context, articleID uint64) (bool, error) {
	var count int64
	err := r.query(ctx).Model(&model.ArticleVersion{}).Where("article_id = ? AND status = ?", articleID, model.ArticleVersionPending).Count(&count).Error
	return count > 0, err
}

// NextVersion 返回文章内下一个可用版本号。
func (r *Repository) NextVersion(ctx context.Context, articleID uint64) (int, error) {
	var max int
	err := r.query(ctx).Model(&model.ArticleVersion{}).Where("article_id = ?", articleID).Select("COALESCE(MAX(version), 0)").Scan(&max).Error
	return max + 1, err
}

// CreateVersion 插入不可变版本快照。
func (r *Repository) CreateVersion(ctx context.Context, item *model.ArticleVersion) error {
	return r.query(ctx).Create(item).Error
}

// UpdateVersion 应用允许的审核状态变更。
func (r *Repository) UpdateVersion(ctx context.Context, id uint64, changes map[string]any) error {
	return r.query(ctx).Model(&model.ArticleVersion{}).Where("id = ?", id).Updates(changes).Error
}
