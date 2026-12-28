package service

import (
	"context"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/module/article/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/article/dto"
)

// Status changes an article online state without creating a version.
func (s *Service) Status(ctx context.Context, actorID string, input dto.StatusRequest) (dto.ArticleSummaryResponse, error) {
	if err := input.Validate(); err != nil {
		return dto.ArticleSummaryResponse{}, err
	}
	actorName, err := s.resolveName(ctx, actorID)
	if err != nil {
		return dto.ArticleSummaryResponse{}, err
	}
	id, err := parseID(input.ID)
	if err != nil {
		return dto.ArticleSummaryResponse{}, err
	}
	actorIDNumber := parseNumeric(actorID)
	var result dto.ArticleSummaryResponse
	err = s.store.Run(ctx, func(txctx context.Context, store contract.Store) error {
		item, e := store.FindArticle(txctx, id, true)
		if e != nil {
			return e
		}
		if item == nil || item.CurrentVersionID == nil {
			return notFound("文章不存在")
		}
		now := time.Now().UTC()
		changes := map[string]any{"is_online": *input.IsOnline, "online_changed_by": actorIDNumber, "online_changed_by_name": actorName, "online_changed_at": now}
		if e = store.UpdateArticle(txctx, id, changes); e != nil {
			return e
		}
		item.IsOnline = *input.IsOnline
		item.OnlineChangedBy = &actorIDNumber
		item.OnlineChangedByName = &actorName
		item.OnlineChangedAt = &now
		name, _, e := s.category(txctx, item.CategoryID, false)
		if e != nil {
			return e
		}
		result = s.articleSummary(*item, name)
		return nil
	})
	return result, err
}
