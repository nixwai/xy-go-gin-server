package article_test

import (
	"context"
	"strings"
	"testing"

	"github.com/nixwai/xy-go-gin-server/app/module/article"
	"github.com/nixwai/xy-go-gin-server/app/module/articlecategory"
)

// TestNormalizeContentMigratesOwnedImagesAndRemovesExternalImages 验证内容规范化迁移自有图片并移除外部图片。
func TestNormalizeContentMigratesOwnedImagesAndRemovesExternalImages(t *testing.T) {
	content, err := article.NormalizeContent(article.ArticleContent{
		Title: " 标题 ", Summary: " 摘要 ", BodyHTML: `<p style="text-align:center" onclick="x()">正文</p><script>secret()</script><img src="https://test.local/images/body.png"><img src="https://evil.example/x.png"><a href="javascript:alert(1)">坏链接</a>`,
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
	if !strings.Contains(content.BodyHTML, `src="/images/body.png"`) {
		t.Fatalf("owned image was not stored as an internal path: %s", content.BodyHTML)
	}
	if strings.Contains(content.BodyHTML, "evil.example") || strings.Contains(content.BodyHTML, "javascript:") || strings.Contains(content.BodyHTML, "onclick") || strings.Contains(content.BodyHTML, "script") || strings.Contains(content.BodyHTML, "secret") {
		t.Fatalf("unsafe content survived: %s", content.BodyHTML)
	}
}

// TestClientHTMLAdaptsFigureAndExternalLinks 验证客户端 HTML 会适配 figure 和外部链接。
func TestClientHTMLAdaptsFigureAndExternalLinks(t *testing.T) {
	got := article.ClientHTML(`<figure class="image"><img src="/images/a.png"><figcaption>说明</figcaption></figure><a href="https://example.com">链接</a>`, "https://test.local/images/")
	if !strings.Contains(got, `<div class="image">`) {
		t.Fatalf("figure was not adapted: %s", got)
	}
	if !strings.Contains(got, `<p class="article-image-caption">说明</p>`) {
		t.Fatalf("figcaption was not adapted to a paragraph: %s", got)
	}
	if !strings.Contains(got, `class="article-image-caption"`) {
		t.Fatalf("caption was not adapted: %s", got)
	}
	if !strings.Contains(got, `target="_blank"`) || !strings.Contains(got, `rel="noopener noreferrer"`) {
		t.Fatalf("external link was not normalized: %s", got)
	}
}

// TestNormalizeContentRejectsTraversalImages 验证内容规范化拒绝路径穿越图片。
func TestNormalizeContentRejectsTraversalImages(t *testing.T) {
	content, err := article.NormalizeContent(article.ArticleContent{
		Title:    "标题",
		BodyHTML: `<p>正文</p><img src="https://test.local/images/../evil.png">`,
	}, "https://test.local/images/")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(content.BodyHTML, "evil.png") || !strings.Contains(content.BodyHTML, "正文") {
		t.Fatalf("traversal image was not removed: %s", content.BodyHTML)
	}
}

// TestNormalizeContentAllowsConfiguredImagePrefix 验证内容规范化允许配置的图片 URL 前缀。
func TestNormalizeContentAllowsConfiguredImagePrefix(t *testing.T) {
	content, err := article.NormalizeContent(article.ArticleContent{
		Title:    "标题",
		BodyHTML: `<p>正文</p><img src="https://cdn.example.test/resources/images/body.png">`,
	}, "https://cdn.example.test/resources/images/")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(content.BodyHTML, `src="/images/body.png"`) {
		t.Fatalf("configured image prefix was not normalized: %s", content.BodyHTML)
	}
}

// TestNormalizeContentRejectsGIFCover 验证内容规范化拒绝 GIF 封面。
func TestNormalizeContentRejectsGIFCover(t *testing.T) {
	_, err := article.NormalizeContent(article.ArticleContent{Title: "标题", BodyHTML: "正文", CoverURL: stringPtr("https://test.local/images/cover.gif")}, "https://test.local/images/")
	if err == nil {
		t.Fatal("expected GIF cover to be rejected")
	}
}

func stringPtr(value string) *string { return &value }

var _ = context.Background
var _ = articlecategory.CategoryOption{}

// TestNormalizeAndClientHTMLMatchNestExactStringsAndHash 验证内容规范化与客户端 HTML 的精确字符串及内容哈希。
func TestNormalizeAndClientHTMLMatchNestExactStringsAndHash(t *testing.T) {
	prefix := "https://cdn.test/images/"
	body := `<p title="a<b>c&d&nbsp;e">x &amp; y</p>` +
		`<a href="javascript:alert(1)">bad</a>` +
		`<a href="https://example.com" target="_blank" rel="opener">good</a>` +
		`<figure class="image"><img src="https://CDN.TEST:443/images/a%20b.png" alt="a" width="100"><figcaption>cap</figcaption></figure>` +
		`<table><tr><td width="100">x</td></tr></table>` +
		`<script>alert(1)</script><br>`
	content, err := article.NormalizeContent(article.ArticleContent{Title: " 标题 ", Summary: " 摘要 ", BodyHTML: body}, prefix)
	if err != nil {
		t.Fatal(err)
	}
	wantStored := `<p title="a&lt;b&gt;c&amp;d&nbsp;e">x &amp; y</p>` +
		`<a rel="noopener noreferrer">bad</a>` +
		`<a href="https://example.com" rel="noopener noreferrer">good</a>` +
		`<figure class="image"><img src="/images/a%20b.png" alt="a" width="100"><figcaption>cap</figcaption></figure>` +
		`<table><tbody><tr><td width="100">x</td></tr></tbody></table>` +
		`<br>`
	if content.BodyHTML != wantStored {
		t.Fatalf("stored HTML mismatch:\n got: %s\nwant: %s", content.BodyHTML, wantStored)
	}
	if content.Title != "标题" || content.Summary != "摘要" {
		t.Fatalf("trimmed content = %+v", content)
	}
	client := article.ClientHTML(content.BodyHTML, prefix)
	wantClient := `<p title="a&lt;b&gt;c&amp;d&nbsp;e">x &amp; y</p>` +
		`<a rel="noopener noreferrer">bad</a>` +
		`<a href="https://example.com" rel="noopener noreferrer" target="_blank">good</a>` +
		`<div class="image"><img src="https://cdn.test/images/a%20b.png" alt="a" width="100"><p class="article-image-caption">cap</p></div>` +
		`<table><tbody><tr><td width="100">x</td></tr></tbody></table>` +
		`<br>`
	if client != wantClient {
		t.Fatalf("client HTML mismatch:\n got: %s\nwant: %s", client, wantClient)
	}
}

// TestArticleContentHashMatchesNest 验证文章内容经规范化后生成固定 SHA-1 指纹 0ff5267a7a09a40fba3b7fbd91e1f3e82d2588be。
func TestArticleContentHashMatchesNest(t *testing.T) {
	prefix := "https://cdn.test/images/"
	content, err := article.NormalizeContent(article.ArticleContent{
		Title: "标题", Summary: "摘要", CategoryID: uint64Pointer(1), CoverURL: stringPtr("https://CDN.TEST:443/images/cover.png"), BodyHTML: "<p>x</p>",
	}, prefix)
	if err != nil {
		t.Fatal(err)
	}
	if got := article.HashArticleContent(content); got != "0ff5267a7a09a40fba3b7fbd91e1f3e82d2588be" {
		t.Fatalf("hash = %s", got)
	}
}

// TestArticleCoverURLNormalizationMatchesWHATWG 验证文章封面 URL 按 WHATWG 规则规范化。
func TestArticleCoverURLNormalizationMatchesWHATWG(t *testing.T) {
	prefix := "https://cdn.test/images/"
	cases := []struct {
		value string
		want  string
	}{
		{"https://cdn.test:443/images/a.png", "/images/a.png"},
		{"https://CDN.TEST/images/a.png", "/images/a.png"},
		{"https://cdn.test/images/a%20b.png", "/images/a%20b.png"},
		{"https://cdn.test/images/a%2Fb.png", "/images/a%2Fb.png"},
		{"https://cdn.test/images/a%2fb.png", "/images/a%2fb.png"},
		{"https://cdn.test:0443/images/a.png", "/images/a.png"},
		{"https://cdn.test/images/a.png?", "/images/a.png"},
		{"https://cdn.test/images/a.png#", "/images/a.png"},
	}
	for _, test := range cases {
		t.Run(test.value, func(t *testing.T) {
			content, err := article.NormalizeContent(article.ArticleContent{Title: "t", BodyHTML: "", CoverURL: stringPtr(test.value)}, prefix)
			if err != nil {
				t.Fatalf("cover %q rejected: %v", test.value, err)
			}
			if content.CoverURL == nil || *content.CoverURL != test.want {
				t.Fatalf("cover %q path = %v", test.value, content.CoverURL)
			}
		})
	}
	for _, value := range []string{
		"https://cdn.test/images/../evil.png",
		"https://cdn.test/images/%2e%2e/evil.png",
		"https://cdn.test/images/a.png?x=1",
		"https://cdn.test/images/a.png#x",
		"https://user:pass@cdn.test/images/a.png",
		"https://other.test/images/a.png",
	} {
		_, err := article.NormalizeContent(article.ArticleContent{Title: "t", BodyHTML: "", CoverURL: stringPtr(value)}, prefix)
		if err == nil {
			t.Fatalf("cover %q was accepted", value)
		}
	}
	_, err := article.NormalizeContent(article.ArticleContent{Title: "t", BodyHTML: "", CoverURL: stringPtr("https://cdn.test/images/a%.png")}, prefix)
	if err == nil || !strings.Contains(err.Error(), "封面图片路径无效") {
		t.Fatalf("invalid percent cover error = %v", err)
	}
	_, err = article.NormalizeContent(article.ArticleContent{Title: "t", BodyHTML: "", CoverURL: stringPtr("https://cdn.test/images/cover%2Egif")}, prefix)
	if err == nil || !strings.Contains(err.Error(), "封面不支持 GIF 图片") {
		t.Fatalf("encoded GIF cover error = %v", err)
	}
}

// TestArticleHTMLSanitizationMatchesDOMPurifyEdgeCases 验证文章 HTML 清洗会裁剪属性空白、丢弃属性逃逸值，存储和公开输出保留空 href 而客户端输出移除，为链接补 rel（客户端有效链接另补 target），并处理 figure、连续图片与 noscript 边界。
func TestArticleHTMLSanitizationMatchesDOMPurifyEdgeCases(t *testing.T) {
	prefix := "https://cdn.test/images/"
	cases := []struct {
		name   string
		body   string
		stored string
		public string
		client string
	}{
		{
			name:   "trims href whitespace",
			body:   `<a href="  https://example.com  ">sp</a>`,
			stored: `<a href="https://example.com" rel="noopener noreferrer">sp</a>`,
			public: `<a href="https://example.com" rel="noopener noreferrer">sp</a>`,
			client: `<a href="https://example.com" rel="noopener noreferrer" target="_blank">sp</a>`,
		},
		{
			name:   "trims title and keeps empty href in storage",
			body:   `<p title="  t  ">x</p><a href="">e</a>`,
			stored: `<p title="t">x</p><a href="" rel="noopener noreferrer">e</a>`,
			public: `<p title="t">x</p><a href="" rel="noopener noreferrer">e</a>`,
			client: `<p title="t">x</p><a rel="noopener noreferrer">e</a>`,
		},
		{
			name:   "trims absolute image source before storage mapping",
			body:   `<img src="  https://cdn.test/images/a.png  ">`,
			stored: `<img src="/images/a.png">`,
			public: `<img src="https://cdn.test/images/a.png">`,
			client: `<img src="https://cdn.test/images/a.png">`,
		},
		{
			name:   "drops attribute breakout values",
			body:   `<p title="</script>">x</p><img src="https://cdn.test/images/a.png" alt="</TITLE>">`,
			stored: `<p>x</p><img src="/images/a.png">`,
			public: `<p>x</p><img src="https://cdn.test/images/a.png">`,
			client: `<p>x</p><img src="https://cdn.test/images/a.png">`,
		},
		{
			name:   "maps figure and keeps consecutive images",
			body:   `<figure class="image"><img src="https://cdn.test/images/a.png"><figcaption class="x">cap</figcaption></figure><img src="https://cdn.test/images/b.png"><img src="https://cdn.test/images/c.png">`,
			stored: `<figure class="image"><img src="/images/a.png"><figcaption>cap</figcaption></figure><img src="/images/b.png"><img src="/images/c.png">`,
			public: `<figure class="image"><img src="https://cdn.test/images/a.png"><figcaption>cap</figcaption></figure><img src="https://cdn.test/images/b.png"><img src="https://cdn.test/images/c.png">`,
			client: `<div class="image"><img src="https://cdn.test/images/a.png"><p class="article-image-caption">cap</p></div><img src="https://cdn.test/images/b.png"><img src="https://cdn.test/images/c.png">`,
		},
		{
			name:   "leading noscript promotes element children",
			body:   `<noscript><p>x</p></noscript>`,
			stored: `<p>x</p>`,
			public: `<p>x</p>`,
			client: `<p>x</p>`,
		},
		{
			name:   "leading noscript promotes plain text",
			body:   `<noscript>plain</noscript>`,
			stored: `plain`,
			public: `plain`,
			client: `plain`,
		},
		{
			name:   "body noscript is dropped with content",
			body:   `<div><noscript><p>x</p></noscript></div>`,
			stored: ``,
			public: ``,
			client: ``,
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			content, err := article.NormalizeContent(article.ArticleContent{Title: "t", Summary: "s", BodyHTML: test.body}, prefix)
			if err != nil {
				t.Fatalf("normalize: %v", err)
			}
			if content.BodyHTML != test.stored {
				t.Fatalf("stored mismatch:\n got: %s\nwant: %s", content.BodyHTML, test.stored)
			}
			if got := article.PublicHTML(content.BodyHTML, prefix); got != test.public {
				t.Fatalf("public mismatch:\n got: %s\nwant: %s", got, test.public)
			}
			if got := article.ClientHTML(content.BodyHTML, prefix); got != test.client {
				t.Fatalf("client mismatch:\n got: %s\nwant: %s", got, test.client)
			}
		})
	}
	if got := article.PublicHTML(`<img src="https://cdn.test/images/a.png"><img src="https://cdn.test/images/b.png">`, prefix); got != "" {
		t.Fatalf("consecutive external images were not removed: %s", got)
	}
	if got := article.PublicHTML(`<p><img src="https://cdn.test/images/a.png"></p><p><img src="https://cdn.test/images/b.png"></p>`, prefix); got != "<p></p><p></p>" {
		t.Fatalf("nested external images mismatch: %s", got)
	}
	if got := article.PublicHTML(`<img src="  /images/a.png  ">`, prefix); got != `<img src="https://cdn.test/images/a.png">` {
		t.Fatalf("stored image src whitespace not trimmed: %s", got)
	}
}

// TestLocalStorageRelativeImagePrefixRoundTrips 验证本地存储相对图片前缀往返转换。
func TestLocalStorageRelativeImagePrefixRoundTrips(t *testing.T) {
	prefix := "/images/"
	content, err := article.NormalizeContent(article.ArticleContent{
		Title:    "标题",
		CoverURL: stringPtr("/images/cover.png"),
		BodyHTML: `<p>正文</p><img src="/images/a%20b.png"><img src="https://evil.example/x.png">`,
	}, prefix)
	if err != nil {
		t.Fatalf("local storage cover rejected: %v", err)
	}
	if content.CoverURL == nil || *content.CoverURL != "/images/cover.png" {
		t.Fatalf("local cover path = %v", content.CoverURL)
	}
	if !strings.Contains(content.BodyHTML, `src="/images/a%20b.png"`) || strings.Contains(content.BodyHTML, "evil.example") {
		t.Fatalf("local body images mismatch: %s", content.BodyHTML)
	}
	if got := article.PublicHTML(content.BodyHTML, prefix); !strings.Contains(got, `src="/images/a%20b.png"`) {
		t.Fatalf("local public image mismatch: %s", got)
	}
	for _, value := range []string{"/images/../evil.png", "/images/%2e%2e/evil.png", "/images/", "/images/a.png?x=1", "https://cdn.test/images/a.png"} {
		if _, err := article.NormalizeContent(article.ArticleContent{Title: "标题", BodyHTML: "正文", CoverURL: stringPtr(value)}, prefix); err == nil {
			t.Fatalf("local cover %q was accepted", value)
		}
	}
	_, err = article.NormalizeContent(article.ArticleContent{Title: "标题", BodyHTML: "正文", CoverURL: stringPtr("/images/a%.png")}, prefix)
	if err == nil || !strings.Contains(err.Error(), "封面图片路径无效") {
		t.Fatalf("invalid percent local cover error = %v", err)
	}
}

func uint64Pointer(value uint64) *uint64 { return &value }

// TestClientHTMLLinksAcceptWHATWGHostFormsAndASCIIWhitespace 验证客户端 HTML 链接接受 WHATWG 主机形式与 ASCII 空白。
func TestClientHTMLLinksAcceptWHATWGHostFormsAndASCIIWhitespace(t *testing.T) {
	prefix := "https://cdn.test/images/"
	cases := []struct {
		name       string
		href       string
		storedHref string
		wantTarget bool
	}{
		{"percent_m_d_host", "https://exa%6dple.com/p?x=1#f", "https://exa%6dple.com/p?x=1#f", true},
		{"percent_dot_host", "https://example%2ecom/p", "https://example%2ecom/p", true},
		{"tab_in_path", "http://example.com/a\tb", "http://example.com/a\tb", true},
		{"lf_in_path", "http://example.com/a\nb", "http://example.com/a\nb", true},
		{"cr_in_path", "http://example.com/a\rb", "http://example.com/a\nb", true},
		{"tab_in_host", "http://exa\tmple.com/p", "http://exa\tmple.com/p", true},
		{"invalid_port", "https://example.com:99999/p", "https://example.com:99999/p", false},
		{"encoded_slash_in_host", "https://example%2Fcom/p", "https://example%2Fcom/p", false},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			content, err := article.NormalizeContent(article.ArticleContent{Title: "t", Summary: "s", BodyHTML: "<a href=\"" + test.href + "\">x</a>"}, prefix)
			if err != nil {
				t.Fatalf("normalize: %v", err)
			}
			wantStored := `<a href="` + test.storedHref + `" rel="noopener noreferrer">x</a>`
			if content.BodyHTML != wantStored {
				t.Fatalf("stored HTML mismatch:\n got: %s\nwant: %s", content.BodyHTML, wantStored)
			}
			if got := article.PublicHTML(content.BodyHTML, prefix); got != wantStored {
				t.Fatalf("public HTML mismatch:\n got: %s\nwant: %s", got, wantStored)
			}
			wantClient := `<a rel="noopener noreferrer">x</a>`
			if test.wantTarget {
				wantClient = `<a href="` + test.storedHref + `" rel="noopener noreferrer" target="_blank">x</a>`
			}
			if got := article.ClientHTML(content.BodyHTML, prefix); got != wantClient {
				t.Fatalf("client HTML mismatch:\n got: %s\nwant: %s", got, wantClient)
			}
		})
	}
}

