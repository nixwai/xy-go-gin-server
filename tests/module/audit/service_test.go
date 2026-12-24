package audit_test

import (
	"context"
	"testing"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/module/audit"
)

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
