package config_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/nixwai/xy-go-gin-server/app/config"
)

func productionEnvironment(t *testing.T) map[string]string {
	t.Helper()
	env := testEnvironment(t)
	env["NODE_ENV"] = "production"
	env["DB_ENABLED"] = "true"
	env["DB_HOST"] = "mysql.internal"
	env["DB_PORT"] = "3306"
	env["DB_USERNAME"] = "xy_app"
	env["DB_PASSWORD"] = "strong-database-password"
	env["DB_DATABASE"] = "xy"
	env["JWT_SECRET"] = "a-strong-production-jwt-secret-value-1234567890"
	env["OSS_REGION"] = "oss-cn-hangzhou"
	env["OSS_BUCKET"] = "xy-bucket"
	env["OSS_ACCESS_KEY_ID"] = "access-key-id"
	env["OSS_ACCESS_KEY_SECRET"] = "access-key-secret"
	return env
}

// TestProductionRequiresCompleteOSSConfiguration 验证生产环境要求完整的 OSS 配置。
func TestProductionRequiresCompleteOSSConfiguration(t *testing.T) {
	env := productionEnvironment(t)
	delete(env, "OSS_REGION")
	delete(env, "OSS_BUCKET")
	delete(env, "OSS_ACCESS_KEY_ID")
	delete(env, "OSS_ACCESS_KEY_SECRET")
	if _, err := config.LoadFrom(t.TempDir(), env); err == nil || !strings.Contains(err.Error(), "OSS") {
		t.Fatalf("expected production OSS error, got %v", err)
	}

	env = productionEnvironment(t)
	if _, err := config.LoadFrom(t.TempDir(), env); err != nil {
		t.Fatalf("complete production config rejected: %v", err)
	}
}

// TestConfigRejectsInvalidValuesInsteadOfFallingBack 验证无效配置值会被拒绝而不会静默回退。
func TestConfigRejectsInvalidValuesInsteadOfFallingBack(t *testing.T) {
	cases := []struct {
		name  string
		key   string
		value string
	}{
		{"node env", "NODE_ENV", "staging"},
		{"node env spaces", "NODE_ENV", " production "},
		{"node env empty", "NODE_ENV", ""},
		{"db bool", "DB_ENABLED", "yes"},
		{"wechat bool", "WECHAT_LOGIN_ENABLED", "yes"},
		{"rsa private key", "AUTH_RSA_PRIVATE_KEY", "not-a-valid-key"},
		{"cors uri", "CORS_ORIGINS", "not-a-uri"},
		{"oss public uri", "OSS_PUBLIC_BASE_URL", "/relative"},
		{"image width", "IMAGE_MAX_WIDTH", "0"},
		{"image height", "IMAGE_MAX_HEIGHT", "-1"},
		{"image quality", "IMAGE_QUALITY", "101"},
		{"json body", "APP_JSON_BODY_LIMIT", "abc"},
		{"throttle ttl", "THROTTLE_TTL", "0"},
		{"jwt access duration", "JWT_ACCESS_TOKEN_EXPIRES_IN", "1.5h"},
		{"jwt refresh duration", "JWT_REFRESH_TOKEN_EXPIRES_IN", "500ms"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			env := productionEnvironment(t)
			env[test.key] = test.value
			if _, err := config.LoadFrom(t.TempDir(), env); err == nil {
				t.Fatalf("expected %s=%q to fail", test.key, test.value)
			}
		})
	}
}

// TestConfigAcceptsNestJWTDurationUnits 验证配置接受 JWT 时长单位。
func TestConfigAcceptsNestJWTDurationUnits(t *testing.T) {
	for _, value := range []string{"30s", "2m", "3h", "1d"} {
		env := testEnvironment(t)
		env["JWT_ACCESS_TOKEN_EXPIRES_IN"] = value
		env["JWT_REFRESH_TOKEN_EXPIRES_IN"] = value
		if _, err := config.LoadFrom(t.TempDir(), env); err != nil {
			t.Fatalf("duration %q rejected: %v", value, err)
		}
	}
}

// TestProductionRejectsWeakJWTSecret 验证生产环境拒绝弱 JWT 密钥。
func TestProductionRejectsWeakJWTSecret(t *testing.T) {
	env := productionEnvironment(t)
	env["JWT_SECRET"] = "replace-with-a-random-secret-32chars"
	if _, err := config.LoadFrom(t.TempDir(), env); err == nil || !strings.Contains(err.Error(), "占位或测试") {
		t.Fatalf("expected weak production secret error, got %v", err)
	}
}

