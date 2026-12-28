package router_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/admin"
	"github.com/nixwai/xy-go-gin-server/app/module/article"
	"github.com/nixwai/xy-go-gin-server/app/module/articlecategory"
	"github.com/nixwai/xy-go-gin-server/app/module/asset"
	"github.com/nixwai/xy-go-gin-server/app/module/audit"
	"github.com/nixwai/xy-go-gin-server/app/module/auth"
	"github.com/nixwai/xy-go-gin-server/app/module/menu"
	"github.com/nixwai/xy-go-gin-server/app/module/permission"
	"github.com/nixwai/xy-go-gin-server/app/module/role"
	"github.com/nixwai/xy-go-gin-server/app/module/upload"
	"github.com/nixwai/xy-go-gin-server/app/module/user"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

func jsonBindingMessage(t *testing.T, body string, dst any) string {
	t.Helper()
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	err := ginext.JSON(c, dst)
	if err == nil {
		return ""
	}
	var public *response.Error
	if !errors.As(err, &public) {
		t.Fatalf("unexpected error type %T: %v", err, err)
	}
	return public.Message
}

func queryBindingMessage(t *testing.T, rawQuery string, dst any) string {
	t.Helper()
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/?"+rawQuery, nil)
	err := ginext.Query(c, dst)
	if err == nil {
		return ""
	}
	var public *response.Error
	if !errors.As(err, &public) {
		t.Fatalf("unexpected error type %T: %v", err, err)
	}
	return public.Message
}

