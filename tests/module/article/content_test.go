package article_test

import (
	"context"
	"strings"
	"testing"

	"github.com/nixwai/xy-go-gin-server/app/module/article"
	"github.com/nixwai/xy-go-gin-server/app/module/articlecategory"
)

func TestNormalizeContentMigratesOwnedImagesAndRemovesExternalImages(t *testing.T) {
	content, err := article.NormalizeContent(article.ArticleContent{
		Title: " 标题 ", Summary: " 摘要 ", BodyHTML: `<p style="text-align:center">正文</p><img src="https://test.local/images/body.png"><img src="https://evil.example/x.png"><a href="javascript:alert(1)">坏链接</a>`,
		CoverURL: stringPtr("https://test.local/images/cover.png"),
	}, "https://test.local/images/")
	if err != nil {
		t.Fatal(err)
	}
	if content.Title != "标题" || content.Summary != "摘要" {
		t.Fatalf("content was not trimmed: %+v", content)
	}
	if content.CoverURL == nil || *content.CoverURL != "/images/cover.png" {
		t.Fatalf("cover path = %v", content.CoverURL)
	}
	if !strings.Contains(content.BodyHTML, `src="https://test.local/images/body.png"`) {
		t.Fatalf("owned image was not retained: %s", content.BodyHTML)
	}
	if strings.Contains(content.BodyHTML, "evil.example") || strings.Contains(content.BodyHTML, "javascript:") {
		t.Fatalf("unsafe image or link survived: %s", content.BodyHTML)
	}
}

func TestClientHTMLAdaptsFigureAndExternalLinks(t *testing.T) {
	got := article.ClientHTML(`<figure class="image"><img src="/images/a.png"><figcaption>说明</figcaption></figure><a href="https://example.com">链接</a>`, "https://test.local/images/")
	if !strings.Contains(got, `<div class="image">`) {
		t.Fatalf("figure was not adapted: %s", got)
	}
	if !strings.Contains(got, `class="article-image-caption"`) {
		t.Fatalf("caption was not adapted: %s", got)
	}
	if !strings.Contains(got, `target="_blank"`) || !strings.Contains(got, `rel="noopener noreferrer"`) {
		t.Fatalf("external link was not normalized: %s", got)
	}
}

func TestNormalizeContentRejectsGIFCover(t *testing.T) {
	_, err := article.NormalizeContent(article.ArticleContent{Title: "标题", BodyHTML: "正文", CoverURL: stringPtr("https://test.local/images/cover.gif")}, "https://test.local/images/")
	if err == nil {
		t.Fatal("expected GIF cover to be rejected")
	}
}

func stringPtr(value string) *string { return &value }

var _ = context.Background
var _ = articlecategory.CategoryOption{}
