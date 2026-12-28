package auth_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/auth"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"github.com/nixwai/xy-go-gin-server/app/security"
)

type adminStore struct{ items map[uint64]*model.Admin }

func (s *adminStore) FindByID(_ context.Context, id string) (*model.Admin, error) {
	for key, item := range s.items {
		if formatID(key) == id {
			copy := *item
			return &copy, nil
		}
	}
	return nil, nil
}
func (s *adminStore) FindByUsername(_ context.Context, username string) (*model.Admin, error) {
	for _, item := range s.items {
		if item.Username == username {
			copy := *item
			return &copy, nil
		}
	}
	return nil, nil
}

type userStore struct {
	items map[uint64]*model.User
	next  uint64
}

func (s *userStore) FindByID(_ context.Context, id string) (*model.User, error) {
	for key, item := range s.items {
		if formatID(key) == id {
			copy := *item
			return &copy, nil
		}
	}
	return nil, nil
}
func (s *userStore) FindByOpenID(_ context.Context, openID string) (*model.User, error) {
	for _, item := range s.items {
		if item.OpenID != nil && *item.OpenID == openID {
			copy := *item
			return &copy, nil
		}
	}
	return nil, nil
}
func (s *userStore) Create(_ context.Context, input auth.UserCreateInput) (*model.User, error) {
	s.next++
	now := time.Now().UTC()
	item := &model.User{ID: s.next, Nickname: input.Nickname, AvatarURL: input.AvatarURL, IsActive: true, CreatedAt: now, UpdatedAt: now}
	s.items[s.next] = item
	copy := *item
	return &copy, nil
}
func (s *userStore) UpsertWechat(_ context.Context, input auth.WechatIdentityInput) (*model.User, error) {
	existing, _ := s.FindByOpenID(context.Background(), input.OpenID)
	now := time.Now().UTC()
	if existing != nil {
		existing.Nickname = input.Nickname
		existing.AvatarURL = input.AvatarURL
		existing.LastLoginAt = &now
		s.items[existing.ID] = existing
		return existing, nil
	}
	openID := input.OpenID
	item := &model.User{ID: s.next + 1, OpenID: &openID, Nickname: input.Nickname, AvatarURL: input.AvatarURL, IsActive: true, LastLoginAt: &now, CreatedAt: now, UpdatedAt: now}
	s.next = item.ID
	s.items[item.ID] = item
	return item, nil
}

type wechatProvider struct{}

func (wechatProvider) ExchangeCode(_ context.Context, code string) (auth.WechatIdentity, error) {
	if code != "wechat-code" {
		return auth.WechatIdentity{}, errors.New("unexpected code")
	}
	return auth.WechatIdentity{OpenID: "open-id", UnionID: "union-id"}, nil
}

type passwordTransport struct {
	publicKey string
	password  string
}

func (p passwordTransport) PublicKey() string                      { return p.publicKey }
func (p passwordTransport) DecryptPassword(string) (string, error) { return p.password, nil }

// TestServiceAdminLoginAuthenticateAndRefreshReplay 验证管理员登录、认证及刷新令牌重放处理。
func TestServiceAdminLoginAuthenticateAndRefreshReplay(t *testing.T) {
	passwordHash, passwordSalt, err := security.HashPassword("Password123")
	if err != nil {
		t.Fatal(err)
	}
	admin := &model.Admin{ID: 7, Username: "admin", PasswordHash: passwordHash, PasswordSalt: passwordSalt, IsActive: true, IsRoot: true}
	admins := &adminStore{items: map[uint64]*model.Admin{7: admin}}
	users := &userStore{items: map[uint64]*model.User{}}
	service, err := auth.NewService(auth.Options{JWTSecret: "01234567890123456789012345678901", AccessTokenTTL: time.Minute, RefreshTokenTTL: time.Hour, NodeEnv: "development", Admins: admins, Users: users, Sessions: auth.NewMemorySessionStore(), PasswordTransport: passwordTransport{password: "Password123"}})
	if err != nil {
		t.Fatal(err)
	}
	result, err := service.AdminLogin(context.Background(), "admin", "ciphertext")
	if err != nil {
		t.Fatal(err)
	}
	if result.Admin == nil || result.Admin.ID != "7" || result.AccessToken == "" || result.RefreshToken == "" {
		t.Fatalf("unexpected result: %+v", result)
	}
	actor, err := service.Authenticate(context.Background(), result.AccessToken)
	if err != nil {
		t.Fatal(err)
	}
	if actor != (middleware.Actor{ID: "7", Role: middleware.Admin, IsRoot: true}) {
		t.Fatalf("actor = %+v", actor)
	}
	refreshed, err := service.Refresh(context.Background(), result.RefreshToken, auth.RefreshKindAdmin)
	if err != nil {
		t.Fatal(err)
	}
	if refreshed.RefreshToken == result.RefreshToken {
		t.Fatal("expected token rotation")
	}
	if _, err := service.Refresh(context.Background(), result.RefreshToken, auth.RefreshKindAdmin); err == nil {
		t.Fatal("expected replay to fail")
	}
	if _, err := service.Refresh(context.Background(), refreshed.RefreshToken, auth.RefreshKindAdmin); err == nil {
		t.Fatal("expected family revocation after replay")
	}
}

