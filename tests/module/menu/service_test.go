package menu_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/audit"
	"github.com/nixwai/xy-go-gin-server/app/module/menu"
	menudto "github.com/nixwai/xy-go-gin-server/app/module/menu/dto"
	"github.com/nixwai/xy-go-gin-server/app/module/permission"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

type auditSpy struct{ events []audit.RecordInput }

func (s *auditSpy) Record(_ context.Context, event audit.RecordInput) error {
	s.events = append(s.events, event)
	return nil
}

type driftRepo struct{ item model.Menu }

func (r driftRepo) List(context.Context) ([]model.Menu, error)            { return []model.Menu{r.item}, nil }
func (r driftRepo) FindByID(context.Context, uint64) (*model.Menu, error) { return &r.item, nil }
func (r driftRepo) FindByMenuKey(_ context.Context, key string) (*model.Menu, error) {
	if key == r.item.MenuKey {
		copy := r.item
		return &copy, nil
	}
	return nil, nil
}
func (r driftRepo) Create(_ context.Context, item *model.Menu) (*model.Menu, error) { return item, nil }
func (r driftRepo) Update(_ context.Context, _ uint64, _ map[string]any) (*model.Menu, error) {
	return &r.item, nil
}

// TestMenuSyncSeedsRegistryAndAuditsUpdates 验证菜单同步补齐注册表并审计更新。
func TestMenuSyncSeedsRegistryAndAuditsUpdates(t *testing.T) {
	permissions := permission.NewService(nil, nil)
	if err := permissions.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	auditSpy := &auditSpy{}
	service := menu.NewService(nil, permissions, auditSpy)
	if err := service.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	list, err := service.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if list.Total != len(menu.RegisteredEntries()) || len(list.Items) != list.Total {
		t.Fatalf("unexpected menu count: %+v", list)
	}
	if list.Items[0].MenuKey != "home" || !list.Items[0].PermissionAvailable {
		t.Fatalf("unexpected first menu: %+v", list.Items[0])
	}
	var target menu.Response
	for _, item := range list.Items {
		if item.MenuKey == "operation-article" {
			target = item
			break
		}
	}
	if target.ID == "" || target.PermissionAvailable != true {
		t.Fatalf("operation-article missing: %+v", target)
	}
	title := "文章列表（新）"
	order := 2
	updated, err := service.Update(context.Background(), "1", menu.Request{ID: target.ID, Title: ginext.NullableString{Set: true, Value: &title}, Order: ginext.NullableInt{Set: true, Value: &order}})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Title != title || updated.Order != order || len(auditSpy.events) != 1 || auditSpy.events[0].Action != "menu.update" {
		t.Fatalf("unexpected update: %+v audit=%+v", updated, auditSpy.events)
	}
	disabled, err := service.SetActive(context.Background(), "1", target.ID, false)
	if err != nil || disabled.IsActive || len(auditSpy.events) != 2 {
		t.Fatalf("unexpected disable: %+v err=%v audit=%+v", disabled, err, auditSpy.events)
	}
}

// TestMenuInvalidIDReturnsNotFound 验证菜单非法 ID 返回未找到错误。
func TestMenuInvalidIDReturnsNotFound(t *testing.T) {
	permissions := permission.NewService(nil, nil)
	if err := permissions.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	service := menu.NewService(nil, permissions, nil)
	if err := service.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	title := "新标题"
	for _, err := range []error{
		func() error {
			_, e := service.Update(context.Background(), "1", menu.Request{ID: "abc", Title: ginext.NullableString{Set: true, Value: &title}})
			return e
		}(),
		func() error {
			_, e := service.Update(context.Background(), "1", menu.Request{ID: "abc"})
			return e
		}(),
		func() error { _, e := service.SetActive(context.Background(), "1", "abc", false); return e }(),
	} {
		var public *response.Error
		if !errors.As(err, &public) || public.Code != response.CodeNotFound {
			t.Fatalf("expected not-found business error, got %v", err)
		}
	}
}

// TestMenuSyncRejectsPersistedStructuralDrift 验证菜单同步拒绝持久化结构漂移。
func TestMenuSyncRejectsPersistedStructuralDrift(t *testing.T) {
	permissions := permission.NewService(nil, nil)
	if err := permissions.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	bad := model.Menu{ID: 1, MenuKey: "home", Title: "工作台", Path: "/wrong", Order: 1, IsActive: true}
	service := menu.NewServiceWithRepository(driftRepo{item: bad}, permissions, nil)
	err := service.Sync(context.Background())
	if err == nil || !strings.Contains(err.Error(), "path") {
		t.Fatalf("expected structural drift error, got %v", err)
	}
}

