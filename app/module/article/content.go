package article

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const (
	articleTitleLimit   = 40
	articleSummaryLimit = 100
	articleBodyLimit    = 1024 * 1024
	rejectReasonLimit   = 500
	articleImagePath    = "/images/"
)

var (
	allowedArticleTags = map[string]struct{}{
		"p": {}, "br": {}, "h1": {}, "h2": {}, "h3": {}, "h4": {}, "strong": {}, "b": {}, "em": {}, "i": {}, "u": {}, "s": {},
		"ol": {}, "ul": {}, "li": {}, "blockquote": {}, "a": {}, "figure": {}, "figcaption": {}, "img": {}, "table": {},
		"thead": {}, "tbody": {}, "tfoot": {}, "tr": {}, "th": {}, "td": {}, "colgroup": {}, "col": {},
	}
	forbiddenArticleContentTags = map[string]struct{}{
		"annotation-xml": {}, "audio": {}, "colgroup": {}, "desc": {}, "foreignobject": {}, "head": {}, "iframe": {},
		"math": {}, "mi": {}, "mn": {}, "mo": {}, "ms": {}, "mtext": {}, "noembed": {}, "noframes": {}, "noscript": {},
		"plaintext": {}, "script": {}, "selectedcontent": {}, "style": {}, "svg": {}, "template": {}, "thead": {},
		"title": {}, "video": {}, "xmp": {},
	}
	allowedArticleAttrs = map[string]struct{}{
		"href": {}, "src": {}, "alt": {}, "title": {}, "class": {}, "style": {}, "target": {}, "rel": {},
		"colspan": {}, "rowspan": {}, "scope": {}, "width": {}, "height": {}, "start": {}, "type": {},
		"data-list-item-id": {}, "span": {},
	}
	allowedArticleClasses = map[string]struct{}{
		"image": {}, "image-inline": {}, "image-style-align-left": {}, "image-style-align-center": {},
		"image-style-align-right": {}, "image-style-side": {}, "table": {},
	}
	allowedListMarkerClasses = map[string]struct{}{"ck-list-marker-bold": {}, "ck-list-marker-italic": {}}
	absoluteArticleURI       = regexp.MustCompile(`(?i)^(?:(?:https?|mailto|tel):)`)
	storedArticleURI         = regexp.MustCompile(`(?i)^(?:(?:https?|mailto|tel):|/images/)`)
	articleNumericAttr       = regexp.MustCompile(`^[1-9][0-9]{0,4}$`)
	articleTextAlign         = regexp.MustCompile(`(?i)^\s*text-align\s*:\s*(left|center|right|justify)\s*;?\s*$`)
	articleSchemePattern     = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*$`)
	articleUnsafeAttrValue   = regexp.MustCompile(`(?i)(?:(?:--!?|])>|</(?:style|script|title|xmp|textarea|noscript|iframe|noembed|noframes))`)
	idPattern                = regexp.MustCompile(`^[1-9][0-9]{0,19}$`)
)

// ArticleContent is the editable content shared by drafts and versions.
type ArticleContent struct {
	Title      string
	Summary    string
	CategoryID *uint64
	CoverURL   *string
	BodyHTML   string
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
		storagePath, ok := toArticleImageStoragePath(*input.CoverURL, imagePrefix)
		if !ok {
			return ArticleContent{}, response.New(response.CodeBadRequest, "封面必须使用文章上传的图片")
		}
		decoded, err := url.PathUnescape(storagePath)
		if err != nil {
			return ArticleContent{}, response.New(response.CodeBadRequest, "封面图片路径无效")
		}
		if strings.HasSuffix(strings.ToLower(decoded), ".gif") {
			return ArticleContent{}, response.New(response.CodeBadRequest, "封面不支持 GIF 图片")
		}
		cover = &storagePath
	}

	body := sanitizeArticleHTML(input.BodyHTML, imagePrefix, false, true)
	if len([]byte(body)) > articleBodyLimit {
		return ArticleContent{}, response.New(response.CodeBadRequest, "清理后的正文 HTML 不能超过1 MiB")
	}
	return ArticleContent{
		Title: ginext.JSTrim(input.Title), Summary: ginext.JSTrim(input.Summary),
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
	if content.CoverURL == nil || *content.CoverURL == "" {
		return response.New(response.CodeBadRequest, "请上传文章封面")
	}
	return nil
}

// PublicHTML converts stored image paths into public URLs for private readers.
func PublicHTML(body, imagePrefix string) string {
	if !strings.Contains(body, articleImagePath) {
		return body
	}
	return sanitizeArticleHTML(body, imagePrefix, false, false)
}

// ClientHTML converts stored article markup for anonymous readers.
func ClientHTML(body, imagePrefix string) string {
	return sanitizeArticleHTML(body, imagePrefix, true, false)
}

// PublicImageURL converts a stored article image path into a public URL.
func PublicImageURL(storagePath, imagePrefix string) string {
	if storagePath == "" {
		return ""
	}
	if strings.HasPrefix(storagePath, articleImagePath) {
		return imagePrefix + strings.TrimPrefix(storagePath, articleImagePath)
	}
	return imagePrefix + strings.TrimPrefix(storagePath, "/")
}

func sanitizeArticleHTML(source, imagePrefix string, client, storage bool) string {
	fragment, err := html.ParseFragment(strings.NewReader(source), &html.Node{Type: html.ElementNode, DataAtom: atom.Div, Data: "div"})
	if err != nil {
		return ""
	}
	fragment = promoteLeadingNoscript(fragment)
	allowedURI := storedArticleURI
	if storage && !isRelativeImagePrefix(imagePrefix) {
		allowedURI = absoluteArticleURI
	}
	container := &html.Node{Type: html.ElementNode, DataAtom: atom.Div, Data: "div"}
	for _, node := range fragment {
		sanitizeArticleNode(container, node, allowedURI)
	}
	for child := container.FirstChild; child != nil; {
		next := child.NextSibling
		cleanArticleNode(child, imagePrefix, storage)
		child = next
	}
	if client {
		adaptClientArticleMarkup(container)
	}
	var builder strings.Builder
	for child := container.FirstChild; child != nil; child = child.NextSibling {
		renderArticleNode(&builder, child)
	}
	return builder.String()
}

// promoteLeadingNoscript mirrors DOMPurify's full-document parsing: a leading <noscript>
// is placed in <head> by the HTML parser and its children become body content.
func promoteLeadingNoscript(fragment []*html.Node) []*html.Node {
	for index, node := range fragment {
		if node.Type == html.CommentNode {
			continue
		}
		if node.Type == html.TextNode && strings.TrimSpace(node.Data) == "" {
			continue
		}
		if node.Type != html.ElementNode || strings.ToLower(node.Data) != "noscript" {
			return fragment
		}
		raw := node.FirstChild
		if raw == nil || raw.Type != html.TextNode || raw.NextSibling != nil {
			return fragment
		}
		children, err := html.ParseFragment(strings.NewReader(raw.Data), &html.Node{Type: html.ElementNode, DataAtom: atom.Div, Data: "div"})
		if err != nil {
			return fragment
		}
		result := make([]*html.Node, 0, len(fragment)-1+len(children))
		result = append(result, fragment[:index]...)
		result = append(result, children...)
		result = append(result, fragment[index+1:]...)
		return result
	}
	return fragment
}

func sanitizeArticleNode(parent, node *html.Node, allowedURI *regexp.Regexp) {
	switch node.Type {
	case html.TextNode:
		parent.AppendChild(&html.Node{Type: html.TextNode, Data: node.Data})
	case html.ElementNode:
		tag := strings.ToLower(node.Data)
		if _, allowed := allowedArticleTags[tag]; !allowed {
			if _, forbid := forbiddenArticleContentTags[tag]; forbid {
				return
			}
			for child := node.FirstChild; child != nil; child = child.NextSibling {
				sanitizeArticleNode(parent, child, allowedURI)
			}
			return
		}
		element := &html.Node{Type: html.ElementNode, DataAtom: node.DataAtom, Data: tag}
		for _, attr := range node.Attr {
			key := strings.ToLower(attr.Key)
			if _, allowed := allowedArticleAttrs[key]; !allowed {
				continue
			}
			value := ginext.JSTrim(attr.Val)
			if articleUnsafeAttrValue.MatchString(value) {
				continue
			}
			switch key {
			case "href", "src":
				if value != "" && !articleURIAllowed(value, allowedURI) {
					continue
				}
			case "target", "rel":
				// DOMPurify treats these as URI-bearing attributes and removes them before
				// the article post-processing step sets rel.
				continue
			}
			element.Attr = append(element.Attr, html.Attribute{Key: key, Val: value})
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			sanitizeArticleNode(element, child, allowedURI)
		}
		parent.AppendChild(element)
	}
}

func cleanArticleNode(node *html.Node, imagePrefix string, storage bool) {
	if node.Type != html.ElementNode {
		return
	}
	cleanPresentation(node)
	if node.Data == "img" {
		src, ok := attrValue(node, "src")
		if !ok {
			removeNode(node)
			return
		}
		if storage {
			stored, valid := toArticleImageStoragePath(src, imagePrefix)
			if !valid {
				removeNode(node)
				return
			}
			replaceAttrValue(node, "src", stored)
		} else if strings.HasPrefix(src, articleImagePath) {
			replaceAttrValue(node, "src", PublicImageURL(src, imagePrefix))
		} else {
			removeNode(node)
			return
		}
	}
	if node.Data == "a" {
		removeAttr(node, "target")
		removeAttr(node, "rel")
		node.Attr = append(node.Attr, html.Attribute{Key: "rel", Val: "noopener noreferrer"})
	}
	for child := node.FirstChild; child != nil; {
		next := child.NextSibling
		cleanArticleNode(child, imagePrefix, storage)
		child = next
	}
}

func adaptClientArticleMarkup(container *html.Node) {
	for node := container.FirstChild; node != nil; {
		next := node.NextSibling
		if node.Type == html.ElementNode && node.Data == "a" {
			if href, ok := attrValue(node, "href"); ok {
				lower := strings.ToLower(href)
				switch {
				case strings.HasPrefix(lower, "http:") || strings.HasPrefix(lower, "https:"):
					if !validClientHTTPURL(href) {
						removeAttr(node, "href")
						removeAttr(node, "target")
					} else {
						removeAttr(node, "target")
						node.Attr = append(node.Attr, html.Attribute{Key: "target", Val: "_blank"})
					}
				case strings.HasPrefix(lower, "mailto:") || strings.HasPrefix(lower, "tel:"):
					removeAttr(node, "target")
				default:
					removeAttr(node, "href")
					removeAttr(node, "target")
				}
			}
		}
		if node.Type == html.ElementNode && (node.Data == "figure" || node.Data == "figcaption") {
			replacement := &html.Node{Type: html.ElementNode, DataAtom: atom.Div, Data: "div"}
			if node.Data == "figcaption" {
				replacement.DataAtom = atom.P
				replacement.Data = "p"
			}
			replacement.Attr = append(replacement.Attr, node.Attr...)
			if node.Data == "figcaption" {
				appendClass(replacement, "article-image-caption")
			}
			for child := node.FirstChild; child != nil; {
				childNext := child.NextSibling
				node.RemoveChild(child)
				replacement.AppendChild(child)
				child = childNext
			}
			if node.Parent != nil {
				node.Parent.InsertBefore(replacement, node)
				node.Parent.RemoveChild(node)
			}
			adaptClientArticleMarkup(replacement)
		} else {
			adaptClientArticleMarkup(node)
		}
		node = next
	}
}

func articleURIAllowed(value string, pattern *regexp.Regexp) bool {
	var compact strings.Builder
	for _, r := range value {
		if isDOMPurifyAttributeWhitespace(r) {
			continue
		}
		compact.WriteRune(r)
	}
	return pattern.MatchString(compact.String())
}

func isDOMPurifyAttributeWhitespace(r rune) bool {
	if r <= 0x20 || r == 0xA0 || r == 0x1680 || r == 0x180E || r == 0x205F || r == 0x3000 {
		return true
	}
	return r >= 0x2000 && r <= 0x2029
}

func cleanPresentation(node *html.Node) {
	alignment := ""
	if style, ok := attrValue(node, "style"); ok {
		if match := articleTextAlign.FindStringSubmatch(style); len(match) == 2 {
			alignment = "text-align: " + strings.ToLower(match[1]) + ";"
		}
	}
	classes := make([]string, 0)
	seen := map[string]struct{}{}
	if classValue, ok := attrValue(node, "class"); ok {
		for _, className := range strings.Fields(classValue) {
			if _, duplicate := seen[className]; duplicate {
				continue
			}
			if _, allowed := allowedArticleClasses[className]; allowed {
				classes = append(classes, className)
				seen[className] = struct{}{}
				continue
			}
			if node.Data == "li" {
				if _, allowed := allowedListMarkerClasses[className]; allowed {
					classes = append(classes, className)
					seen[className] = struct{}{}
				}
			}
		}
	}
	removeAttr(node, "class")
	removeAttr(node, "style")
	if alignment != "" {
		node.Attr = append(node.Attr, html.Attribute{Key: "style", Val: alignment})
	}
	if len(classes) > 0 {
		node.Attr = append(node.Attr, html.Attribute{Key: "class", Val: strings.Join(classes, " ")})
	}
	for _, key := range []string{"width", "height", "colspan", "rowspan", "span", "start"} {
		value, ok := attrValue(node, key)
		if ok && !articleNumericAttr.MatchString(value) {
			removeAttr(node, key)
		}
	}
}

func appendClass(node *html.Node, className string) {
	if existing, ok := attrValue(node, "class"); ok {
		for _, current := range strings.Fields(existing) {
			if current == className {
				return
			}
		}
		replaceAttrValue(node, "class", strings.TrimSpace(existing+" "+className))
		return
	}
	setAttr(node, "class", className)
}

func renderArticleNode(builder *strings.Builder, node *html.Node) {
	switch node.Type {
	case html.TextNode:
		builder.WriteString(escapeArticleText(node.Data))
	case html.ElementNode:
		builder.WriteByte('<')
		builder.WriteString(node.Data)
		for _, attr := range node.Attr {
			builder.WriteByte(' ')
			builder.WriteString(attr.Key)
			builder.WriteString(`="`)
			builder.WriteString(escapeArticleAttribute(attr.Val))
			builder.WriteByte('"')
		}
		builder.WriteByte('>')
		if isArticleVoidElement(node.Data) {
			return
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			renderArticleNode(builder, child)
		}
		builder.WriteString("</")
		builder.WriteString(node.Data)
		builder.WriteByte('>')
	}
}

