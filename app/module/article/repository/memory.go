package repository

import (
	"context"
	"sync"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/article/contract"
)

type memoryTransactionKey struct{}

// MemoryRepository 为无数据库测试保存文章数据。
type MemoryRepository struct {
	mu          sync.RWMutex
	articles    map[uint64]model.Article
	versions    map[uint64]model.ArticleVersion
	drafts      map[uint64]model.ArticleDraft
	nextArticle uint64
	nextVersion uint64
	nextDraft   uint64
}

// NewMemoryRepository 创建空的内存文章仓储。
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

// Run 在内存仓储中执行事务，并在失败时回滚。
func (r *MemoryRepository) Run(ctx context.Context, work func(context.Context, contract.Store) error) error {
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