// TestJSONDTOValidationMatchesNest 验证 JSON DTO 对缺失、类型错误、越界和未知字段返回分号分隔的精确校验消息，未知字段先于已声明字段且按字段顺序排列；重复键取最后值，可空/可选字段与非对象空 DTO 根值被接受。
func TestJSONDTOValidationMatchesNest(t *testing.T) {
	cases := []struct {
		name string
		body string
		dst  any
		want string
	}{
		{
			name: "admin login missing",
			body: `{}`,
			dst:  &auth.AdminLoginRequest{},
			want: "用户名格式不正确; 用户名长度不能超过64个字符; 用户名长度不能少于3个字符; 用户名不能为空; 用户名必须是字符串; 密码密文必须是 Base64 字符串; 密码长度不能超过512个字符; 密码不能为空; 密码必须是字符串",
		},
		{
			name: "admin create all invalid",
			body: `{"username":123,"password":123,"isRoot":"false","currentPassword":123}`,
			dst:  &admin.CreateRequest{},
			want: "用户名格式不正确; 用户名长度不能超过64个字符; 用户名长度不能少于3个字符; 用户名必须是字符串; 密码密文必须是 Base64 字符串; 密码长度不能超过512个字符; 密码必须是字符串; 根管理员标识必须是布尔值; 当前密码密文必须是 Base64 字符串; 当前密码长度不能超过512个字符; 当前密码必须是字符串",
		},
		{
			name: "admin update all invalid",
			body: `{"id":null,"username":123,"password":123,"isActive":"true","isRoot":"true","currentPassword":123}`,
			dst:  &admin.UpdateRequest{},
			want: "ID不能为空; ID必须是字符串; 用户名格式不正确; 用户名长度不能超过64个字符; 用户名长度不能少于3个字符; 用户名必须是字符串; 密码密文必须是 Base64 字符串; 密码长度不能超过512个字符; 密码必须是字符串; 启用状态必须是布尔值; 根管理员标识必须是布尔值; 当前密码密文必须是 Base64 字符串; 当前密码长度不能超过512个字符; 当前密码必须是字符串",
		},
		{
			name: "admin reset empty",
			body: `{"id":"","password":"","currentPassword":""}`,
			dst:  &admin.ResetPasswordRequest{},
			want: "ID不能为空; 密码不能为空; 当前密码不能为空",
		},
		{
			name: "admin soft delete bad current",
			body: `{"id":"1","currentPassword":"abc"}`,
			dst:  &admin.SoftDeleteRequest{},
			want: "当前密码密文必须是 Base64 字符串",
		},
		{
			name: "admin role binding missing",
			body: `{}`,
			dst:  &admin.RoleBindingRequest{},
			want: "管理员 ID不能为空; 管理员 ID必须是字符串; 角色 ID不能为空; 角色 ID必须是字符串",
		},
		{
			name: "refresh missing",
			body: `{}`,
			dst:  &auth.RefreshRequest{},
			want: "刷新令牌长度不能超过256个字符; 刷新令牌长度不能少于32个字符; 刷新令牌不能为空; 刷新令牌必须是字符串",
		},
		{
			name: "wechat all invalid",
			body: `{"code":123,"nickname":123,"avatarUrl":"not-a-url"}`,
			dst:  &auth.WechatLoginRequest{},
			want: "微信登录凭证长度不能超过256个字符; 微信登录凭证必须是字符串; 昵称长度不能超过128个字符; 昵称必须是字符串; 头像地址必须是合法的 HTTP(S) URL",
		},
		{
			name: "user update all invalid",
			body: `{"id":null,"nickname":123,"avatarUrl":"bad","isActive":"true"}`,
			dst:  &user.UpdateRequest{},
			want: "用户 ID不能为空; 用户 ID必须是字符串; 昵称长度不能超过128个字符; 昵称必须是字符串; 头像地址必须是合法的 HTTP(S) URL; 启用状态必须是布尔值",
		},
		{
			name: "role binding missing",
			body: `{}`,
			dst:  &role.BindingInput{},
			want: "角色 ID不能为空; 角色 ID必须是字符串; 权限 ID不能为空; 权限 ID必须是字符串; 权限 ID 列表不能包含重复项; 权限 ID 列表不能为空; 权限 ID 列表必须是数组",
		},
		{
			name: "role binding duplicate",
			body: `{"roleId":"1","permissionIds":["1","1"]}`,
			dst:  &role.BindingInput{},
			want: "权限 ID 列表不能包含重复项",
		},
		{
			name: "role binding mixed items",
			body: `{"roleId":"1","permissionIds":["",null,2]}`,
			dst:  &role.BindingInput{},
			want: "权限 ID不能为空; 权限 ID必须是字符串",
		},
		{
			name: "draft save all invalid",
			body: `{"id":null,"revision":"1","title":123,"summary":123,"categoryId":123,"coverUrl":123,"bodyHtml":123}`,
			dst:  &article.DraftSaveRequest{},
			want: "标题不能超过40个字符; 标题必须为字符串; 摘要不能超过100个字符; 摘要必须为字符串; 分类 ID 必须为正整数字符串; 分类 ID 必须为字符串或null; 封面地址过长; 封面地址必须为字符串或null; 正文 HTML 不能超过1 MiB; 正文必须为字符串; 记录 ID 必须为正整数字符串; 记录 ID 必须为字符串; 草稿修订号超出允许范围; 草稿修订号不能小于0; 草稿修订号必须为整数",
		},
		{
			name: "draft save nulls",
			body: `{"id":null,"revision":null,"title":null,"summary":null,"categoryId":null,"coverUrl":null,"bodyHtml":null}`,
			dst:  &article.DraftSaveRequest{},
			want: "标题不能超过40个字符; 标题必须为字符串; 摘要不能超过100个字符; 摘要必须为字符串; 正文 HTML 不能超过1 MiB; 正文必须为字符串; 记录 ID 必须为正整数字符串; 记录 ID 必须为字符串; 草稿修订号超出允许范围; 草稿修订号不能小于0; 草稿修订号必须为整数",
		},
		{
			name: "category create nulls",
			body: `{"name":null,"sortOrder":null}`,
			dst:  &articlecategory.CreateRequest{},
			want: "分类名称不能超过128个字符; 请输入分类名称; 分类名称必须为字符串; 排序超出允许范围; 排序超出允许范围; 排序必须为整数",
		},
		{
			name: "category update all invalid",
			body: `{"id":null,"name":123,"sortOrder":"1"}`,
			dst:  &articlecategory.UpdateRequest{},
			want: "分类名称不能超过128个字符; 分类名称必须为字符串; 排序超出允许范围; 排序超出允许范围; 排序必须为整数; 分类 ID 必须为正整数字符串; 分类 ID 必须为字符串",
		},
		{
			name: "asset folder all invalid",
			body: `{"name":123,"ownerId":123,"parentId":123}`,
			dst:  &asset.CreateFolderRequest{},
			want: "文件夹名称长度必须为 1 到 128 个字符; 文件夹名称必须为字符串; 拥有者 ID 必须为正整数字符串; 拥有者 ID 必须为字符串; 父文件夹 ID 必须为正整数字符串; 父文件夹 ID 必须为字符串",
		},
		{
			name: "asset folder nulls",
			body: `{"name":null,"ownerId":null,"parentId":null}`,
			dst:  &asset.CreateFolderRequest{},
			want: "文件夹名称长度必须为 1 到 128 个字符; 文件夹名称不能为空; 文件夹名称必须为字符串",
		},
		{
			name: "asset image update nulls",
			body: `{"id":null,"originalName":null}`,
			dst:  &asset.ImageUpdateRequest{},
			want: "图片 ID 必须为正整数字符串; 图片 ID 必须为字符串; 图片名称长度不能超过255个字符; 请输入图片名称; 图片名称必须为字符串",
		},
		{
			name: "menu update all invalid",
			body: `{"id":null,"title":123,"order":"1","isActive":"true"}`,
			dst:  &menu.Request{},
			want: "菜单 ID不能为空; 菜单 ID必须是字符串; 菜单标题长度不能超过128个字符; 菜单标题必须是字符串; 菜单排序不能小于0; 菜单排序必须是整数; 启用状态必须是布尔值",
		},
		{
			name: "menu update empty",
			body: `{"id":"1","title":"","order":-1}`,
			dst:  &menu.Request{},
			want: "菜单标题不能为空; 菜单排序不能小于0",
		},
		{
			name: "unknown and known errors preserve order",
			body: `{"z":1,"username":"a","password":"1","a":2}`,
			dst:  &auth.AdminLoginRequest{},
			want: "不允许提交字段：z; 不允许提交字段：a; 用户名长度不能少于3个字符; 密码密文必须是 Base64 字符串",
		},
		{
			name: "duplicate json keys use last value",
			body: `{"username":"a","username":"admin","password":"AQ=="}`,
			dst:  &auth.AdminLoginRequest{},
			want: "",
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := jsonBindingMessage(t, test.body, test.dst); got != test.want {
				t.Fatalf("message mismatch:\n got: %s\nwant: %s", got, test.want)
			}
		})
	}

	accepted := []struct {
		name string
		body string
		dst  any
	}{
		{"admin create current null", `{"username":"admin","password":"AQ==","currentPassword":null}`, &admin.CreateRequest{}},
		{"admin create current empty", `{"username":"admin","password":"AQ==","currentPassword":""}`, &admin.CreateRequest{}},
		{"admin update optional nulls", `{"id":"1","username":null,"isActive":null,"isRoot":null,"currentPassword":null}`, &admin.UpdateRequest{}},
		{"user update nullable fields", `{"id":"1","nickname":null,"avatarUrl":null}`, &user.UpdateRequest{}},
		{"draft save nullable fields", `{"id":"1","revision":1,"title":"","summary":"","categoryId":null,"coverUrl":null,"bodyHtml":""}`, &article.DraftSaveRequest{}},
		{"review submit null version", `{"id":"1","revision":1,"expectedCurrentVersionId":null}`, &article.ReviewSubmitRequest{}},
		{"asset folder nullable fields", `{"name":"x","ownerId":null,"parentId":null}`, &asset.CreateFolderRequest{}},
		{"wechat nullable avatar", `{"code":"x","avatarUrl":null}`, &auth.WechatLoginRequest{}},
		{"non-object empty dto root", `[]`, &struct{}{}},
	}
	for _, test := range accepted {
		t.Run(test.name, func(t *testing.T) {
			if got := jsonBindingMessage(t, test.body, test.dst); got != "" {
				t.Fatalf("expected acceptance, got %q", got)
			}
		})
	}
}