// TestArticleImageHostNormalizationMatchesNest 验证文章图片主机规范化接受百分号编码、Unicode 与 punycode 互认、下划线/首尾连字符/波浪号/加号/叹号主机、制表符与默认端口 443 归并及非默认端口，并拒绝主机内编码的斜杠、冒号、@、跨源、端口不匹配、查询、片段与用户信息。
func TestArticleImageHostNormalizationMatchesNest(t *testing.T) {
	accepted := []struct {
		name      string
		prefix    string
		cover     string
		body      string
		wantCover string
		wantBody  string
	}{
		{
			name:      "percent_hosts_both_sides",
			prefix:    "https://exa%6dple.com/images/",
			cover:     "https://example%2ecom/images/cover.png",
			body:      `<p><img src="https://example.com/images/a.png"></p>`,
			wantCover: "/images/cover.png",
			wantBody:  `<p><img src="/images/a.png"></p>`,
		},
		{
			name:      "underscore_host",
			prefix:    "https://cdn_test.local/images/",
			cover:     "https://cdn_test.local/images/cover.png",
			body:      `<p><img src="https://cdn_test.local/images/a.png"></p>`,
			wantCover: "/images/cover.png",
			wantBody:  `<p><img src="/images/a.png"></p>`,
		},
		{
			name:      "leading_hyphen_host",
			prefix:    "https://-bad.example/images/",
			cover:     "https://-bad.example/images/cover.png",
			body:      `<p><img src="https://-bad.example/images/a.png"></p>`,
			wantCover: "/images/cover.png",
			wantBody:  `<p><img src="/images/a.png"></p>`,
		},
		{
			name:      "trailing_hyphen_host",
			prefix:    "https://bad-.example/images/",
			cover:     "https://bad-.example/images/cover.png",
			body:      `<p><img src="https://bad-.example/images/a.png"></p>`,
			wantCover: "/images/cover.png",
			wantBody:  `<p><img src="/images/a.png"></p>`,
		},
		{
			name:      "tilde_host",
			prefix:    "https://a~b.example/images/",
			cover:     "https://a~b.example/images/cover.png",
			body:      `<p><img src="https://a~b.example/images/a.png"></p>`,
			wantCover: "/images/cover.png",
			wantBody:  `<p><img src="/images/a.png"></p>`,
		},
		{
			name:      "plus_host",
			prefix:    "https://a+b.example/images/",
			cover:     "https://a+b.example/images/cover.png",
			body:      `<p><img src="https://a+b.example/images/a.png"></p>`,
			wantCover: "/images/cover.png",
			wantBody:  `<p><img src="/images/a.png"></p>`,
		},
		{
			name:      "bang_host",
			prefix:    "https://a!b.example/images/",
			cover:     "https://a!b.example/images/cover.png",
			body:      `<p><img src="https://a!b.example/images/a.png"></p>`,
			wantCover: "/images/cover.png",
			wantBody:  `<p><img src="/images/a.png"></p>`,
		},
		{
			name:      "percent_encoded_unicode_host",
			prefix:    "https://b%C3%BCcher.example/images/",
			cover:     "https://xn--bcher-kva.example/images/cover.png",
			body:      `<p><img src="https://xn--bcher-kva.example/images/a.png"></p>`,
			wantCover: "/images/cover.png",
			wantBody:  `<p><img src="/images/a.png"></p>`,
		},
		{
			name:      "tab_host_and_default_port",
			prefix:    "https://example.com/images/",
			cover:     "https://exa\tmple.com:443/images/cover.png",
			body:      `<p><img src="https://example%2ecom:443/images/a.png"></p>`,
			wantCover: "/images/cover.png",
			wantBody:  `<p><img src="/images/a.png"></p>`,
		},
		{
			name:      "nondefault_port_and_percent_path",
			prefix:    "https://example.com:8443/images/",
			cover:     "https://exa%6dple.com:8443/images/cover%20a.png",
			body:      `<p><img src="https://example%2ecom:8443/images/a%2Fb.png"></p>`,
			wantCover: "/images/cover%20a.png",
			wantBody:  `<p><img src="/images/a%2Fb.png"></p>`,
		},
		{
			name:      "punycode_prefix_fallback_ascii",
			prefix:    "https://xn--/images/",
			cover:     "https://xn--/images/cover.png",
			body:      `<p><img src="https://xn--/images/a.png"></p>`,
			wantCover: "/images/cover.png",
			wantBody:  `<p><img src="/images/a.png"></p>`,
		},
	}
	for _, test := range accepted {
		t.Run(test.name, func(t *testing.T) {
			content, err := article.NormalizeContent(article.ArticleContent{Title: "t", Summary: "s", CoverURL: stringPtr(test.cover), BodyHTML: test.body}, test.prefix)
			if err != nil {
				t.Fatalf("normalize: %v", err)
			}
			if content.CoverURL == nil || *content.CoverURL != test.wantCover || content.BodyHTML != test.wantBody {
				t.Fatalf("content mismatch: cover=%v body=%s, want cover=%s body=%s", content.CoverURL, content.BodyHTML, test.wantCover, test.wantBody)
			}
		})
	}
	invalidImages := []struct {
		name   string
		prefix string
		body   string
	}{
		{"encoded_slash_in_host", "https://example.com/images/", `<p><img src="https://example.com%2F/images/a.png"></p>`},
		{"encoded_colon_in_host", "https://example.com/images/", `<p><img src="https://example.com%3A443/images/a.png"></p>`},
		{"encoded_at_in_host", "https://example.com/images/", `<p><img src="https://example.com%40evil.example/images/a.png"></p>`},
		{"cross_origin", "https://example.com/images/", `<p><img src="https://evil.example/images/a.png"></p>`},
		{"port_mismatch", "https://example.com:8443/images/", `<p><img src="https://example%2ecom:9443/images/a.png"></p>`},
		{"query", "https://example.com/images/", `<p><img src="https://exa%6dple.com/images/a.png?x=1"></p>`},
		{"fragment", "https://example.com/images/", `<p><img src="https://exa%6dple.com/images/a.png#x"></p>`},
		{"userinfo", "https://example.com/images/", `<p><img src="https://user:pass@exa%6dple.com/images/a.png"></p>`},
	}
	for _, test := range invalidImages {
		t.Run(test.name, func(t *testing.T) {
			content, err := article.NormalizeContent(article.ArticleContent{Title: "t", Summary: "s", BodyHTML: test.body}, test.prefix)
			if err != nil {
				t.Fatalf("normalize: %v", err)
			}
			if content.BodyHTML != `<p></p>` {
				t.Fatalf("invalid image survived: %s", content.BodyHTML)
			}
		})
	}
	invalidCovers := []struct {
		name   string
		prefix string
		cover  string
	}{
		{"encoded_slash_in_host", "https://example.com/images/", "https://example.com%2F/images/cover.png"},
		{"encoded_colon_in_host", "https://example.com/images/", "https://example.com%3A443/images/cover.png"},
		{"encoded_at_in_host", "https://example.com/images/", "https://example.com%40evil.example/images/cover.png"},
		{"cross_origin", "https://example.com/images/", "https://evil.example/images/cover.png"},
		{"port_mismatch", "https://example.com:8443/images/", "https://exa%6dple.com:9443/images/cover.png"},
		{"query", "https://example.com/images/", "https://exa%6dple.com/images/cover.png?x=1"},
		{"fragment", "https://example.com/images/", "https://exa%6dple.com/images/cover.png#x"},
		{"userinfo", "https://example.com/images/", "https://user:pass@exa%6dple.com/images/cover.png"},
	}
	for _, test := range invalidCovers {
		t.Run(test.name, func(t *testing.T) {
			_, err := article.NormalizeContent(article.ArticleContent{Title: "t", Summary: "s", CoverURL: stringPtr(test.cover)}, test.prefix)
			if err == nil || !strings.Contains(err.Error(), "封面必须使用文章上传的图片") {
				t.Fatalf("invalid cover error = %v", err)
			}
		})
	}
}

