package auth_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/auth"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"github.com/nixwai/xy-go-gin-server/app/security"
)

// TestRefreshAndLogoutIsolateAdministratorAndUserSessions 验证刷新与注销隔离管理员和用户会话。
func TestRefreshAndLogoutIsolateAdministratorAndUserSessions(t *testing.T) {
	hash, salt, err := security.HashPassword("Password123")
	if err != nil {
		t.Fatal(err)
	}
	admins := &adminStore{items: map[uint64]*model.Admin{7: {ID: 7, Username: "admin", PasswordHash: hash, PasswordSalt: salt, IsActive: true}}}
	users := &userStore{items: map[uint64]*model.User{}}
	sessions := auth.NewMemorySessionStore()
	service, err := auth.NewService(auth.Options{JWTSecret: "01234567890123456789012345678901", AccessTokenTTL: time.Minute, RefreshTokenTTL: time.Hour, NodeEnv: "development", Admins: admins, Users: users, Sessions: sessions, Wechat: wechatProvider{}, PasswordTransport: passwordTransport{password: "Password123"}})
	if err != nil {
		t.Fatal(err)
	}
	adminLogin, err := service.AdminLogin(context.Background(), "admin", "ciphertext")
	if err != nil {
		t.Fatal(err)
	}
	userLogin, err := service.WechatLogin(context.Background(), "wechat-code", "用户", "")
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.Refresh(context.Background(), userLogin.RefreshToken, auth.RefreshKindAdmin)
	assertRefreshCode(t, err)
	_, err = service.Refresh(context.Background(), adminLogin.RefreshToken, auth.RefreshKindUser)
	assertRefreshCode(t, err)

	if err := service.Logout(context.Background(), userLogin.RefreshToken, auth.RefreshKindAdmin); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Refresh(context.Background(), userLogin.RefreshToken, auth.RefreshKindUser); err != nil {
		t.Fatalf("admin logout must not revoke a user session: %v", err)
	}
	if err := service.Logout(context.Background(), adminLogin.RefreshToken, auth.RefreshKindUser); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Refresh(context.Background(), adminLogin.RefreshToken, auth.RefreshKindAdmin); err != nil {
		t.Fatalf("user logout must not revoke an admin session: %v", err)
	}
}

func assertRefreshCode(t *testing.T, err error) {
	t.Helper()
	var public *response.Error
	if !errors.As(err, &public) || public.Code != response.CodeRefreshInvalid {
		t.Fatalf("expected refresh invalid, got %v", err)
	}
}

// TestCleanupServiceRemovesExpiredSessionFamiliesOnStart 验证清理服务启动时删除过期会话族。
func TestCleanupServiceRemovesExpiredSessionFamiliesOnStart(t *testing.T) {
	store := auth.NewMemorySessionStore()
	service, err := auth.NewService(auth.Options{JWTSecret: "01234567890123456789012345678901", AccessTokenTTL: time.Minute, RefreshTokenTTL: time.Hour, Admins: &adminStore{items: map[uint64]*model.Admin{}}, Users: &userStore{items: map[uint64]*model.User{}}, Sessions: store})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	if _, err := store.Create(context.Background(), &model.Session{SubjectID: 1, Role: middleware.Admin, SessionFamilyID: "old-family", TokenHash: "old-token", ExpiresAt: now.Add(-48 * time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.RevokeByTokenHash(context.Background(), middleware.Admin, "old-token", now); err != nil {
		t.Fatal(err)
	}
	cleanup := auth.NewCleanupService(service, time.Hour, 10, time.Hour)
	cleanup.Start(context.Background())
	defer cleanup.Stop()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		item, err := store.FindByTokenHash(context.Background(), middleware.Admin, "old-token")
		if err != nil {
			t.Fatal(err)
		}
		if item == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("expired session was not removed by cleanup worker")
}

// TestHTTPWechatProviderMatchesNestResponseClassification 验证 HTTP 微信提供者按响应状态分类结果。
func TestHTTPWechatProviderMatchesNestResponseClassification(t *testing.T) {
	cases := []struct {
		name       string
		status     int
		body       string
		wantCode   int
		wantOpenID string
		plainError bool
	}{
		{"success", http.StatusOK, `{"openid":"openid-1","unionid":"unionid-1"}`, 0, "openid-1", false},
		{"errcode", http.StatusOK, `{"errcode":40029,"errmsg":"invalid code"}`, response.CodeUnauthorized, "", false},
		{"non object", http.StatusOK, `[]`, response.CodeUnauthorized, "", false},
		{"invalid json", http.StatusOK, `{`, 0, "", true},
		{"missing openid", http.StatusOK, `{"unionid":"unionid-1"}`, 0, "", true},
		{"upstream status", http.StatusBadGateway, `{}`, 0, "", true},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(test.status)
				_, _ = w.Write([]byte(test.body))
			}))
			defer server.Close()
			provider, err := auth.NewHTTPWechatProvider(auth.WechatOptions{AppID: "app", AppSecret: "secret", Endpoint: server.URL, Client: server.Client()})
			if err != nil {
				t.Fatal(err)
			}
			identity, err := provider.ExchangeCode(context.Background(), "code")
			if test.wantOpenID != "" {
				if err != nil || identity.OpenID != test.wantOpenID {
					t.Fatalf("identity=%+v err=%v", identity, err)
				}
				return
			}
			if test.plainError {
				var public *response.Error
				if err == nil || errors.As(err, &public) {
					t.Fatalf("expected internal error, got %v", err)
				}
				return
			}
			var public *response.Error
			if !errors.As(err, &public) || public.Code != test.wantCode {
				t.Fatalf("expected public code %d, got %v", test.wantCode, err)
			}
		})
	}
}

type failingCleanupStore struct {
	*auth.MemorySessionStore
	err error
}

func (s *failingCleanupStore) DeleteExpiredFamilies(context.Context, time.Time, time.Time, int) (int, error) {
	return 0, s.err
}

// TestCleanupServiceReportsErrors 验证清理服务会报告错误。
func TestCleanupServiceReportsErrors(t *testing.T) {
	store := &failingCleanupStore{MemorySessionStore: auth.NewMemorySessionStore(), err: errors.New("cleanup failed")}
	service, err := auth.NewService(auth.Options{
		JWTSecret: "01234567890123456789012345678901", AccessTokenTTL: time.Minute, RefreshTokenTTL: time.Hour,
		Admins: &adminStore{items: map[uint64]*model.Admin{}}, Users: &userStore{items: map[uint64]*model.User{}}, Sessions: store,
	})
	if err != nil {
		t.Fatal(err)
	}
	cleanup := auth.NewCleanupService(service, time.Hour, 10, time.Hour)
	observed := make(chan error, 1)
	cleanup.SetErrorHandler(func(err error) { observed <- err })
	cleanup.Start(context.Background())
	defer cleanup.Stop()
	select {
	case err := <-observed:
		if err == nil || err.Error() != "cleanup failed" {
			t.Fatalf("unexpected cleanup error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("cleanup error was not reported")
	}
}