// TestQueryDTOValidationMatchesNest 验证查询 DTO 对重复、未知、类型错误和越界参数返回分号分隔的精确校验消息（未知字段先于已声明字段），并将十六进制 0x10、指数 1e2 分页值规范化为 16、100，同时正确绑定 true/false 布尔筛选。
func TestQueryDTOValidationMatchesNest(t *testing.T) {
	cases := []struct {
		name     string
		rawQuery string
		dst      any
		want     string
	}{
		{
			name:     "page invalid",
			rawQuery: "page=abc&pageSize=abc",
			dst:      &article.PageQuery{},
			want:     "页码不能小于1; 页码必须是整数; 每页条数不能大于100; 每页条数不能小于1; 每页条数必须是整数",
		},
		{
			name:     "page repeated",
			rawQuery: "page=1&page=2&pageSize=101&pageSize=102",
			dst:      &article.PageQuery{},
			want:     "页码不能小于1; 页码必须是整数; 每页条数不能大于100; 每页条数不能小于1; 每页条数必须是整数",
		},
		{
			name:     "article query all invalid",
			rawQuery: "createdByName=a&createdByName=b&publishedByName=a&publishedByName=b&publishedFrom=bad&publishedTo=bad&isOnline=TRUE&page=abc&pageSize=abc&title=a&title=b&categoryId=a&categoryId=b",
			dst:      &article.ArticleQuery{},
			want:     "首次发布人过长; 首次发布人必须为字符串; 发布人过长; 发布人必须为字符串; 发布开始时间格式无效; 发布结束时间格式无效; 上下架状态必须为布尔值; 页码不能小于1; 页码必须是整数; 每页条数不能大于100; 每页条数不能小于1; 每页条数必须是整数; 标题不能超过40个字符; 标题必须为字符串; 分类 ID 必须为正整数字符串; 分类 ID 必须为字符串",
		},
		{
			name:     "article query unknown and known",
			rawQuery: "z=1&a=2&page=0&isOnline=TRUE",
			dst:      &article.ArticleQuery{},
			want:     "不允许提交字段：z; 不允许提交字段：a; 上下架状态必须为布尔值; 页码不能小于1",
		},
		{
			name:     "review query all invalid",
			rawQuery: "submittedByName=a&submittedByName=b&submittedFrom=bad&submittedTo=bad&page=abc&pageSize=abc&title=a&title=b&categoryId=a&categoryId=b",
			dst:      &article.ReviewQuery{},
			want:     "提交人过长; 提交人必须为字符串; 提交开始时间格式无效; 提交结束时间格式无效; 页码不能小于1; 页码必须是整数; 每页条数不能大于100; 每页条数不能小于1; 每页条数必须是整数; 标题不能超过40个字符; 标题必须为字符串; 分类 ID 必须为正整数字符串; 分类 ID 必须为字符串",
		},
		{
			name:     "asset search all invalid",
			rawQuery: "keyword=a&keyword=b&folderId=a&folderId=b&ownerId=a&ownerId=b&all=TRUE&page=abc&pageSize=abc",
			dst:      &asset.ImageSearchQuery{},
			want:     "关键词长度不能超过64个字符; 关键词必须为字符串; 文件夹 ID 必须为正整数字符串; 文件夹 ID 必须为字符串; 账号 ID 必须为正整数字符串; 账号 ID 必须为字符串; 全部范围标识必须为布尔值; 页码不能小于1; 页码必须是整数; 每页条数不能大于100; 每页条数不能小于1; 每页条数必须是整数",
		},
		{
			name:     "asset list missing folder",
			rawQuery: "",
			dst:      &asset.ImageListQuery{},
			want:     "文件夹 ID 必须为正整数字符串; 文件夹 ID 必须为字符串",
		},
		{
			name:     "audit query all invalid",
			rawQuery: "limit=abc&cursor=a&cursor=b&actorAdminId=a&actorAdminId=b&targetId=a&targetId=b&action=a&action=b&resourceType=a&resourceType=b&succeeded=TRUE&createdFrom=bad&createdTo=bad",
			dst:      &audit.ListQuery{},
			want:     "标识长度不能超过64个字符; 标识必须是字符串; 标识长度不能超过64个字符; 标识必须是字符串; 操作编码长度不能超过64个字符; 操作编码必须是字符串; 资源类型长度不能超过64个字符; 资源类型必须是字符串; 请求参数错误; 时间必须是字符串，格式应为 ISO 时间; 时间必须是字符串，格式应为 ISO 时间; 每页条数不能大于100; 每页条数不能小于1; 每页条数必须是整数; 游标必须是字符串",
		},
		{
			name:     "audit empty dates",
			rawQuery: "createdFrom=&createdTo=",
			dst:      &audit.ListQuery{},
			want:     "时间必须是字符串，格式应为 ISO 时间; 时间必须是字符串，格式应为 ISO 时间",
		},
		{
			name:     "audit bool invalid",
			rawQuery: "succeeded=1",
			dst:      &audit.ListQuery{},
			want:     "请求参数错误",
		},
		{
			name:     "user list all invalid",
			rawQuery: "id=a&id=b&openId=a&openId=b&unionId=a&unionId=b&nickname=a&nickname=b&isActive=TRUE&page=abc&pageSize=abc",
			dst:      &user.ListQuery{},
			want:     "请求参数错误; 请求参数错误; 请求参数错误; 请求参数错误; 请求参数错误; 请求参数错误; 昵称长度不能超过128个字符; 昵称必须是字符串; 启用状态必须是布尔值; 页码不能小于1; 页码必须是整数; 每页条数不能大于100; 每页条数不能小于1; 每页条数必须是整数",
		},
		{
			name:     "admin list all invalid",
			rawQuery: "id=a&id=b&username=a&username=b&isActive=TRUE&isRoot=TRUE&page=abc&pageSize=abc",
			dst:      &admin.ListQuery{},
			want:     "ID长度不能超过64个字符; ID必须是字符串; 用户名长度不能超过64个字符; 用户名必须是字符串; 启用状态必须是布尔值; 根管理员标识必须是布尔值; 页码不能小于1; 页码必须是整数; 每页条数不能大于100; 每页条数不能小于1; 每页条数必须是整数",
		},
		{
			name:     "role list all invalid",
			rawQuery: "code=a&code=b&name=a&name=b&isActive=TRUE&isSystem=TRUE&page=abc&pageSize=abc",
			dst:      &role.ListQuery{},
			want:     "角色编码长度不能超过64个字符; 角色编码必须是字符串; 角色名称长度不能超过128个字符; 角色名称必须是字符串; 启用状态必须是布尔值; 系统角色标识必须是布尔值; 页码不能小于1; 页码必须是整数; 每页条数不能大于100; 每页条数不能小于1; 每页条数必须是整数",
		},
		{
			name:     "article repeated title",
			rawQuery: "title=a&title=b",
			dst:      &article.ArticleQuery{},
			want:     "标题不能超过40个字符; 标题必须为字符串",
		},
		{
			name:     "article empty category id",
			rawQuery: "categoryId=",
			dst:      &article.ArticleQuery{},
			want:     "分类 ID 必须为正整数字符串",
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := queryBindingMessage(t, test.rawQuery, test.dst); got != test.want {
				t.Fatalf("message mismatch:\n got: %s\nwant: %s", got, test.want)
			}
		})
	}

	var page article.PageQuery
	if got := queryBindingMessage(t, "page=0x10&pageSize=1e2", &page); got != "" {
		t.Fatalf("hex/exponent page query rejected: %q", got)
	}
	if page.Page != 16 || page.PageSize != 100 {
		t.Fatalf("transformed page=%d pageSize=%d", page.Page, page.PageSize)
	}
	var articleQuery article.ArticleQuery
	if got := queryBindingMessage(t, "isOnline=true&page=2&pageSize=5", &articleQuery); got != "" {
		t.Fatalf("valid article query rejected: %q", got)
	}
	if articleQuery.IsOnline == nil || !*articleQuery.IsOnline || articleQuery.Page != 2 || articleQuery.PageSize != 5 {
		t.Fatalf("article query not bound: %+v", articleQuery)
	}
	var articleQueryFalse article.ArticleQuery
	if got := queryBindingMessage(t, "isOnline=false", &articleQueryFalse); got != "" || articleQueryFalse.IsOnline == nil || *articleQueryFalse.IsOnline {
		t.Fatalf("false boolean query not bound: msg=%q query=%+v", got, articleQueryFalse)
	}
}

