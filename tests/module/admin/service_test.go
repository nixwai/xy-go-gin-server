package admin_test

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
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/admin"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

type passwordStub struct{}

func (passwordStub) Hash(value string) (string, string, error) {
	return "hash:" + value, "salt:" + value, nil
}
func (passwordStub) Verify(value, encodedHash, salt string) bool {
	return encodedHash == "hash:"+value && salt == "salt:"+value
}

type roleStub struct{}

func (roleStub) FindByID(_ context.Context, id string) (*model.Role, error) {
	return &model.Role{ID: 2, Code: id}, nil
}
func (roleStub) FindByCode(_ context.Context, code string) (*model.Role, error) {
	if code != "operator" {
		return nil, nil
	}
	return &model.Role{ID: 2, Code: code}, nil
}

type sessionStub struct{ revoked []string }

func (s *sessionStub) RevokeAllAdminSessions(_ context.Context, id string) error {
	s.revoked = append(s.revoked, id)
	return nil
}

func TestServiceConstructorAndAdminLifecycle(t *testing.T) {
	sessions := &sessionStub{}
	service := admin.NewService(nil, admin.Dependencies{Passwords: passwordStub{}, Roles: roleStub{}, Sessions: sessions})
	root, err := service.CreateInitialAdmin(context.Background(), "root", "hash:rootPass1", "salt:rootPass1")
	if err != nil {
		t.Fatal(err)
	}
	if root.ID == 0 || !root.IsRoot {
		t.Fatalf("unexpected root: %+v", root)
	}

	created, err := service.CreateAdmin(context.Background(), "1", admin.CreateInput{Username: "operator", Password: "operator1"})
	if err != nil {
		t.Fatal(err)
	}
	if created.Username != "operator" || len(created.RoleIDs) != 1 || created.RoleIDs[0] != "2" {
		t.Fatalf("unexpected admin: %+v", created)
	}
	found, err := service.FindByUsername(context.Background(), "operator")
	if err != nil || found == nil || found.PasswordHash != "hash:operator1" || found.PasswordSalt != "salt:operator1" {
		t.Fatalf("unexpected lookup: %+v %v", found, err)
	}
	if _, ok := any(created).(struct{ PasswordHash string }); ok {
		t.Fatal("public response exposed password hash")
	}

	updated, err := service.ResetAdminPassword(context.Background(), "1", created.ID, "changed1", "rootPass1")
	if err != nil {
		t.Fatal(err)
	}
	if updated.ID != created.ID || len(sessions.revoked) != 0 {
		t.Fatalf("password reset should not revoke sessions: %+v", sessions.revoked)
	}
}

func TestServicePreservesTheLastActiveRoot(t *testing.T) {
	service := admin.NewService(nil, admin.Dependencies{Passwords: passwordStub{}})
	_, err := service.CreateInitialAdmin(context.Background(), "root", "hash:rootPass1", "salt:rootPass1")
	if err != nil {
		t.Fatal(err)
	}
	active := false
	_, err = service.UpdateAdmin(context.Background(), "1", admin.UpdateInput{ID: "1", IsActive: &active, CurrentPassword: "rootPass1"})
	if err == nil || !strings.Contains(err.Error(), "至少保留") {
		t.Fatalf("unexpected error: %v", err)
	}
}

type failingBindRepository struct {
	*admin.MemoryRepository
	bindErr error
}

func (r *failingBindRepository) BindRole(context.Context, uint64, uint64) error {
	return r.bindErr
}

func (r *failingBindRepository) Transaction(ctx context.Context, work func(context.Context, admin.Repository) error) error {
	return r.MemoryRepository.Transaction(ctx, func(txCtx context.Context, _ admin.Repository) error {
		return work(txCtx, r)
	})
}

type failingSessionStub struct{}

func (failingSessionStub) RevokeAllAdminSessions(context.Context, string) error {
	return errors.New("session revoke failed")
}

func TestCreateAdminRollsBackWhenOperatorBindingFails(t *testing.T) {
	repository := &failingBindRepository{MemoryRepository: admin.NewMemoryRepository(), bindErr: errors.New("bind failed")}
	service := admin.NewServiceWithRepository(repository, admin.Dependencies{Passwords: passwordStub{}, Roles: roleStub{}})
	if _, err := service.CreateAdmin(context.Background(), "1", admin.CreateInput{Username: "operator", Password: "operator1"}); err == nil {
		t.Fatal("expected operator binding failure")
	}
	found, err := service.FindByUsername(context.Background(), "operator")
	if err != nil {
		t.Fatal(err)
	}
	if found != nil {
		t.Fatalf("administrator remained after rollback: %+v", found)
	}
}

