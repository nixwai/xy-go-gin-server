package content

import (
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"regexp"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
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
	articleSchemePattern     = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*$`)
	articleUnsafeAttrValue   = regexp.MustCompile(`(?i)(?:(?:--!?|])>|</(?:style|script|title|xmp|textarea|noscript|iframe|noembed|noframes))`)
)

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
		alignment = normalizeArticleTextAlign(style)
	}
	classes := make([]string, 0)
	seen := map[string]struct{}{}
	if classValue, ok := attrValue(node, "class"); ok {
		for _, className := range splitHTMLClassTokens(classValue) {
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

func asciiLowerArticleRune(value rune) rune {
	if value >= 'A' && value <= 'Z' {
		return value + ('a' - 'A')
	}
	return value
}

func normalizeArticleTextAlign(value string) string {
	runes := []rune(ginext.JSTrim(value))
	index := 0
	skipWhitespace := func() {
		for index < len(runes) && ginext.IsJSWhitespaceRune(runes[index]) {
			index++
		}
	}
	skipWhitespace()
	const prefix = "text-align"
	if len(runes)-index < len(prefix) {
		return ""
	}
	for _, expected := range prefix {
		if asciiLowerArticleRune(runes[index]) != expected {
			return ""
		}
		index++
	}
	skipWhitespace()
	if index >= len(runes) || runes[index] != ':' {
		return ""
	}
	index++
	skipWhitespace()
	start := index
	for index < len(runes) {
		r := runes[index]
		if !(r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z') {
			break
		}
		index++
	}
	if start == index {
		return ""
	}
	keyword := strings.ToLower(string(runes[start:index]))
	switch keyword {
	case "left", "center", "right", "justify":
	default:
		return ""
	}
	skipWhitespace()
	if index < len(runes) && runes[index] == ';' {
		index++
		skipWhitespace()
	}
	if index != len(runes) {
		return ""
	}
	return "text-align: " + keyword + ";"
}

func splitHTMLClassTokens(value string) []string {
	return strings.FieldsFunc(value, func(r rune) bool {
		switch r {
		case '\t', '\n', '\f', '\r', ' ':
			return true
		default:
			return false
		}
	})
}

func appendClass(node *html.Node, className string) {
	if existing, ok := attrValue(node, "class"); ok {
		for _, current := range splitHTMLClassTokens(existing) {
			if current == className {
				return
			}
		}
		existing = strings.Trim(existing, "\t\n\f\r ")
		if existing == "" {
			replaceAttrValue(node, "class", className)
			return
		}
		replaceAttrValue(node, "class", existing+" "+className)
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
