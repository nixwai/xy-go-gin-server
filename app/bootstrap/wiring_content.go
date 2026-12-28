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
	upload     *upload.Module
	category   *articlecategory.Module
	article    *article.Module
	asset      *asset.Module
	localFiles http.Handler
}

func buildContent(deps *Deps, accounts *accountsWiring) (*contentWiring, error) {
	uploadModule, err := upload.NewModule(uploadDependencies(deps))
	if err != nil {
		return nil, err
	}
	adminName := articlecategory.AdminNameResolver(adminNameResolver(accounts.admin.Service))
	categoryModule := articlecategory.NewModule(articlecategory.Dependencies{
		DB:        deps.DB,
		AdminName: adminName,
	})
	articleModule := article.NewModule(article.Dependencies{
		DB:         deps.DB,
		Categories: categoryModule.Service,
		AdminName:  adminNameResolver(accounts.admin.Service),
		Uploads:    uploadModule.Service,
		CategoryOptions: func(ctx context.Context, query article.CategoryOptionsQuery) (any, error) {
			return categoryModule.Service.Options(ctx, articlecategory.CategoryQuery{
				Page:          query.Page,
				PageSize:      query.PageSize,
				Name:          query.Name,
				CreatedByName: query.CreatedByName,
				CreatedFrom:   query.CreatedFrom,
				CreatedTo:     query.CreatedTo,
			})
		},
	})
	categoryModule.SetReferences(articleModule.Store)
	assetModule := asset.NewGormModule(deps.DB, accounts.admin.Service, accounts.authorization, uploadModule.Service)
	var localFiles http.Handler
	if deps.Config.App.Environment == "development" {
		localFiles = uploadModule.LocalFileServer()
	}
	return &contentWiring{
		upload:     uploadModule,
		category:   categoryModule,
		article:    articleModule,
		asset:      assetModule,
		localFiles: localFiles,
	}, nil
}