// TestMultipartDTOValidationMatchesNest 验证 multipart 上传拒绝重复 category 字段、未知字段及缺失或重复 folderId，并以 HTTP 200、CodeBadRequest 返回分类格式、未知字段与文件夹 ID 的有序校验消息。
func TestMultipartDTOValidationMatchesNest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service, err := upload.NewService(upload.Options{MaxFileSize: 64, MaxFiles: 3, MemoryBudget: 128}, upload.NewMemoryStorage(), nil)
	if err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	allow := func(middleware.Access) gin.HandlerFunc { return func(c *gin.Context) { c.Next() } }
	upload.RegisterRoutes(r, service, allow)
	asset.RegisterRoutes(r.Group(""), asset.NewHandler(asset.NewService(asset.Dependencies{Uploads: service})), allow)
	cases := []struct {
		name    string
		path    string
		field   string
		fields  [][2]string
		message string
	}{
		{
			name:    "upload duplicate category",
			path:    "/upload/image",
			field:   "file",
			fields:  [][2]string{{"category", "a"}, {"category", "b"}},
			message: "分类只能包含字母、数字、下划线和短横线; 请求参数错误; 请求参数错误",
		},
		{
			name:    "batch duplicate category",
			path:    "/upload/batch-images",
			field:   "files",
			fields:  [][2]string{{"category", "a"}, {"category", "b"}},
			message: "分类只能包含字母、数字、下划线和短横线; 请求参数错误; 请求参数错误",
		},
		{
			name:    "upload unknown field",
			path:    "/upload/image",
			field:   "file",
			fields:  [][2]string{{"unexpected", "x"}},
			message: "不允许提交字段：unexpected",
		},
		{
			name:    "batch unknown field",
			path:    "/upload/batch-images",
			field:   "files",
			fields:  [][2]string{{"unexpected", "x"}},
			message: "不允许提交字段：unexpected",
		},
		{
			name:    "asset missing folder",
			path:    "/asset/image/upload",
			field:   "files",
			fields:  nil,
			message: "文件夹 ID 必须为正整数字符串; 文件夹 ID 必须为字符串",
		},
		{
			name:    "asset duplicate folder",
			path:    "/asset/image/upload",
			field:   "files",
			fields:  [][2]string{{"folderId", "1"}, {"folderId", "2"}},
			message: "文件夹 ID 必须为正整数字符串; 文件夹 ID 必须为字符串",
		},
		{
			name:    "asset unknown field",
			path:    "/asset/image/upload",
			field:   "files",
			fields:  [][2]string{{"folderId", "1"}, {"unexpected", "x"}},
			message: "不允许提交字段：unexpected",
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			for _, field := range test.fields {
				if err := writer.WriteField(field[0], field[1]); err != nil {
					t.Fatal(err)
				}
			}
			part, err := writer.CreateFormFile(test.field, "image.png")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := part.Write([]byte("1234")); err != nil {
				t.Fatal(err)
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

// TestUnexportedRequestDTOValidationMatchesNest 验证角色创建/更新/软删除、菜单启用和权限启用路由在字段缺失或非法时返回 HTTP 200、CodeBadRequest 及有序校验消息。
func TestUnexportedRequestDTOValidationMatchesNest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	allow := func(middleware.Access) gin.HandlerFunc { return func(c *gin.Context) { c.Next() } }
	role.RegisterRoutes(r, nil, allow)
	menu.RegisterRoutes(r, nil, allow)
	permission.RegisterRoutes(r, nil, allow)
	cases := []struct {
		name, path, body, want string
	}{
		{
			name: "role create missing",
			path: "/role/create",
			body: `{}`,
			want: "角色编码格式不正确; 角色编码长度不能超过64个字符; 角色编码不能为空; 角色编码必须是字符串; 角色名称长度不能超过128个字符; 角色名称不能为空; 角色名称必须是字符串",
		},
		{
			name: "role update all invalid",
			path: "/role/update",
			body: `{"id":null,"name":123,"description":123,"isActive":"true"}`,
			want: "ID不能为空; ID必须是字符串; 角色名称长度不能超过128个字符; 角色名称必须是字符串; 角色描述长度不能超过255个字符; 角色描述必须是字符串; 启用状态必须是布尔值",
		},
		{
			name: "role delete missing",
			path: "/role/soft-delete",
			body: `{}`,
			want: "ID不能为空; ID必须是字符串",
		},
		{
			name: "menu status missing",
			path: "/menu/enable",
			body: `{}`,
			want: "菜单 ID不能为空; 菜单 ID必须是字符串",
		},
		{
			name: "permission status missing",
			path: "/permission/enable",
			body: `{}`,
			want: "权限 ID不能为空; 权限 ID必须是字符串",
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, test.path, strings.NewReader(test.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			var envelope struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
				t.Fatal(err)
			}
			if rec.Code != http.StatusOK || envelope.Code != response.CodeBadRequest || envelope.Message != test.want {
				t.Fatalf("status=%d envelope=%+v body=%s", rec.Code, envelope, rec.Body.String())
			}
		})
	}
}

// TestAdditionalDTOValidationMatchesNest 验证文章草稿、审核、上下架、分类与资源库 DTO 对非法 JSON 字段及重复/非法查询参数按字段顺序返回精确校验消息。
func TestAdditionalDTOValidationMatchesNest(t *testing.T) {
	jsonCases := []struct {
		name, body string
		dst        any
		want       string
	}{
		{
			name: "draft open invalid",
			body: `{"articleId":123,"sourceVersionId":123}`,
			dst:  &article.DraftOpenRequest{},
			want: "文章 ID 必须为正整数字符串; 文章 ID 必须为字符串; 版本 ID 必须为正整数字符串; 版本 ID 必须为字符串",
		},
		{
			name: "draft revision invalid",
			body: `{"id":null,"revision":"1"}`,
			dst:  &article.DraftRevisionRequest{},
			want: "草稿修订号超出允许范围; 草稿修订号不能小于0; 草稿修订号必须为整数; 记录 ID 必须为正整数字符串; 记录 ID 必须为字符串",
		},
		{
			name: "draft reset invalid",
			body: `{"sourceVersionId":"abc","id":"01","revision":1.5}`,
			dst:  &article.DraftResetRequest{},
			want: "版本 ID 必须为正整数字符串; 记录 ID 必须为正整数字符串; 草稿修订号必须为整数",
		},
		{
			name: "review submit invalid",
			body: `{"id":"01","revision":-1,"expectedCurrentVersionId":123}`,
			dst:  &article.ReviewSubmitRequest{},
			want: "当前版本 ID 必须为正整数字符串; 当前版本 ID 必须为字符串或null; 记录 ID 必须为正整数字符串; 草稿修订号不能小于0",
		},
		{
			name: "review action invalid",
			body: `{"versionId":123,"expectedCurrentVersionId":123}`,
			dst:  &article.ReviewActionRequest{},
			want: "版本 ID 必须为正整数字符串; 版本 ID 必须为字符串; 文章版本 ID 必须为正整数字符串; 文章版本 ID 必须为字符串或null",
		},
		{
			name: "article status invalid",
			body: `{"id":"abc","isOnline":"true"}`,
			dst:  &article.StatusRequest{},
			want: "上下架状态必须为布尔值; 记录 ID 必须为正整数字符串",
		},
		{
			name: "category id invalid",
			body: `{"id":123}`,
			dst:  &articlecategory.IDRequest{},
			want: "分类 ID 必须为正整数字符串; 分类 ID 必须为字符串",
		},
		{
			name: "asset folder update invalid",
			body: `{"id":123,"name":123}`,
			dst:  &asset.UpdateFolderRequest{},
			want: "文件夹 ID 必须为正整数字符串; 文件夹 ID 必须为字符串; 文件夹名称长度必须为 1 到 128 个字符; 文件夹名称必须为字符串",
		},
		{
			name: "asset folder delete invalid",
			body: `{"id":123}`,
			dst:  &asset.IDRequest{},
			want: "文件夹 ID 必须为正整数字符串; 文件夹 ID 必须为字符串",
		},
		{
			name: "asset image delete invalid",
			body: `{"id":123}`,
			dst:  &asset.ImageSoftDeleteRequest{},
			want: "图片 ID 必须为正整数字符串; 图片 ID 必须为字符串",
		},
		{
			name: "asset image move invalid",
			body: `{"id":123,"folderId":123}`,
			dst:  &asset.ImageMoveRequest{},
			want: "图片 ID 必须为正整数字符串; 图片 ID 必须为字符串; 文件夹 ID 必须为正整数字符串; 文件夹 ID 必须为字符串",
		},
	}
	for _, test := range jsonCases {
		t.Run(test.name, func(t *testing.T) {
			if got := jsonBindingMessage(t, test.body, test.dst); got != test.want {
				t.Fatalf("message mismatch:\n got: %s\nwant: %s", got, test.want)
			}
		})
	}

	queryCases := []struct {
		name, rawQuery string
		dst            any
		want           string
	}{
		{
			name:     "draft query invalid",
			rawQuery: "title=a&title=b&categoryId=a&categoryId=b&page=abc&pageSize=abc",
			dst:      &article.DraftQuery{},
			want:     "标题不能超过40个字符; 标题必须为字符串; 分类 ID 必须为正整数字符串; 分类 ID 必须为字符串; 页码不能小于1; 页码必须是整数; 每页条数不能大于100; 每页条数不能小于1; 每页条数必须是整数",
		},
		{
			name:     "version query invalid",
			rawQuery: "articleId=a&articleId=b&page=abc&pageSize=abc",
			dst:      &article.VersionQuery{},
			want:     "文章 ID 必须为正整数字符串; 文章 ID 必须为字符串; 页码不能小于1; 页码必须是整数; 每页条数不能大于100; 每页条数不能小于1; 每页条数必须是整数",
		},
		{
			name:     "content query invalid",
			rawQuery: "id=01&versionId=abc",
			dst:      &article.ContentQuery{},
			want:     "版本 ID 必须为正整数字符串; 记录 ID 必须为正整数字符串",
		},
		{
			name:     "category query invalid",
			rawQuery: "name=a&name=b&createdByName=a&createdByName=b&createdFrom=bad&createdTo=bad&page=abc&pageSize=abc",
			dst:      &articlecategory.CategoryQuery{},
			want:     "名称过长; 名称必须为字符串; 创建人过长; 创建人必须为字符串; 创建开始时间格式无效; 创建结束时间格式无效; 页码不能小于1; 页码必须是整数; 每页条数不能大于100; 每页条数不能小于1; 每页条数必须是整数",
		},
		{
			name:     "image list invalid",
			rawQuery: "folderId=a&folderId=b&page=abc&pageSize=abc",
			dst:      &asset.ImageListQuery{},
			want:     "文件夹 ID 必须为正整数字符串; 文件夹 ID 必须为字符串; 页码不能小于1; 页码必须是整数; 每页条数不能大于100; 每页条数不能小于1; 每页条数必须是整数",
		},
	}
	for _, test := range queryCases {
		t.Run(test.name, func(t *testing.T) {
			if got := queryBindingMessage(t, test.rawQuery, test.dst); got != test.want {
				t.Fatalf("message mismatch:\n got: %s\nwant: %s", got, test.want)
			}
		})
	}
}

// TestJSONNumericFormsNormalizeLikeNest 验证 JSON 数值 1.0、1e2 在草稿修订、分类排序和菜单排序中规范化为整数 1、100，并拒绝 1.5、2147483648、2147483647.5、1e400 等非法修订及小数或负数菜单排序。
func TestJSONNumericFormsNormalizeLikeNest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		name  string
		body  string
		dst   any
		check func(t *testing.T)
	}{
		{
			name: "draft revision 1.0",
			body: `{"id":"1","revision":1.0,"title":"","summary":"","categoryId":null,"coverUrl":null,"bodyHtml":""}`,
			dst:  &article.DraftSaveRequest{},
			check: func(t *testing.T) {
				// 具体数值由下方通用包装逻辑检查。
			},
		},
		{
			name:  "draft revision 1e2",
			body:  `{"id":"1","revision":1e2,"title":"","summary":"","categoryId":null,"coverUrl":null,"bodyHtml":""}`,
			dst:   &article.DraftSaveRequest{},
			check: func(t *testing.T) {},
		},
		{
			name:  "category create sortOrder 1.0",
			body:  `{"name":"分类","sortOrder":1.0}`,
			dst:   &articlecategory.CreateRequest{},
			check: func(t *testing.T) {},
		},
		{
			name:  "category update sortOrder 1e2",
			body:  `{"id":"1","sortOrder":1e2}`,
			dst:   &articlecategory.UpdateRequest{},
			check: func(t *testing.T) {},
		},
		{
			name:  "menu order 1.0",
			body:  `{"id":"1","order":1.0}`,
			dst:   &menu.Request{},
			check: func(t *testing.T) {},
		},
		{
			name:  "menu order 1e2",
			body:  `{"id":"1","order":1e2}`,
			dst:   &menu.Request{},
			check: func(t *testing.T) {},
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(test.body))
			c.Request.Header.Set("Content-Type", "application/json")
			if err := ginext.JSON(c, test.dst); err != nil {
				t.Fatalf("valid JSON number rejected: %v", err)
			}
			switch value := test.dst.(type) {
			case *article.DraftSaveRequest:
				if value.Revision == nil || (*value.Revision != 1 && *value.Revision != 100) {
					t.Fatalf("revision was not normalized: %#v", value.Revision)
				}
			case *articlecategory.CreateRequest:
				if !value.SortOrder.Set || value.SortOrder.Value == nil || *value.SortOrder.Value != 1 {
					t.Fatalf("sortOrder was not normalized: %#v", value.SortOrder)
				}
			case *articlecategory.UpdateRequest:
				if !value.SortOrder.Set || value.SortOrder.Value == nil || *value.SortOrder.Value != 100 {
					t.Fatalf("sortOrder was not normalized: %#v", value.SortOrder)
				}
			case *menu.Request:
				if !value.Order.Set || value.Order.Value == nil || (*value.Order.Value != 1 && *value.Order.Value != 100) {
					t.Fatalf("menu order was not normalized: %#v", value.Order)
				}
			}
		})
	}

	for _, body := range []string{
		`{"id":"1","revision":1.5,"title":"","summary":"","categoryId":null,"coverUrl":null,"bodyHtml":""}`,
		`{"id":"1","revision":2147483648,"title":"","summary":"","categoryId":null,"coverUrl":null,"bodyHtml":""}`,
		`{"id":"1","revision":2147483647.5,"title":"","summary":"","categoryId":null,"coverUrl":null,"bodyHtml":""}`,
		`{"id":"1","revision":1e400,"title":"","summary":"","categoryId":null,"coverUrl":null,"bodyHtml":""}`,
	} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		if err := ginext.JSON(c, &article.DraftSaveRequest{}); err == nil {
			t.Fatalf("invalid revision %s was accepted", body)
		}
	}
	for _, body := range []string{
		`{"id":"1","order":1.5}`,
		`{"id":"1","order":-1}`,
		`{"id":"1","order":-1e2}`,
	} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		if err := ginext.JSON(c, &menu.Request{}); err == nil {
			t.Fatalf("invalid menu order %s was accepted", body)
		}
	}
}

