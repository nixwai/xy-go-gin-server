package bootstrap

import (
	"context"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/admin"
	"github.com/nixwai/xy-go-gin-server/app/module/article"
	"github.com/nixwai/xy-go-gin-server/app/module/menu"
)

type menuReader struct{ service *menu.Service }

func (r menuReader) List(ctx context.Context) ([]model.Menu, error) { return r.service.Records(ctx) }

type adminNameResolverFunc func(context.Context, string) (string, error)

func (f adminNameResolverFunc) resolve(ctx context.Context, id string) (string, error) {
	item, err := f(ctx, id)
	if err != nil {
		return "", err
	}
	return item, nil
}

func adminNameResolver(service *admin.Service) article.AdminNameResolver {
	return func(ctx context.Context, id string) (string, error) {
		item, err := service.FindByID(ctx, id)
		if err != nil || item == nil {
			return id, err
		}
		return item.Username, nil
	}
}
