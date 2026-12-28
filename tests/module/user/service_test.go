package user_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/auth"
	"github.com/nixwai/xy-go-gin-server/app/module/user"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

type auditSpy struct{ events []user.AuditEvent }

func (s *auditSpy) Record(_ context.Context, event user.AuditEvent) error {
	s.events = append(s.events, event)
	return nil
}

// TestUserServiceProfileListUpdateAndAudit 验证用户服务资料、列表、更新与审计。
func TestUserServiceProfileListUpdateAndAudit(t *testing.T) {
	auditor := &auditSpy{}
	service := user.NewService(nil, auditor)
	nickname := "微信用户"
	created, err := service.Create(context.Background(), auth.UserCreateInput{OpenID: stringPointer("open-id"), Nickname: &nickname, IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	profile, err := service.GetProfile(context.Background(), "1")
	if err != nil {
		t.Fatal(err)
	}
	if profile.ID != "1" || profile.Nickname == nil || *profile.Nickname != "微信用户" {
		t.Fatalf("profile=%+v", profile)
	}
	page, err := service.ListUsers(context.Background(), user.ListQuery{Page: 1, PageSize: 20, OpenID: "open-id"})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != "1" {
		t.Fatalf("page=%+v", page)
	}
	updatedNickname := "更新用户"
	updated, err := service.UpdateUser(context.Background(), "9", user.UpdateRequest{ID: "1", Nickname: ginext.NullableString{Set: true, Value: &updatedNickname}, IsActive: ginext.NullableBool{Set: true, Value: boolPointer(false)}})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Nickname == nil || *updated.Nickname != "更新用户" || updated.IsActive {
		t.Fatalf("updated=%+v", updated)
	}
	if len(auditor.events) != 1 || auditor.events[0].Action != "user.update" || auditor.events[0].ActorAdminID == nil || *auditor.events[0].ActorAdminID != "9" {
		t.Fatalf("events=%+v", auditor.events)
	}
	if _, err := service.FindActiveUser(context.Background(), "1"); err == nil {
		t.Fatal("expected inactive user to be rejected")
	}
	if created.ID != 1 {
		t.Fatalf("created=%+v", created)
	}
}

// TestUserInvalidIDReturnsNotFound 验证用户非法 ID 返回未找到错误。
func TestUserInvalidIDReturnsNotFound(t *testing.T) {
	service := user.NewService(nil, nil)
	nickname := "用户"
	_, err := service.UpdateUser(context.Background(), "1", user.UpdateRequest{ID: "abc", Nickname: ginext.NullableString{Set: true, Value: &nickname}})
	var public *response.Error
	if !errors.As(err, &public) || public.Code != response.CodeNotFound {
		t.Fatalf("expected not-found business error, got %v", err)
	}
}

// TestUserRoutesRegisterThreeEndpoints 验证用户路由注册三个端点。
func TestUserRoutesRegisterThreeEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := user.NewService(nil, nil)
	nickname := "route user"
	if _, err := service.Create(context.Background(), auth.UserCreateInput{Nickname: &nickname, IsActive: true}); err != nil {
		t.Fatal(err)
	}
	guard := middleware.NewGuard(func(_ context.Context, token string) (middleware.Actor, error) {
		if token == "user-token" {
			return middleware.Actor{ID: "1", Role: middleware.User}, nil
		}
		return middleware.Actor{ID: "9", Role: middleware.Admin}, nil
	}, func(context.Context, string, string) (bool, error) { return true, nil })
	router := gin.New()
	user.Register(router, service, guard)
	routes := map[string]bool{}
	for _, route := range router.Routes() {
		routes[route.Method+" "+route.Path] = true
	}
	for _, path := range []string{"GET /user/me", "GET /user/list", "POST /user/update"} {
		if !routes[path] {
			t.Fatalf("missing route %s", path)
		}
	}
	request := httptest.NewRequest(http.MethodGet, "/user/me", nil)
	request.Header.Set("Authorization", "Bearer user-token")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != 200 {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var envelope struct {
		Code int
		Data map[string]any
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Code != response.CodeSuccess || envelope.Data["id"] != "1" {
		t.Fatalf("envelope=%s", recorder.Body.String())
	}
	listRequest := httptest.NewRequest(http.MethodGet, "/user/list?page=1&pageSize=20", nil)
	listRequest.Header.Set("Authorization", "Bearer admin-token")
	listRecorder := httptest.NewRecorder()
	router.ServeHTTP(listRecorder, listRequest)
	if listRecorder.Code != 200 || !strings.Contains(listRecorder.Body.String(), "\"total\":1") {
		t.Fatalf("list=%s", listRecorder.Body.String())
	}
}

func stringPointer(value string) *string { return &value }
func boolPointer(value bool) *bool       { return &value }
