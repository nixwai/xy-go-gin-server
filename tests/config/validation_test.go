package config_test

import (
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

func TestProductionRejectsWeakJWTSecret(t *testing.T) {
	env := productionEnvironment(t)
	env["JWT_SECRET"] = "replace-with-a-random-secret-32chars"
	if _, err := config.LoadFrom(t.TempDir(), env); err == nil || !strings.Contains(err.Error(), "占位或测试") {
		t.Fatalf("expected weak production secret error, got %v", err)
	}
}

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