// TestArticleTextAlignUsesASCIICaseFolding 验证文章文本对齐属性使用 ASCII 大小写折叠。
func TestArticleTextAlignUsesASCIICaseFolding(t *testing.T) {
	prefix := "https://cdn.test/images/"
	body := "<p style=\"text-al\u0130gn: center\">bad</p>" +
		"<p style=\"TeXt-AlIgN:\u00a0RIGHT;\">good</p>" +
		"<figure class=\"image\u00a0image-style-side\"><img src=\"https://cdn.test/images/a.png\"></figure>"
	content, err := article.NormalizeContent(article.ArticleContent{Title: "t", Summary: "s", BodyHTML: body}, prefix)
	if err != nil {
		t.Fatal(err)
	}
	wantStored := `<p>bad</p><p style="text-align: right;">good</p><figure><img src="/images/a.png"></figure>`
	if content.BodyHTML != wantStored {
		t.Fatalf("stored HTML mismatch:\n got: %s\nwant: %s", content.BodyHTML, wantStored)
	}
	wantPublic := `<p>bad</p><p style="text-align: right;">good</p><figure><img src="https://cdn.test/images/a.png"></figure>`
	if got := article.PublicHTML(content.BodyHTML, prefix); got != wantPublic {
		t.Fatalf("public HTML mismatch:\n got: %s\nwant: %s", got, wantPublic)
	}
	wantClient := `<p>bad</p><p style="text-align: right;">good</p><div><img src="https://cdn.test/images/a.png"></div>`
	if got := article.ClientHTML(content.BodyHTML, prefix); got != wantClient {
		t.Fatalf("client HTML mismatch:\n got: %s\nwant: %s", got, wantClient)
	}
	nonCanonical := "<p style=\"text-al\u0130gn: center\">x</p><img src=\"/images/a.png\">"
	for name, got := range map[string]string{
		"public": article.PublicHTML(nonCanonical, prefix),
		"client": article.ClientHTML(nonCanonical, prefix),
	} {
		want := `<p>x</p><img src="https://cdn.test/images/a.png">`
		if got != want {
			t.Fatalf("%s stage kept non-ASCII style key: %s", name, got)
		}
	}
}

