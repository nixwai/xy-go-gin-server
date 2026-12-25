package article

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/database"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Repository persists articles, versions, and drafts with GORM.
type Repository struct{ db *gorm.DB }

// NewRepository creates a GORM article repository.
func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) query(ctx context.Context) *gorm.DB { return database.Handle(ctx, r.db) }

// Run executes a multi-record article mutation in one database transaction.
func (r *Repository) Run(ctx context.Context, work func(context.Context, Store) error) error {
	return database.Transaction(ctx, r.db, func(txctx context.Context) error { return work(txctx, &Repository{db: database.Handle(txctx, r.db)}) })
}

// ListArticles returns the current projection for published articles.
func (r *Repository) ListArticles(ctx context.Context, query ArticleQuery) ([]model.Article, int64, error) {
	if err := query.Validate(); err != nil {
		return nil, 0, err
	}
	var err error
	query.PageQuery, err = query.PageQuery.normalized()
	if err != nil {
		return nil, 0, err
	}
	db := r.query(ctx).Model(&model.Article{}).Where("current_version_id IS NOT NULL")
	db = applyArticleFilters(db, query)
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.Article
	err = db.Order("published_at DESC").Order("id DESC").Offset((query.Page - 1) * query.PageSize).Limit(query.PageSize).Find(&items).Error
	return items, total, err
}

// ListPublicArticles returns only online article cards.
func (r *Repository) ListPublicArticles(ctx context.Context, query PageQuery) ([]model.Article, int64, error) {
	var err error
	query, err = query.normalized()
	if err != nil {
		return nil, 0, err
	}
	db := r.query(ctx).Model(&model.Article{}).Where("current_version_id IS NOT NULL AND is_online = ?", true)
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.Article
	err = db.Select("id", "title", "cover_url", "published_at").Order("published_at DESC").Order("id DESC").Offset((query.Page - 1) * query.PageSize).Limit(query.PageSize).Find(&items).Error
	return items, total, err
}

