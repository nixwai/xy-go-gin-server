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
	categoryHandler, categoryStore := articlecategory.Wire(articlecategory.Dependencies{DB: deps.DB, AdminName: articlecategory.AdminNameResolver(adminNameResolver(accounts.adminService))})
	articleHandler, articleStore := article.Wire(article.Dependencies{DB: deps.DB, Categories: categoryHandler, AdminName: adminNameResolver(accounts.adminService), Uploads: uploadService, CategoryOptions: func(ctx context.Context, query article.CategoryOptionsQuery) (any, error) {
		return categoryHandler.OptionsData(ctx, articlecategory.CategoryQuery{Page: query.Page, PageSize: query.PageSize, Name: query.Name, CreatedByName: query.CreatedByName, CreatedFrom: query.CreatedFrom, CreatedTo: query.CreatedTo})
	}})
	categoryHandler.SetReferences(articleStore)
	_ = categoryStore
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