func isArticleVoidElement(tag string) bool {
	switch tag {
	case "br", "img", "col":
		return true
	}
	return false
}

func escapeArticleText(value string) string {
	var builder strings.Builder
	for _, r := range value {
		switch r {
		case '&':
			builder.WriteString("&amp;")
		case '<':
			builder.WriteString("&lt;")
		case '>':
			builder.WriteString("&gt;")
		case '\u00A0':
			builder.WriteString("&nbsp;")
		default:
			builder.WriteRune(r)
		}
	}
	return builder.String()
}

func escapeArticleAttribute(value string) string {
	var builder strings.Builder
	for _, r := range value {
		switch r {
		case '&':
			builder.WriteString("&amp;")
		case '"':
			builder.WriteString("&quot;")
		case '<':
			builder.WriteString("&lt;")
		case '>':
			builder.WriteString("&gt;")
		case '\u00A0':
			builder.WriteString("&nbsp;")
		default:
			builder.WriteRune(r)
		}
	}
	return builder.String()
}

type articleURL struct {
	scheme   string
	host     string
	port     string
	path     string
	userInfo bool
	query    bool
	fragment bool
}

func toArticleImageStoragePath(value, imagePrefix string) (string, bool) {
	if isRelativeImagePrefix(imagePrefix) {
		return localArticleImagePath(value)
	}
	image, ok := parseArticleURL(value, true)
	if !ok {
		return "", false
	}
	prefix, ok := parseArticleURL(imagePrefix, false)
	if !ok {
		return "", false
	}
	if image.scheme != prefix.scheme || image.host != prefix.host || image.port != prefix.port {
		return "", false
	}
	if image.userInfo || image.query || image.fragment {
		return "", false
	}
	if !strings.HasPrefix(image.path, prefix.path) || len(image.path) <= len(prefix.path) {
		return "", false
	}
	return articleImagePath + image.path[len(prefix.path):], true
}

