package security_test

import (
	"strings"
	"testing"

	"github.com/nixwai/xy-go-gin-server/app/security"
)

func TestPasswordHashUsesArgon2idAndVerifies(t *testing.T) {
	hash, err := security.HashPassword("Password123")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$") {
		t.Fatalf("hash format = %q", hash)
	}
	if !security.VerifyPassword("Password123", hash) {
		t.Fatal("expected matching password to verify")
	}
	if security.VerifyPassword("Password124", hash) {
		t.Fatal("expected mismatched password to fail")
	}
	if security.VerifyPassword("Password123", "malformed") {
		t.Fatal("expected malformed hash to fail")
	}
}

func TestPasswordHashRejectsInvalidPassword(t *testing.T) {
	for _, password := range []string{"short1", "onlyletters", "12345678"} {
		if _, err := security.HashPassword(password); err == nil {
			t.Fatalf("expected %q to be rejected", password)
		}
	}
}
