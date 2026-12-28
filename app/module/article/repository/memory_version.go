package repository

import (
	"context"
	"sort"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/article/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/article/dto"
)

// ListVersions 返回指定文章的版本记录。
func (r *MemoryRepository) ListVersions(ctx context.Context, id uint64, q dto.PageQuery) ([]model.ArticleVersion, int64, error) {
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

// ListReviewVersions 返回待审核版本。
func (r *MemoryRepository) ListReviewVersions(ctx context.Context, q dto.ReviewQuery) ([]model.ArticleVersion, int64, error) {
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

// FindVersion 读取属于指定文章的版本。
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

// FindVersionByID 读取版本。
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

// FindVersionByDraft 按来源草稿和提交人查找版本，使审核提交保持幂等。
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

// HasPendingVersion 检查文章是否存在待审核版本。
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

// NextVersion 返回文章内下一个版本号。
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

// CreateVersion 在唯一性检查后插入版本。
func (r *MemoryRepository) CreateVersion(ctx context.Context, item *model.ArticleVersion) error {
	unlock := r.lockWrite(ctx)
	defer unlock()
	for _, existing := range r.versions {
		if existing.ArticleID == item.ArticleID && existing.Version == item.Version {
			return contract.ErrVersionConflict
		}
		if existing.ArticleID == item.ArticleID && existing.Status == model.ArticleVersionPending && item.Status == model.ArticleVersionPending {
			return contract.ErrVersionConflict
		}
	}
	if item.ID == 0 {
		item.ID = r.nextVersion
		r.nextVersion++
	}
	r.versions[item.ID] = cloneVersion(*item)
	return nil
}

// UpdateVersion 更新审核状态。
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