func isRelativeImagePrefix(imagePrefix string) bool {
	return strings.HasPrefix(imagePrefix, "/") && !strings.HasPrefix(imagePrefix, "//")
}

// localArticleImagePath keeps development local-storage URLs relative while rejecting traversal.
func localArticleImagePath(value string) (string, bool) {
	if !strings.HasPrefix(value, articleImagePath) || strings.ContainsAny(value, "?#") {
		return "", false
	}
	if decoded, err := url.PathUnescape(value); err == nil {
		cleanedDecoded := path.Clean(decoded)
		if !strings.HasPrefix(cleanedDecoded, articleImagePath) || cleanedDecoded == strings.TrimSuffix(articleImagePath, "/") {
			return "", false
		}
	}
	normalized := normalizeWHATWGPath(value)
	if !strings.HasPrefix(normalized, articleImagePath) || normalized == strings.TrimSuffix(articleImagePath, "/") {
		return "", false
	}
	return normalized, true
}

func parseArticleURL(value string, rejectQueryFragmentUserInfo bool) (articleURL, bool) {
	value = strings.ReplaceAll(value, "\\", "/")
	colon := strings.IndexByte(value, ':')
	if colon <= 0 {
		return articleURL{}, false
	}
	scheme := strings.ToLower(value[:colon])
	if scheme != "http" && scheme != "https" || !articleSchemePattern.MatchString(value[:colon]) {
		return articleURL{}, false
	}
	rest := strings.TrimLeft(value[colon+1:], "/")
	if rest == "" {
		return articleURL{}, false
	}
	authority := rest
	pathAndSuffix := ""
	if slash := strings.IndexByte(rest, '/'); slash >= 0 {
		authority = rest[:slash]
		pathAndSuffix = rest[slash:]
	}
	userInfo := ""
	hostPort := authority
	if at := strings.LastIndexByte(authority, '@'); at >= 0 {
		userInfo = authority[:at]
		hostPort = authority[at+1:]
	}
	if hostPort == "" {
		return articleURL{}, false
	}
	host := hostPort
	port := ""
	if strings.HasPrefix(hostPort, "[") {
		close := strings.IndexByte(hostPort, ']')
		if close < 0 {
			return articleURL{}, false
		}
		host = hostPort[:close+1]
		suffix := hostPort[close+1:]
		if suffix != "" {
			if suffix[0] != ':' || !allDigits(suffix[1:]) {
				return articleURL{}, false
			}
			port = suffix[1:]
		}
	} else if colon := strings.LastIndexByte(hostPort, ':'); colon >= 0 {
		host = hostPort[:colon]
		port = hostPort[colon+1:]
		if !allDigits(port) {
			return articleURL{}, false
		}
	}
	host = strings.ToLower(host)
	if host == "" || strings.ContainsAny(host, " \t\r\n<>\"'`{}|^?#") {
		return articleURL{}, false
	}
	if port != "" {
		number, err := strconv.Atoi(port)
		if err != nil || number > 65535 {
			return articleURL{}, false
		}
		if (scheme == "http" && number == 80) || (scheme == "https" && number == 443) {
			port = ""
		} else {
			port = strconv.Itoa(number)
		}
	}
	path := pathAndSuffix
	query := false
	fragment := false
	if hash := strings.IndexByte(path, '#'); hash >= 0 {
		fragment = path[hash+1:] != ""
		path = path[:hash]
	}
	if question := strings.IndexByte(path, '?'); question >= 0 {
		query = path[question+1:] != ""
		path = path[:question]
	}
	if path == "" {
		path = "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	path = normalizeWHATWGPath(path)
	if rejectQueryFragmentUserInfo && (query || fragment || userInfoNotBlank(userInfo)) {
		return articleURL{}, false
	}
	return articleURL{scheme: scheme, host: host, port: port, path: path, userInfo: userInfoNotBlank(userInfo), query: query, fragment: fragment}, true
}

func userInfoNotBlank(value string) bool {
	return value != "" && value != ":"
}

func normalizeWHATWGPath(value string) string {
	var encoded strings.Builder
	for _, r := range value {
		if r == '/' || r == '%' || isWHATWGPathRune(r) {
			encoded.WriteRune(r)
			continue
		}
		for _, b := range []byte(string(r)) {
			encoded.WriteByte('%')
			encoded.WriteString(strings.ToUpper(hex.EncodeToString([]byte{b})))
		}
	}
	segments := strings.Split(encoded.String(), "/")
	out := make([]string, 0, len(segments))
	trailingDot := false
	for index, segment := range segments {
		if index == 0 && segment == "" {
			out = append(out, "")
			continue
		}
		lower := strings.ToLower(segment)
		switch lower {
		case ".", "%2e":
			trailingDot = index == len(segments)-1
			continue
		case "..", ".%2e", "%2e.", "%2e%2e":
			trailingDot = index == len(segments)-1
			if len(out) > 1 {
				out = out[:len(out)-1]
			}
			continue
		}
		out = append(out, segment)
	}
	result := strings.Join(out, "/")
	if result == "" {
		result = "/"
	}
	if !strings.HasPrefix(result, "/") {
		result = "/" + result
	}
	if (strings.HasSuffix(encoded.String(), "/") || trailingDot) && !strings.HasSuffix(result, "/") {
		result += "/"
	}
	return result
}

func isWHATWGPathRune(r rune) bool {
	if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
		return true
	}
	switch r {
	case '-', '.', '_', '~', '!', '$', '&', '\'', '(', ')', '*', '+', ',', ';', '=', ':', '@':
		return true
	}
	return false
}