// TestJSONRootValidationMatchesNest 验证 []、"x"、123、true 等非对象 JSON 根值在必填和可选字段 schema 下返回“请求参数错误”，空 DTO 接受这些根值，可选 schema 接受 null。
func TestJSONRootValidationMatchesNest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, body := range []string{`[]`, `"x"`, `123`, `true`} {
		t.Run("optional schema root "+body, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
			c.Request.Header.Set("Content-Type", "application/json")
			err := ginext.JSON(c, &auth.DevelopmentLoginRequest{})
			var public *response.Error
			if !errors.As(err, &public) || public.Message != "请求参数错误" {
				t.Fatalf("root %s error=%v", body, err)
			}
		})
		t.Run("required schema root "+body, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
			c.Request.Header.Set("Content-Type", "application/json")
			err := ginext.JSON(c, &auth.AdminLoginRequest{})
			var public *response.Error
			if !errors.As(err, &public) || public.Message != "请求参数错误" {
				t.Fatalf("root %s error=%v", body, err)
			}
		})
		t.Run("empty dto root "+body, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
			c.Request.Header.Set("Content-Type", "application/json")
			if err := ginext.JSON(c, &struct{}{}); err != nil {
				t.Fatalf("empty DTO root %s rejected: %v", body, err)
			}
		})
	}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`null`))
	c.Request.Header.Set("Content-Type", "application/json")
	if err := ginext.JSON(c, &auth.DevelopmentLoginRequest{}); err != nil {
		t.Fatalf("optional schema null root rejected: %v", err)
	}
}

