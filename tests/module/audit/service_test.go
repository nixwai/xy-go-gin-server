package audit_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/audit"
)

// TestServiceRecordsRedactedEventsAndUsesCursor 验证审计服务记录脱敏事件并使用游标分页。
func TestServiceRecordsRedactedEventsAndUsesCursor(t *testing.T) {
	service := audit.NewService(nil)
	actorID := "7"
	targetID := "11"
	secret := "do-not-store"
	if err := service.Record(context.Background(), audit.RecordInput{
		ActorAdminID: &actorID,
		Action:       "admin.update",
		ResourceType: "admin",
		TargetID:     &targetID,
		Details:      map[string]any{"username": "operator", "password": secret, "nested": map[string]any{"token": secret}},
	}); err != nil {
		t.Fatal(err)
	}

	first, err := service.List(context.Background(), audit.ListQuery{Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Items) != 1 || first.HasMore {
		t.Fatalf("unexpected first page: %+v", first)
	}
	if first.Items[0].ActorAdminID == nil || *first.Items[0].ActorAdminID != actorID {
		t.Fatalf("unexpected actor: %+v", first.Items[0])
	}
	if _, exists := first.Items[0].Details["password"]; exists {
		t.Fatal("password was retained in audit details")
	}
	if _, exists := first.Items[0].Details["nested"]; exists {
		t.Fatal("nested sensitive details were retained")
	}
}

// TestServiceRejectsInvalidCursorAndExposesStableOptions 验证审计服务拒绝无效游标并返回稳定筛选项。
func TestServiceRejectsInvalidCursorAndExposesStableOptions(t *testing.T) {
	service := audit.NewService(nil)
	if _, err := service.List(context.Background(), audit.ListQuery{Cursor: "bad"}); err == nil {
		t.Fatal("expected invalid cursor error")
	}
	options := service.GetOptions()
	if len(options.Actions) == 0 || options.Actions[0].Value != "admin.create" {
		t.Fatalf("unexpected action options: %+v", options.Actions)
	}
	if len(options.Results) != 2 || options.Results[0].Value != "succeeded" {
		t.Fatalf("unexpected result options: %+v", options.Results)
	}
}

// TestMemoryRepositoryKeepsUTCPrecision 验证内存审计仓储保留 UTC 时间精度。
func TestMemoryRepositoryKeepsUTCPrecision(t *testing.T) {
	repository := audit.NewMemoryRepository()
	service := audit.NewServiceWithRepository(repository)
	if err := service.Record(context.Background(), audit.RecordInput{Action: "x", ResourceType: "y"}); err != nil {
		t.Fatal(err)
	}
	page, err := service.List(context.Background(), audit.ListQuery{Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := time.Parse(time.RFC3339Nano, page.Items[0].CreatedAt)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Location() != time.UTC || len(page.Items[0].CreatedAt) < len("2026-01-01T00:00:00.000Z") {
		t.Fatalf("unexpected timestamp: %q", page.Items[0].CreatedAt)
	}
}

func encodeTestCursor(t *testing.T, createdAt, id string) string {
	t.Helper()
	payload, err := json.Marshal(map[string]string{"createdAt": createdAt, "id": id})
	if err != nil {
		t.Fatal(err)
	}
	return base64.RawURLEncoding.EncodeToString(payload)
}

// TestCursorPreservesMicrosecondsAndStableTieBreaker 验证审计游标保留微秒并使用稳定并列排序。
func TestCursorPreservesMicrosecondsAndStableTieBreaker(t *testing.T) {
	repository := audit.NewMemoryRepository()
	service := audit.NewServiceWithRepository(repository)
	base := time.Date(2026, 12, 25, 8, 0, 0, 123000000, time.UTC)
	for _, item := range []model.AuditLog{
		{ID: 9, Action: "x", ResourceType: "y", CreatedAt: base.Add(456 * time.Microsecond), UpdatedAt: base},
		{ID: 10, Action: "x", ResourceType: "y", CreatedAt: base.Add(789 * time.Microsecond), UpdatedAt: base},
	} {
		if err := repository.Create(context.Background(), &item); err != nil {
			t.Fatal(err)
		}
	}
	first, err := service.List(context.Background(), audit.ListQuery{Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Items) != 1 || first.Items[0].ID != "10" || first.NextCursor == nil {
		t.Fatalf("unexpected first page: %+v", first)
	}
	second, err := service.List(context.Background(), audit.ListQuery{Limit: 1, Cursor: *first.NextCursor})
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Items) != 1 || second.Items[0].ID != "9" {
		t.Fatalf("microsecond tie-breaker skipped a row: first=%+v second=%+v", first, second)
	}
}

// TestCursorIDBoundarySemanticsMatchNest 验证审计游标按 ID 降序排他分页：ID 0 不返回同时间戳记录，前导零 00010 按数值返回 2、1，超出 uint64 的值返回全部 10、2、1，并拒绝负数、空串和字母。
func TestCursorIDBoundarySemanticsMatchNest(t *testing.T) {
	repository := audit.NewMemoryRepository()
	service := audit.NewServiceWithRepository(repository)
	timestamp := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	for _, id := range []uint64{1, 2, 10} {
		if err := repository.Create(context.Background(), &model.AuditLog{ID: id, Action: "x", ResourceType: "y", CreatedAt: timestamp, UpdatedAt: timestamp}); err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct {
		id       string
		wantIDs  []string
		wantCode bool
	}{
		{"0", nil, false},
		{"00010", []string{"2", "1"}, false},
		{"999999999999999999999999999999999999", []string{"10", "2", "1"}, false},
		{"-1", nil, true},
		{"", nil, true},
		{"abc", nil, true},
	}
	for _, test := range cases {
		t.Run(test.id, func(t *testing.T) {
			page, err := service.List(context.Background(), audit.ListQuery{Limit: 100, Cursor: encodeTestCursor(t, timestamp.Format(time.RFC3339Nano), test.id)})
			if test.wantCode {
				if err == nil {
					t.Fatalf("cursor %q was accepted", test.id)
				}
				return
			}
			if err != nil {
				t.Fatalf("cursor %q rejected: %v", test.id, err)
			}
			got := make([]string, 0, len(page.Items))
			for _, item := range page.Items {
				got = append(got, item.ID)
			}
			if strings.Join(got, ",") != strings.Join(test.wantIDs, ",") {
				t.Fatalf("cursor %q ids=%v want=%v", test.id, got, test.wantIDs)
			}
		})
	}
}

// TestAuditInvalidV8DateFilterReturnsEmpty 验证无效 V8 日期过滤返回空审计列表。
func TestAuditInvalidV8DateFilterReturnsEmpty(t *testing.T) {
	repository := audit.NewMemoryRepository()
	service := audit.NewServiceWithRepository(repository)
	created := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := repository.Create(context.Background(), &model.AuditLog{ID: 1, Action: "x", ResourceType: "y", CreatedAt: created, UpdatedAt: created}); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"2025-366", "2025-W01-7", "2025-01-02T", "2025-01-02T03"} {
		page, err := service.List(context.Background(), audit.ListQuery{Limit: 20, CreatedFrom: value})
		if err != nil || len(page.Items) != 0 {
			t.Fatalf("createdFrom=%q items=%d err=%v", value, len(page.Items), err)
		}
		page, err = service.List(context.Background(), audit.ListQuery{Limit: 20, CreatedTo: value})
		if err != nil || len(page.Items) != 0 {
			t.Fatalf("createdTo=%q items=%d err=%v", value, len(page.Items), err)
		}
	}
	page, err := service.List(context.Background(), audit.ListQuery{Limit: 20, CreatedFrom: "2025-01-01"})
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("valid date items=%d err=%v", len(page.Items), err)
	}
}

// TestAuditYearMonthDateTimeFilterMatchesV8Date 验证年月日期时间过滤可匹配审计记录。
func TestAuditYearMonthDateTimeFilterMatchesV8Date(t *testing.T) {
	repository := audit.NewMemoryRepository()
	service := audit.NewServiceWithRepository(repository)
	created := time.Date(2025, 1, 1, 3, 4, 5, 0, time.UTC)
	if err := repository.Create(context.Background(), &model.AuditLog{ID: 1, Action: "x", ResourceType: "y", CreatedAt: created, UpdatedAt: created}); err != nil {
		t.Fatal(err)
	}
	page, err := service.List(context.Background(), audit.ListQuery{Limit: 20, CreatedFrom: "2025-01T03:04:05Z"})
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("audit createdFrom year-month date items=%d err=%v", len(page.Items), err)
	}
	reversed, err := service.List(context.Background(), audit.ListQuery{
		Limit: 20, CreatedFrom: "2025-01T04:00:00Z", CreatedTo: "2025-01T03:00:00Z",
	})
	if err != nil || len(reversed.Items) != 0 {
		t.Fatalf("audit reversed year-month range items=%d err=%v", len(reversed.Items), err)
	}
}

// TestAuditFilterLengthUsesValidatorJSLength 验证审计筛选项长度按 validator.js 规则校验。
func TestAuditFilterLengthUsesValidatorJSLength(t *testing.T) {
	service := audit.NewService(nil)
	value := strings.Repeat("a", 63) + "\u2764\uFE0F"
	if _, err := service.List(context.Background(), audit.ListQuery{Limit: 20, Action: value, ResourceType: value}); err != nil {
		t.Fatalf("audit list rejected validator.js boundary filter: %v", err)
	}
	over := strings.Repeat("a", 64) + "\u2764\uFE0F"
	if err := (audit.ListQuery{Action: over}).Validate(); err == nil {
		t.Fatal("audit list accepted filter over validator.js max length")
	}
}
