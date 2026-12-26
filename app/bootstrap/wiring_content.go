package bootstrap

import (
	"context"
	"net/http"

	"github.com/nixwai/xy-go-gin-server/app/module/article"
	"github.com/nixwai/xy-go-gin-server/app/module/articlecategory"
	"github.com/nixwai/xy-go-gin-server/app/module/asset"
	"github.com/nixwai/xy-go-gin-server/app/module/upload"
)

type contentWiring struct {
	uploadService   *upload.Service
	categoryHandler *articlecategory.Handler
	articleHandler  *article.Handler
	assetModule     *asset.Module
	localFiles      http.Handler
}

func buildContent(deps *Deps, accounts *accountsWiring) (*contentWiring, error) {
	uploadService, err := newUploadService(deps)
	if err != nil {
		return nil, err
	}
	var categoryStore articlecategory.Store
	if deps.DB == nil {
		categoryStore = articlecategory.NewMemoryRepository()
	} else {
		categoryStore = articlecategory.NewRepository(deps.DB)
	}
	var articleStore article.Store
	if deps.DB == nil {
		articleStore = article.NewMemoryRepository()
	} else {
		articleStore = article.NewRepository(deps.DB)
	}
	adminName := articlecategory.AdminNameResolver(adminNameResolver(accounts.adminService))
	categoryService := articlecategory.NewService(categoryStore, articleStore, adminName)
	categoryHandler := articlecategory.NewHandler(categoryService)
	articleService := article.NewService(articleStore, categoryService, adminNameResolver(accounts.adminService), uploadService)
	articleHandler := article.NewArticleHandler(articleService, uploadService.ParseMultipart, func(ctx context.Context, query article.CategoryOptionsQuery) (any, error) {
		return categoryService.Options(ctx, articlecategory.CategoryQuery{Page: query.Page, PageSize: query.PageSize, Name: query.Name, CreatedByName: query.CreatedByName, CreatedFrom: query.CreatedFrom, CreatedTo: query.CreatedTo})
	})
	assetModule := asset.NewGormModule(deps.DB, accounts.adminService, accounts.authorizationService, uploadService)
	var localFiles http.Handler
	if deps.Config.App.Environment == "development" {
		localFiles = uploadService.LocalFileServer()
	}
	return &contentWiring{
		uploadService:   uploadService,
		categoryHandler: categoryHandler,
		articleHandler:  articleHandler,
		assetModule:     assetModule,
		localFiles:      localFiles,
	}, nil
}
