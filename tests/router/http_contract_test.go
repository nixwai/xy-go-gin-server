package router_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/nixwai/xy-go-gin-server/app/config"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/article"
	"github.com/nixwai/xy-go-gin-server/app/module/asset"
	"github.com/nixwai/xy-go-gin-server/app/module/audit"
	"github.com/nixwai/xy-go-gin-server/app/module/upload"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"github.com/nixwai/xy-go-gin-server/docs"
)

// TestErrorEnvelopeAndStatus 验证错误响应信封和 HTTP 状态码。
func TestErrorEnvelopeAndStatus(t *testing.T) {
	for _, test := range []struct {
		name         string
		err          error
		status, code int
	}{
		{"invalid", response.New(40001, "请求参数错误"), 200, 40001},
		{"refresh", response.New(40101, "刷新令牌已失效"), 200, 40101},
		{"not found", &response.Error{Status: 404, Code: 40400, Message: "文章不存在"}, 200, 40400},
		{"internal", context.DeadlineExceeded, 500, 50000},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := gin.New()
			r.GET("/", ginext.Wrap(func(*gin.Context) (any, error) { return nil, test.err }))
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
			var got struct {
				Code int
				Data json.RawMessage
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if rec.Code != test.status || got.Code != test.code || string(got.Data) != "null" {
				t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
			}
		})
	}
}

