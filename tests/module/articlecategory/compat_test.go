package articlecategory_test

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/article"
	"github.com/nixwai/xy-go-gin-server/app/module/articlecategory"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

var _ article.CategoryPort = (*articlecategory.Handler)(nil)

// TestLegacyWireCompositionSupportsCategoryPortAndOptionsData 验证兼容组合支持 CategoryPort 和 OptionsData。
func TestLegacyWireCompositionSupportsCategoryPortAndOptionsData(t *testing.T) {
	ctx := context.Background()
	categoryHandler, categoryStore := articlecategory.Wire(articlecategory.Dependencies{})
	if categoryHandler == nil || categoryStore == nil {
		t.Fatal("legacy category Wire returned nil dependencies")
	}
	if err := categoryStore.Create(ctx, &model.ArticleCategory{Name: "legacy-category", CreatedBy: 1, CreatedByName: "admin"}); err != nil {
		t.Fatal(err)
	}

	articleHandler, articleStore := article.Wire(article.Dependencies{
		Categories: categoryHandler,
		CategoryOptions: func(ctx context.Context, query article.CategoryOptionsQuery) (any, error) {
			return categoryHandler.OptionsData(ctx, articlecategory.CategoryQuery{
				Page:          query.Page,
				PageSize:      query.PageSize,
				Name:          query.Name,
				CreatedByName: query.CreatedByName,
				CreatedFrom:   query.CreatedFrom,
				CreatedTo:     query.CreatedTo,
			})
		},
	})
	if articleHandler == nil || articleStore == nil {
		t.Fatal("legacy article Wire returned nil dependencies")
	}
	categoryHandler.SetReferences(articleStore)

	name, found, err := categoryHandler.FindByID(ctx, 1, false)
	if err != nil || !found || name != "legacy-category" {
		t.Fatalf("FindByID = (%q, %v, %v)", name, found, err)
	}
	names, err := categoryHandler.FindMany(ctx, []uint64{1})
	if err != nil || names[1] != "legacy-category" {
		t.Fatalf("FindMany = (%v, %v)", names, err)
	}
	name, found, err = categoryHandler.LockForReference(ctx, 1)
	if err != nil || !found || name != "legacy-category" {
		t.Fatalf("LockForReference = (%q, %v, %v)", name, found, err)
	}

	options, err := categoryHandler.OptionsData(ctx, articlecategory.CategoryQuery{Page: 1, PageSize: 20})
	if err != nil || len(options.Items) != 1 || options.Items[0].ID != "1" {
		t.Fatalf("OptionsData = (%+v, %v)", options, err)
	}

	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/", nil)
	page, err := articleHandler.CategoryOptions(c, article.CategoryOptionsQuery{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatal(err)
	}
	options, ok := page.(articlecategory.OptionPage)
	if !ok || len(options.Items) != 1 {
		t.Fatalf("article category options = (%#v, %v)", page, ok)
	}

	versionID := uint64(1)
	if err := articleStore.CreateArticle(ctx, &model.Article{
		ID: 1, Title: "referencing-article", CategoryID: 1, CurrentVersionID: &versionID,
		Version: 1, CreatedBy: 1,
	}); err != nil {
		t.Fatal(err)
	}
	deleteContext, _ := gin.CreateTestContext(httptest.NewRecorder())
	deleteContext.Request = httptest.NewRequest("POST", "/", nil)
	_, err = categoryHandler.SoftDelete(deleteContext, articlecategory.IDRequest{ID: "1"})
	var public *response.Error
	if !errors.As(err, &public) || public.Code != response.CodeConflict {
		t.Fatalf("referenced category delete error = %v", err)
	}
}

// TestModuleTwoPhaseReferenceWiring 验证模块两阶段引用检查装配。
func TestModuleTwoPhaseReferenceWiring(t *testing.T) {
	ctx := context.Background()
	categoryModule := articlecategory.NewModule(articlecategory.Dependencies{})
	articleModule := article.NewModule(article.Dependencies{Categories: categoryModule.Service})
	categoryModule.SetReferences(articleModule.Store)
	if err := categoryModule.Store.Create(ctx, &model.ArticleCategory{Name: "module-category", CreatedBy: 1}); err != nil {
		t.Fatal(err)
	}
	versionID := uint64(1)
	if err := articleModule.Store.CreateArticle(ctx, &model.Article{
		ID: 1, Title: "module-reference", CategoryID: 1, CurrentVersionID: &versionID,
		Version: 1, CreatedBy: 1,
	}); err != nil {
		t.Fatal(err)
	}
	err := categoryModule.Service.SoftDelete(ctx, "1")
	var public *response.Error
	if !errors.As(err, &public) || public.Code != response.CodeConflict {
		t.Fatalf("module reference wiring delete error = %v", err)
	}
}
