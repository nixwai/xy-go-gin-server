package article

import (
	"context"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
)

// DraftList returns private draft metadata for one administrator.
func (s *Service) DraftList(ctx context.Context, actorID string, query DraftQuery) (Page[DraftResponse], error) {
	owner, err := parseID(actorID)
	if err != nil {
		return Page[DraftResponse]{}, err
	}
	query.PageQuery, _ = query.PageQuery.normalized()
	items, total, err := s.store.ListDrafts(ctx, owner, query)
	if err != nil {
		return Page[DraftResponse]{}, err
	}
	names, err := s.categoryNamesForDrafts(ctx, items)
	if err != nil {
		return Page[DraftResponse]{}, err
	}
	result := make([]DraftResponse, 0, len(items))
	for _, item := range items {
		name := ""
		if item.CategoryID != nil {
			name = names[*item.CategoryID]
		}
		result = append(result, s.draftResponse(item, name, false))
	}
	return makePage(result, total, query.Page, query.PageSize), nil
}

// DraftDetail returns one private draft and hides ownership details.
func (s *Service) DraftDetail(ctx context.Context, actorID, idValue string) (DraftResponse, error) {
	owner, err := parseID(actorID)
	if err != nil {
		return DraftResponse{}, err
	}
	id, err := parseID(idValue)
	if err != nil {
		return DraftResponse{}, err
	}
	item, err := s.store.FindDraft(ctx, id, owner, false)
	if err != nil {
		return DraftResponse{}, err
	}
	if item == nil {
		return DraftResponse{}, notFound("草稿不存在或已提交")
	}
	if err = s.assertDraftEditable(ctx, item); err != nil {
		return DraftResponse{}, err
	}
	return s.publicDraft(ctx, *item), nil
}

