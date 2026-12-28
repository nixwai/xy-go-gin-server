package security_test

import (
	"strings"
	"testing"

	"github.com/nixwai/xy-go-gin-server/app/security"
)

// TestPasswordHashUsesScryptAndVerifies 验证密码使用 scrypt 哈希并可校验。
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

// TestPasswordHashRejectsInvalidPassword 验证密码哈希拒绝无效密码。
func TestPasswordHashRejectsInvalidPassword(t *testing.T) {
	for _, password := range []string{"short1", "onlyletters", "12345678"} {
		if _, _, err := security.HashPassword(password); err == nil {
			t.Fatalf("expected %q to be rejected", password)
		}
	}
}

var _ = strings.HasPrefix

// TestPasswordPolicyUsesJavaScriptUTF16Length 验证密码策略使用 JavaScript UTF-16 长度。
func TestPasswordPolicyUsesJavaScriptUTF16Length(t *testing.T) {
	valid := []string{
		"\U0001F600\U0001F600ab12", // 8 个 UTF-16 码元，6 个码点
		"\u5bc6\u7801Ab1\U0001F600x",
		strings.Repeat("e\u0301", 3) + "a1",     // 组合字符按每个 UTF-16 码元计数
		strings.Repeat("a", 70) + "1b",          // 恰好 72
		strings.Repeat("\U0001F600", 35) + "a1", // 35*2 + 2 = 72 个 UTF-16 码元
	}
	for _, password := range valid {
		if err := security.ValidatePassword(password); err != nil {
			t.Fatalf("valid UTF-16 password %q rejected: %v", password, err)
		}
	}
	invalid := []string{
		"\U0001F600\U0001F600ab1",                // 7 个 UTF-16 码元
		strings.Repeat("a", 71) + "1b",           // 73
		strings.Repeat("\U0001F600", 36) + "a1",  // 74 个 UTF-16 码元，38 个码点
		strings.Repeat("\U0001F600", 2) + "abcd", // 无数字
		strings.Repeat("\U0001F600", 36) + "a",   // 超长且无数字
		strings.Repeat("e\u0301", 36) + "1",      // 74 个 UTF-16 码元
	}
	for _, password := range invalid {
		if err := security.ValidatePassword(password); err == nil {
			t.Fatalf("invalid UTF-16 password %q accepted", password)
		}
	}
}

// TestPasswordHashRoundTripPreservesRawUTF8Bytes 验证密码哈希往返保留原始 UTF-8 字节。
func TestPasswordHashRoundTripPreservesRawUTF8Bytes(t *testing.T) {
	for _, password := range []string{
		"\U0001F600\U0001F600ab12",
		"\u5bc6\u7801Ab1\U0001F600x",
		strings.Repeat("e\u0301", 3) + "a1",
		strings.Repeat("\U0001F600", 35) + "a1",
	} {
		hash, salt, err := security.HashPassword(password)
		if err != nil {
			t.Fatalf("HashPassword(%q): %v", password, err)
		}
		if !security.VerifyPassword(password, hash, salt) {
			t.Fatalf("VerifyPassword(%q) failed", password)
		}
		if security.VerifyPassword(password+"x", hash, salt) {
			t.Fatalf("VerifyPassword accepted modified %q", password)
		}
	}
}