// TestMenuTitleValidationUsesValidatorJSLength 验证菜单标题长度按 validator.js 规则校验。
func TestMenuTitleValidationUsesValidatorJSLength(t *testing.T) {
	permissions := permission.NewService(nil, nil)
	if err := permissions.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	service := menu.NewService(nil, permissions, nil)
	if err := service.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	list, err := service.List(context.Background())
	if err != nil || len(list.Items) == 0 {
		t.Fatalf("menu list: %+v err=%v", list, err)
	}
	title := strings.Repeat("a", 127) + "\u2764\uFE0F"
	if _, err := service.Update(context.Background(), "1", menu.Request{ID: list.Items[0].ID, Title: ginext.NullableString{Set: true, Value: &title}}); err != nil {
		t.Fatalf("menu title at validator.js boundary rejected: %v", err)
	}
	over := strings.Repeat("a", 128) + "\u2764\uFE0F"
	if err := (menu.Request{ID: list.Items[0].ID, Title: ginext.NullableString{Set: true, Value: &over}}).Validate(); err == nil {
		t.Fatal("menu title accepted over validator.js max length")
	}
}

func menuHTTPRouter(service *menu.Service, root bool, allow func(context.Context, string, string) (bool, error)) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	guard := middleware.NewGuard(
		func(context.Context, string) (middleware.Actor, error) {
			return middleware.Actor{ID: "1", Role: middleware.Admin, IsRoot: root}, nil
		},
		allow,
	)
	menu.RegisterRoutes(router, service, guard)
	return router
}

func menuPost(t *testing.T, router http.Handler, body string) (int, int, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/menu/update", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var envelope struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("body=%s err=%v", rec.Body.String(), err)
	}
	return rec.Code, envelope.Code, rec.Body.String()
}

func menuCurrentOrder(t *testing.T, service *menu.Service, id string) int {
	t.Helper()
	items, err := service.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items.Items {
		if item.ID == id {
			return item.Order
		}
	}
	t.Fatalf("menu %s not found", id)
	return 0
}

// TestNullableIntPreservesPublicLayoutEncodingAndBaselineJSONBehavior 验证 NullableInt 保留公开结构、编码和基线 JSON 行为。
func TestNullableIntPreservesPublicLayoutEncodingAndBaselineJSONBehavior(t *testing.T) {
	value := 7
	typed := ginext.NullableInt{Set: true, Value: &value}
	copyValue := 7
	copied := ginext.NullableInt{Set: true, Value: &copyValue}
	if !reflect.DeepEqual(typed, copied) {
		t.Fatalf("equal NullableInt values differ: %+v vs %+v", typed, copied)
	}
	typ := reflect.TypeOf(ginext.NullableInt{})
	if typ.NumField() != 2 || typ.Field(0).Name != "Set" || typ.Field(0).Type.Kind() != reflect.Bool || typ.Field(1).Name != "Value" || typ.Field(1).Type != reflect.TypeOf((*int)(nil)) {
		t.Fatalf("NullableInt public field layout changed: %+v", typ)
	}
	legacyRequest := menu.Request{ID: "1", Order: ginext.NullableInt{Set: true, Value: &value}}
	if legacyRequest.Order.Value == nil || *legacyRequest.Order.Value != value {
		t.Fatalf("legacy request lost order: %+v", legacyRequest.Order)
	}
	encoded, err := json.Marshal(typed)
	if err != nil {
		t.Fatal(err)
	}
	if string(encoded) != `{"Set":true,"Value":7}` {
		t.Fatalf("NullableInt encoding changed: %s", encoded)
	}
	var decoded ginext.NullableInt
	if err := json.Unmarshal([]byte(`7`), &decoded); err != nil || !decoded.Set || decoded.Value == nil || *decoded.Value != 7 {
		t.Fatalf("NullableInt decode changed: %+v err=%v", decoded, err)
	}
	var large ginext.NullableInt
	if err := json.Unmarshal([]byte(`1e20`), &large); err == nil {
		t.Fatalf("baseline NullableInt accepted out-of-range integer: %+v", large)
	}
}

