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
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/bootstrap"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/admin"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"github.com/nixwai/xy-go-gin-server/tests/testdb"
)

// TestMySQLInitializeAdminRestoresSoftDeletedRootOperatorAndBindings 验证 MySQL 初始化会恢复已软删除的根管理员、operator 角色和绑定。
func TestMySQLInitializeAdminRestoresSoftDeletedRootOperatorAndBindings(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	root, err := bootstrap.InitializeAdmin(ctx, db, bootstrap.AdminInitInput{Username: "root", PasswordHash: "hash:oldRootPass1", PasswordSalt: "salt:oldRootPass1"})
	if err != nil {
		t.Fatal(err)
	}
	nonRoot := model.Admin{Username: "operator", PasswordHash: "hash:operator1", PasswordSalt: "salt:operator1", IsActive: true, IsRoot: false}
	if err := db.Create(&nonRoot).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&model.Role{}).Where("code = ?", "operator").Updates(map[string]any{"deleted_at": "2026-01-01 00:00:00", "is_active": false}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Where("role_id = (SELECT id FROM role WHERE code = ?)", "operator").Delete(&model.AdminRoleAssignment{}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&model.Admin{}).Where("id = ?", root.ID).Updates(map[string]any{"deleted_at": "2026-01-01 00:00:00", "is_active": false}).Error; err != nil {
		t.Fatal(err)
	}
	restored, err := bootstrap.InitializeAdmin(ctx, db, bootstrap.AdminInitInput{Username: "root", PasswordHash: "hash:newRootPass1", PasswordSalt: "salt:newRootPass1"})
	if err != nil {
		t.Fatalf("admin-init recovery failed: %v", err)
	}
	if restored.DeletedAt != nil || !restored.IsActive || !restored.IsRoot || restored.PasswordHash != "hash:newRootPass1" {
		t.Fatalf("root was not restored: %+v", restored)
	}
	var operator model.Role
	if err := db.Where("code = ?", "operator").First(&operator).Error; err != nil {
		t.Fatal(err)
	}
	if operator.DeletedAt != nil || !operator.IsActive || !operator.IsSystem || !operator.IsProtected {
		t.Fatalf("operator role was not restored: %+v", operator)
	}
	var relation model.AdminRoleAssignment
	if err := db.Where("admin_id = ? AND role_id = ?", nonRoot.ID, operator.ID).First(&relation).Error; err != nil {
		t.Fatalf("non-root operator binding was not restored: %v", err)
	}
}

// TestMySQLConcurrentRootDisableAndDeleteKeepAnActiveRoot 验证 MySQL 并发停用和删除根管理员时仍保留一名有效根管理员。
func TestMySQLConcurrentRootDisableAndDeleteKeepAnActiveRoot(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	first := model.Admin{Username: "root1", PasswordHash: "hash:rootPass1", PasswordSalt: "salt:rootPass1", IsActive: true, IsRoot: true}
	second := model.Admin{Username: "root2", PasswordHash: "hash:rootPass2", PasswordSalt: "salt:rootPass2", IsActive: true, IsRoot: true}
	if err := db.Create(&first).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&second).Error; err != nil {
		t.Fatal(err)
	}
	service := admin.NewService(db, admin.Dependencies{Passwords: passwordStub{}, Roles: roleStub{}})
	for round := 0; round < 8; round++ {
		if err := db.Model(&model.Admin{}).Where("id IN ?", []uint64{first.ID, second.ID}).Updates(map[string]any{"is_active": true, "deleted_at": nil}).Error; err != nil {
			t.Fatal(err)
		}
		start := make(chan struct{})
		results := make(chan error, 2)
		var wait sync.WaitGroup
		wait.Add(2)
		for index, target := range []model.Admin{first, second} {
			go func(index int, target model.Admin) {
				defer wait.Done()
				<-start
				actorID := strconv.FormatUint(target.ID, 10)
				password := "rootPass" + strconv.Itoa(index+1)
				if round%2 == 0 {
					inactive := false
					_, err := service.UpdateAdmin(ctx, actorID, admin.UpdateInput{ID: actorID, IsActive: &inactive, CurrentPassword: password})
					results <- err
					return
				}
				results <- service.SoftDeleteAdmin(ctx, actorID, actorID, password)
			}(index, target)
		}
		close(start)
		wait.Wait()
		close(results)
		successes := 0
		for err := range results {
			if err == nil {
				successes++
				continue
			}
			var public *response.Error
			if !errors.As(err, &public) || public.Code != response.CodeForbidden {
				t.Fatalf("round %d unexpected error: %v", round, err)
			}
		}
		if successes != 1 {
			t.Fatalf("round %d successful root mutations=%d, want 1", round, successes)
		}
		var activeRoots int64
		if err := db.Model(&model.Admin{}).Where("deleted_at IS NULL AND is_active = true AND is_root = true").Count(&activeRoots).Error; err != nil {
			t.Fatal(err)
		}
		if activeRoots != 1 {
			t.Fatalf("round %d active roots=%d, want 1", round, activeRoots)
		}
	}
}

// TestMySQLExplicitNullAdminUpdateReturnsInternalEnvelope 验证 MySQL 管理员显式 null 更新返回内部错误信封。
func TestMySQLExplicitNullAdminUpdateReturnsInternalEnvelope(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	root, err := bootstrap.InitializeAdmin(ctx, db, bootstrap.AdminInitInput{Username: "root", PasswordHash: "hash:rootPass1", PasswordSalt: "salt:rootPass1"})
	if err != nil {
		t.Fatal(err)
	}
	target := model.Admin{Username: "target", PasswordHash: "hash:targetPass1", PasswordSalt: "salt:targetPass1", IsActive: true, IsRoot: false}
	if err := db.Create(&target).Error; err != nil {
		t.Fatal(err)
	}
	service := admin.NewService(db, admin.Dependencies{Passwords: passwordStub{}, Roles: roleStub{}})
	gin.SetMode(gin.TestMode)
	guard := middleware.NewGuard(
		func(context.Context, string) (middleware.Actor, error) {
			return middleware.Actor{ID: strconv.FormatUint(root.ID, 10), Role: middleware.Admin, IsRoot: true}, nil
		},
		func(context.Context, string, string) (bool, error) { return true, nil },
	)
	router := gin.New()
	admin.RegisterRoutes(router, service, nil, guard)
	body := `{"id":"` + strconv.FormatUint(target.ID, 10) + `","username":null}`
	req := httptest.NewRequest(http.MethodPost, "/admin/update", strings.NewReader(body))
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
	if rec.Code != http.StatusInternalServerError || envelope.Code != response.CodeInternal || envelope.Message != "服务器内部错误" {
		t.Fatalf("status=%d envelope=%+v body=%s", rec.Code, envelope, rec.Body.String())
	}
	var stored model.Admin
	if err := db.Where("id = ?", target.ID).First(&stored).Error; err != nil {
		t.Fatal(err)
	}
	if stored.Username != "target" || !stored.IsActive || stored.IsRoot {
		t.Fatalf("target changed after NOT NULL failure: %+v", stored)
	}
}
