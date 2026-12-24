package article

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/microcosm-cc/bluemonday"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/nixwai/xy-go-gin-server/app/response"
)

const (
	articleTitleLimit   = 40
	articleSummaryLimit = 100
	articleBodyLimit    = 1024 * 1024
	rejectReasonLimit   = 500
	articleImagePath    = "/images/"
)

var (
	allowedArticleTags = []string{
		"p", "br", "h1", "h2", "h3", "h4", "strong", "b", "em", "i", "u", "s",
		"ol", "ul", "li", "blockquote", "a", "figure", "figcaption", "img", "table",
		"thead", "tbody", "tfoot", "tr", "th", "td", "colgroup", "col",
	}
	allowedArticleClasses = map[string]struct{}{
		"image": {}, "image-inline": {}, "image-style-align-left": {}, "image-style-align-center": {},
		"image-style-align-right": {}, "image-style-side": {}, "table": {},
		"ck-list-marker-bold": {}, "ck-list-marker-italic": {},
	}
	articlePolicy = buildArticlePolicy()
	idPattern     = regexp.MustCompile(`^[1-9][0-9]{0,19}$`)
)

// ArticleContent is the editable content shared by drafts and versions.
type ArticleContent struct {
	Title      string
	Summary    string
	CategoryID *uint64
	CoverURL   *string
	BodyHTML   string
}

func buildArticlePolicy() *bluemonday.Policy {
	policy := bluemonday.NewPolicy()
	policy.AllowElements(allowedArticleTags...)
	policy.AllowAttrs("href").OnElements("a")
	policy.AllowAttrs("src").OnElements("img")
	policy.AllowAttrs("alt", "title", "target", "rel", "class", "style", "colspan", "rowspan", "scope", "width", "height", "start", "type", "data-list-item-id", "span").OnElements(allowedArticleTags...)
	policy.AllowURLSchemes("http", "https", "mailto", "tel")
	return policy
}

// NormalizeContent validates editable fields, migrates image URLs, and sanitizes HTML.
func NormalizeContent(input ArticleContent, imagePrefix string) (ArticleContent, error) {
	if utf8.RuneCountInString(input.Title) > articleTitleLimit {
		return ArticleContent{}, response.New(response.CodeBadRequest, "标题不能超过40个字符")
	}
	if utf8.RuneCountInString(input.Summary) > articleSummaryLimit {
		return ArticleContent{}, response.New(response.CodeBadRequest, "摘要不能超过100个字符")
	}
	if len([]byte(input.BodyHTML)) > articleBodyLimit {
		return ArticleContent{}, response.New(response.CodeBadRequest, "正文 HTML 不能超过1 MiB")
	}

	cover := (*string)(nil)
	if input.CoverURL != nil {
		path, ok := toArticleImageStoragePath(*input.CoverURL, imagePrefix)
		if !ok {
			return ArticleContent{}, response.New(response.CodeBadRequest, "封面必须使用文章上传的图片")
		}
		decoded, err := url.PathUnescape(path)
		if err != nil {
			return ArticleContent{}, response.New(response.CodeBadRequest, "封面图片路径无效")
		}
		if strings.HasSuffix(strings.ToLower(decoded), ".gif") {
			return ArticleContent{}, response.New(response.CodeBadRequest, "封面不支持 GIF 图片")
		}
		cover = &path
	}

	body := sanitizeArticleHTML(input.BodyHTML, imagePrefix, false)
	if len([]byte(body)) > articleBodyLimit {
		return ArticleContent{}, response.New(response.CodeBadRequest, "清理后的正文 HTML 不能超过1 MiB")
	}
	return ArticleContent{
		Title: strings.TrimSpace(input.Title), Summary: strings.TrimSpace(input.Summary),
		CategoryID: input.CategoryID, CoverURL: cover, BodyHTML: body,
	}, nil
}

// AssertPublishableContent rejects a draft that cannot become a published version.
func AssertPublishableContent(content ArticleContent) error {
	text := visibleText(content.BodyHTML)
	if strings.TrimSpace(removeInvisible(content.Title)) == "" || strings.TrimSpace(removeInvisible(text)) == "" {
		return response.New(response.CodeBadRequest, "请填写文章标题和正文")
	}
	if content.CategoryID == nil {
		return response.New(response.CodeBadRequest, "请选择文章分类")
	}
	if content.CoverURL == nil {
		return response.New(response.CodeBadRequest, "请上传文章封面")
	}
	return nil
}