// TestMenuUpdateIntegerRangeAndErrorPriority 验证菜单更新整数范围及错误优先级。
func TestMenuUpdateIntegerRangeAndErrorPriority(t *testing.T) {
	ctx := context.Background()
	permissions := permission.NewService(nil, nil)
	if err := permissions.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	audit := &auditSpy{}
	repo := menu.NewMemoryRepository()
	service := menu.NewServiceWithRepository(repo, permissions, audit)
	if err := service.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	list, err := service.List(ctx)
	if err != nil || len(list.Items) == 0 {
		t.Fatalf("menu list: %+v err=%v", list, err)
	}
	targetID := list.Items[0].ID
	router := menuHTTPRouter(service, true, func(context.Context, string, string) (bool, error) { return true, nil })
	reset := func(t *testing.T) {
		t.Helper()
		seven := 7
		if _, err := service.Update(ctx, "1", menu.Request{ID: targetID, Order: ginext.NullableInt{Set: true, Value: &seven}}); err != nil {
			t.Fatal(err)
		}
		audit.events = nil
	}

	var parsed menudto.UpdateRequest
	if err := ginext.JSON(jsonContextForMenu(t, `{"id":"1","order":1e20}`), &parsed); err != nil {
		t.Fatalf("ginext JSON rejected finite large integer: %v", err)
	}
	if !parsed.Order.Set || parsed.Order.Null || parsed.Order.Number != 1e20 {
		t.Fatalf("large integer representation lost: %+v", parsed.Order)
	}
	var nullParsed menudto.UpdateRequest
	if err := ginext.JSON(jsonContextForMenu(t, `{"id":"1","order":null}`), &nullParsed); err != nil {
		t.Fatalf("ginext JSON rejected explicit null: %v", err)
	}
	if !nullParsed.Order.Set || !nullParsed.Order.Null {
		t.Fatalf("explicit null representation lost: %+v", nullParsed.Order)
	}

	cases := []struct {
		raw        string
		wantStatus int
		wantCode   int
		wantOrder  int
		wantAudit  int
	}{
		{"0", http.StatusOK, 0, 0, 1},
		{"1.0", http.StatusOK, 0, 1, 1},
		{"1e2", http.StatusOK, 0, 100, 1},
		{"-1", http.StatusOK, response.CodeBadRequest, 7, 0},
		{"1.5", http.StatusOK, response.CodeBadRequest, 7, 0},
		{"2147483647", http.StatusOK, 0, 2147483647, 1},
		{"2147483648", http.StatusInternalServerError, response.CodeInternal, 7, 0},
		{"4294967295", http.StatusInternalServerError, response.CodeInternal, 7, 0},
		{"9007199254740992", http.StatusInternalServerError, response.CodeInternal, 7, 0},
		{"9007199254740993", http.StatusInternalServerError, response.CodeInternal, 7, 0},
		{"9223372036854775807", http.StatusInternalServerError, response.CodeInternal, 7, 0},
		{"1e20", http.StatusInternalServerError, response.CodeInternal, 7, 0},
		{"1e309", http.StatusOK, response.CodeBadRequest, 7, 0},
		{"null", http.StatusInternalServerError, response.CodeInternal, 7, 0},
	}
	for _, test := range cases {
		t.Run(test.raw, func(t *testing.T) {
			reset(t)
			status, code, body := menuPost(t, router, `{"id":"`+targetID+`","order":`+test.raw+`}`)
			if status != test.wantStatus || code != test.wantCode {
				t.Fatalf("status=%d code=%d body=%s, want status=%d code=%d", status, code, body, test.wantStatus, test.wantCode)
			}
			if got := menuCurrentOrder(t, service, targetID); got != test.wantOrder {
				t.Fatalf("menu order=%d, want %d", got, test.wantOrder)
			}
			if len(audit.events) != test.wantAudit {
				t.Fatalf("audit events=%d, want %d", len(audit.events), test.wantAudit)
			}
		})
	}

	reset(t)
	status, code, body := menuPost(t, router, `{"id":"999999","order":1e20}`)
	if status != http.StatusOK || code != response.CodeNotFound {
		t.Fatalf("missing menu priority status=%d code=%d body=%s", status, code, body)
	}
	if got := menuCurrentOrder(t, service, targetID); got != 7 || len(audit.events) != 0 {
		t.Fatalf("missing menu request changed state: order=%d audits=%d", got, len(audit.events))
	}

	deniedRouter := menuHTTPRouter(service, false, func(context.Context, string, string) (bool, error) { return false, nil })
	status, code, body = menuPost(t, deniedRouter, `{"id":"`+targetID+`","order":1e20}`)
	if status != http.StatusOK || code != response.CodeForbidden {
		t.Fatalf("permission priority status=%d code=%d body=%s", status, code, body)
	}
	if got := menuCurrentOrder(t, service, targetID); got != 7 || len(audit.events) != 0 {
		t.Fatalf("denied request changed state: order=%d audits=%d", got, len(audit.events))
	}
}

func jsonContextForMenu(t *testing.T, body string) *gin.Context {
	t.Helper()
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	return c
}