// TestServiceDevelopmentLoginAndWechatUpsert 验证开发登录与微信用户写入。
func TestServiceDevelopmentLoginAndWechatUpsert(t *testing.T) {
	users := &userStore{items: map[uint64]*model.User{}}
	service, err := auth.NewService(auth.Options{JWTSecret: "01234567890123456789012345678901", AccessTokenTTL: time.Minute, RefreshTokenTTL: time.Hour, NodeEnv: "development", Users: users, Admins: &adminStore{items: map[uint64]*model.Admin{}}, Sessions: auth.NewMemorySessionStore(), Wechat: wechatProvider{}})
	if err != nil {
		t.Fatal(err)
	}
	dev, err := service.DevelopmentLogin(context.Background(), "开发用户")
	if err != nil || dev.User == nil {
		t.Fatalf("development login: %+v %v", dev, err)
	}
	first, err := service.WechatLogin(context.Background(), "wechat-code", "昵称", "https://example.com/a.png")
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.WechatLogin(context.Background(), "wechat-code", "新昵称", "https://example.com/b.png")
	if err != nil {
		t.Fatal(err)
	}
	if first.User == nil || first.User.ID != second.User.ID || second.User.Nickname == nil || *second.User.Nickname != "新昵称" {
		t.Fatalf("unexpected users: %+v %+v", first.User, second.User)
	}
}

