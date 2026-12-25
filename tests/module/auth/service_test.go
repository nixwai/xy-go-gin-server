package auth_test

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/auth"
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
