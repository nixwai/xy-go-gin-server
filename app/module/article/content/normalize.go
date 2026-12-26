package content

import (
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/module/article/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/article/dto"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// NormalizeContent validates editable fields, migrates image URLs, and sanitizes HTML.
func NormalizeContent(input contract.ArticleContent, imagePrefix string) (contract.ArticleContent, error) {
	if utf8.RuneCountInString(input.Title) > dto.ArticleTitleLimit {
		return contract.ArticleContent{}, response.New(response.CodeBadRequest, "标题不能超过40个字符")
	}
	if utf8.RuneCountInString(input.Summary) > dto.ArticleSummaryLimit {
		return contract.ArticleContent{}, response.New(response.CodeBadRequest, "摘要不能超过100个字符")
	}
	if len([]byte(input.BodyHTML)) > dto.ArticleBodyLimit {
		return contract.ArticleContent{}, response.New(response.CodeBadRequest, "正文 HTML 不能超过1 MiB")
	}

	cover := (*string)(nil)
	if input.CoverURL != nil {
		storagePath, ok := toArticleImageStoragePath(*input.CoverURL, imagePrefix)
		if !ok {
			return contract.ArticleContent{}, response.New(response.CodeBadRequest, "封面必须使用文章上传的图片")
		}
		decoded, err := url.PathUnescape(storagePath)
		if err != nil {
			return contract.ArticleContent{}, response.New(response.CodeBadRequest, "封面图片路径无效")
		}
		if strings.HasSuffix(strings.ToLower(decoded), ".gif") {
			return contract.ArticleContent{}, response.New(response.CodeBadRequest, "封面不支持 GIF 图片")
		}
		cover = &storagePath
	}

	body := sanitizeArticleHTML(input.BodyHTML, imagePrefix, false, true)
	if len([]byte(body)) > dto.ArticleBodyLimit {
		return contract.ArticleContent{}, response.New(response.CodeBadRequest, "清理后的正文 HTML 不能超过1 MiB")
	}
	return contract.ArticleContent{
		Title: ginext.JSTrim(input.Title), Summary: ginext.JSTrim(input.Summary),
		CategoryID: input.CategoryID, CoverURL: cover, BodyHTML: body,
	}, nil
}

// AssertPublishableContent rejects a draft that cannot become a published version.
func AssertPublishableContent(content contract.ArticleContent) error {
	text := visibleText(content.BodyHTML)
	if strings.TrimSpace(removeInvisible(content.Title)) == "" || strings.TrimSpace(removeInvisible(text)) == "" {
		return response.New(response.CodeBadRequest, "请填写文章标题和正文")
	}
	if content.CategoryID == nil {
		return response.New(response.CodeBadRequest, "请选择文章分类")
	}
	if content.CoverURL == nil || *content.CoverURL == "" {
		return response.New(response.CodeBadRequest, "请上传文章封面")
	}
	return nil
}

func visibleText(source string) string {
	fragment, err := html.ParseFragment(strings.NewReader(source), &html.Node{Type: html.ElementNode, DataAtom: atom.Div, Data: "div"})
	if err != nil {
		return ""
	}
	var builder strings.Builder
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.TextNode {
			builder.WriteString(node.Data)
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	for _, node := range fragment {
		walk(node)
	}
	return builder.String()
}

func removeInvisible(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, value)
}
