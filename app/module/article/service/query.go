package service

import (
	"context"
	"strconv"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
	contentpkg "github.com/nixwai/xy-go-gin-server/app/module/article/content"
	"github.com/nixwai/xy-go-gin-server/app/module/article/dto"
)

// List returns administrator article summaries.
func (s *Service) List(ctx context.Context, query dto.ArticleQuery) (dto.Page[dto.ArticleSummaryResponse], error) {
	if err := query.Validate(); err != nil {
		return dto.Page[dto.ArticleSummaryResponse]{}, err
	}
	var err error
	query.PageQuery, err = query.PageQuery.Normalized()
	if err != nil {
		return dto.Page[dto.ArticleSummaryResponse]{}, err
	}
	items, total, err := s.store.ListArticles(ctx, query)
	if err != nil {
		return dto.Page[dto.ArticleSummaryResponse]{}, err
	}
	names, err := s.categoryNames(ctx, items)
	if err != nil {
		return dto.Page[dto.ArticleSummaryResponse]{}, err
	}
	result := make([]dto.ArticleSummaryResponse, 0, len(items))
	for _, item := range items {
		result = append(result, s.articleSummary(item, names[item.CategoryID]))
	}
	return makePage(result, total, query.Page, query.PageSize), nil
}

// Detail returns current article metadata.
func (s *Service) Detail(ctx context.Context, idValue string) (dto.ArticleSummaryResponse, error) {
	id, err := parseID(idValue)
	if err != nil {
		return dto.ArticleSummaryResponse{}, err
	}
	item, err := s.store.FindArticle(ctx, id, false)
	if err != nil {
		return dto.ArticleSummaryResponse{}, err
	}
	if item == nil || item.CurrentVersionID == nil {
		return dto.ArticleSummaryResponse{}, notFound("文章不存在")
	}
	name, _, err := s.category(ctx, item.CategoryID, false)
	if err != nil {
		return dto.ArticleSummaryResponse{}, err
	}
	return s.articleSummary(*item, name), nil
}

// Content returns current or selected version content for administrators.
func (s *Service) Content(ctx context.Context, idValue, versionValue string) (dto.ArticleContentResponse, error) {
	id, err := parseID(idValue)
	if err != nil {
		return dto.ArticleContentResponse{}, err
	}
	articleItem, err := s.store.FindArticle(ctx, id, false)
	if err != nil {
		return dto.ArticleContentResponse{}, err
	}
	if articleItem == nil {
		return dto.ArticleContentResponse{}, notFound("文章不存在")
	}
	versionID := articleItem.CurrentVersionID
	if versionValue != "" {
		versionID, err = optionalID(versionValue)
		if err != nil {
			return dto.ArticleContentResponse{}, err
		}
	}
	if versionID == nil {
		return dto.ArticleContentResponse{}, notFound("文章不存在")
	}
	versionItem, err := s.store.FindVersion(ctx, id, *versionID)
	if err != nil {
		return dto.ArticleContentResponse{}, err
	}
	if versionItem == nil {
		return dto.ArticleContentResponse{}, notFound("文章版本不存在")
	}
	name, ok, err := s.category(ctx, versionItem.CategoryID, false)
	if err != nil {
		return dto.ArticleContentResponse{}, err
	}
	if !ok {
		name = "分类已删除"
	}
	return s.contentResponse(*versionItem, *articleItem, name), nil
}

// Versions returns immutable version summaries for an article.
func (s *Service) Versions(ctx context.Context, query dto.VersionQuery) (dto.Page[dto.ArticleVersionSummaryResponse], error) {
	if err := query.Validate(); err != nil {
		return dto.Page[dto.ArticleVersionSummaryResponse]{}, err
	}
	id, err := parseID(query.ArticleID)
	if err != nil {
		return dto.Page[dto.ArticleVersionSummaryResponse]{}, err
	}
	query.PageQuery, err = query.PageQuery.Normalized()
	if err != nil {
		return dto.Page[dto.ArticleVersionSummaryResponse]{}, err
	}
	item, err := s.store.FindArticle(ctx, id, false)
	if err != nil {
		return dto.Page[dto.ArticleVersionSummaryResponse]{}, err
	}
	if item == nil || item.CurrentVersionID == nil {
		return dto.Page[dto.ArticleVersionSummaryResponse]{}, notFound("文章不存在")
	}
	versions, total, err := s.store.ListVersions(ctx, id, query.PageQuery)
	if err != nil {
		return dto.Page[dto.ArticleVersionSummaryResponse]{}, err
	}
	result := make([]dto.ArticleVersionSummaryResponse, 0, len(versions))
	for _, version := range versions {
		result = append(result, versionSummary(version))
	}
	return makePage(result, total, query.Page, query.PageSize), nil
}

