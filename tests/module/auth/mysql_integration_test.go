package auth_test

import (
	"context"
	"testing"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/auth"
	"github.com/nixwai/xy-go-gin-server/tests/testdb"
)

// TestMySQLSessionCleanupDeletesBoundedExpiredFamilies 验证 MySQL 会话清理按上限删除过期令牌族。
func TestMySQLSessionCleanupDeletesBoundedExpiredFamilies(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	store := auth.NewGormSessionStore(db)
	now := time.Date(2026, 12, 25, 8, 0, 0, 0, time.UTC)
	cutoff := now.Add(-24 * time.Hour)
	for index := 0; index < 5; index++ {
		family := "expired-" + string(rune('a'+index))
		if _, err := store.Create(ctx, &model.Session{
			SubjectID: 1, Role: middleware.Admin, SessionFamilyID: family,
			TokenHash: "expired-token-" + family, ExpiresAt: cutoff.Add(-time.Hour),
		}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := store.Create(ctx, &model.Session{
		SubjectID: 1, Role: middleware.Admin, SessionFamilyID: "active",
		TokenHash: "active-token", ExpiresAt: now.Add(time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []int{2, 2, 1} {
		deleted, err := store.DeleteExpiredFamilies(ctx, now, cutoff, 2)
		if err != nil {
			t.Fatal(err)
		}
		if deleted != want {
			t.Fatalf("deleted=%d want=%d", deleted, want)
		}
	}
	var remaining int64
	if err := db.Model(&model.AdminSession{}).Count(&remaining).Error; err != nil {
		t.Fatal(err)
	}
	if remaining != 1 {
		t.Fatalf("remaining sessions=%d, want active session only", remaining)
	}
	current, err := store.FindByTokenHash(ctx, middleware.Admin, "active-token")
	if err != nil || current == nil {
		t.Fatalf("active session was removed: %+v err=%v", current, err)
	}
}