// TestDevelopmentLoginIsNotAvailableOutsideDevelopment 验证开发登录在非开发环境不可用。
func TestDevelopmentLoginIsNotAvailableOutsideDevelopment(t *testing.T) {
	service, err := auth.NewService(auth.Options{JWTSecret: "01234567890123456789012345678901", AccessTokenTTL: time.Minute, RefreshTokenTTL: time.Hour, NodeEnv: "production", Users: &userStore{items: map[uint64]*model.User{}}, Admins: &adminStore{items: map[uint64]*model.Admin{}}, Sessions: auth.NewMemorySessionStore()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.DevelopmentLogin(context.Background(), "开发用户"); err == nil {
		t.Fatal("expected development login to be hidden")
	}
}

func formatID(id uint64) string { return strconv.FormatUint(id, 10) }

// TestAuthenticateRejectsTamperingAndInactiveAdmin 验证认证拒绝被篡改令牌和停用管理员。
func TestAuthenticateRejectsTamperingAndInactiveAdmin(t *testing.T) {
	passwordHash, passwordSalt, err := security.HashPassword("Password123")
	if err != nil {
		t.Fatal(err)
	}
	admins := &adminStore{items: map[uint64]*model.Admin{7: {ID: 7, Username: "admin", PasswordHash: passwordHash, PasswordSalt: passwordSalt, IsActive: true}}}
	service, err := auth.NewService(auth.Options{JWTSecret: "01234567890123456789012345678901", AccessTokenTTL: time.Minute, RefreshTokenTTL: time.Hour, Admins: admins, Users: &userStore{items: map[uint64]*model.User{}}, Sessions: auth.NewMemorySessionStore(), PasswordTransport: passwordTransport{password: "Password123"}})
	if err != nil {
		t.Fatal(err)
	}
	login, err := service.AdminLogin(context.Background(), "admin", "ciphertext")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Authenticate(context.Background(), login.AccessToken+"tampered"); err == nil {
		t.Fatal("expected tampered token to fail")
	}
	admins.items[7].IsActive = false
	if _, err := service.Authenticate(context.Background(), login.AccessToken); err == nil {
		t.Fatal("expected inactive admin token to fail")
	}
}

// TestRevokeAllAdminSessionsInvalidatesRefreshToken 验证撤销管理员全部会话会使刷新令牌失效。
func TestRevokeAllAdminSessionsInvalidatesRefreshToken(t *testing.T) {
	passwordHash, passwordSalt, err := security.HashPassword("Password123")
	if err != nil {
		t.Fatal(err)
	}
	admins := &adminStore{items: map[uint64]*model.Admin{7: {ID: 7, Username: "admin", PasswordHash: passwordHash, PasswordSalt: passwordSalt, IsActive: true}}}
	service, err := auth.NewService(auth.Options{JWTSecret: "01234567890123456789012345678901", AccessTokenTTL: time.Minute, RefreshTokenTTL: time.Hour, Admins: admins, Users: &userStore{items: map[uint64]*model.User{}}, Sessions: auth.NewMemorySessionStore(), PasswordTransport: passwordTransport{password: "Password123"}})
	if err != nil {
		t.Fatal(err)
	}
	login, err := service.AdminLogin(context.Background(), "admin", "ciphertext")
	if err != nil {
		t.Fatal(err)
	}
	if err := service.RevokeAllAdminSessions(context.Background(), "7"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Refresh(context.Background(), login.RefreshToken, auth.RefreshKindAdmin); err == nil {
		t.Fatal("expected revoked session to fail")
	}
}

// TestMemorySessionCleanupKeepsActiveFamilies 验证内存会话清理保留有效令牌族。
func TestMemorySessionCleanupKeepsActiveFamilies(t *testing.T) {
	store := auth.NewMemorySessionStore()
	now := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	oldExpiry := now.Add(-48 * time.Hour)
	old, err := store.Create(context.Background(), &model.Session{SubjectID: 7, Role: middleware.Admin, SessionFamilyID: "old-family", TokenHash: "old-token", ExpiresAt: oldExpiry})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.RevokeByTokenHash(context.Background(), middleware.Admin, "old-token", now); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Create(context.Background(), &model.Session{SubjectID: 7, Role: middleware.Admin, SessionFamilyID: "active-family", TokenHash: "active-token", ExpiresAt: now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	deleted, err := store.DeleteExpiredFamilies(context.Background(), now, now.Add(-24*time.Hour), 10)
	if err != nil {
		t.Fatal(err)
	}
	if deleted != 1 {
		t.Fatalf("deleted=%d old=%+v", deleted, old)
	}
	if current, err := store.FindByTokenHash(context.Background(), middleware.Admin, "active-token"); err != nil || current == nil {
		t.Fatal("active session was removed")
	}
}

type revokeFaultSessionStore struct {
	*auth.MemorySessionStore
	err   error
	calls int
}

func (s *revokeFaultSessionStore) RevokeByFamily(context.Context, string, string, time.Time) error {
	s.calls++
	return s.err
}

// TestRefreshRevocationFailuresReturnInternalErrorForEveryBranch 验证刷新撤销各分支失败均返回内部错误。
func TestRefreshRevocationFailuresReturnInternalErrorForEveryBranch(t *testing.T) {
	gin.SetMode(gin.TestMode)
	injected := errors.New("injected revocation failure token=refresh-secret family-secret password=Password123")
	var logs bytes.Buffer
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelError})))
	defer slog.SetDefault(previousLogger)

	for _, test := range []struct {
		name     string
		role     string
		path     string
		inactive bool
		replay   bool
		reason   string
	}{
		{"admin inactive", middleware.Admin, "/auth/refresh", true, false, "inactive"},
		{"admin replay", middleware.Admin, "/auth/refresh", false, true, "replayed"},
		{"user inactive", middleware.User, "/auth/user/refresh", true, false, "inactive"},
		{"user replay", middleware.User, "/auth/user/refresh", false, true, "replayed"},
	} {
		t.Run(test.name, func(t *testing.T) {
			admins := &adminStore{items: map[uint64]*model.Admin{7: {ID: 7, Username: "admin", IsActive: true}}}
			users := &userStore{items: map[uint64]*model.User{9: {ID: 9, IsActive: true}}}
			sessions := &revokeFaultSessionStore{MemorySessionStore: auth.NewMemorySessionStore(), err: injected}
			service, err := auth.NewService(auth.Options{
				JWTSecret: "01234567890123456789012345678901", AccessTokenTTL: time.Minute, RefreshTokenTTL: time.Hour, NodeEnv: "development",
				Admins: admins, Users: users, Sessions: sessions,
			})
			if err != nil {
				t.Fatal(err)
			}
			ctx := context.Background()
			const originalToken = "refresh-secret-token-0123456789abcdef0123456789"
			subjectID := uint64(9)
			if test.role == middleware.Admin {
				subjectID = 7
			}
			if _, err := sessions.Create(ctx, &model.Session{
				SubjectID: subjectID, Role: test.role, SessionFamilyID: "family-secret",
				TokenHash: auth.HashRefreshToken(originalToken), ExpiresAt: time.Now().UTC().Add(time.Hour),
			}); err != nil {
				t.Fatal(err)
			}
			kind := auth.RefreshKindAdmin
			if test.role == middleware.User {
				kind = auth.RefreshKindUser
			}
			if test.replay {
				if _, err := service.Refresh(ctx, originalToken, kind); err != nil {
					t.Fatalf("initial rotation failed: %v", err)
				}
			} else if test.inactive {
				if test.role == middleware.Admin {
					admins.items[7].IsActive = false
				} else {
					users.items[9].IsActive = false
				}
			}
			if _, err := service.Refresh(ctx, originalToken, kind); !errors.Is(err, injected) {
				t.Fatalf("Refresh error=%v, want injected revocation error", err)
			}
			if sessions.calls != 1 {
				t.Fatalf("revoke calls=%d, want 1", sessions.calls)
			}

			router := gin.New()
			auth.Register(router, service)
			sessions.calls = 0
			body, _ := json.Marshal(map[string]string{"refreshToken": originalToken})
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, test.path, bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), `"code":50000`) {
				t.Fatalf("HTTP status=%d body=%s", rec.Code, rec.Body.String())
			}
			if sessions.calls != 1 {
				t.Fatalf("HTTP revoke calls=%d, want 1", sessions.calls)
			}
			for _, text := range []string{rec.Body.String(), logs.String()} {
				for _, secret := range []string{originalToken, "family-secret", "Password123", injected.Error()} {
					if strings.Contains(text, secret) {
						t.Fatalf("failure output leaked %q: %s", secret, text)
					}
				}
			}
			logText := logs.String()
			for _, expected := range []string{"operation=refresh.revoke_family", "role=" + test.role, "reason=" + test.reason, "error_type="} {
				if !strings.Contains(logText, expected) {
					t.Fatalf("failure log missing %q: %s", expected, logText)
				}
			}
		})
	}
}