// TestClientHTMLLinkValidationMatchesNestForQueryFragmentAndPort 验证客户端 HTML 链接对查询、片段和端口的校验。
func TestClientHTMLLinkValidationMatchesNestForQueryFragmentAndPort(t *testing.T) {
	prefix := "https://cdn.test/images/"
	body := `<p><a href="https://example.com?x=1">q</a><a href="https://example.com#f">f</a><a href="https://example.com:99999/p">bad</a><a href="https://example.com/p?x=1#f">all</a><a href="mailto:reader@example.org">mail</a><a href="tel:123">tel</a></p><img src="https://cdn.test/images/a.png">`
	content, err := article.NormalizeContent(article.ArticleContent{Title: "t", Summary: "s", BodyHTML: body}, prefix)
	if err != nil {
		t.Fatal(err)
	}
	wantStored := `<p><a href="https://example.com?x=1" rel="noopener noreferrer">q</a><a href="https://example.com#f" rel="noopener noreferrer">f</a><a href="https://example.com:99999/p" rel="noopener noreferrer">bad</a><a href="https://example.com/p?x=1#f" rel="noopener noreferrer">all</a><a href="mailto:reader@example.org" rel="noopener noreferrer">mail</a><a href="tel:123" rel="noopener noreferrer">tel</a></p><img src="/images/a.png">`
	if content.BodyHTML != wantStored {
		t.Fatalf("stored HTML mismatch:\n got: %s\nwant: %s", content.BodyHTML, wantStored)
	}
	wantClient := `<p><a href="https://example.com?x=1" rel="noopener noreferrer" target="_blank">q</a><a href="https://example.com#f" rel="noopener noreferrer" target="_blank">f</a><a rel="noopener noreferrer">bad</a><a href="https://example.com/p?x=1#f" rel="noopener noreferrer" target="_blank">all</a><a href="mailto:reader@example.org" rel="noopener noreferrer">mail</a><a href="tel:123" rel="noopener noreferrer">tel</a></p><img src="https://cdn.test/images/a.png">`
	if got := article.ClientHTML(content.BodyHTML, prefix); got != wantClient {
		t.Fatalf("client HTML mismatch:\n got: %s\nwant: %s", got, wantClient)
	}
}

