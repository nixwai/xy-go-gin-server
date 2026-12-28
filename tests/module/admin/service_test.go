package admin_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/admin"
	auditcontract "github.com/nixwai/xy-go-gin-server/app/module/audit/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/role"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"github.com/nixwai/xy-go-gin-server/app/security"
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

// TestServiceConstructorAndAdminLifecycle 验证服务构造及管理员生命周期操作。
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

// TestServicePreservesTheLastActiveRoot 验证服务始终保留最后一名有效根管理员。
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
	return r.MemoryRepository.RootTransaction(ctx, func(txCtx context.Context, _ admin.Repository) error {
		return work(txCtx, r)
	})
}

type failingSessionStub struct{}

func (failingSessionStub) RevokeAllAdminSessions(context.Context, string) error {
	return errors.New("session revoke failed")
}

// TestCreateAdminRollsBackWhenOperatorBindingFails 验证创建管理员时 operator 角色绑定失败会触发回滚。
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

// TestSoftDeleteAdminRollsBackWhenSessionRevocationFails 验证软删除管理员时会话撤销失败会触发回滚。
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

// TestAdminInvalidIDsReturnNotFound 验证管理员非法 ID 返回未找到错误。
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

// TestAdminRoleBindingUsesRoleServiceSingleIDParsing 验证管理员角色绑定使用角色服务的单 ID 解析规则。
func TestAdminRoleBindingUsesRoleServiceSingleIDParsing(t *testing.T) {
	ctx := context.Background()
	roles := role.NewService(nil, nil, nil)
	createdRole, err := roles.CreateRole(ctx, "1", role.CreateInput{Code: "operator-access", Name: "operator access"})
	if err != nil {
		t.Fatal(err)
	}
	service := admin.NewService(nil, admin.Dependencies{Passwords: passwordStub{}, Roles: roles})
	if _, err := service.CreateInitialAdmin(ctx, "root", "hash:rootPass1", "salt:rootPass1"); err != nil {
		t.Fatal(err)
	}
	target, err := service.CreateAdmin(ctx, "1", admin.CreateInput{Username: "target", Password: "targetPass1"})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.BindRole(ctx, "1", target.ID, " "+createdRole.ID); err != nil {
		t.Fatalf("bind padded role id: %v", err)
	}
	roleIDs, err := service.ListRoleIDs(ctx, target.ID)
	if err != nil || len(roleIDs) != 1 || roleIDs[0] != createdRole.ID {
		t.Fatalf("role ids after padded bind=%v err=%v", roleIDs, err)
	}
	if err := service.UnbindRole(ctx, "1", target.ID, "0"+createdRole.ID); err != nil {
		t.Fatalf("unbind leading-zero role id: %v", err)
	}
	roleIDs, err = service.ListRoleIDs(ctx, target.ID)
	if err != nil || len(roleIDs) != 0 {
		t.Fatalf("role ids after leading-zero unbind=%v err=%v", roleIDs, err)
	}
	err = service.BindRole(ctx, "1", target.ID, "abc")
	var public *response.Error
	if !errors.As(err, &public) || public.Code != response.CodeNotFound || public.Message != "角色不存在" {
		t.Fatalf("invalid role error=%v, want 40400 角色不存在", err)
	}
}

type passwordTransportStub struct{}

func (passwordTransportStub) DecryptPassword(value string) (string, error) {
	if value == "" {
		return "", errors.New("empty ciphertext")
	}
	return "ValidPass123", nil
}

// TestAdminOptionalPasswordNullAndEmptyValidation 验证管理员可选密码对 null 和空值的校验。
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

type adminAuditStub struct {
	records []auditcontract.RecordInput
}

func (a *adminAuditStub) Record(_ context.Context, input auditcontract.RecordInput) error {
	a.records = append(a.records, input)
	return nil
}