// TestURLValidatorUnicodeHostsAndIPv6ZonesMatchNest 验证 URL 校验器处理 Unicode 主机和 IPv6 zone。
func TestURLValidatorUnicodeHostsAndIPv6ZonesMatchNest(t *testing.T) {
	valid := []string{
		"http://😀.com",
		"http://" + strings.Repeat("😀", 31) + ".com",
		"http://[::1%25]",
		"https://example.com:443/path",
		"http://example.com:80/path",
	}
	for _, value := range valid {
		if got := jsonBindingMessage(t, `{"id":"1","avatarUrl":`+strconv.Quote(value)+`}`, &user.UpdateRequest{}); got != "" {
			t.Fatalf("valid URL %q rejected: %s", value, got)
		}
	}
	invalid := []string{
		"http://[::1%bad!]",
		"http://[::1%25bad!]",
		"http://" + strings.Repeat("😀", 32) + ".com",
		"http://😀",
	}
	for _, value := range invalid {
		if got := jsonBindingMessage(t, `{"id":"1","avatarUrl":`+strconv.Quote(value)+`}`, &user.UpdateRequest{}); got != "头像地址必须是合法的 HTTP(S) URL" {
			t.Fatalf("invalid URL %q message=%q", value, got)
		}
	}
}

// TestMalformedMultipartUsesRequestParameterError 验证格式错误的多部分请求返回请求参数错误。
func TestMalformedMultipartUsesRequestParameterError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service, err := upload.NewService(upload.Options{MaxFileSize: 4, MaxFiles: 3, MemoryBudget: 128}, upload.NewMemoryStorage(), nil)
	if err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	allow := func(middleware.Access) gin.HandlerFunc { return func(c *gin.Context) { c.Next() } }
	upload.RegisterRoutes(r, service, allow)
	cases := []struct {
		name, contentType, body, want string
	}{
		{"missing boundary", "multipart/form-data", "x", "请求参数错误"},
		{"invalid multipart body", "multipart/form-data; boundary=bad", "not-a-multipart-body", "请求参数错误"},
		{"non multipart content type", "application/json", "{}", "请求参数错误"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/upload/image", strings.NewReader(test.body))
			req.Header.Set("Content-Type", test.contentType)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			var envelope struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
				t.Fatal(err)
			}
			if rec.Code != http.StatusOK || envelope.Code != response.CodeBadRequest || envelope.Message != test.want {
				t.Fatalf("status=%d envelope=%+v body=%s", rec.Code, envelope, rec.Body.String())
			}
		})
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, _ := writer.CreateFormFile("file", "large.png")
	_, _ = part.Write([]byte("12345"))
	_ = writer.Close()
	req := httptest.NewRequest(http.MethodPost, "/upload/image", &body)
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
	if rec.Code != http.StatusOK || envelope.Code != response.CodeBadRequest || envelope.Message != "请求内容过大" {
		t.Fatalf("file size status=%d envelope=%+v body=%s", rec.Code, envelope, rec.Body.String())
	}
}