// TestArticleHTMLPreservesTextAlignAcrossNBSPAndUsesASCIIClassWhitespace 验证文章 HTML 在 NBSP 下保留文本对齐并使用 ASCII 类空白。
func TestArticleHTMLPreservesTextAlignAcrossNBSPAndUsesASCIIClassWhitespace(t *testing.T) {
	prefix := "https://cdn.test/images/"
	body := "<p style=\"text-align:\u00a0center\">x</p><figure class=\"image\u00a0image-style-side\"><img src=\"https://cdn.test/images/a.png\"></figure>"
	content, err := article.NormalizeContent(article.ArticleContent{Title: "t", Summary: "s", BodyHTML: body}, prefix)
	if err != nil {
		t.Fatal(err)
	}
	wantStored := `<p style="text-align: center;">x</p><figure><img src="/images/a.png"></figure>`
	if content.BodyHTML != wantStored {
		t.Fatalf("stored HTML mismatch:\n got: %s\nwant: %s", content.BodyHTML, wantStored)
	}
	wantPublic := `<p style="text-align: center;">x</p><figure><img src="https://cdn.test/images/a.png"></figure>`
	if got := article.PublicHTML(content.BodyHTML, prefix); got != wantPublic {
		t.Fatalf("public HTML mismatch:\n got: %s\nwant: %s", got, wantPublic)
	}
	wantClient := `<p style="text-align: center;">x</p><div><img src="https://cdn.test/images/a.png"></div>`
	if got := article.ClientHTML(content.BodyHTML, prefix); got != wantClient {
		t.Fatalf("client HTML mismatch:\n got: %s\nwant: %s", got, wantClient)
	}
}