// TestQueryBindingRejectsInvalidRequiredFiltersAndAllowsOptionalEmptyFilters 验证查询绑定拒绝无效必填筛选并允许可选空筛选。
func TestQueryBindingRejectsInvalidRequiredFiltersAndAllowsOptionalEmptyFilters(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/audit", ginext.WrapQuery(func(_ *gin.Context, query audit.ListQuery) (string, error) {
		return query.ActorAdminID, nil
	}))
	r.GET("/articles", ginext.WrapQuery(func(_ *gin.Context, query article.ArticleQuery) (string, error) {
		return query.CategoryID, nil
	}))
	r.GET("/pages", ginext.WrapQuery(func(_ *gin.Context, query struct {
		Page int `form:"page"`
	}) (int, error) {
		return query.Page, nil
	}))

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/audit?actorAdminId=", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"code":0`) {
		t.Fatalf("optional empty audit filter was rejected: status=%d body=%s", rec.Code, rec.Body.String())
	}

	for _, path := range []string{"/articles?categoryId=", "/articles?categoryId=01", "/pages?page=1.5", "/pages?page=0", "/pages?pageSize=101", "/audit?createdFrom=", "/audit?createdTo=", "/audit?createdFrom=not-a-date"} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"code":40001`) {
			t.Fatalf("invalid query %s was accepted: status=%d body=%s", path, rec.Code, rec.Body.String())
		}
	}
}

// TestParseISO8601AcceptsNestCompatibleDateForms 验证 ParseISO8601 接受日期、分钟或秒精度、空格分隔、毫秒及带时区偏移（含 +08:00、+0800）的格式，日期按 UTC 零点解析，并拒绝首尾空白。
func TestParseISO8601AcceptsNestCompatibleDateForms(t *testing.T) {
	for _, value := range []string{
		"2025-01-02",
		"2025-01-02T03:04",
		"2025-01-02 03:04:05",
		"2025-01-02T03:04:05.123Z",
		"2025-01-02T03:04:05.123+08:00",
		"2025-01-02T03:04:05.123+0800",
	} {
		if _, err := ginext.ParseISO8601(value); err != nil {
			t.Fatalf("ParseISO8601(%q): %v", value, err)
		}
	}
	dateOnly, err := ginext.ParseISO8601("2025-01-02")
	if err != nil || dateOnly.Location() != time.UTC || dateOnly.Hour() != 0 {
		t.Fatalf("date-only parse = %v, %v", dateOnly, err)
	}
	if _, err := ginext.ParseISO8601(" 2025-01-02 "); err == nil {
		t.Fatal("surrounding whitespace must not be accepted")
	}
}

// TestPublicArticleHeadCacheAndRouterSecurityHeaders 验证公开文章 HEAD 缓存和路由安全响应头。
func TestPublicArticleHeadCacheAndRouterSecurityHeaders(t *testing.T) {
	t.Chdir(t.TempDir())
	engine := newLocalStorageRouter(t, "development", config.OSSConfig{})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/article/public/detail?id=1", nil)
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound || rec.Header().Get("Cache-Control") != "no-store" || !strings.Contains(rec.Body.String(), `"code":40400`) {
		t.Fatalf("public detail GET status=%d cache=%q body=%s", rec.Code, rec.Header().Get("Cache-Control"), rec.Body.String())
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodHead, "/api/article/public/detail?id=1", nil)
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound || rec.Header().Get("Cache-Control") != "no-store" || rec.Body.Len() != 0 {
		t.Fatalf("public detail HEAD status=%d cache=%q bodyLen=%d", rec.Code, rec.Header().Get("Cache-Control"), rec.Body.Len())
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodHead, "/api/health", nil)
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 || rec.Header().Get("Content-Length") == "" {
		t.Fatalf("health HEAD status=%d bodyLen=%d contentLength=%q", rec.Code, rec.Body.Len(), rec.Header().Get("Content-Length"))
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/health", nil)
	req.Header.Set("Origin", "http://allowed.test")
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Header().Get("Access-Control-Allow-Origin") != "http://allowed.test" || rec.Header().Get("Access-Control-Allow-Credentials") != "true" || rec.Header().Get("X-Content-Type-Options") != "nosniff" || rec.Header().Get("X-Frame-Options") != "SAMEORIGIN" || rec.Header().Get("X-Request-ID") == "" {
		t.Fatalf("health GET status=%d headers=%v", rec.Code, rec.Header())
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodOptions, "/api/health", nil)
	req.Header.Set("Origin", "http://allowed.test")
	req.Header.Set("Access-Control-Request-Headers", "Authorization, Content-Type")
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Methods") != "GET,HEAD,PUT,PATCH,POST,DELETE" || rec.Header().Get("Access-Control-Allow-Headers") != "Authorization, Content-Type" {
		t.Fatalf("health OPTIONS status=%d headers=%v", rec.Code, rec.Header())
	}
}

// TestDevelopmentDocsMatchNestSwaggerRoutes 验证开发文档路由与 Swagger 路由一致。
func TestDevelopmentDocsMatchNestSwaggerRoutes(t *testing.T) {
	t.Chdir(t.TempDir())
	engine := newLocalStorageRouter(t, "development", config.OSSConfig{})
	cases := []struct {
		path        string
		contentType string
		contains    string
	}{
		{"/api/docs-yaml", "text/yaml; charset=utf-8", "openapi:"},
		{"/api/docs/", "text/html; charset=utf-8", "swagger-ui-bundle.js"},
		{"/api/docs", "text/html; charset=utf-8", "swagger-ui-bundle.js"},
		{"/api/docs/index.html", "text/html; charset=utf-8", "swagger-ui-bundle.js"},
		{"/api/docs/swagger-ui.css", "text/css; charset=utf-8", ".swagger-ui"},
		{"/api/docs/docs/swagger-ui.css", "text/css; charset=utf-8", ".swagger-ui"},
		{"/api/docs/swagger-ui-bundle.js", "application/javascript; charset=utf-8", "SwaggerUIBundle"},
		{"/api/docs/docs/swagger-ui-bundle.js", "application/javascript; charset=utf-8", "SwaggerUIBundle"},
		{"/api/docs/swagger-ui-init.js", "application/javascript; charset=utf-8", `"openapi"`},
		{"/api/docs/docs/swagger-ui-init.js", "application/javascript; charset=utf-8", `"openapi"`},
		{"/api/docs/favicon-32x32.png", "image/png", ""},
		{"/api/docs-json", "application/json; charset=utf-8", `"openapi"`},
	}
	for _, test := range cases {
		t.Run(test.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, test.path, nil))
			if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != test.contentType || rec.Header().Get("Location") != "" {
				t.Fatalf("status=%d contentType=%q location=%q", rec.Code, rec.Header().Get("Content-Type"), rec.Header().Get("Location"))
			}
			if test.contains != "" && !strings.Contains(rec.Body.String(), test.contains) {
				t.Fatalf("body does not contain %q", test.contains)
			}
		})
	}
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/docs-yaml", nil))
	if !bytes.Equal(rec.Body.Bytes(), docs.OpenAPIYAML) {
		t.Fatal("docs YAML does not match the embedded repository OpenAPI document")
	}
	rec = httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/docs-json", nil))
	var document map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &document); err != nil || document["openapi"] == nil || len(document["paths"].(map[string]any)) == 0 {
		t.Fatalf("docs JSON body invalid: %v %s", err, rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("article/public/detail")) {
		t.Fatal("docs JSON does not expose the aligned OpenAPI contract")
	}
}

// TestProductionDoesNotExposeGoDocsOrLocalStaticRoutes 验证生产环境不暴露 Go 文档或本地静态路由。
func TestProductionDoesNotExposeGoDocsOrLocalStaticRoutes(t *testing.T) {
	t.Chdir(t.TempDir())
	engine := newLocalStorageRouter(t, "production", config.OSSConfig{
		Region: "oss-cn-hangzhou", Bucket: "bucket", AccessKeyID: "id", AccessKeySecret: "secret",
	})
	for _, path := range []string{"/api/docs", "/api/docs/", "/api/docs-json", "/api/docs-yaml", "/images/photo.png", "/assets/photo.png"} {
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		var envelope struct {
			Code int `json:"code"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil || rec.Code != http.StatusOK || envelope.Code != 40400 {
			t.Fatalf("production path %s status=%d body=%s", path, rec.Code, rec.Body.String())
		}
	}
}

