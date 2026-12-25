package permission_test

import (
	"context"
	"errors"
	"testing"

	"github.com/nixwai/xy-go-gin-server/app/module/permission"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

func TestServiceSyncCreatesAndAlignsRegisteredPermissions(t *testing.T) {
	repository := permission.NewMemoryRepository()
	service := permission.NewServiceWithRepository(repository, nil)
	if err := service.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	items, err := service.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != len(permission.RegisteredDefinitions()) {
		t.Fatalf("got %d permissions, want %d", len(items), len(permission.RegisteredDefinitions()))
	}
	item, err := service.FindByCode(context.Background(), "system.audit.read")
	if err != nil || item == nil {
		t.Fatalf("audit permission missing: %+v %v", item, err)
	}
	if _, err := service.SetActive(context.Background(), "1", ""+itoa(item.ID), false); err != nil {
		t.Fatal(err)
	}
	if err := service.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	item, err = service.FindByCode(context.Background(), "system.audit.read")
	if err != nil || item == nil || item.IsActive {
		t.Fatalf("sync changed active state: %+v %v", item, err)
	}
}

func TestServiceInvalidIDReturnsNotFound(t *testing.T) {
	service := permission.NewService(nil, nil)
	if err := service.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	_, err := service.SetActive(context.Background(), "1", "abc", false)
	var public *response.Error
	if !errors.As(err, &public) || public.Code != response.CodeNotFound {
		t.Fatalf("expected not-found business error, got %v", err)
	}
}

func TestServiceAssignableGroupsExcludeInactiveAndProtectedPermissions(t *testing.T) {
	service := permission.NewService(nil, nil)
	if err := service.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	groups, err := service.ListAssignableGroups(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) == 0 {
		t.Fatal("expected assignable groups")
	}
	for _, group := range groups {
		for _, item := range group.Permissions {
			if !item.IsActive || !item.IsAssignable || item.IsProtected {
				t.Fatalf("invalid assignable item: %+v", item)
			}
		}
	}
}

func itoa(value uint64) string {
	if value == 0 {
		return "0"
	}
	result := make([]byte, 0, 20)
	for value > 0 {
		result = append([]byte{byte('0' + value%10)}, result...)
		value /= 10
	}
	return string(result)
}