// ReviewList returns pending review versions with current article state.
func (s *Service) ReviewList(ctx context.Context, query dto.ReviewQuery) (dto.Page[dto.ReviewListItemResponse], error) {
	if err := query.Validate(); err != nil {
		return dto.Page[dto.ReviewListItemResponse]{}, err
	}
	var err error
	query.PageQuery, err = query.PageQuery.Normalized()
	if err != nil {
		return dto.Page[dto.ReviewListItemResponse]{}, err
	}
	items, total, err := s.store.ListReviewVersions(ctx, query)
	if err != nil {
		return dto.Page[dto.ReviewListItemResponse]{}, err
	}
	result := make([]dto.ReviewListItemResponse, 0, len(items))
	for _, item := range items {
		articleItem, e := s.store.FindArticle(ctx, item.ArticleID, false)
		if e != nil {
			return dto.Page[dto.ReviewListItemResponse]{}, e
		}
		name, ok, e := s.category(ctx, item.CategoryID, false)
		if e != nil {
			return dto.Page[dto.ReviewListItemResponse]{}, e
		}
		if !ok {
			name = "分类已删除"
		}
		var current *string
		currentVersion := 0
		isNew := true
		if articleItem != nil {
			current = uintPtrString(articleItem.CurrentVersionID)
			currentVersion = articleItem.Version
			isNew = articleItem.CurrentVersionID == nil
		}
		result = append(result, dto.ReviewListItemResponse{ArticleID: strconv.FormatUint(item.ArticleID, 10), VersionID: strconv.FormatUint(item.ID, 10), Version: item.Version, Title: item.Title, CategoryID: strconv.FormatUint(item.CategoryID, 10), CategoryName: name, CoverURL: contentpkg.PublicImageURL(item.CoverURL, s.imagePrefix()), Status: item.Status, SubmittedBy: strconv.FormatUint(item.SubmittedBy, 10), SubmittedByName: item.SubmittedByName, SubmittedAt: ginext.Time(item.SubmittedAt), CurrentVersionID: current, CurrentVersion: currentVersion, IsNewArticle: isNew})
	}
	return makePage(result, total, query.Page, query.PageSize), nil
}

// ReviewDetail returns a full review version preview.
func (s *Service) ReviewDetail(ctx context.Context, versionValue string) (dto.ReviewDetailResponse, error) {
	versionID, err := parseID(versionValue)
	if err != nil {
		return dto.ReviewDetailResponse{}, err
	}
	version, err := s.store.FindVersionByID(ctx, versionID, false)
	if err != nil {
		return dto.ReviewDetailResponse{}, err
	}
	if version == nil {
		return dto.ReviewDetailResponse{}, notFound("文章版本不存在")
	}
	articleItem, err := s.store.FindArticle(ctx, version.ArticleID, false)
	if err != nil {
		return dto.ReviewDetailResponse{}, err
	}
	if articleItem == nil {
		return dto.ReviewDetailResponse{}, notFound("文章不存在")
	}
	name, ok, err := s.category(ctx, version.CategoryID, false)
	if err != nil {
		return dto.ReviewDetailResponse{}, err
	}
	if !ok {
		name = "分类已删除"
	}
	content := s.contentResponse(*version, *articleItem, name)
	return dto.ReviewDetailResponse{ArticleContentResponse: content, CurrentVersionID: uintPtrString(articleItem.CurrentVersionID), CurrentVersion: articleItem.Version, IsNewArticle: articleItem.CurrentVersionID == nil}, nil
}