func allDigits(value string) bool {
	for index := 0; index < len(value); index++ {
		if value[index] < '0' || value[index] > '9' {
			return false
		}
	}
	return true
}

func validClientHTTPURL(value string) bool {
	lower := strings.ToLower(value)
	if !strings.HasPrefix(lower, "http:") && !strings.HasPrefix(lower, "https:") {
		return false
	}
	rest := strings.ReplaceAll(value[strings.IndexByte(value, ':')+1:], "\\", "/")
	rest = strings.TrimLeft(rest, "/")
	if rest == "" {
		return false
	}
	authority := rest
	if slash := strings.IndexByte(rest, '/'); slash >= 0 {
		authority = rest[:slash]
	}
	if at := strings.LastIndexByte(authority, '@'); at >= 0 {
		authority = authority[at+1:]
	}
	if authority == "" || strings.ContainsAny(authority, " \t\r\n<>\"'`{}|^?#") {
		return false
	}
	if strings.HasPrefix(authority, "[") {
		close := strings.IndexByte(authority, ']')
		return close > 1
	}
	host := authority
	if colon := strings.LastIndexByte(authority, ':'); colon >= 0 {
		host = authority[:colon]
		if !allDigits(authority[colon+1:]) {
			return false
		}
	}
	return host != ""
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

// HashArticleContent returns the stable content fingerprint used for draft conflict detection.
func HashArticleContent(content ArticleContent) string { return hashContent(content) }
func hashContent(content ArticleContent) string {
	var category any
	if content.CategoryID != nil {
		category = strconv.FormatUint(*content.CategoryID, 10)
	}
	var cover any
	if content.CoverURL != nil {
		cover = *content.CoverURL
	}
	payload := []any{content.Title, content.Summary, category, cover, content.BodyHTML}
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(payload)
	raw := bytes.TrimSuffix(buffer.Bytes(), []byte{'\n'})
	digest := sha1.Sum(raw)
	return hex.EncodeToString(digest[:])
}

func attrValue(node *html.Node, key string) (string, bool) {
	for _, attr := range node.Attr {
		if attr.Key == key {
			return attr.Val, true
		}
	}
	return "", false
}

func replaceAttrValue(node *html.Node, key, value string) {
	for index := range node.Attr {
		if node.Attr[index].Key == key {
			node.Attr[index].Val = value
			return
		}
	}
	node.Attr = append(node.Attr, html.Attribute{Key: key, Val: value})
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
