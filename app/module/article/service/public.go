package service

import (
	"context"
	"strconv"

	contentpkg "github.com/nixwai/xy-go-gin-server/app/module/article/content"
	"github.com/nixwai/xy-go-gin-server/app/module/article/dto"
)

// PublicList returns anonymous cards for online articles.
func (s *Service) PublicList(ctx context.Context, query dto.PageQuery) (dto.Page[dto.PublicArticleCard], error) {
	var err error
	query, err = query.Normalized()
	if err != nil {
		return dto.Page[dto.PublicArticleCard]{}, err
	}
	items, total, err := s.store.ListPublicArticles(ctx, query)
	if err != nil {
		return dto.Page[dto.PublicArticleCard]{}, err
	}
	result := make([]dto.PublicArticleCard, 0, len(items))
	for _, item := range items {
		result = append(result, dto.PublicArticleCard{ID: strconv.FormatUint(item.ID, 10), Title: item.Title, CoverURL: contentpkg.PublicImageURL(item.CoverURL, s.imagePrefix())})
	}
	return makePage(result, total, query.Page, query.PageSize), nil
}

// PublicDetail returns online content and optionally records one read.
func (s *Service) PublicDetail(ctx context.Context, idValue string, recordRead bool) (dto.PublicArticleDetail, error) {
	id, err := parseID(idValue)
	if err != nil {
		return dto.PublicArticleDetail{}, err
	}
	item, err := s.store.FindArticle(ctx, id, false)
	if err != nil {
		return dto.PublicArticleDetail{}, err
	}
	if item == nil || !item.IsOnline || item.CurrentVersionID == nil {
		return dto.PublicArticleDetail{}, notFound("文章不存在")
	}
	version, err := s.store.FindVersion(ctx, id, *item.CurrentVersionID)
	if err != nil {
		return dto.PublicArticleDetail{}, err
	}
	if version == nil {
		return dto.PublicArticleDetail{}, notFound("文章不存在")
	}
	if recordRead && s.readRecorder != nil {
		s.readRecorder.enqueue(id)
	}
	return dto.PublicArticleDetail{ID: strconv.FormatUint(id, 10), Title: version.Title, Summary: version.Summary, BodyHTML: contentpkg.ClientHTML(version.BodyHTML, s.imagePrefix())}, nil
}
