package role_test

import (
	"context"
	"errors"
	"testing"

	"github.com/nixwai/xy-go-gin-server/app/module/role"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

var _ func() *role.MemoryRepositoryLocal = role.NewMemoryRepository

func TestRoleInvalidIDsReturnNotFound(t *testing.T) {
	service := role.NewService(nil, nil, nil)
	if _, err := service.CreateRole(context.Background(), "1", role.CreateInput{Code: "operator", Name: "运营人员"}); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	checks := []error{}
	_, err := service.UpdateRole(ctx, "1", role.UpdateInput{ID: "abc"})
	checks = append(checks, err)
	checks = append(checks, service.SoftDeleteRole(ctx, "1", "abc"))
	checks = append(checks, service.BindPermissions(ctx, "1", "abc", []string{"1"}))
	checks = append(checks, service.UnbindPermissions(ctx, "1", "abc", []string{"1"}))
	for _, check := range checks {
		var public *response.Error
		if !errors.As(check, &public) || public.Code != response.CodeNotFound {
			t.Fatalf("expected not-found business error, got %v", check)
		}
	}
	if err := (role.BindingInput{RoleID: " ", PermissionIDs: []string{" "}}).Validate(); err != nil {
		t.Fatalf("whitespace non-empty IDs must pass DTO validation: %v", err)
	}
}