// TestDuplicateKeyAndPanicUseUnifiedEnvelope 验证重复键和 panic 使用统一错误信封。
func TestDuplicateKeyAndPanicUseUnifiedEnvelope(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.Recovery())
	r.GET("/duplicate-known", ginext.Wrap(func(*gin.Context) (any, error) {
		return nil, &mysqlDriver.MySQLError{Number: 1062, Message: "Duplicate entry 'admin' for key 'uk_admin_username'"}
	}))
	r.GET("/duplicate-unknown", ginext.Wrap(func(*gin.Context) (any, error) {
		return nil, &mysqlDriver.MySQLError{Number: 1062, Message: "Duplicate entry 'x' for key 'uk_unknown'"}
	}))
	r.GET("/panic", func(*gin.Context) { panic("boom") })

	for _, test := range []struct {
		path, message string
		status, code  int
	}{
		{"/duplicate-known", "用户名已存在", http.StatusOK, 40900},
		{"/duplicate-unknown", "唯一字段已存在", http.StatusOK, 40900},
		{"/panic", "服务器内部错误", http.StatusInternalServerError, 50000},
	} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, test.path, nil))
		var envelope struct {
			Code    int             `json:"code"`
			Message string          `json:"message"`
			Data    json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
			t.Fatalf("%s invalid JSON: %v body=%s", test.path, err, rec.Body.String())
		}
		if rec.Code != test.status || envelope.Code != test.code || envelope.Message != test.message || string(envelope.Data) != "null" {
			t.Fatalf("%s status=%d envelope=%+v body=%s", test.path, rec.Code, envelope, rec.Body.String())
		}
	}
}

// TestStrictBindingAndUnescapedJSON 验证严格绑定与不转义 JSON。
func TestStrictBindingAndUnescapedJSON(t *testing.T) {
	type input struct {
		Value string `json:"value" binding:"required"`
	}
	r := gin.New()
	r.POST("/", ginext.WrapJSON(func(_ *gin.Context, in input) (input, error) { return in, nil }))
	for _, test := range []struct{ body, contains string }{
		{`{"value":"<p>x</p>"}`, `"value":"<p>x</p>"`},
		{`{"value":"x","unknown":true}`, "不允许提交字段：unknown"},
		{`{"Value":"x"}`, "不允许提交字段：Value"},
		{`{"value":"x"}{}`, `"code":40001`},
	} {
		req := httptest.NewRequest("POST", "/", strings.NewReader(test.body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), test.contains) {
			t.Fatalf("request=%s status=%d body=%s", test.body, rec.Code, rec.Body.String())
		}
	}
	if got := ginext.Time(time.Date(2025, 1, 2, 3, 4, 5, 678990000, time.FixedZone("UTC+8", 8*3600))); got != "2025-01-01T19:04:05.678Z" {
		t.Fatal(got)
	}
}

// TestGuardSeparatesIdentityAndPermissionErrors 验证守卫区分身份错误和权限错误。
func TestGuardSeparatesIdentityAndPermissionErrors(t *testing.T) {
	auth := func(_ context.Context, _ string) (middleware.Actor, error) {
		return middleware.Actor{ID: "42", Role: middleware.User}, nil
	}
	perms := func(_ context.Context, _, _ string) (bool, error) { return false, nil }
	guard := middleware.NewGuard(auth, perms)
	r := gin.New()
	r.GET("/", guard(middleware.Access{Role: middleware.Admin}), func(c *gin.Context) { response.OK(c, nil) })
	for _, test := range []struct{ authorization, code string }{{"", "40100"}, {"Bearer sample", "40300"}} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", test.authorization)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"code":`+test.code) {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
		}
	}
}

