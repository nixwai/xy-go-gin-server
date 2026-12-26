package service

import (
	"context"
	"errors"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	contentpkg "github.com/nixwai/xy-go-gin-server/app/module/article/content"
	"github.com/nixwai/xy-go-gin-server/app/module/article/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/article/dto"
)

// DraftList returns private draft metadata for one administrator.
func (s *Service) DraftList(ctx context.Context, actorID string, query dto.DraftQuery) (dto.Page[dto.DraftSummaryResponse], error) {
	if err := query.Validate(); err != nil {
		return dto.Page[dto.DraftSummaryResponse]{}, err
	}
	owner, err := parseID(actorID)
	if err != nil {
		return dto.Page[dto.DraftSummaryResponse]{}, err
	}
	query.PageQuery, err = query.PageQuery.Normalized()
	if err != nil {
		return dto.Page[dto.DraftSummaryResponse]{}, err
	}
	items, total, err := s.store.ListDrafts(ctx, owner, query)
	if err != nil {
		return dto.Page[dto.DraftSummaryResponse]{}, err
	}
	names, err := s.categoryNamesForDrafts(ctx, items)
	if err != nil {
		return dto.Page[dto.DraftSummaryResponse]{}, err
	}
	result := make([]dto.DraftSummaryResponse, 0, len(items))
	for _, item := range items {
		name := ""
		if item.CategoryID != nil {
			name = names[*item.CategoryID]
		}
		result = append(result, s.draftSummaryResponse(item, name))
	}
	return makePage(result, total, query.Page, query.PageSize), nil
}

// DraftDetail returns one private draft and hides ownership details.
func (s *Service) DraftDetail(ctx context.Context, actorID, idValue string) (dto.DraftResponse, error) {
	owner, err := parseID(actorID)
	if err != nil {
		return dto.DraftResponse{}, err
	}
	id, err := parseID(idValue)
	if err != nil {
		return dto.DraftResponse{}, err
	}
	item, err := s.store.FindDraft(ctx, id, owner, false)
	if err != nil {
		return dto.DraftResponse{}, err
	}
	if item == nil {
		return dto.DraftResponse{}, notFound("草稿不存在或已提交")
	}
	if err = s.assertDraftEditable(ctx, item); err != nil {
		return dto.DraftResponse{}, err
	}
	return s.publicDraft(ctx, *item), nil
}

// DraftCreate reuses a blank new-article draft or creates one atomically.
func (s *Service) DraftCreate(ctx context.Context, actorID string) (dto.DraftResponse, error) {
	owner, err := parseID(actorID)
	if err != nil {
		return dto.DraftResponse{}, err
	}
	var result dto.DraftResponse
	err = s.store.Run(ctx, func(txctx context.Context, store contract.Store) error {
		existing, e := store.FindBlankNewDraft(txctx, owner)
		if e != nil {
			return e
		}
		if existing != nil {
			result = s.publicDraft(txctx, *existing)
			return nil
		}
		now := time.Now().UTC()
		item := &model.ArticleDraft{OwnerID: owner, Title: "", Summary: "", BodyHTML: "", Revision: 1, ContentSHA1: contentpkg.HashArticleContent(contract.ArticleContent{}), CreatedAt: now, UpdatedAt: now}
		if e = store.CreateDraft(txctx, item); e != nil {
			if isDuplicate(e) || errors.Is(e, contract.ErrDraftConflict) {
				existing, e = store.FindBlankNewDraft(txctx, owner)
				if e == nil && existing != nil {
					result = s.publicDraft(txctx, *existing)
					return nil
				}
			}
			return e
		}
		result = s.publicDraft(txctx, *item)
		return nil
	})
	return result, err
}

