package service

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	contentpkg "github.com/nixwai/xy-go-gin-server/app/module/article/content"
	"github.com/nixwai/xy-go-gin-server/app/module/article/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/article/dto"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// Submit turns a private draft into a pending review version.
func (s *Service) Submit(ctx context.Context, actorID string, input dto.ReviewSubmitRequest) (map[string]any, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	revision, err := input.RevisionValue()
	if err != nil {
		return nil, err
	}
	owner, err := parseID(actorID)
	if err != nil {
		return nil, err
	}
	draftID, err := parseID(input.ID)
	if err != nil {
		return nil, err
	}
	actorName, err := s.resolveName(ctx, actorID)
	if err != nil {
		return nil, err
	}
	if existing, e := s.store.FindVersionByDraft(ctx, draftID, owner); e != nil {
		return nil, e
	} else if existing != nil {
		return submissionResult(existing), nil
	}
	var result map[string]any
	err = s.store.Run(ctx, func(txctx context.Context, store contract.Store) error {
		if existing, e := store.FindVersionByDraft(txctx, draftID, owner); e != nil {
			return e
		} else if existing != nil {
			result = submissionResult(existing)
			return nil
		}
		draft, e := store.FindDraft(txctx, draftID, owner, true)
		if e != nil {
			return e
		}
		if draft == nil {
			if existing, e := store.FindVersionByDraft(txctx, draftID, owner); e != nil {
				return e
			} else if existing != nil {
				result = submissionResult(existing)
				return nil
			}
			return notFound("草稿不存在或无权访问")
		}
		if e = assertRevision(*draft, revision); e != nil {
			return e
		}
		var articleItem *model.Article
		if draft.ArticleID != nil {
			articleItem, e = store.FindArticle(txctx, *draft.ArticleID, true)
			if e != nil {
				return e
			}
			if articleItem == nil {
				return notFound("文章不存在")
			}
			if e = assertVersion(articleItem.CurrentVersionID, uintPtrString(draft.BaseVersionID)); e != nil {
				return e
			}
			if e = assertVersion(articleItem.CurrentVersionID, input.ExpectedCurrentVersionID.Value); e != nil {
				return e
			}
			pending, e := store.HasPendingVersion(txctx, articleItem.ID)
			if e != nil {
				return e
			}
			if pending {
				return reviewPending()
			}
		} else if draft.BaseVersionID != nil || input.ExpectedCurrentVersionID.Value != nil {
			return versionConflict()
		}
		content := contract.ArticleContent{Title: draft.Title, Summary: draft.Summary, CategoryID: draft.CategoryID, CoverURL: draft.CoverURL, BodyHTML: draft.BodyHTML}
		if e = contentpkg.AssertPublishableContent(content); e != nil {
			return e
		}
		if content.CategoryID == nil {
			return badRequest("请选择文章分类")
		}
		if _, ok, e := s.category(txctx, *content.CategoryID, true); e != nil {
			return e
		} else if !ok {
			return notFound("分类不存在或已删除，请重新选择")
		}
		if articleItem == nil {
			now := time.Now().UTC()
			articleItem = &model.Article{Title: content.Title, CategoryID: *content.CategoryID, CoverURL: deref(content.CoverURL), Version: 0, IsOnline: false, CreatedBy: owner, CreatedByName: actorName, CreatedAt: now}
			if e = store.CreateArticle(txctx, articleItem); e != nil {
				return e
			}
		}
		versionNumber, e := store.NextVersion(txctx, articleItem.ID)
		if e != nil {
			return e
		}
		now := time.Now().UTC()
		version := &model.ArticleVersion{ArticleID: articleItem.ID, Version: versionNumber, Title: content.Title, Summary: content.Summary, CategoryID: *content.CategoryID, CoverURL: deref(content.CoverURL), BodyHTML: content.BodyHTML, BaseVersionID: articleItem.CurrentVersionID, SourceVersionID: draft.SourceVersionID, SubmittedFromDraftID: draft.ID, SubmittedBy: owner, SubmittedByName: actorName, SubmittedAt: now, Status: model.ArticleVersionPending}
		if e = store.CreateVersion(txctx, version); e != nil {
			if isDuplicate(e) || errors.Is(e, contract.ErrVersionConflict) {
				return responseConflict(response.CodeConflict, "文章版本已存在")
			}
			return e
		}
		if e = store.DeleteDraft(txctx, draft.ID); e != nil {
			return e
		}
		result = submissionResult(version)
		return nil
	})
	return result, err
}

