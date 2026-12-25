package security_test

import (
	"strings"
	"testing"

	"github.com/nixwai/xy-go-gin-server/app/security"
)

func TestPasswordHashUsesScryptAndVerifies(t *testing.T) {
	hash, salt, err := security.HashPassword("Password123")
	if err != nil {
		t.Fatal(err)
	}
	if len(hash) != 128 || len(salt) != 32 {
		t.Fatalf("hash/salt lengths = %d/%d", len(hash), len(salt))
	}
	if !security.VerifyPassword("Password123", hash, salt) {
		t.Fatal("expected matching password to verify")
	}
	if security.VerifyPassword("Password124", hash, salt) {
		t.Fatal("expected mismatched password to fail")
	}
	if security.VerifyPassword("Password123", "malformed", salt) {
		t.Fatal("expected malformed hash to fail")
	}
}

func TestPasswordHashRejectsInvalidPassword(t *testing.T) {
	for _, password := range []string{"short1", "onlyletters", "12345678"} {
		if _, _, err := security.HashPassword(password); err == nil {
			t.Fatalf("expected %q to be rejected", password)
		}
	}
}

var _ = strings.HasPrefix
