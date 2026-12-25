package admin_test

import (
	"context"
	"strings"
	"testing"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/admin"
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
	if updated.ID != created.ID || len(sessions.revoked) != 1 || sessions.revoked[0] != created.ID {
		t.Fatalf("password reset did not revoke session: %+v", sessions.revoked)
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
