package repository

import (
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"strconv"
	"strings"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/article/dto"
)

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
func matchArticle(item model.Article, q dto.ArticleQuery) bool {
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
		from, ok := ginext.ParseISO8601Lenient(q.PublishedFrom)
		if !ok || item.PublishedAt == nil || item.PublishedAt.Before(from) {
			return false
		}
	}
	if q.PublishedTo != "" {
		to, ok := ginext.ParseISO8601Lenient(q.PublishedTo)
		if !ok || item.PublishedAt == nil || item.PublishedAt.After(to) {
			return false
		}
	}
	return true
}
func matchReview(item model.ArticleVersion, q dto.ReviewQuery) bool {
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
		from, ok := ginext.ParseISO8601Lenient(q.SubmittedFrom)
		if !ok || item.SubmittedAt.Before(from) {
			return false
		}
	}
	if q.SubmittedTo != "" {
		to, ok := ginext.ParseISO8601Lenient(q.SubmittedTo)
		if !ok || item.SubmittedAt.After(to) {
			return false
		}
	}
	return true
}
func matchDraft(item model.ArticleDraft, q dto.DraftQuery) bool {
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