// TestMultipartUploadLimitsUseNestTransportErrors 验证多部分上传限制使用预期传输错误。
func TestMultipartUploadLimitsUseNestTransportErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service, err := upload.NewService(upload.Options{MaxFileSize: 4, MaxFiles: 3, MemoryBudget: 8}, upload.NewMemoryStorage(), nil)
	if err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	allow := func(middleware.Access) gin.HandlerFunc { return func(c *gin.Context) { c.Next() } }
	upload.RegisterRoutes(r, service, allow)
	asset.RegisterRoutes(r.Group(""), asset.NewHandler(asset.NewService(asset.Dependencies{Uploads: service})), allow)
	article.RegisterRoutes(r.Group(""), article.NewHandler(article.NewService(nil, nil, nil, nil), service.ParseMultipart), allow)

	cases := []struct {
		name    string
		path    string
		field   string
		files   [][]byte
		fields  map[string]string
		message string
	}{
		{"single file size", "/upload/image", "file", [][]byte{[]byte("12345")}, nil, "请求内容过大"},
		{"batch file count", "/upload/batch-images", "files", [][]byte{[]byte("1"), []byte("2"), []byte("3"), []byte("4")}, nil, "请求参数错误"},
		{"asset file size", "/asset/image/upload", "files", [][]byte{[]byte("12345")}, map[string]string{"folderId": "1"}, "请求内容过大"},
		{"asset total size", "/asset/image/upload", "files", [][]byte{[]byte("123"), []byte("456"), []byte("789")}, map[string]string{"folderId": "1"}, "本次上传文件总大小不能超过 8 字节"},
		{"empty category", "/upload/image", "file", [][]byte{[]byte("1234")}, map[string]string{"category": ""}, "分类只能包含字母、数字、下划线和短横线; 请求参数错误"},
		{"invalid category", "/upload/image", "file", [][]byte{[]byte("1234")}, map[string]string{"category": "bad!"}, "分类只能包含字母、数字、下划线和短横线"},
		{"long category", "/upload/image", "file", [][]byte{[]byte("1234")}, map[string]string{"category": strings.Repeat("a", 65)}, "请求参数错误"},
		{"article unexpected field", "/article/image/upload", "file", [][]byte{[]byte("1234")}, map[string]string{"unexpected": "x"}, "请求参数错误"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			for key, value := range test.fields {
				if err := writer.WriteField(key, value); err != nil {
					t.Fatal(err)
				}
			}
			for index, data := range test.files {
				part, err := writer.CreateFormFile(test.field, "image"+strconv.Itoa(index)+".png")
				if err != nil {
					t.Fatal(err)
				}
				if _, err := part.Write(data); err != nil {
					t.Fatal(err)
				}
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodPost, test.path, &body)
			req.Header.Set("Content-Type", writer.FormDataContentType())
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			var envelope struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
				t.Fatal(err)
			}
			if rec.Code != http.StatusOK || envelope.Code != response.CodeBadRequest || envelope.Message != test.message {
				t.Fatalf("status=%d envelope=%+v body=%s", rec.Code, envelope, rec.Body.String())
			}
		})
	}
}

// TestEveryBusinessGETRouteHasEquivalentHEAD 验证每个业务 GET 路由都有等价 HEAD 路由。
func TestEveryBusinessGETRouteHasEquivalentHEAD(t *testing.T) {
	t.Chdir(t.TempDir())
	engine := newLocalStorageRouter(t, "test", config.OSSConfig{})
	checked := 0
	for _, route := range engine.Routes() {
		if route.Method != http.MethodGet || !strings.HasPrefix(route.Path, "/api/") {
			continue
		}
		checked++
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, httptest.NewRequest(http.MethodHead, route.Path, nil))
		if rec.Code != http.StatusOK || rec.Body.Len() != 0 || rec.Header().Get("Content-Length") == "" {
			t.Fatalf("HEAD %s status=%d bodyLen=%d contentLength=%q", route.Path, rec.Code, rec.Body.Len(), rec.Header().Get("Content-Length"))
		}
	}
	if checked != 29 {
		t.Fatalf("checked %d GET business routes, want 29", checked)
	}
}