// TestDevelopmentRequiresExplicitDatabaseEnable 验证开发环境必须显式启用数据库。
func TestDevelopmentRequiresExplicitDatabaseEnable(t *testing.T) {
	env := testEnvironment(t)
	env["NODE_ENV"] = "development"
	delete(env, "DB_ENABLED")
	if _, err := config.LoadFrom(t.TempDir(), env); err == nil || !strings.Contains(err.Error(), "显式启用数据库") {
		t.Fatalf("expected explicit DB_ENABLED error, got %v", err)
	}
	env["DB_ENABLED"] = "true"
	env["DB_HOST"] = "localhost"
	env["DB_PORT"] = "3306"
	env["DB_USERNAME"] = "app"
	env["DB_PASSWORD"] = ""
	env["DB_DATABASE"] = "app"
	if _, err := config.LoadFrom(t.TempDir(), env); err == nil || !strings.Contains(err.Error(), "完整连接配置") {
		t.Fatalf("expected complete database connection error, got %v", err)
	}
}

// TestImageMaxFileSizeClampsToThirtyMiB 验证图片最大文件大小会被限制在 30 MiB。
func TestImageMaxFileSizeClampsToThirtyMiB(t *testing.T) {
	env := testEnvironment(t)
	env["IMAGE_MAX_FILE_SIZE"] = "104857600"
	cfg, err := config.LoadFrom(t.TempDir(), env)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Image.MaxFileSize != 30*1024*1024 {
		t.Fatalf("max file size = %d", cfg.Image.MaxFileSize)
	}
}

// TestProductionURIsAndRSAFollowNestValidation 验证生产配置拒绝非法 OSS/CORS URL 和含换行的 RSA 密钥，裁剪 CORS 列表项首尾空白，并接受 http、https、ftp、mailto 及带用户信息的绝对 URI。
func TestProductionURIsAndRSAFollowNestValidation(t *testing.T) {
	for _, value := range []string{
		"https:foo",
		" https://example.com ",
		"https://example.com/a b",
		"https:/example.com",
		"https:///example.com",
		"https://",
		"/relative",
		"//example.com",
	} {
		t.Run("oss "+value, func(t *testing.T) {
			env := productionEnvironment(t)
			env["OSS_PUBLIC_BASE_URL"] = value
			if _, err := config.LoadFrom(t.TempDir(), env); err == nil {
				t.Fatalf("OSS_PUBLIC_BASE_URL=%q was accepted", value)
			}
		})
	}
	for _, value := range []string{
		"https:foo",
		"https://example.com/a b",
		"https:///example.com",
		"//example.com",
		"/relative",
	} {
		t.Run("cors "+value, func(t *testing.T) {
			env := productionEnvironment(t)
			env["CORS_ORIGINS"] = value
			if _, err := config.LoadFrom(t.TempDir(), env); err == nil {
				t.Fatalf("CORS_ORIGINS=%q was accepted", value)
			}
		})
	}
	env := productionEnvironment(t)
	env["CORS_ORIGINS"] = " https://example.com , http://localhost:3000 "
	if cfg, err := config.LoadFrom(t.TempDir(), env); err != nil || len(cfg.CORS.Origins) != 2 || cfg.CORS.Origins[0] != "https://example.com" {
		t.Fatalf("Nest trims CORS origin list items: cfg=%+v err=%v", cfg.CORS, err)
	}
	for _, value := range []string{
		"https://example.com",
		"http://localhost:3000",
		"ftp://example.com",
		"mailto:admin@example.com",
		"https://user:pass@example.com/path?x=1#f",
	} {
		t.Run("valid uri "+value, func(t *testing.T) {
			env := productionEnvironment(t)
			env["OSS_PUBLIC_BASE_URL"] = value
			if _, err := config.LoadFrom(t.TempDir(), env); err != nil {
				t.Fatalf("valid OSS_PUBLIC_BASE_URL=%q rejected: %v", value, err)
			}
		})
	}

	env = productionEnvironment(t)
	key := env["AUTH_RSA_PRIVATE_KEY"]
	if len(key) < 8 {
		t.Fatal("test key unexpectedly short")
	}
	env["AUTH_RSA_PRIVATE_KEY"] = key[:4] + "\n" + key[4:]
	if _, err := config.LoadFrom(t.TempDir(), env); err == nil {
		t.Fatal("RSA key containing a newline was accepted")
	}
}

// TestRSAValidationRequiresCanonicalBase64PKCS8And2048Bits 验证 RSA 配置要求规范的 Base64 PKCS#8 且密钥为 2048 位。
func TestRSAValidationRequiresCanonicalBase64PKCS8And2048Bits(t *testing.T) {
	env := productionEnvironment(t)
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	invalid := []string{
		"!!!!",
		base64.StdEncoding.EncodeToString(x509.MarshalPKCS1PrivateKey(key)),
	}
	short, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatal(err)
	}
	shortDER, err := x509.MarshalPKCS8PrivateKey(short)
	if err != nil {
		t.Fatal(err)
	}
	invalid = append(invalid, base64.StdEncoding.EncodeToString(shortDER))
	for _, value := range invalid {
		env["AUTH_RSA_PRIVATE_KEY"] = value
		if _, err := config.LoadFrom(t.TempDir(), env); err == nil {
			t.Fatalf("invalid RSA key was accepted: %q", value)
		}
	}
}
