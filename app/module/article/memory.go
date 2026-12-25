package article

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/model"
)

type memoryTransactionKey struct{}

// MemoryRepository stores article data in memory for DB-disabled tests.
type MemoryRepository struct {
	mu          sync.RWMutex
	articles    map[uint64]model.Article
	versions    map[uint64]model.ArticleVersion
	drafts      map[uint64]model.ArticleDraft
	nextArticle uint64
	nextVersion uint64
	nextDraft   uint64
}

// NewMemoryRepository creates an empty in-memory article repository.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{articles: map[uint64]model.Article{}, versions: map[uint64]model.ArticleVersion{}, drafts: map[uint64]model.ArticleDraft{}, nextArticle: 1, nextVersion: 1, nextDraft: 1}
}

func (r *MemoryRepository) lockRead(ctx context.Context) func() {
	if ctx.Value(memoryTransactionKey{}) != true {
		r.mu.RLock()
		return r.mu.RUnlock
	}
	return func() {}
}
func (r *MemoryRepository) lockWrite(ctx context.Context) func() {
	if ctx.Value(memoryTransactionKey{}) != true {
		r.mu.Lock()
		return r.mu.Unlock
	}
	return func() {}
}

// Run executes an in-memory transaction with rollback on failure.
func (r *MemoryRepository) Run(ctx context.Context, work func(context.Context, Store) error) error {
	if ctx.Value(memoryTransactionKey{}) == true {
		return work(ctx, r)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	snapshot := r.clone()
	txctx := context.WithValue(ctx, memoryTransactionKey{}, true)
	if err := work(txctx, r); err != nil {
		r.restore(snapshot)
		return err
	}
	return nil
}

type memorySnapshot struct {
	articles                            map[uint64]model.Article
	versions                            map[uint64]model.ArticleVersion
	drafts                              map[uint64]model.ArticleDraft
	nextArticle, nextVersion, nextDraft uint64
}

func (r *MemoryRepository) clone() memorySnapshot {
	snapshot := memorySnapshot{articles: map[uint64]model.Article{}, versions: map[uint64]model.ArticleVersion{}, drafts: map[uint64]model.ArticleDraft{}, nextArticle: r.nextArticle, nextVersion: r.nextVersion, nextDraft: r.nextDraft}
	for id, item := range r.articles {
		snapshot.articles[id] = cloneArticle(item)
	}
	for id, item := range r.versions {
		snapshot.versions[id] = cloneVersion(item)
	}
	for id, item := range r.drafts {
		snapshot.drafts[id] = cloneDraft(item)
	}
	return snapshot
}
func (r *MemoryRepository) restore(snapshot memorySnapshot) {
	r.articles = snapshot.articles
	r.versions = snapshot.versions
	r.drafts = snapshot.drafts
	r.nextArticle = snapshot.nextArticle
	r.nextVersion = snapshot.nextVersion
	r.nextDraft = snapshot.nextDraft
}

// ListArticles returns current article projections.
func (r *MemoryRepository) ListArticles(ctx context.Context, q ArticleQuery) ([]model.Article, int64, error) {
	unlock := r.lockRead(ctx)
	defer unlock()
	items := make([]model.Article, 0)
	for _, item := range r.articles {
		if item.CurrentVersionID == nil || !matchArticle(item, q) {
			continue
		}
		items = append(items, cloneArticle(item))
	}
	sort.Slice(items, func(i, j int) bool {
		return newer(items[i].PublishedAt, items[j].PublishedAt, items[i].ID, items[j].ID)
	})
	return pageArticles(items, q.Page, q.PageSize)
}

// ListPublicArticles returns online article projections.
func (r *MemoryRepository) ListPublicArticles(ctx context.Context, q PageQuery) ([]model.Article, int64, error) {
	unlock := r.lockRead(ctx)
	defer unlock()
	items := make([]model.Article, 0)
	for _, item := range r.articles {
		if item.CurrentVersionID != nil && item.IsOnline {
			items = append(items, cloneArticle(item))
		}
	}
	sort.Slice(items, func(i, j int) bool {
		return newer(items[i].PublishedAt, items[j].PublishedAt, items[i].ID, items[j].ID)
	})
	return pageArticles(items, q.Page, q.PageSize)
}

// ListVersions returns article versions.
func (r *MemoryRepository) ListVersions(ctx context.Context, id uint64, q PageQuery) ([]model.ArticleVersion, int64, error) {
	unlock := r.lockRead(ctx)
	defer unlock()
	items := make([]model.ArticleVersion, 0)
	for _, item := range r.versions {
		if item.ArticleID == id {
			items = append(items, cloneVersion(item))
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Version != items[j].Version {
			return items[i].Version > items[j].Version
		}
		return items[i].ID > items[j].ID
	})
	return pageVersions(items, q.Page, q.PageSize)
}

// ListReviewVersions returns pending versions.
func (r *MemoryRepository) ListReviewVersions(ctx context.Context, q ReviewQuery) ([]model.ArticleVersion, int64, error) {
	unlock := r.lockRead(ctx)
	defer unlock()
	items := make([]model.ArticleVersion, 0)
	for _, item := range r.versions {
		if item.Status != model.ArticleVersionPending || !matchReview(item, q) {
			continue
		}
		items = append(items, cloneVersion(item))
	}
	sort.Slice(items, func(i, j int) bool {
		return newer(&items[i].SubmittedAt, &items[j].SubmittedAt, items[i].ID, items[j].ID)
	})
	return pageVersions(items, q.Page, q.PageSize)
}

// ListDrafts returns owner drafts.
func (r *MemoryRepository) ListDrafts(ctx context.Context, owner uint64, q DraftQuery) ([]model.ArticleDraft, int64, error) {
	unlock := r.lockRead(ctx)
	defer unlock()
	items := make([]model.ArticleDraft, 0)
	for _, item := range r.drafts {
		if item.OwnerID == owner && matchDraft(item, q) {
			items = append(items, cloneDraft(item))
		}
	}
	sort.Slice(items, func(i, j int) bool { return newer(&items[i].UpdatedAt, &items[j].UpdatedAt, items[i].ID, items[j].ID) })
	return pageDrafts(items, q.Page, q.PageSize)
}

// HasCategoryReferences checks current article, draft, and pending version references.
func (r *MemoryRepository) HasCategoryReferences(ctx context.Context, id uint64) (bool, error) {
	unlock := r.lockRead(ctx)
	defer unlock()
	for _, item := range r.articles {
		if item.CategoryID == id && item.CurrentVersionID != nil {
			return true, nil
		}
	}
	for _, item := range r.drafts {
		if item.CategoryID != nil && *item.CategoryID == id {
			return true, nil
		}
	}
	for _, item := range r.versions {
		if item.Status == model.ArticleVersionPending && item.CategoryID == id {
			return true, nil
		}
	}
	return false, nil
}

// FindArticle reads an article.
func (r *MemoryRepository) FindArticle(ctx context.Context, id uint64, _ bool) (*model.Article, error) {
	unlock := r.lockRead(ctx)
	defer unlock()
	item, ok := r.articles[id]
	if !ok {
		return nil, nil
	}
	copy := cloneArticle(item)
	return &copy, nil
}

// CreateArticle inserts an article.
func (r *MemoryRepository) CreateArticle(ctx context.Context, item *model.Article) error {
	unlock := r.lockWrite(ctx)
	defer unlock()
	if item.ID == 0 {
		item.ID = r.nextArticle
		r.nextArticle++
	}
	if item.CreatedAt.IsZero() {
		item.CreatedAt = time.Now().UTC()
	}
	r.articles[item.ID] = cloneArticle(*item)
	return nil
}

// UpdateArticle updates an article projection.
func (r *MemoryRepository) UpdateArticle(ctx context.Context, id uint64, changes map[string]any) error {
	unlock := r.lockWrite(ctx)
	defer unlock()
	item, ok := r.articles[id]
	if !ok {
		return nil
	}
	applyArticleMap(&item, changes)
	r.articles[id] = item
	return nil
}

// IncrementReadCount increments an online article.
func (r *MemoryRepository) IncrementReadCount(ctx context.Context, id uint64) (bool, error) {
	unlock := r.lockWrite(ctx)
	defer unlock()
	item, ok := r.articles[id]
	if !ok || !item.IsOnline || item.CurrentVersionID == nil {
		return false, nil
	}
	item.ReadCount++
	r.articles[id] = item
	return true, nil
}

// FindVersion reads a version belonging to an article.
func (r *MemoryRepository) FindVersion(ctx context.Context, articleID, versionID uint64) (*model.ArticleVersion, error) {
	unlock := r.lockRead(ctx)
	defer unlock()
	item, ok := r.versions[versionID]
	if !ok || item.ArticleID != articleID {
		return nil, nil
	}
	copy := cloneVersion(item)
	return &copy, nil
}

// FindVersionByID reads a version.
func (r *MemoryRepository) FindVersionByID(ctx context.Context, id uint64, _ bool) (*model.ArticleVersion, error) {
	unlock := r.lockRead(ctx)
	defer unlock()
	item, ok := r.versions[id]
	if !ok {
		return nil, nil
	}
	copy := cloneVersion(item)
	return &copy, nil
}

// FindVersionByDraft makes submission idempotent.
func (r *MemoryRepository) FindVersionByDraft(ctx context.Context, draftID, owner uint64) (*model.ArticleVersion, error) {
	unlock := r.lockRead(ctx)
	defer unlock()
	for _, item := range r.versions {
		if item.SubmittedFromDraftID == draftID && item.SubmittedBy == owner {
			copy := cloneVersion(item)
			return &copy, nil
		}
	}
	return nil, nil
}

// HasPendingVersion checks pending review state.
func (r *MemoryRepository) HasPendingVersion(ctx context.Context, articleID uint64) (bool, error) {
	unlock := r.lockRead(ctx)
	defer unlock()
	for _, item := range r.versions {
		if item.ArticleID == articleID && item.Status == model.ArticleVersionPending {
			return true, nil
		}
	}
	return false, nil
}

// NextVersion returns next article-local number.
func (r *MemoryRepository) NextVersion(ctx context.Context, articleID uint64) (int, error) {
	unlock := r.lockRead(ctx)
	defer unlock()
	max := 0
	for _, item := range r.versions {
		if item.ArticleID == articleID && item.Version > max {
			max = item.Version
		}
	}
	return max + 1, nil
}

// CreateVersion inserts a version with uniqueness checks.
func (r *MemoryRepository) CreateVersion(ctx context.Context, item *model.ArticleVersion) error {
	unlock := r.lockWrite(ctx)
	defer unlock()
	for _, existing := range r.versions {
		if existing.ArticleID == item.ArticleID && existing.Version == item.Version {
			return errVersionConflict
		}
		if existing.ArticleID == item.ArticleID && existing.Status == model.ArticleVersionPending && item.Status == model.ArticleVersionPending {
			return errVersionConflict
		}
	}
	if item.ID == 0 {
		item.ID = r.nextVersion
		r.nextVersion++
	}
	r.versions[item.ID] = cloneVersion(*item)
	return nil
}

// UpdateVersion updates a review state.
func (r *MemoryRepository) UpdateVersion(ctx context.Context, id uint64, changes map[string]any) error {
	unlock := r.lockWrite(ctx)
	defer unlock()
	item, ok := r.versions[id]
	if !ok {
		return nil
	}
	applyVersionMap(&item, changes)
	r.versions[id] = item
	return nil
}

// FindDraft reads an owned draft.
func (r *MemoryRepository) FindDraft(ctx context.Context, id, owner uint64, _ bool) (*model.ArticleDraft, error) {
	unlock := r.lockRead(ctx)
	defer unlock()
	item, ok := r.drafts[id]
	if !ok || item.OwnerID != owner {
		return nil, nil
	}
	copy := cloneDraft(item)
	return &copy, nil
}

// FindArticleDraft finds an owner's article draft.
func (r *MemoryRepository) FindArticleDraft(ctx context.Context, articleID, owner uint64) (*model.ArticleDraft, error) {
	unlock := r.lockRead(ctx)
	defer unlock()
	for _, item := range r.drafts {
		if item.ArticleID != nil && *item.ArticleID == articleID && item.OwnerID == owner {
			copy := cloneDraft(item)
			return &copy, nil
		}
	}
	return nil, nil
}

// FindBlankNewDraft finds a reusable blank draft.
func (r *MemoryRepository) FindBlankNewDraft(ctx context.Context, owner uint64) (*model.ArticleDraft, error) {
	unlock := r.lockRead(ctx)
	defer unlock()
	for _, item := range r.drafts {
		if item.OwnerID == owner && item.ArticleID == nil && item.Title == "" && item.Summary == "" && item.BodyHTML == "" && item.CategoryID == nil && item.CoverURL == nil {
			copy := cloneDraft(item)
			return &copy, nil
		}
	}
	return nil, nil
}

// CreateDraft inserts a draft with owner uniqueness checks.
func (r *MemoryRepository) CreateDraft(ctx context.Context, item *model.ArticleDraft) error {
	unlock := r.lockWrite(ctx)
	defer unlock()
	for _, existing := range r.drafts {
		sameArticle := item.ArticleID != nil && existing.ArticleID != nil && *item.ArticleID == *existing.ArticleID && item.OwnerID == existing.OwnerID
		blank := item.ArticleID == nil && existing.ArticleID == nil && item.OwnerID == existing.OwnerID && item.Title == "" && item.Summary == "" && item.BodyHTML == "" && item.CategoryID == nil && item.CoverURL == nil && existing.Title == "" && existing.Summary == "" && existing.BodyHTML == "" && existing.CategoryID == nil && existing.CoverURL == nil
		if sameArticle || blank {
			return errDraftConflict
		}
	}
	if item.ID == 0 {
		item.ID = r.nextDraft
		r.nextDraft++
	}
	if item.CreatedAt.IsZero() {
		item.CreatedAt = time.Now().UTC()
	}
	if item.UpdatedAt.IsZero() {
		item.UpdatedAt = item.CreatedAt
	}
	r.drafts[item.ID] = cloneDraft(*item)
	return nil
}

// UpdateDraft performs an optimistic revision compare-and-set.
func (r *MemoryRepository) UpdateDraft(ctx context.Context, id, owner uint64, revision int, changes map[string]any) error {
	unlock := r.lockWrite(ctx)
	defer unlock()
	item, ok := r.drafts[id]
	if !ok || item.OwnerID != owner || item.Revision != revision {
		return errRevisionMismatch
	}
	candidate := cloneDraft(item)
	applyDraftMap(&candidate, changes)
	blankCandidate := candidate.ArticleID == nil && candidate.Title == "" && candidate.Summary == "" && candidate.BodyHTML == "" && candidate.CategoryID == nil && candidate.CoverURL == nil
	if blankCandidate {
		for otherID, other := range r.drafts {
			if otherID == id {
				continue
			}
			if other.OwnerID == candidate.OwnerID && other.ArticleID == nil && other.Title == "" && other.Summary == "" && other.BodyHTML == "" && other.CategoryID == nil && other.CoverURL == nil {
				return errBlankDraftConflict
			}
		}
	}
	candidate.UpdatedAt = time.Now().UTC()
	r.drafts[id] = candidate
	return nil
}

// DeleteDraft removes a draft.
func (r *MemoryRepository) DeleteDraft(ctx context.Context, id uint64) error {
	unlock := r.lockWrite(ctx)
	defer unlock()
	delete(r.drafts, id)
	return nil
}

func pageArticles(items []model.Article, page, size int) ([]model.Article, int64, error) {
	page, size = normalizePage(page, size)
	total := int64(len(items))
	start := (page - 1) * size
	if start > len(items) {
		start = len(items)
	}
	end := start + size
	if end > len(items) {
		end = len(items)
	}
	return items[start:end], total, nil
}
func pageVersions(items []model.ArticleVersion, page, size int) ([]model.ArticleVersion, int64, error) {
	page, size = normalizePage(page, size)
	total := int64(len(items))
	start := (page - 1) * size
	if start > len(items) {
		start = len(items)
	}
	end := start + size
	if end > len(items) {
		end = len(items)
	}
	return items[start:end], total, nil
}
func pageDrafts(items []model.ArticleDraft, page, size int) ([]model.ArticleDraft, int64, error) {
	page, size = normalizePage(page, size)
	total := int64(len(items))
	start := (page - 1) * size
	if start > len(items) {
		start = len(items)
	}
	end := start + size
	if end > len(items) {
		end = len(items)
	}
	return items[start:end], total, nil
}
func normalizePage(page, size int) (int, int) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	return page, size
}
func newer(a, b *time.Time, aid, bid uint64) bool {
	if a == nil && b == nil {
		return aid > bid
	}
	if a == nil {
		return false
	}
	if b == nil {
		return true
	}
	if !a.Equal(*b) {
		return a.After(*b)
	}
	return aid > bid
}
func matchArticle(item model.Article, q ArticleQuery) bool {
	if q.Title != "" && !containsFold(item.Title, q.Title) {
		return false
	}
	if q.CategoryID != "" && strconv.FormatUint(item.CategoryID, 10) != q.CategoryID {
		return false
	}
	if q.CreatedByName != "" && !containsFold(item.CreatedByName, q.CreatedByName) {
		return false
	}
	if q.PublishedByName != "" && (item.PublishedByName == nil || !containsFold(*item.PublishedByName, q.PublishedByName)) {
		return false
	}
	if q.IsOnline != nil && item.IsOnline != *q.IsOnline {
		return false
	}
	if q.PublishedFrom != "" {
		from, err := ginext.ParseISO8601(q.PublishedFrom)
		if err != nil || item.PublishedAt == nil || item.PublishedAt.Before(from) {
			return false
		}
	}
	if q.PublishedTo != "" {
		to, err := ginext.ParseISO8601(q.PublishedTo)
		if err != nil || item.PublishedAt == nil || item.PublishedAt.After(to) {
			return false
		}
	}
	return true
}
func matchReview(item model.ArticleVersion, q ReviewQuery) bool {
	if q.Title != "" && !containsFold(item.Title, q.Title) {
		return false
	}
	if q.CategoryID != "" && strconv.FormatUint(item.CategoryID, 10) != q.CategoryID {
		return false
	}
	if q.SubmittedByName != "" && !containsFold(item.SubmittedByName, q.SubmittedByName) {
		return false
	}
	if q.SubmittedFrom != "" {
		from, err := ginext.ParseISO8601(q.SubmittedFrom)
		if err != nil || item.SubmittedAt.Before(from) {
			return false
		}
	}
	if q.SubmittedTo != "" {
		to, err := ginext.ParseISO8601(q.SubmittedTo)
		if err != nil || item.SubmittedAt.After(to) {
			return false
		}
	}
	return true
}
func matchDraft(item model.ArticleDraft, q DraftQuery) bool {
	if q.Title != "" && !containsFold(item.Title, q.Title) {
		return false
	}
	if q.CategoryID != "" && (item.CategoryID == nil || strconv.FormatUint(*item.CategoryID, 10) != q.CategoryID) {
		return false
	}
	return true
}
func containsFold(value, search string) bool {
	return strings.Contains(strings.ToLower(value), strings.ToLower(search))
}
func cloneArticle(item model.Article) model.Article               { return item }
func cloneVersion(item model.ArticleVersion) model.ArticleVersion { return item }
func cloneDraft(item model.ArticleDraft) model.ArticleDraft       { return item }
func applyArticleMap(item *model.Article, m map[string]any) {
	for key, value := range m {
		switch key {
		case "title":
			item.Title = value.(string)
		case "category_id":
			item.CategoryID = value.(uint64)
		case "cover_url":
			item.CoverURL = value.(string)
		case "current_version_id":
			item.CurrentVersionID = toUintPtr(value)
		case "version":
			item.Version = value.(int)
		case "is_online":
			item.IsOnline = value.(bool)
		case "published_by":
			item.PublishedBy = toUintPtr(value)
		case "published_by_name":
			item.PublishedByName = toStringPtr(value)
		case "published_at":
			item.PublishedAt = toTimePtr(value)
		case "online_changed_by":
			item.OnlineChangedBy = toUintPtr(value)
		case "online_changed_by_name":
			item.OnlineChangedByName = toStringPtr(value)
		case "online_changed_at":
			item.OnlineChangedAt = toTimePtr(value)
		}
	}
}
func applyVersionMap(item *model.ArticleVersion, m map[string]any) {
	for key, value := range m {
		switch key {
		case "status":
			item.Status = value.(string)
		case "published_by":
			item.PublishedBy = toUintPtr(value)
		case "published_by_name":
			item.PublishedByName = toStringPtr(value)
		case "published_at":
			item.PublishedAt = toTimePtr(value)
		case "rejected_by":
			item.RejectedBy = toUintPtr(value)
		case "rejected_by_name":
			item.RejectedByName = toStringPtr(value)
		case "rejected_at":
			item.RejectedAt = toTimePtr(value)
		case "reject_reason":
			item.RejectReason = toStringPtr(value)
		}
	}
}
func applyDraftMap(item *model.ArticleDraft, m map[string]any) {
	for key, value := range m {
		switch key {
		case "title":
			item.Title = value.(string)
		case "summary":
			item.Summary = value.(string)
		case "body_html":
			item.BodyHTML = value.(string)
		case "category_id":
			if value == nil {
				item.CategoryID = nil
			} else {
				item.CategoryID = toUintPtr(value)
			}
		case "cover_url":
			if value == nil {
				item.CoverURL = nil
			} else {
				item.CoverURL = toStringPtr(value)
			}
		case "source_version_id":
			item.SourceVersionID = toUintPtr(value)
		case "base_version_id":
			item.BaseVersionID = toUintPtr(value)
		case "revision":
			item.Revision = value.(int)
		case "content_sha1":
			item.ContentSHA1 = value.(string)
		}
	}
}
func toUintPtr(value any) *uint64 {
	if value == nil {
		return nil
	}
	switch v := value.(type) {
	case uint64:
		return &v
	case uint:
		n := uint64(v)
		return &n
	case int:
		n := uint64(v)
		return &n
	case int64:
		n := uint64(v)
		return &n
	case *uint64:
		return v
	}
	return nil
}
func toStringPtr(value any) *string {
	if value == nil {
		return nil
	}
	switch v := value.(type) {
	case string:
		return &v
	case *string:
		return v
	}
	return nil
}
func toTimePtr(value any) *time.Time {
	if value == nil {
		return nil
	}
	if v, ok := value.(time.Time); ok {
		return &v
	}
	if v, ok := value.(*time.Time); ok {
		return v
	}
	return nil
}