// PublicHTML converts stored image paths into public URLs for private readers.
func PublicHTML(body, imagePrefix string) string {
	return sanitizeArticleHTML(body, imagePrefix, false)
}

// ClientHTML converts stored article markup for anonymous readers.
func ClientHTML(body, imagePrefix string) string { return sanitizeArticleHTML(body, imagePrefix, true) }

// PublicImageURL converts a stored article image path into a public URL.
func PublicImageURL(path, imagePrefix string) string {
	if path == "" {
		return ""
	}
	path = strings.TrimPrefix(path, "/")
	if strings.HasPrefix(path, "images/") {
		return strings.TrimRight(imagePrefix, "/") + "/" + strings.TrimPrefix(path, "images/")
	}
	return strings.TrimRight(imagePrefix, "/") + "/" + path
}

func sanitizeArticleHTML(source, imagePrefix string, client bool) string {
	safe := articlePolicy.Sanitize(source)
	fragment, err := html.ParseFragment(strings.NewReader(safe), &html.Node{Type: html.ElementNode, DataAtom: atom.Div, Data: "div"})
	if err != nil {
		return ""
	}
	container := &html.Node{Type: html.ElementNode, DataAtom: atom.Div, Data: "div"}
	for _, node := range fragment {
		container.AppendChild(node)
	}
	for child := container.FirstChild; child != nil; {
		next := child.NextSibling
		walkArticleNode(child, imagePrefix, client)
		child = next
	}
	var builder strings.Builder
	for child := container.FirstChild; child != nil; child = child.NextSibling {
		if err := html.Render(&builder, child); err != nil {
			return ""
		}
	}
	return builder.String()
}

func walkArticleNode(node *html.Node, imagePrefix string, client bool) {
	if node.Type == html.ElementNode {
		cleanPresentation(node)
		if node.Data == "img" {
			if src, ok := attrValue(node, "src"); ok {
				if storage, valid := toArticleImageStoragePath(src, imagePrefix); valid {
					setAttr(node, "src", PublicImageURL(storage, imagePrefix))
				} else if strings.HasPrefix(src, articleImagePath) {
					setAttr(node, "src", PublicImageURL(src, imagePrefix))
				} else {
					removeNode(node)
					return
				}
			} else {
				removeNode(node)
				return
			}
		}
		if node.Data == "a" {
			cleanLink(node)
		}
	}
	for child := node.FirstChild; child != nil; {
		next := child.NextSibling
		walkArticleNode(child, imagePrefix, client)
		child = next
	}
	if client && node.Type == html.ElementNode && (node.Data == "figure" || node.Data == "figcaption") {
		adaptClientNode(node)
	}
}

func cleanPresentation(node *html.Node) {
	classes := make([]string, 0)
	style := ""
	for _, attr := range node.Attr {
		switch attr.Key {
		case "class":
			for _, className := range strings.Fields(attr.Val) {
				if _, ok := allowedArticleClasses[className]; ok && (node.Data != "li" || strings.HasPrefix(className, "ck-list-marker-")) {
					classes = append(classes, className)
				}
			}
		case "style":
			style = safeTextAlign(attr.Val)
		}
	}
	removeAttr(node, "class")
	removeAttr(node, "style")
	if len(classes) > 0 {
		node.Attr = append(node.Attr, html.Attribute{Key: "class", Val: strings.Join(classes, " ")})
	}
	if style != "" {
		node.Attr = append(node.Attr, html.Attribute{Key: "style", Val: style})
	}
	for _, key := range []string{"width", "height", "colspan", "rowspan", "span", "start"} {
		value, ok := attrValue(node, key)
		if ok && !regexp.MustCompile(`^[1-9][0-9]{0,4}$`).MatchString(value) {
			removeAttr(node, key)
		}
	}
}