// TestAdminOptionalPasswordPresenceAndBusinessOrder 验证管理员可选密码的字段存在性与业务校验顺序。
func TestAdminOptionalPasswordPresenceAndBusinessOrder(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx := context.Background()
	audit := &adminAuditStub{}
	sessions := &sessionStub{}
	service := admin.NewService(nil, admin.Dependencies{
		Transport: passwordTransportStub{}, Passwords: passwordStub{}, Roles: roleStub{}, Sessions: sessions, Audit: audit,
	})
	root, err := service.CreateInitialAdmin(ctx, "root", "hash:ValidPass123", "salt:ValidPass123")
	if err != nil {
		t.Fatal(err)
	}
	target, err := service.CreateAdmin(ctx, "1", admin.CreateInput{Username: "target", Password: "ValidPass123"})
	if err != nil {
		t.Fatal(err)
	}
	authenticate := func(context.Context, string) (middleware.Actor, error) {
		return middleware.Actor{ID: "1", Role: middleware.Admin, IsRoot: true}, nil
	}
	allow := func(context.Context, string, string) (bool, error) { return true, nil }
	router := gin.New()
	admin.RegisterRoutes(router, service, nil, middleware.NewGuard(authenticate, allow))

	doRequest := func(path, body string) (int, int, string) {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer test")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		var envelope struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
			t.Fatalf("body=%s err=%v", rec.Body.String(), err)
		}
		return rec.Code, envelope.Code, envelope.Message
	}
	assertSnapshot := func(t *testing.T, adminID string, before *model.Admin, rolesBefore string, auditBefore, sessionsBefore int) {
		t.Helper()
		after, findErr := service.FindByID(ctx, adminID)
		if findErr != nil || after == nil {
			t.Fatalf("admin %s disappeared after failed request: %+v err=%v", adminID, after, findErr)
		}
		if after.Username != before.Username || after.PasswordHash != before.PasswordHash || after.PasswordSalt != before.PasswordSalt || after.IsActive != before.IsActive || after.IsRoot != before.IsRoot || after.DeletedAt != nil {
			t.Fatalf("admin row changed after failed request: before=%+v after=%+v", before, after)
		}
		rolesAfter, roleErr := service.ListRoleIDs(ctx, adminID)
		if roleErr != nil || strings.Join(rolesAfter, ",") != rolesBefore {
			t.Fatalf("role assignments changed: before=%s after=%v err=%v", rolesBefore, rolesAfter, roleErr)
		}
		if len(audit.records) != auditBefore {
			t.Fatalf("audit count changed: before=%d after=%d", auditBefore, len(audit.records))
		}
		if len(sessions.revoked) != sessionsBefore {
			t.Fatalf("session revocations changed: before=%d after=%d", sessionsBefore, len(sessions.revoked))
		}
	}
	failures := []struct {
		name       string
		path       string
		body       string
		adminID    string
		createName string
		wantCode   int
	}{
		{"create currentPassword null", "/admin/create", `{"username":"null-create","password":"Y2lwaGVy","currentPassword":null}`, target.ID, "null-create", response.CodeBadRequest},
		{"create currentPassword empty", "/admin/create", `{"username":"empty-create","password":"Y2lwaGVy","currentPassword":""}`, target.ID, "empty-create", response.CodeBadRequest},
		{"root create currentPassword null", "/admin/create", `{"username":"null-root","password":"Y2lwaGVy","isRoot":true,"currentPassword":null}`, target.ID, "null-root", response.CodeBadRequest},
		{"update password null with username", "/admin/update", `{"id":"` + target.ID + `","username":"renamed-null","password":null}`, target.ID, "", response.CodeBadRequest},
		{"update password empty", "/admin/update", `{"id":"` + target.ID + `","password":""}`, target.ID, "", response.CodeBadRequest},
		{"update currentPassword null with username", "/admin/update", `{"id":"` + target.ID + `","username":"renamed-current-null","currentPassword":null}`, target.ID, "", response.CodeBadRequest},
		{"update currentPassword empty", "/admin/update", `{"id":"` + target.ID + `","currentPassword":""}`, target.ID, "", response.CodeBadRequest},
		{"soft-delete currentPassword null", "/admin/soft-delete", `{"id":"` + target.ID + `","currentPassword":null}`, target.ID, "", response.CodeBadRequest},
		{"soft-delete currentPassword empty", "/admin/soft-delete", `{"id":"` + target.ID + `","currentPassword":""}`, target.ID, "", response.CodeBadRequest},
		{"root update currentPassword empty", "/admin/update", `{"id":"` + strconv.FormatUint(root.ID, 10) + `","currentPassword":""}`, strconv.FormatUint(root.ID, 10), "", response.CodeBadRequest},
		{"root update currentPassword omitted", "/admin/update", `{"id":"` + strconv.FormatUint(root.ID, 10) + `"}`, strconv.FormatUint(root.ID, 10), "", response.CodeForbidden},
		{"soft-delete currentPassword omitted", "/admin/soft-delete", `{"id":"` + target.ID + `"}`, target.ID, "", response.CodeForbidden},
	}
	for _, test := range failures {
		t.Run(test.name, func(t *testing.T) {
			before, findErr := service.FindByID(ctx, test.adminID)
			if findErr != nil || before == nil {
				t.Fatalf("load snapshot admin: %+v err=%v", before, findErr)
			}
			rolesBefore, roleErr := service.ListRoleIDs(ctx, test.adminID)
			if roleErr != nil {
				t.Fatal(roleErr)
			}
			auditBefore := len(audit.records)
			sessionsBefore := len(sessions.revoked)
			status, code, message := doRequest(test.path, test.body)
			if status != http.StatusOK || code != test.wantCode {
				t.Fatalf("status=%d code=%d message=%q body expected code=%d", status, code, message, test.wantCode)
			}
			assertSnapshot(t, test.adminID, before, strings.Join(rolesBefore, ","), auditBefore, sessionsBefore)
			if test.createName != "" {
				created, lookupErr := service.FindByUsername(ctx, test.createName)
				if lookupErr != nil || created != nil {
					t.Fatalf("failed create persisted account %q: %+v err=%v", test.createName, created, lookupErr)
				}
			}
		})
	}

	// 有效密文在解密后继续进入现有业务流程。
	status, code, message := doRequest("/admin/create", `{"username":"valid-cipher","password":"Y2lwaGVy","currentPassword":"Y2lwaGVy"}`)
	if status != http.StatusOK || code != response.CodeSuccess {
		t.Fatalf("valid create ciphertext status=%d code=%d message=%q", status, code, message)
	}
	status, code, message = doRequest("/admin/update", `{"id":"`+target.ID+`","password":"Y2lwaGVy","currentPassword":"Y2lwaGVy"}`)
	if status != http.StatusOK || code != response.CodeSuccess {
		t.Fatalf("valid update ciphertext status=%d code=%d message=%q", status, code, message)
	}
	status, code, message = doRequest("/admin/create", `{"username":"valid-root","password":"Y2lwaGVy","isRoot":true,"currentPassword":"Y2lwaGVy"}`)
	if status != http.StatusOK || code != response.CodeSuccess {
		t.Fatalf("valid root create ciphertext status=%d code=%d message=%q", status, code, message)
	}
	created, err := service.FindByUsername(ctx, "valid-cipher")
	if err != nil || created == nil {
		t.Fatalf("valid create missing: %+v err=%v", created, err)
	}
	createdID := strconv.FormatUint(created.ID, 10)
	status, code, message = doRequest("/admin/soft-delete", `{"id":"`+createdID+`","currentPassword":"Y2lwaGVy"}`)
	if status != http.StatusOK || code != response.CodeSuccess {
		t.Fatalf("valid soft-delete ciphertext status=%d code=%d message=%q", status, code, message)
	}
	deleted, err := service.FindByID(ctx, createdID)
	if err != nil || deleted != nil {
		t.Fatalf("soft-deleted admin still active: %+v err=%v", deleted, err)
	}
	if len(sessions.revoked) == 0 || sessions.revoked[len(sessions.revoked)-1] != createdID {
		t.Fatalf("soft-delete did not revoke sessions: %v", sessions.revoked)
	}
}