// TestUnknownRoutesAndWrongMethodsUseNestEnvelope 验证未知路由和错误方法使用统一响应信封。
func TestUnknownRoutesAndWrongMethodsUseNestEnvelope(t *testing.T) {
	t.Chdir(t.TempDir())
	engine := newLocalStorageRouter(t, "development", config.OSSConfig{})
	cases := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/nope"},
		{http.MethodPost, "/api/health"},
		{http.MethodGet, "/api/upload/image"},
		{http.MethodPost, "/api/docs-json"},
		{http.MethodPost, "/images/photo.png"},
	}
	for _, test := range cases {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, httptest.NewRequest(test.method, test.path, nil))
			var envelope struct {
				Code    int             `json:"code"`
				Message string          `json:"message"`
				Data    json.RawMessage `json:"data"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
				t.Fatalf("status=%d body=%s err=%v", rec.Code, rec.Body.String(), err)
			}
			if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/json; charset=utf-8" || envelope.Code != response.CodeNotFound || envelope.Message != "请求的资源不存在" || string(envelope.Data) != "null" {
				t.Fatalf("status=%d contentType=%q envelope=%+v", rec.Code, rec.Header().Get("Content-Type"), envelope)
			}
		})
	}
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodHead, "/api/nope", nil))
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 || rec.Header().Get("Content-Type") != "application/json; charset=utf-8" || rec.Header().Get("Content-Length") == "" {
		t.Fatalf("HEAD unknown status=%d bodyLen=%d headers=%v", rec.Code, rec.Body.Len(), rec.Header())
	}
}

// TestPublicArticleDetailUsesClientLinkValidation 验证公开文章详情使用客户端链接校验。
func TestPublicArticleDetailUsesClientLinkValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	module := article.NewModule(article.Dependencies{})
	t.Cleanup(module.Stop)
	ctx := context.Background()
	versionID := uint64(1)
	if err := module.Store.CreateArticle(ctx, &model.Article{
		ID: 1, Title: "article", CategoryID: 1, CoverURL: "/images/a.png", CurrentVersionID: &versionID,
		Version: 1, IsOnline: true, CreatedBy: 1, CreatedByName: "admin",
	}); err != nil {
		t.Fatal(err)
	}
	body := "<p><a href=\"https://example.com?x=1\">q</a><a href=\"https://exa%6dple.com/p?x=1#f\">pct</a><a href=\"http://exa\tmple.com/p\">tab</a><a href=\"https://example.com:99999/p\">bad</a><img src=\"/images/a.png\"></p>"
	if err := module.Store.CreateVersion(ctx, &model.ArticleVersion{
		ID: 1, ArticleID: 1, Version: 1, Title: "article", Summary: "s", CategoryID: 1,
		BodyHTML: body, Status: model.ArticleVersionPublished, SubmittedBy: 1, SubmittedByName: "admin",
	}); err != nil {
		t.Fatal(err)
	}
	authenticate := func(context.Context, string) (middleware.Actor, error) {
		return middleware.Actor{ID: "1", Role: middleware.Admin, IsRoot: true}, nil
	}
	allow := func(context.Context, string, string) (bool, error) { return true, nil }
	engine := gin.New()
	api := engine.Group("/api")
	module.RegisterRoutes(api, middleware.NewGuard(authenticate, allow))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/article/public/detail?id=1", nil)
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("status=%d cache=%q body=%s", rec.Code, rec.Header().Get("Cache-Control"), rec.Body.String())
	}
	var envelope struct {
		Code int `json:"code"`
		Data struct {
			BodyHTML string `json:"bodyHtml"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	want := "<p><a href=\"https://example.com?x=1\" rel=\"noopener noreferrer\" target=\"_blank\">q</a><a href=\"https://exa%6dple.com/p?x=1#f\" rel=\"noopener noreferrer\" target=\"_blank\">pct</a><a href=\"http://exa\tmple.com/p\" rel=\"noopener noreferrer\" target=\"_blank\">tab</a><a rel=\"noopener noreferrer\">bad</a><img src=\"http://test.local/images/a.png\"></p>"
	if envelope.Code != 0 || envelope.Data.BodyHTML != want {
		t.Fatalf("code=%d bodyHtml=%s", envelope.Code, envelope.Data.BodyHTML)
	}
}