// Publish approves a pending version and makes it the current online version.
func (s *Service) Publish(ctx context.Context, actorID string, input dto.ReviewActionRequest) (map[string]any, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	actorName, err := s.resolveName(ctx, actorID)
	if err != nil {
		return nil, err
	}
	versionID, err := parseID(input.VersionID)
	if err != nil {
		return nil, err
	}
	actorIDNumber := parseNumeric(actorID)
	var result map[string]any
	err = s.store.Run(ctx, func(txctx context.Context, store contract.Store) error {
		version, e := store.FindVersionByID(txctx, versionID, true)
		if e != nil {
			return e
		}
		if version == nil {
			return notFound("文章版本不存在")
		}
		articleItem, e := store.FindArticle(txctx, version.ArticleID, true)
		if e != nil {
			return e
		}
		if version.Status == model.ArticleVersionPublished && articleItem != nil && articleItem.CurrentVersionID != nil && *articleItem.CurrentVersionID == version.ID {
			result = publishResult(version, articleItem.IsOnline)
			return nil
		}
		if version.Status != model.ArticleVersionPending {
			return reviewStateConflict()
		}
		if articleItem == nil {
			return notFound("文章不存在")
		}
		if e = assertVersion(articleItem.CurrentVersionID, uintPtrString(version.BaseVersionID)); e != nil {
			return e
		}
		if e = assertVersion(articleItem.CurrentVersionID, input.ExpectedCurrentVersionID.Value); e != nil {
			return e
		}
		if _, ok, e := s.category(txctx, version.CategoryID, true); e != nil {
			return e
		} else if !ok {
			return notFound("分类不存在或已删除，请重新选择")
		}
		now := time.Now().UTC()
		publishedBy := actorIDNumber
		publishedName := actorName
		if e = store.UpdateVersion(txctx, version.ID, map[string]any{"status": model.ArticleVersionPublished, "published_by": publishedBy, "published_by_name": publishedName, "published_at": now}); e != nil {
			return e
		}
		if e = store.UpdateArticle(txctx, articleItem.ID, map[string]any{"title": version.Title, "category_id": version.CategoryID, "cover_url": version.CoverURL, "current_version_id": version.ID, "version": version.Version, "is_online": true, "published_by": publishedBy, "published_by_name": publishedName, "published_at": now, "online_changed_by": publishedBy, "online_changed_by_name": publishedName, "online_changed_at": now}); e != nil {
			return e
		}
		version.PublishedBy = &publishedBy
		version.PublishedByName = &publishedName
		version.PublishedAt = &now
		version.Status = model.ArticleVersionPublished
		result = publishResult(version, true)
		return nil
	})
	return result, err
}

// Reject marks a pending version rejected and restores an editable draft.
func (s *Service) Reject(ctx context.Context, actorID string, input dto.ReviewRejectRequest) (map[string]any, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	actorName, err := s.resolveName(ctx, actorID)
	if err != nil {
		return nil, err
	}
	versionID, err := parseID(input.VersionID)
	if err != nil {
		return nil, err
	}
	reason, err := normalizeReason(input.Reason.Value)
	if err != nil {
		return nil, err
	}
	actorIDNumber := parseNumeric(actorID)
	var result map[string]any
	err = s.store.Run(ctx, func(txctx context.Context, store contract.Store) error {
		version, e := store.FindVersionByID(txctx, versionID, true)
		if e != nil {
			return e
		}
		if version == nil {
			return notFound("文章版本不存在")
		}
		if version.Status != model.ArticleVersionPending {
			return reviewStateConflict()
		}
		articleItem, e := store.FindArticle(txctx, version.ArticleID, true)
		if e != nil {
			return e
		}
		if articleItem == nil {
			return notFound("文章不存在")
		}
		if e = assertVersion(articleItem.CurrentVersionID, uintPtrString(version.BaseVersionID)); e != nil {
			return e
		}
		if e = assertVersion(articleItem.CurrentVersionID, input.ExpectedCurrentVersionID.Value); e != nil {
			return e
		}
		now := time.Now().UTC()
		if e = store.UpdateVersion(txctx, version.ID, map[string]any{"status": model.ArticleVersionRejected, "rejected_by": actorIDNumber, "rejected_by_name": actorName, "rejected_at": now, "reject_reason": reason}); e != nil {
			return e
		}
		var categoryID *uint64
		if _, ok, e := s.category(txctx, version.CategoryID, false); e != nil {
			return e
		} else if ok {
			value := version.CategoryID
			categoryID = &value
		}
		cover := version.CoverURL
		content := contract.ArticleContent{Title: version.Title, Summary: version.Summary, CategoryID: categoryID, CoverURL: &cover, BodyHTML: version.BodyHTML}
		draft := &model.ArticleDraft{ArticleID: &version.ArticleID, OwnerID: version.SubmittedBy, Title: content.Title, Summary: content.Summary, CategoryID: categoryID, CoverURL: &cover, BodyHTML: content.BodyHTML, SourceVersionID: &version.ID, BaseVersionID: articleItem.CurrentVersionID, Revision: 1, ContentSHA1: contentpkg.HashArticleContent(content), CreatedAt: now, UpdatedAt: now}
		if e = store.CreateDraft(txctx, draft); e != nil {
			if isDuplicate(e) || errors.Is(e, contract.ErrDraftConflict) {
				return responseConflict(response.CodeConflict, "文章草稿已存在")
			}
			return e
		}
		result = map[string]any{"versionId": strconv.FormatUint(version.ID, 10), "status": model.ArticleVersionRejected, "draftId": strconv.FormatUint(draft.ID, 10)}
		return nil
	})
	return result, err
}

// VersionForReview returns a review version with article state.
func (s *Service) ReviewVersion(ctx context.Context, versionValue string) (dto.ReviewDetailResponse, error) {
	return s.ReviewDetail(ctx, versionValue)
}