func TestSoftDeleteAdminRollsBackWhenSessionRevocationFails(t *testing.T) {
	service := admin.NewService(nil, admin.Dependencies{Passwords: passwordStub{}, Sessions: failingSessionStub{}})
	if _, err := service.CreateInitialAdmin(context.Background(), "root", "hash:rootPass1", "salt:rootPass1"); err != nil {
		t.Fatal(err)
	}
	created, err := service.CreateAdmin(context.Background(), "1", admin.CreateInput{Username: "operator", Password: "operator1"})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.SoftDeleteAdmin(context.Background(), "1", created.ID, "rootPass1"); err == nil {
		t.Fatal("expected session revocation failure")
	}
	found, err := service.FindByUsername(context.Background(), "operator")
	if err != nil {
		t.Fatal(err)
	}
	if found == nil {
		t.Fatal("administrator deletion was not rolled back")
	}
}

func TestAdminInvalidIDsReturnNotFound(t *testing.T) {
	service := admin.NewService(nil, admin.Dependencies{Passwords: passwordStub{}, Roles: roleStub{}})
	if _, err := service.CreateInitialAdmin(context.Background(), "root", "hash:rootPass1", "salt:rootPass1"); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	checks := []error{}
	_, err := service.UpdateAdmin(ctx, "1", admin.UpdateInput{ID: "abc"})
	checks = append(checks, err)
	_, err = service.ResetAdminPassword(ctx, "1", "abc", "changed1", "rootPass1")
	checks = append(checks, err)
	checks = append(checks, service.SoftDeleteAdmin(ctx, "1", "abc", "rootPass1"))
	checks = append(checks, service.BindRole(ctx, "1", "abc", "2"))
	checks = append(checks, service.UnbindRole(ctx, "1", "abc", "2"))
	checks = append(checks, service.BindRole(ctx, "1", "1", "abc"))
	checks = append(checks, service.UnbindRole(ctx, "1", "1", "abc"))
	for _, check := range checks {
		var public *response.Error
		if !errors.As(check, &public) || public.Code != response.CodeNotFound {
			t.Fatalf("expected not-found business error, got %v", check)
		}
	}
}

type passwordTransportStub struct{}

func (passwordTransportStub) DecryptPassword(value string) (string, error) {
	if value == "" {
		return "", errors.New("empty ciphertext")
	}
	return "ValidPass123", nil
}

func TestAdminOptionalPasswordNullAndEmptyValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	bind := func(body string, dst any) error {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		return ginext.JSON(c, dst)
	}
	var create admin.CreateRequest
	if err := bind(`{"username":"operator","password":"Y2lwaGVy","currentPassword":null}`, &create); err != nil {
		t.Fatalf("explicit null optional password was rejected: %v", err)
	}
	var update admin.UpdateRequest
	if err := bind(`{"id":"1","password":"","currentPassword":""}`, &update); err != nil {
		t.Fatalf("empty optional passwords must pass DTO validation: %v", err)
	}
	var createEmpty admin.CreateRequest
	if err := bind(`{"username":"operator","password":"Y2lwaGVy","currentPassword":""}`, &createEmpty); err != nil {
		t.Fatalf("empty optional current password must pass DTO validation: %v", err)
	}
}

func TestAdminOptionalPasswordEmptyReachesDecryptFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := admin.NewService(nil, admin.Dependencies{Transport: passwordTransportStub{}})
	authenticate := func(context.Context, string) (middleware.Actor, error) {
		return middleware.Actor{ID: "1", Role: middleware.Admin, IsRoot: true}, nil
	}
	allow := func(context.Context, string, string) (bool, error) { return true, nil }
	router := gin.New()
	admin.RegisterRoutes(router, service, nil, middleware.NewGuard(authenticate, allow))
	cases := []struct{ name, path, body string }{
		{"update password empty", "/admin/update", `{"id":"1","password":""}`},
		{"update current password empty", "/admin/update", `{"id":"1","currentPassword":""}`},
		{"create current password empty", "/admin/create", `{"username":"operator","password":"AQ==","currentPassword":""}`},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, test.path, strings.NewReader(test.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer test")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			var envelope struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
				t.Fatal(err)
			}
			if rec.Code != http.StatusOK || envelope.Code != response.CodeBadRequest || envelope.Message != "密码解密失败" {
				t.Fatalf("status=%d envelope=%+v body=%s", rec.Code, envelope, rec.Body.String())
			}
		})
	}
}