// TestBusinessRoutesAcceptSingleTrailingSlashWithoutRedirect 验证业务路由接受单个尾斜杠且不重定向。
func TestBusinessRoutesAcceptSingleTrailingSlashWithoutRedirect(t *testing.T) {
	t.Chdir(t.TempDir())
	engine := newLocalStorageRouter(t, "development", config.OSSConfig{})
	checked := 0
	for _, route := range engine.Routes() {
		if !strings.HasPrefix(route.Path, "/api/") || strings.Contains(route.Path, "*") || strings.HasPrefix(route.Path, "/api/docs") {
			continue
		}
		if route.Method != http.MethodGet && route.Method != http.MethodPost {
			continue
		}
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, httptest.NewRequest(route.Method, route.Path+"/", nil))
		if rec.Code == http.StatusMovedPermanently || rec.Code == http.StatusTemporaryRedirect || rec.Header().Get("Location") != "" {
			t.Fatalf("%s %s redirected: status=%d location=%q", route.Method, route.Path+"/", rec.Code, rec.Header().Get("Location"))
		}
		var envelope struct {
			Code int `json:"code"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
			t.Fatalf("%s %s body=%s err=%v", route.Method, route.Path+"/", rec.Body.String(), err)
		}
		if route.Method == http.MethodGet {
			head := httptest.NewRecorder()
			engine.ServeHTTP(head, httptest.NewRequest(http.MethodHead, route.Path+"/", nil))
			if head.Code != rec.Code || head.Body.Len() != 0 || head.Header().Get("Location") != "" {
				t.Fatalf("HEAD %s status=%d bodyLen=%d location=%q", route.Path+"/", head.Code, head.Body.Len(), head.Header().Get("Location"))
			}
		}
		checked++
	}
	if checked < 70 {
		t.Fatalf("checked %d business routes, want at least 70", checked)
	}

	for _, path := range []string{"/api/health//", "/api//health/", "/api/nope/"} {
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK || rec.Header().Get("Location") != "" || !strings.Contains(rec.Body.String(), `"code":40400`) {
			t.Fatalf("non-canonical path %s status=%d location=%q body=%s", path, rec.Code, rec.Header().Get("Location"), rec.Body.String())
		}
	}
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/health", nil))
	if rec.Code != http.StatusOK || rec.Header().Get("Location") != "" || !strings.Contains(rec.Body.String(), `"code":40400`) {
		t.Fatalf("wrong method status=%d location=%q body=%s", rec.Code, rec.Header().Get("Location"), rec.Body.String())
	}
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/article/public/detail/?id=1", nil)
	req.Header.Set("Origin", "http://allowed.test")
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound || rec.Header().Get("Location") != "" || rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("Access-Control-Allow-Origin") != "http://allowed.test" {
		t.Fatalf("public detail trailing slash status=%d location=%q cache=%q cors=%q", rec.Code, rec.Header().Get("Location"), rec.Header().Get("Cache-Control"), rec.Header().Get("Access-Control-Allow-Origin"))
	}
}

// TestTrailingSlashHTTPClientDoesNotFollowRedirects 验证尾斜杠 HTTP 客户端不跟随重定向。
func TestTrailingSlashHTTPClientDoesNotFollowRedirects(t *testing.T) {
	t.Chdir(t.TempDir())
	handler := newLocalStorageRouter(t, "development", config.OSSConfig{})
	server := httptest.NewServer(handler)
	defer server.Close()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	assertResponse := func(method, path, contentType, body, wantCode string) {
		t.Helper()
		req, err := http.NewRequest(method, server.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK || resp.Header.Get("Location") != "" || (wantCode != "" && !strings.Contains(string(data), `"code":`+wantCode)) {
			t.Fatalf("%s %s status=%d location=%q body=%s", method, path, resp.StatusCode, resp.Header.Get("Location"), string(data))
		}
		if method == http.MethodHead && len(data) != 0 {
			t.Fatalf("HEAD %s returned %d body bytes", path, len(data))
		}
	}
	assertResponse(http.MethodGet, "/api/health/", "", "", "0")
	assertResponse(http.MethodHead, "/api/health/", "", "", "")
	assertResponse(http.MethodPost, "/api/auth/refresh/", "application/json", "{}", "40001")
	assertResponse(http.MethodGet, "/api/health//", "", "", "40400")
}