// TestAdminLoginPasswordPolicyUsesUTF16Length 验证管理员登录密码策略使用 UTF-16 长度。
func TestAdminLoginPasswordPolicyUsesUTF16Length(t *testing.T) {
	valid := "\U0001F600\U0001F600ab12"
	hash, salt, err := security.HashPassword(valid)
	if err != nil {
		t.Fatal(err)
	}
	admins := &adminStore{items: map[uint64]*model.Admin{7: {ID: 7, Username: "admin", PasswordHash: hash, PasswordSalt: salt, IsActive: true}}}
	users := &userStore{items: map[uint64]*model.User{}}
	service, err := auth.NewService(auth.Options{JWTSecret: "01234567890123456789012345678901", AccessTokenTTL: time.Minute, RefreshTokenTTL: time.Hour, NodeEnv: "development", Admins: admins, Users: users, Sessions: auth.NewMemorySessionStore(), PasswordTransport: passwordTransport{password: valid}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.AdminLogin(context.Background(), "admin", "ciphertext"); err != nil {
		t.Fatalf("valid UTF-16 password login failed: %v", err)
	}
	over := strings.Repeat("\U0001F600", 36) + "a1"
	invalidService, err := auth.NewService(auth.Options{JWTSecret: "01234567890123456789012345678901", AccessTokenTTL: time.Minute, RefreshTokenTTL: time.Hour, NodeEnv: "development", Admins: admins, Users: users, Sessions: auth.NewMemorySessionStore(), PasswordTransport: passwordTransport{password: over}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := invalidService.AdminLogin(context.Background(), "admin", "ciphertext"); err == nil {
		t.Fatal("login accepted UTF-16 over-limit password")
	} else {
		var public *response.Error
		if !errors.As(err, &public) || public.Code != response.CodeBadRequest {
			t.Fatalf("login over-limit error=%v, want 40001", err)
		}
	}
}