func cleanLink(node *html.Node) {
	href, ok := attrValue(node, "href")
	if !ok || !safeArticleURI(href) {
		removeAttr(node, "href")
		removeAttr(node, "target")
		removeAttr(node, "rel")
		return
	}
	removeAttr(node, "rel")
	node.Attr = append(node.Attr, html.Attribute{Key: "rel", Val: "noopener noreferrer"})
	if strings.HasPrefix(strings.ToLower(href), "http:") || strings.HasPrefix(strings.ToLower(href), "https:") {
		setAttr(node, "target", "_blank")
	} else {
		removeAttr(node, "target")
	}
}

func adaptClientNode(node *html.Node) {
	if node.Parent == nil {
		return
	}
	replacement := &html.Node{Type: html.ElementNode, DataAtom: atom.Div, Data: "div"}
	if node.Data == "figcaption" {
		replacement.Data = "p"
		replacement.Attr = append(replacement.Attr, html.Attribute{Key: "class", Val: "article-image-caption"})
	}
	replacement.Attr = append(replacement.Attr, node.Attr...)
	for child := node.FirstChild; child != nil; {
		next := child.NextSibling
		node.RemoveChild(child)
		replacement.AppendChild(child)
		child = next
	}
	node.Parent.InsertBefore(replacement, node)
	node.Parent.RemoveChild(node)
}

func safeTextAlign(style string) string {
	matches := regexp.MustCompile(`(?i)^\s*text-align\s*:\s*(left|center|right|justify)\s*;?\s*$`).FindStringSubmatch(style)
	if len(matches) == 2 {
		return "text-align: " + strings.ToLower(matches[1]) + ";"
	}
	return ""
}

func toArticleImageStoragePath(value, imagePrefix string) (string, bool) {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, articleImagePath) && !strings.ContainsAny(value, "?#") {
		return value, true
	}
	parsed, err := url.Parse(value)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", false
	}
	prefix, err := url.Parse(strings.TrimRight(imagePrefix, "/") + "/")
	if err != nil || prefix.Host == "" || parsed.Scheme != prefix.Scheme || parsed.Host != prefix.Host {
		return "", false
	}
	prefixPath := strings.TrimSuffix(prefix.Path, "/") + "/"
	if !strings.HasPrefix(parsed.Path, prefixPath) || len(parsed.Path) == len(prefixPath) {
		return "", false
	}
	return articleImagePath + strings.TrimPrefix(parsed.Path, prefixPath), true
}

func safeArticleURI(value string) bool {
	parsed, err := url.Parse(value)
	if err != nil {
		return false
	}
	if parsed.Scheme == "" {
		return false
	}
	switch strings.ToLower(parsed.Scheme) {
	case "http", "https", "mailto", "tel":
		return true
	default:
		return false
	}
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
		if r == '\u200b' || r == '\u200c' || r == '\u200d' || r == '\ufeff' {
			return -1
		}
		return r
	}, value)
}

func hashContent(content ArticleContent) string {
	hash := sha1.New()
	io.WriteString(hash, content.Title)
	io.WriteString(hash, "\x00")
	io.WriteString(hash, content.Summary)
	io.WriteString(hash, "\x00")
	if content.CategoryID != nil {
		io.WriteString(hash, fmt.Sprint(*content.CategoryID))
	}
	io.WriteString(hash, "\x00")
	if content.CoverURL != nil {
		io.WriteString(hash, *content.CoverURL)
	}
	io.WriteString(hash, "\x00")
	io.WriteString(hash, content.BodyHTML)
	return hex.EncodeToString(hash.Sum(nil))
}

func attrValue(node *html.Node, key string) (string, bool) {
	for _, attr := range node.Attr {
		if attr.Key == key {
			return attr.Val, true
		}
	}
	return "", false
}
func setAttr(node *html.Node, key, value string) {
	removeAttr(node, key)
	node.Attr = append(node.Attr, html.Attribute{Key: key, Val: value})
}
func removeAttr(node *html.Node, key string) {
	attrs := node.Attr[:0]
	for _, attr := range node.Attr {
		if attr.Key != key {
			attrs = append(attrs, attr)
		}
	}
	node.Attr = attrs
}
func removeNode(node *html.Node) {
	if node.Parent != nil {
		node.Parent.RemoveChild(node)
	}
}

func responseNotFound(message string) error {
	err := response.New(response.CodeNotFound, message)
	err.Status = 404
	return err
}
func isNotFound(err error) bool { return errors.Is(err, gormErrRecordNotFound) }

var gormErrRecordNotFound = errors.New("record not found")