// DraftOpen opens an existing draft or creates one from an article version.
func (s *Service) DraftOpen(ctx context.Context, actorID string, input dto.DraftOpenRequest) (struct {
	Draft dto.DraftResponse `json:"draft"`
}, error) {
	if err := input.Validate(); err != nil {
		return struct {
			Draft dto.DraftResponse `json:"draft"`
		}{}, err
	}
	owner, err := parseID(actorID)
	if err != nil {
		return struct {
			Draft dto.DraftResponse `json:"draft"`
		}{}, err
	}
	articleID, err := parseID(input.ArticleID)
	if err != nil {
		return struct {
			Draft dto.DraftResponse `json:"draft"`
		}{}, err
	}
	var result struct {
		Draft dto.DraftResponse `json:"draft"`
	}
	err = s.store.Run(ctx, func(txctx context.Context, store contract.Store) error {
		item, e := store.FindArticle(txctx, articleID, true)
		if e != nil {
			return e
		}
		if item == nil {
			return notFound("文章不存在")
		}
		pending, e := store.HasPendingVersion(txctx, articleID)
		if e != nil {
			return e
		}
		if pending {
			return reviewPending()
		}
		existing, e := store.FindArticleDraft(txctx, articleID, owner)
		if e != nil {
			return e
		}
		if existing != nil {
			result.Draft = s.publicDraft(txctx, *existing)
			return nil
		}
		if item.CurrentVersionID == nil {
			return notFound("文章不存在")
		}
		sourceID := item.CurrentVersionID
		if input.SourceVersionID.Set && input.SourceVersionID.Value != nil {
			sourceID, e = optionalID(*input.SourceVersionID.Value)
			if e != nil {
				return e
			}
			if sourceID == nil {
				return notFound("文章版本不存在")
			}
		}
		source, e := store.FindVersion(txctx, articleID, *sourceID)
		if e != nil {
			return e
		}
		if source == nil {
			return notFound("文章版本不存在")
		}
		var categoryID *uint64
		if _, ok, e := s.category(txctx, source.CategoryID, true); e != nil {
			return e
		} else if ok {
			value := source.CategoryID
			categoryID = &value
		}
		cover := source.CoverURL
		now := time.Now().UTC()
		content := contract.ArticleContent{Title: source.Title, Summary: source.Summary, CategoryID: categoryID, CoverURL: &cover, BodyHTML: source.BodyHTML}
		draft := &model.ArticleDraft{ArticleID: &articleID, OwnerID: owner, Title: source.Title, Summary: source.Summary, CategoryID: categoryID, CoverURL: &cover, BodyHTML: source.BodyHTML, SourceVersionID: &source.ID, BaseVersionID: item.CurrentVersionID, Revision: 1, ContentSHA1: contentpkg.HashArticleContent(content), CreatedAt: now, UpdatedAt: now}
		if e = store.CreateDraft(txctx, draft); e != nil {
			if isDuplicate(e) || errors.Is(e, contract.ErrDraftConflict) {
				if existing, findErr := store.FindArticleDraft(txctx, articleID, owner); findErr == nil && existing != nil {
					result.Draft = s.publicDraft(txctx, *existing)
					return nil
				}
			}
			return e
		}
		result.Draft = s.publicDraft(txctx, *draft)
		return nil
	})
	return result, err
}

// DraftReset replaces a draft with an article version snapshot.
func (s *Service) DraftReset(ctx context.Context, actorID string, input dto.DraftResetRequest) (dto.DraftResponse, error) {
	if err := input.Validate(); err != nil {
		return dto.DraftResponse{}, err
	}
	owner, err := parseID(actorID)
	if err != nil {
		return dto.DraftResponse{}, err
	}
	draftID, err := parseID(input.ID)
	if err != nil {
		return dto.DraftResponse{}, err
	}
	revision, err := input.RevisionValue()
	if err != nil {
		return dto.DraftResponse{}, err
	}
	sourceID, err := parseID(input.SourceVersionID)
	if err != nil {
		return dto.DraftResponse{}, err
	}
	var result dto.DraftResponse
	err = s.store.Run(ctx, func(txctx context.Context, store contract.Store) error {
		draft, e := store.FindDraft(txctx, draftID, owner, true)
		if e != nil {
			return e
		}
		if draft == nil {
			return notFound("草稿不存在或已提交")
		}
		if e = assertRevision(*draft, revision); e != nil {
			return e
		}
		if e = s.assertDraftEditable(txctx, draft); e != nil {
			return e
		}
		if draft.ArticleID == nil {
			return badRequest("新文章草稿不能选择历史版本")
		}
		articleItem, e := store.FindArticle(txctx, *draft.ArticleID, true)
		if e != nil {
			return e
		}
		if articleItem == nil || articleItem.CurrentVersionID == nil {
			return notFound("文章不存在")
		}
		source, e := store.FindVersion(txctx, *draft.ArticleID, sourceID)
		if e != nil {
			return e
		}
		if source == nil {
			return notFound("文章版本不存在")
		}
		var categoryID *uint64
		if _, ok, e := s.category(txctx, source.CategoryID, true); e != nil {
			return e
		} else if ok {
			value := source.CategoryID
			categoryID = &value
		}
		cover := source.CoverURL
		content := contract.ArticleContent{Title: source.Title, Summary: source.Summary, CategoryID: categoryID, CoverURL: &cover, BodyHTML: source.BodyHTML}
		var categoryValue any
		if categoryID != nil {
			categoryValue = *categoryID
		}
		changes := map[string]any{"title": content.Title, "summary": content.Summary, "category_id": categoryValue, "cover_url": cover, "body_html": content.BodyHTML, "source_version_id": source.ID, "base_version_id": articleItem.CurrentVersionID, "revision": draft.Revision + 1, "content_sha1": contentpkg.HashArticleContent(content)}
		if e = store.UpdateDraft(txctx, draft.ID, owner, draft.Revision, changes); e != nil {
			return mapDraftUpdateError(e)
		}
		updated, e := store.FindDraft(txctx, draft.ID, owner, false)
		if e == nil && updated != nil {
			result = s.publicDraft(txctx, *updated)
		}
		return e
	})
	return result, err
}