type rootTransactionSpy struct {
	*admin.MemoryRepository
	calls atomic.Int32
}

func (r *rootTransactionSpy) RootTransaction(ctx context.Context, work func(context.Context, admin.Repository) error) error {
	r.calls.Add(1)
	return r.MemoryRepository.RootTransaction(ctx, func(txCtx context.Context, _ admin.Repository) error {
		return work(txCtx, r)
	})
}

// TestConcurrentRootDisableUsesAtomicRootTransaction 验证并发停用根管理员使用原子根事务。
func TestConcurrentRootDisableUsesAtomicRootTransaction(t *testing.T) {
	repository := &rootTransactionSpy{MemoryRepository: admin.NewMemoryRepository()}
	service := admin.NewServiceWithRepository(repository, admin.Dependencies{Passwords: passwordStub{}, Roles: roleStub{}})
	if _, err := service.CreateInitialAdmin(context.Background(), "root1", "hash:rootPass1", "salt:rootPass1"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateAdmin(context.Background(), "1", admin.CreateInput{Username: "root2", Password: "rootPass2", IsRoot: true, CurrentPassword: "rootPass1"}); err != nil {
		t.Fatal(err)
	}
	active := false
	var wait sync.WaitGroup
	wait.Add(2)
	errs := make(chan error, 2)
	go func() {
		defer wait.Done()
		_, err := service.UpdateAdmin(context.Background(), "1", admin.UpdateInput{ID: "1", IsActive: &active, CurrentPassword: "rootPass1"})
		errs <- err
	}()
	go func() {
		defer wait.Done()
		_, err := service.UpdateAdmin(context.Background(), "2", admin.UpdateInput{ID: "2", IsActive: &active, CurrentPassword: "rootPass2"})
		errs <- err
	}()
	wait.Wait()
	close(errs)
	successes := 0
	for err := range errs {
		if err == nil {
			successes++
			continue
		}
		var public *response.Error
		if !errors.As(err, &public) || public.Code != response.CodeForbidden {
			t.Fatalf("unexpected concurrent update error: %v", err)
		}
	}
	if repository.calls.Load() < 1 {
		t.Fatal("root mutation bypassed the atomic root transaction")
	}
	if successes != 1 {
		t.Fatalf("successful concurrent disables=%d, want 1", successes)
	}
	activeRoots, err := repository.CountActiveRoots(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if activeRoots != 1 {
		t.Fatalf("active roots=%d, want 1", activeRoots)
	}
}

// TestAdminPasswordValidationUsesUTF16LengthForEveryBoundary 验证管理员密码校验在所有边界上使用 UTF-16 长度。
func TestAdminPasswordValidationUsesUTF16LengthForEveryBoundary(t *testing.T) {
	ctx := context.Background()
	hasher := admin.PasswordHasherFuncs{HashFunc: security.HashPassword, VerifyFunc: security.VerifyPassword}
	service := admin.NewService(nil, admin.Dependencies{Passwords: hasher, Roles: roleStub{}})
	rootHash, rootSalt, err := security.HashPassword("Password123")
	if err != nil {
		t.Fatal(err)
	}
	root, err := service.CreateInitialAdmin(ctx, "root", rootHash, rootSalt)
	if err != nil {
		t.Fatal(err)
	}
	valid := "\U0001F600\U0001F600ab12"
	target, err := service.CreateAdmin(ctx, strconv.FormatUint(root.ID, 10), admin.CreateInput{Username: "target", Password: valid})
	if err != nil {
		t.Fatalf("create valid UTF-16 password: %v", err)
	}
	targetRecord, err := service.FindByUsername(ctx, "target")
	if err != nil || targetRecord == nil || !security.VerifyPassword(valid, targetRecord.PasswordHash, targetRecord.PasswordSalt) {
		t.Fatalf("created password hash did not preserve raw UTF-8: %+v err=%v", targetRecord, err)
	}
	if _, err := service.UpdateAdmin(ctx, strconv.FormatUint(root.ID, 10), admin.UpdateInput{ID: target.ID, Password: "\u5bc6\u7801Ab1\U0001F600x", CurrentPassword: "Password123"}); err != nil {
		t.Fatalf("update valid UTF-16 password: %v", err)
	}
	updated, err := service.FindByUsername(ctx, "target")
	if err != nil || updated == nil || !security.VerifyPassword("\u5bc6\u7801Ab1\U0001F600x", updated.PasswordHash, updated.PasswordSalt) {
		t.Fatalf("updated password hash did not preserve raw UTF-8: %+v err=%v", updated, err)
	}
	if _, err := service.ResetAdminPassword(ctx, strconv.FormatUint(root.ID, 10), target.ID, strings.Repeat("\U0001F600", 35)+"a1", "Password123"); err != nil {
		t.Fatalf("reset valid UTF-16 password: %v", err)
	}
	reset, err := service.FindByUsername(ctx, "target")
	if err != nil || reset == nil || !security.VerifyPassword(strings.Repeat("\U0001F600", 35)+"a1", reset.PasswordHash, reset.PasswordSalt) {
		t.Fatalf("reset password hash did not preserve raw UTF-8: %+v err=%v", reset, err)
	}
	over := strings.Repeat("\U0001F600", 36) + "a1"
	if _, err := service.CreateAdmin(ctx, strconv.FormatUint(root.ID, 10), admin.CreateInput{Username: "over-limit", Password: over}); err == nil {
		t.Fatal("create accepted UTF-16 over-limit password")
	} else {
		var public *response.Error
		if !errors.As(err, &public) || public.Code != response.CodeBadRequest {
			t.Fatalf("create over-limit error=%v, want 40001", err)
		}
	}
	if _, err := service.UpdateAdmin(ctx, strconv.FormatUint(root.ID, 10), admin.UpdateInput{ID: target.ID, Password: over, CurrentPassword: "Password123"}); err == nil {
		t.Fatal("update accepted UTF-16 over-limit password")
	} else {
		var public *response.Error
		if !errors.As(err, &public) || public.Code != response.CodeBadRequest {
			t.Fatalf("update over-limit error=%v, want 40001", err)
		}
	}
	if _, err := service.ResetAdminPassword(ctx, strconv.FormatUint(root.ID, 10), target.ID, over, "Password123"); err == nil {
		t.Fatal("reset accepted UTF-16 over-limit password")
	} else {
		var public *response.Error
		if !errors.As(err, &public) || public.Code != response.CodeBadRequest {
			t.Fatalf("reset over-limit error=%v, want 40001", err)
		}
	}
}