// DraftCreate reuses a blank new-article draft or creates one atomically.
func (s *Service) DraftCreate(ctx context.Context, actorID string) (DraftResponse, error) {
	owner, err := parseID(actorID)
	if err != nil {
		return DraftResponse{}, err
	}
	var result DraftResponse
	err = s.store.Run(ctx, func(txctx context.Context, store Store) error {
		existing, e := store.FindBlankNewDraft(txctx, owner)
		if e != nil {
			return e
		}
		if existing != nil {
			result = s.publicDraft(txctx, *existing)
			return nil
		}
		now := time.Now().UTC()
		item := &model.ArticleDraft{OwnerID: owner, Title: "", Summary: "", BodyHTML: "", Revision: 1, ContentSHA1: hashContent(ArticleContent{}), CreatedAt: now, UpdatedAt: now}
		if e = store.CreateDraft(txctx, item); e != nil {
			if isDuplicate(e) {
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
func (s *Service) DraftOpen(ctx context.Context, actorID string, input DraftOpenRequest) (struct {
	Draft DraftResponse `json:"draft"`
}, error) {
	owner, err := parseID(actorID)
	if err != nil {
		return struct {
			Draft DraftResponse `json:"draft"`
		}{}, err
	}
	articleID, err := parseID(input.ArticleID)
	if err != nil {
		return struct {
			Draft DraftResponse `json:"draft"`
		}{}, err
	}
	var result struct {
		Draft DraftResponse `json:"draft"`
	}
	err = s.store.Run(ctx, func(txctx context.Context, store Store) error {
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
		if input.SourceVersionID != nil {
			sourceID, e = optionalID(*input.SourceVersionID)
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
		if _, ok, e := s.category(txctx, source.CategoryID, true); e != nil {
			return e
		} else if !ok {
			return notFound("分类不存在或已删除，请重新选择")
		}
		cover := source.CoverURL
		now := time.Now().UTC()
		content := ArticleContent{Title: source.Title, Summary: source.Summary, CategoryID: &source.CategoryID, CoverURL: &cover, BodyHTML: source.BodyHTML}
		draft := &model.ArticleDraft{ArticleID: &articleID, OwnerID: owner, Title: source.Title, Summary: source.Summary, CategoryID: &source.CategoryID, CoverURL: &cover, BodyHTML: source.BodyHTML, SourceVersionID: &source.ID, BaseVersionID: item.CurrentVersionID, Revision: 1, ContentSHA1: hashContent(content), CreatedAt: now, UpdatedAt: now}
		if e = store.CreateDraft(txctx, draft); e != nil {
			return e
		}
		result.Draft = s.publicDraft(txctx, *draft)
		return nil
	})
	return result, err
}

// DraftReset replaces a draft with an article version snapshot.
func (s *Service) DraftReset(ctx context.Context, actorID string, input DraftResetRequest) (DraftResponse, error) {
	owner, err := parseID(actorID)
	if err != nil {
		return DraftResponse{}, err
	}
	draftID, err := parseID(input.ID)
	if err != nil {
		return DraftResponse{}, err
	}
	sourceID, err := parseID(input.SourceVersionID)
	if err != nil {
		return DraftResponse{}, err
	}
	var result DraftResponse
	err = s.store.Run(ctx, func(txctx context.Context, store Store) error {
		draft, e := store.FindDraft(txctx, draftID, owner, true)
		if e != nil {
			return e
		}
		if draft == nil {
			return notFound("草稿不存在或已提交")
		}
		if e = assertRevision(*draft, input.Revision); e != nil {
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
		if _, ok, e := s.category(txctx, source.CategoryID, true); e != nil {
			return e
		} else if !ok {
			return notFound("分类不存在或已删除，请重新选择")
		}
		cover := source.CoverURL
		content := ArticleContent{Title: source.Title, Summary: source.Summary, CategoryID: &source.CategoryID, CoverURL: &cover, BodyHTML: source.BodyHTML}
		changes := map[string]any{"title": content.Title, "summary": content.Summary, "category_id": source.CategoryID, "cover_url": cover, "body_html": content.BodyHTML, "source_version_id": source.ID, "base_version_id": articleItem.CurrentVersionID, "revision": draft.Revision + 1, "content_sha1": hashContent(content)}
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
func (s *Service) DraftSave(ctx context.Context, actorID string, input DraftSaveRequest) (DraftResponse, error) {
	owner, err := parseID(actorID)
	if err != nil {
		return DraftResponse{}, err
	}
	draftID, err := parseID(input.ID)
	if err != nil {
		return DraftResponse{}, err
	}
	categoryID, err := optionalIDValue(input.CategoryID)
	if err != nil {
		return DraftResponse{}, err
	}
	content, err := NormalizeContent(ArticleContent{Title: input.Title, Summary: input.Summary, CategoryID: categoryID, CoverURL: input.CoverURL, BodyHTML: input.BodyHTML}, s.imagePrefix())
	if err != nil {
		return DraftResponse{}, err
	}
	if content.CategoryID != nil {
		if _, ok, err := s.category(ctx, *content.CategoryID, true); err != nil {
			return DraftResponse{}, err
		} else if !ok {
			return DraftResponse{}, notFound("分类不存在或已删除，请重新选择")
		}
	}
	var result DraftResponse
	err = s.store.Run(ctx, func(txctx context.Context, store Store) error {
		draft, e := store.FindDraft(txctx, draftID, owner, true)
		if e != nil {
			return e
		}
		if draft == nil {
			return notFound("草稿不存在或已提交")
		}
		if e = assertRevision(*draft, input.Revision); e != nil {
			return e
		}
		if e = s.assertDraftEditable(txctx, draft); e != nil {
			return e
		}
		fingerprint := hashContent(content)
		if draft.ContentSHA1 == fingerprint {
			result = s.publicDraft(txctx, *draft)
			return nil
		}
		changes := map[string]any{"title": content.Title, "summary": content.Summary, "body_html": content.BodyHTML, "revision": draft.Revision + 1, "content_sha1": fingerprint, "category_id": nil, "cover_url": nil}
		if content.CategoryID != nil {
			changes["category_id"] = *content.CategoryID
		}
		if content.CoverURL != nil {
			changes["cover_url"] = *content.CoverURL
		}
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
func (s *Service) DraftDelete(ctx context.Context, actorID string, input DraftRevisionRequest) error {
	owner, err := parseID(actorID)
	if err != nil {
		return err
	}
	id, err := parseID(input.ID)
	if err != nil {
		return err
	}
	return s.store.Run(ctx, func(txctx context.Context, store Store) error {
		draft, e := store.FindDraft(txctx, id, owner, true)
		if e != nil {
			return e
		}
		if draft == nil {
			return notFound("草稿不存在或已提交")
		}
		if e = assertRevision(*draft, input.Revision); e != nil {
			return e
		}
		return store.DeleteDraft(txctx, id)
	})
}