// TestArticleImageOriginCanonicalizesIDNAAndIPv6 验证文章图片源地址规范化 IDNA 与 IPv6 主机。
func TestArticleImageOriginCanonicalizesIDNAAndIPv6(t *testing.T) {
	cases := []struct {
		name      string
		prefix    string
		cover     string
		body      string
		wantCover string
		wantBody  string
	}{
		{
			name:      "unicode-body-to-punycode-prefix",
			prefix:    "https://xn--bcher-kva.example/images/",
			cover:     "https://xn--bcher-kva.example/images/cover.png",
			body:      "<p><img src=\"https://b\u00fccher.example/images/a.png\"></p>",
			wantCover: "/images/cover.png",
			wantBody:  `<p><img src="/images/a.png"></p>`,
		},
		{
			name:      "punycode-body-to-unicode-prefix",
			prefix:    "https://b\u00fccher.example/images/",
			cover:     "https://xn--bcher-kva.example/images/cover.png",
			body:      `<p><img src="https://xn--bcher-kva.example/images/a.png"></p>`,
			wantCover: "/images/cover.png",
			wantBody:  `<p><img src="/images/a.png"></p>`,
		},
		{
			name:      "expanded-ipv6-to-compressed-prefix",
			prefix:    "http://[0:0:0:0:0:0:0:1]:8080/images/",
			cover:     "http://[::1]:8080/images/cover.png",
			body:      "<p><img src=\"http://[0:0:0:0:0:0:0:1]:8080/images/a.png\"></p>",
			wantCover: "/images/cover.png",
			wantBody:  `<p><img src="/images/a.png"></p>`,
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			content, err := article.NormalizeContent(article.ArticleContent{Title: "t", Summary: "s", CoverURL: stringPtr(test.cover), BodyHTML: test.body}, test.prefix)
			if err != nil {
				t.Fatal(err)
			}
			if content.CoverURL == nil || *content.CoverURL != test.wantCover || content.BodyHTML != test.wantBody {
				t.Fatalf("content mismatch: cover=%v body=%s", content.CoverURL, content.BodyHTML)
			}
		})
	}
}