// ListVersions returns immutable version summaries for one article.
func (r *Repository) ListVersions(ctx context.Context, articleID uint64, query PageQuery) ([]model.ArticleVersion, int64, error) {
	var err error
	query, err = query.normalized()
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

// ListReviewVersions returns pending review rows.
func (r *Repository) ListReviewVersions(ctx context.Context, query ReviewQuery) ([]model.ArticleVersion, int64, error) {
	if err := query.Validate(); err != nil {
		return nil, 0, err
	}
	var err error
	query.PageQuery, err = query.PageQuery.normalized()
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

// ListDrafts returns only the current administrator's draft metadata.
func (r *Repository) ListDrafts(ctx context.Context, ownerID uint64, query DraftQuery) ([]model.ArticleDraft, int64, error) {
	if err := query.Validate(); err != nil {
		return nil, 0, err
	}
	var err error
	query.PageQuery, err = query.PageQuery.normalized()
	if err != nil {
		return nil, 0, err
	}
	db := r.query(ctx).Model(&model.ArticleDraft{}).Where("owner_id = ?", ownerID)
	db = filterContains(db, "title", query.Title)
	if query.CategoryID != "" {
		db = db.Where("category_id = ?", query.CategoryID)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.ArticleDraft
	err = db.Select("id", "article_id", "owner_id", "title", "summary", "category_id", "cover_url", "source_version_id", "base_version_id", "revision", "gmt_create", "gmt_modified").Order("gmt_modified DESC").Order("id DESC").Offset((query.Page - 1) * query.PageSize).Limit(query.PageSize).Find(&items).Error
	return items, total, err
}

// HasCategoryReferences checks current article, draft, and pending-version references.
func (r *Repository) HasCategoryReferences(ctx context.Context, categoryID uint64) (bool, error) {
	var count int64
	if err := r.query(ctx).Model(&model.Article{}).Where("category_id = ? AND current_version_id IS NOT NULL", categoryID).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return true, nil
	}
	if err := r.query(ctx).Model(&model.ArticleDraft{}).Where("category_id = ?", categoryID).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return true, nil
	}
	err := r.query(ctx).Model(&model.ArticleVersion{}).Where("category_id = ? AND status = ?", categoryID, model.ArticleVersionPending).Count(&count).Error
	return count > 0, err
}

// FindArticle reads an article and optionally takes a row lock.
func (r *Repository) FindArticle(ctx context.Context, id uint64, lock bool) (*model.Article, error) {
	var item model.Article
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

// CreateArticle inserts an article projection.
func (r *Repository) CreateArticle(ctx context.Context, item *model.Article) error {
	return r.query(ctx).Create(item).Error
}

// UpdateArticle applies a whitelisted article projection update.
func (r *Repository) UpdateArticle(ctx context.Context, id uint64, changes map[string]any) error {
	return r.query(ctx).Model(&model.Article{}).Where("id = ?", id).Updates(changes).Error
}

// IncrementReadCount increments an online article only after a successful public detail lookup.
func (r *Repository) IncrementReadCount(ctx context.Context, id uint64) (bool, error) {
	result := r.query(ctx).Model(&model.Article{}).Where("id = ? AND is_online = ? AND current_version_id IS NOT NULL", id, true).UpdateColumn("read_count", gorm.Expr("read_count + ?", 1))
	return result.RowsAffected == 1, result.Error
}

// FindVersion reads one version belonging to an article.
func (r *Repository) FindVersion(ctx context.Context, articleID, versionID uint64) (*model.ArticleVersion, error) {
	var item model.ArticleVersion
	err := r.query(ctx).Where("id = ? AND article_id = ?", versionID, articleID).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &item, err
}

// FindVersionByID reads a version and optionally locks it.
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

// FindVersionByDraft makes review submission idempotent.
func (r *Repository) FindVersionByDraft(ctx context.Context, draftID, ownerID uint64) (*model.ArticleVersion, error) {
	var item model.ArticleVersion
	err := r.query(ctx).Where("submitted_from_draft_id = ? AND submitted_by = ?", draftID, ownerID).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &item, err
}

// HasPendingVersion reports whether an article already has a pending review version.
func (r *Repository) HasPendingVersion(ctx context.Context, articleID uint64) (bool, error) {
	var count int64
	err := r.query(ctx).Model(&model.ArticleVersion{}).Where("article_id = ? AND status = ?", articleID, model.ArticleVersionPending).Count(&count).Error
	return count > 0, err
}

// NextVersion returns the next article-local version number.
func (r *Repository) NextVersion(ctx context.Context, articleID uint64) (int, error) {
	var max int
	err := r.query(ctx).Model(&model.ArticleVersion{}).Where("article_id = ?", articleID).Select("COALESCE(MAX(version), 0)").Scan(&max).Error
	return max + 1, err
}

// CreateVersion inserts an immutable version snapshot.
func (r *Repository) CreateVersion(ctx context.Context, item *model.ArticleVersion) error {
	return r.query(ctx).Create(item).Error
}

// UpdateVersion applies an allowed review-state transition.
func (r *Repository) UpdateVersion(ctx context.Context, id uint64, changes map[string]any) error {
	return r.query(ctx).Model(&model.ArticleVersion{}).Where("id = ?", id).Updates(changes).Error
}

// FindDraft reads only a draft owned by the requested administrator.
func (r *Repository) FindDraft(ctx context.Context, id, ownerID uint64, lock bool) (*model.ArticleDraft, error) {
	var item model.ArticleDraft
	db := r.query(ctx)
	if lock {
		db = db.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	err := db.Where("id = ? AND owner_id = ?", id, ownerID).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &item, err
}

// FindArticleDraft finds one draft per owner and article.
func (r *Repository) FindArticleDraft(ctx context.Context, articleID, ownerID uint64) (*model.ArticleDraft, error) {
	var item model.ArticleDraft
	err := r.query(ctx).Where("article_id = ? AND owner_id = ?", articleID, ownerID).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &item, err
}

// FindBlankNewDraft finds the unique reusable blank new-article draft.
func (r *Repository) FindBlankNewDraft(ctx context.Context, ownerID uint64) (*model.ArticleDraft, error) {
	var item model.ArticleDraft
	err := r.query(ctx).Where("owner_id = ? AND article_id IS NULL AND title = '' AND summary = '' AND body_html = '' AND category_id IS NULL AND cover_url IS NULL", ownerID).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &item, err
}

// CreateDraft inserts a private draft.
func (r *Repository) CreateDraft(ctx context.Context, item *model.ArticleDraft) error {
	return r.query(ctx).Create(item).Error
}

// UpdateDraft performs an optimistic revision compare-and-set.
func (r *Repository) UpdateDraft(ctx context.Context, id, ownerID uint64, revision int, changes map[string]any) error {
	result := r.query(ctx).Model(&model.ArticleDraft{}).Where("id = ? AND owner_id = ? AND revision = ?", id, ownerID, revision).Updates(changes)
	if result.Error != nil {
		if database.IsDuplicate(result.Error) {
			return errBlankDraftConflict
		}
		return result.Error
	}
	if result.RowsAffected != 1 {
		return errRevisionMismatch
	}
	return nil
}

// DeleteDraft physically removes a private draft.
func (r *Repository) DeleteDraft(ctx context.Context, id uint64) error {
	return r.query(ctx).Delete(&model.ArticleDraft{}, id).Error
}

var (
	errRevisionMismatch   = errors.New("draft revision mismatch")
	errDraftConflict      = errors.New("draft already exists")
	errBlankDraftConflict = errors.New("blank draft already exists")
	errVersionConflict    = errors.New("article version already exists")
)

func applyArticleFilters(db *gorm.DB, query ArticleQuery) *gorm.DB {
	db = filterContains(db, "title", query.Title)
	if query.CategoryID != "" {
		db = db.Where("category_id = ?", query.CategoryID)
	}
	db = filterContains(db, "created_by_name", query.CreatedByName)
	db = filterContains(db, "published_by_name", query.PublishedByName)
	if query.IsOnline != nil {
		db = db.Where("is_online = ?", *query.IsOnline)
	}
	if strings.TrimSpace(query.PublishedFrom) != "" {
		if from, ok := parseQueryTime(query.PublishedFrom); ok {
			db = db.Where("published_at >= ?", from)
		} else {
			db = db.Where("1 = 0")
		}
	}
	if strings.TrimSpace(query.PublishedTo) != "" {
		if to, ok := parseQueryTime(query.PublishedTo); ok {
			db = db.Where("published_at <= ?", to)
		} else {
			db = db.Where("1 = 0")
		}
	}
	return db
}

func filterContains(db *gorm.DB, column, value string) *gorm.DB {
	if value == "" {
		return db
	}
	return db.Where(fmt.Sprintf("LOCATE(CAST(LOWER(?) AS BINARY), CAST(LOWER(%s) AS BINARY)) > 0", column), value)
}

func parseQueryTime(value string) (time.Time, bool) {
	if strings.TrimSpace(value) == "" {
		return time.Time{}, false
	}
	return ginext.ParseISO8601Lenient(value)
}
