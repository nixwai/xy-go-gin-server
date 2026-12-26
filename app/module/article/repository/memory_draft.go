package repository

import (
	"context"
	"github.com/nixwai/xy-go-gin-server/app/module/article/contract"
	"sort"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/article/dto"
)

func (r *MemoryRepository) ListDrafts(ctx context.Context, owner uint64, q dto.DraftQuery) ([]model.ArticleDraft, int64, error) {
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
			return contract.ErrDraftConflict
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
		return contract.ErrRevisionMismatch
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
				return contract.ErrBlankDraftConflict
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
