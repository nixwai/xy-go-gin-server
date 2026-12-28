package config_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/config"
)

func testEnvironment(t *testing.T) map[string]string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{
		"NODE_ENV":             "test",
		"DB_ENABLED":           "true",
		"JWT_SECRET":           strings.Repeat("x", 32),
		"AUTH_RSA_PRIVATE_KEY": base64.StdEncoding.EncodeToString(der),
	}
}

func setFile(t *testing.T, dir, name, value string) {
	t.Helper()
	dest := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(dest), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, []byte(value), 0600); err != nil {
		t.Fatal(err)
	}
}

// TestRuntimeAndEnvFilesOverrideYAML 验证运行环境和环境文件覆盖 YAML 配置。
func TestRuntimeAndEnvFilesOverrideYAML(t *testing.T) {
	env := testEnvironment(t)
	dir := t.TempDir()
	setFile(t, dir, "config/config.yaml", "app:\n  port: 3001\n  globalPrefix: services\n")
	setFile(t, dir, ".env.test", "APP_PORT=3002\nIMAGE_QUALITY=70\nTHROTTLE_LIMIT=50\n")
	setFile(t, dir, ".env.test.local", "APP_PORT=3003\nTHROTTLE_LIMIT=60\n")
	env["PORT"] = "3004"
	cfg, err := config.LoadFrom(dir, env)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.App.Port != 3004 || cfg.App.GlobalPrefix != "services" || cfg.Image.Quality != 70 || cfg.Throttler.Limit != 60 || cfg.Database.Enabled || cfg.JWT.RefreshTTL != 7*24*time.Hour {
		t.Fatalf("unexpected merged settings: port=%d prefix=%q quality=%d rate=%d db=%v ttl=%v", cfg.App.Port, cfg.App.GlobalPrefix, cfg.Image.Quality, cfg.Throttler.Limit, cfg.Database.Enabled, cfg.JWT.RefreshTTL)
	}
	if env["APP_PORT"] != "" {
		t.Fatal("input environment was modified")
	}
}

// TestInvalidConfigurationDoesNotIncludeSecrets 验证配置错误信息不会泄露敏感内容。
func TestInvalidConfigurationDoesNotIncludeSecrets(t *testing.T) {
	env := testEnvironment(t)
	dir := t.TempDir()
	const sentinel = "bad-key-do-not-log"
	env["AUTH_RSA_PRIVATE_KEY"] = sentinel
	_, err := config.LoadFrom(dir, env)
	if err == nil || !strings.Contains(err.Error(), "AUTH_RSA_PRIVATE_KEY") || strings.Contains(err.Error(), sentinel) {
		t.Fatalf("unexpected error: %v", err)
	}
}

// TestProductionRequiresRuntimeDatabaseConfiguration 验证生产环境必须提供运行时数据库配置。
func TestProductionRequiresRuntimeDatabaseConfiguration(t *testing.T) {
	env := testEnvironment(t)
	dir := t.TempDir()
	env["NODE_ENV"] = "production"
	setFile(t, dir, ".env", "DB_HOST=localhost\nDB_USERNAME=fixture\nDB_PORT=3306\nDB_PASSWORD=fixture\nDB_DATABASE=fixture\n")
	_, err := config.LoadFrom(dir, env)
	if err == nil || !strings.Contains(err.Error(), "DB_HOST") {
		t.Fatalf("unexpected error: %v", err)
	}
}
