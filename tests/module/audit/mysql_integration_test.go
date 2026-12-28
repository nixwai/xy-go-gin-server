package audit_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/audit"
	"github.com/nixwai/xy-go-gin-server/tests/testdb"
)

// TestMySQLAuditCursorPreservesMicrosecondsAndTieBreaker 验证 MySQL 审计游标保留微秒并使用稳定并列排序。
func TestMySQLAuditCursorPreservesMicrosecondsAndTieBreaker(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	base := time.Date(2026, 12, 25, 8, 0, 0, 123000000, time.UTC)
	items := []model.AuditLog{
		{ID: 9, Action: "x", ResourceType: "y", CreatedAt: base.Add(456 * time.Microsecond), UpdatedAt: base},
		{ID: 10, Action: "x", ResourceType: "y", CreatedAt: base.Add(789 * time.Microsecond), UpdatedAt: base},
	}
	for index := range items {
		if err := db.Create(&items[index]).Error; err != nil {
			t.Fatal(err)
		}
	}
	service := audit.NewService(db)
	first, err := service.List(ctx, audit.ListQuery{Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Items) != 1 || first.Items[0].ID != "10" || first.NextCursor == nil {
		t.Fatalf("first page=%+v", first)
	}
	second, err := service.List(ctx, audit.ListQuery{Limit: 1, Cursor: *first.NextCursor})
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Items) != 1 || second.Items[0].ID != "9" {
		t.Fatalf("microsecond tie-breaker skipped row: first=%+v second=%+v", first, second)
	}
}

// TestMySQLAuditCursorBoundaryAndInvalidDate 验证 MySQL 审计游标边界与无效日期处理。
func TestMySQLAuditCursorBoundaryAndInvalidDate(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	created := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	for _, id := range []uint64{1, 2, 10} {
		item := model.AuditLog{ID: id, Action: "x", ResourceType: "y", CreatedAt: created, UpdatedAt: created}
		if err := db.Create(&item).Error; err != nil {
			t.Fatal(err)
		}
	}
	service := audit.NewService(db)
	payload := func(id string) string {
		raw, _ := json.Marshal(map[string]string{"createdAt": created.Format(time.RFC3339Nano), "id": id})
		return base64.RawURLEncoding.EncodeToString(raw)
	}
	for _, test := range []struct {
		id   string
		want []string
	}{
		{"0", nil},
		{"00010", []string{"2", "1"}},
		{"999999999999999999999999999999999999", []string{"10", "2", "1"}},
	} {
		page, err := service.List(ctx, audit.ListQuery{Limit: 100, Cursor: payload(test.id)})
		if err != nil {
			t.Fatalf("cursor %q rejected: %v", test.id, err)
		}
		got := make([]string, 0, len(page.Items))
		for _, item := range page.Items {
			got = append(got, item.ID)
		}
		if len(got) != len(test.want) {
			t.Fatalf("cursor %q ids=%v want=%v", test.id, got, test.want)
		}
		for index := range got {
			if got[index] != test.want[index] {
				t.Fatalf("cursor %q ids=%v want=%v", test.id, got, test.want)
			}
		}
	}
	for _, value := range []string{"2025-366", "2025-W01-7", "2025-01-02T"} {
		page, err := service.List(ctx, audit.ListQuery{Limit: 100, CreatedFrom: value})
		if err != nil || len(page.Items) != 0 {
			t.Fatalf("invalid V8 date %q items=%d err=%v", value, len(page.Items), err)
		}
	}
	page, err := service.List(ctx, audit.ListQuery{Limit: 100, CreatedFrom: "2025-01-01"})
	if err != nil || len(page.Items) != 3 {
		t.Fatalf("valid date items=%d err=%v", len(page.Items), err)
	}
	page, err = service.List(ctx, audit.ListQuery{Limit: 100, CreatedFrom: "2025-01T03:04:05Z"})
	if err != nil || len(page.Items) != 3 {
		t.Fatalf("year-month date items=%d err=%v", len(page.Items), err)
	}
}