// DraftSave validates and saves a private draft with optimistic revision control.
func (s *Service) DraftSave(ctx context.Context, actorID string, input dto.DraftSaveRequest) (dto.DraftResponse, error) {
	if err := input.Validate(); err != nil {
		return dto.DraftResponse{}, err
	}
	owner, err := parseID(actorID)
	if err != nil {
		return dto.DraftResponse{}, err
	}
	draftID, err := parseID(input.ID)
	if err != nil {
		return dto.DraftResponse{}, err
	}
	revision, err := input.RevisionValue()
	if err != nil {
		return dto.DraftResponse{}, err
	}
	categoryID, err := optionalIDValue(input.CategoryID.Value)
	if err != nil {
		return dto.DraftResponse{}, err
	}
	content, err := contentpkg.NormalizeContent(contract.ArticleContent{
		Title:      *input.Title.Value,
		Summary:    *input.Summary.Value,
		CategoryID: categoryID,
		CoverURL:   input.CoverURL.Value,
		BodyHTML:   *input.BodyHTML.Value,
	}, s.imagePrefix())
	if err != nil {
		return dto.DraftResponse{}, err
	}
	var result dto.DraftResponse
	err = s.store.Run(ctx, func(txctx context.Context, store contract.Store) error {
		draft, e := store.FindDraft(txctx, draftID, owner, true)
		if e != nil {
			return e
		}
		if draft == nil {
			return notFound("草稿不存在或已提交")
		}
		if e = assertRevision(*draft, revision); e != nil {
			return e
		}
		if e = s.assertDraftEditable(txctx, draft); e != nil {
			return e
		}
		if content.CategoryID != nil {
			if _, ok, categoryErr := s.category(txctx, *content.CategoryID, true); categoryErr != nil {
				return categoryErr
			} else if !ok {
				return badRequest("分类不存在或已删除，请重新选择")
			}
		}
		fingerprint := contentpkg.HashArticleContent(content)
		if draft.ContentSHA1 == fingerprint {
			result = s.publicDraft(txctx, *draft)
			return nil
		}
		var categoryValue any
		if content.CategoryID != nil {
			categoryValue = *content.CategoryID
		}
		changes := map[string]any{"title": content.Title, "summary": content.Summary, "body_html": content.BodyHTML, "revision": draft.Revision + 1, "content_sha1": fingerprint, "category_id": categoryValue, "cover_url": content.CoverURL}
		if e = store.UpdateDraft(txctx, draft.ID, owner, draft.Revision, changes); e != nil {
			return mapDraftUpdateError(e)
		}
		updated, e := store.FindDraft(txctx, draft.ID, owner, false)
		if e == nil && updated != nil {
			result = s.publicDraft(txctx, *updated)
		}
		return e
	})
	return result, err
}

// DraftDelete removes a private draft after a revision check.
func (s *Service) DraftDelete(ctx context.Context, actorID string, input dto.DraftRevisionRequest) error {
	if err := input.Validate(); err != nil {
		return err
	}
	revision, err := input.RevisionValue()
	if err != nil {
		return err
	}
	owner, err := parseID(actorID)
	if err != nil {
		return err
	}
	id, err := parseID(input.ID)
	if err != nil {
		return err
	}
	return s.store.Run(ctx, func(txctx context.Context, store contract.Store) error {
		draft, e := store.FindDraft(txctx, id, owner, true)
		if e != nil {
			return e
		}
		if draft == nil {
			return notFound("草稿不存在或已提交")
		}
		if e = assertRevision(*draft, revision); e != nil {
			return e
		}
		return store.DeleteDraft(txctx, id)
	})
}
