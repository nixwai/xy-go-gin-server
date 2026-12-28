package config_test

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/nixwai/xy-go-gin-server/app/config"
)

func writeDotEnv(t *testing.T, dir, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func unsetEnvForTest(t *testing.T, key string) {
	t.Helper()
	original, existed := os.LookupEnv(key)
	if err := os.Unsetenv(key); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if existed {
			_ = os.Setenv(key, original)
			return
		}
		_ = os.Unsetenv(key)
	})
}

// TestLoadDotEnvLoadsCurrentDirectoryFile 验证 LoadDotEnv 加载当前目录的 .env 文件。
func TestLoadDotEnvLoadsCurrentDirectoryFile(t *testing.T) {
	const key = "XY_GO_DOTENV_FILE_ONLY"
	unsetEnvForTest(t, key)
	dir := t.TempDir()
	writeDotEnv(t, dir, key+"=from-file\n")
	t.Chdir(dir)

	if err := config.LoadDotEnv(); err != nil {
		t.Fatalf("LoadDotEnv: %v", err)
	}
	if got := os.Getenv(key); got != "from-file" {
		t.Fatalf("%s = %q, want %q", key, got, "from-file")
	}
}

// TestLoadDotEnvPreservesProcessEnvironment 验证 LoadDotEnv 保留已有进程环境变量。
func TestLoadDotEnvPreservesProcessEnvironment(t *testing.T) {
	const priorityKey = "XY_GO_DOTENV_PRIORITY"
	const fileKey = "XY_GO_DOTENV_DEFAULT"
	t.Setenv(priorityKey, "from-process")
	unsetEnvForTest(t, fileKey)
	dir := t.TempDir()
	writeDotEnv(t, dir, priorityKey+"=from-file\n"+fileKey+"=from-file\n")
	t.Chdir(dir)

	if err := config.LoadDotEnv(); err != nil {
		t.Fatalf("LoadDotEnv: %v", err)
	}
	if got := os.Getenv(priorityKey); got != "from-process" {
		t.Fatalf("%s = %q, want %q", priorityKey, got, "from-process")
	}
	if got := os.Getenv(fileKey); got != "from-file" {
		t.Fatalf("%s = %q, want %q", fileKey, got, "from-file")
	}
}

// TestLoadDotEnvOnlyReadsDotEnvInCurrentDirectory 验证 LoadDotEnv 仅读取当前目录的 .env 文件。
func TestLoadDotEnvOnlyReadsDotEnvInCurrentDirectory(t *testing.T) {
	const parentKey = "XY_GO_DOTENV_PARENT_ONLY"
	const developmentKey = "XY_GO_DOTENV_DEVELOPMENT_ONLY"
	unsetEnvForTest(t, parentKey)
	unsetEnvForTest(t, developmentKey)
	parent := t.TempDir()
	writeDotEnv(t, parent, parentKey+"=from-parent\n")
	child := filepath.Join(parent, "child")
	if err := os.Mkdir(child, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(child, ".env.development"), []byte(developmentKey+"=from-development\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(child)

	if err := config.LoadDotEnv(); err != nil {
		t.Fatalf("LoadDotEnv: %v", err)
	}
	if got := os.Getenv(parentKey); got != "" {
		t.Fatalf("%s = %q, want unset", parentKey, got)
	}
	if got := os.Getenv(developmentKey); got != "" {
		t.Fatalf("%s = %q, want unset", developmentKey, got)
	}
}

// TestLoadDotEnvMissingFileIsNotError 验证 .env 缺失不会使 LoadDotEnv 返回错误。
func TestLoadDotEnvMissingFileIsNotError(t *testing.T) {
	t.Chdir(t.TempDir())

	if err := config.LoadDotEnv(); err != nil {
		t.Fatalf("LoadDotEnv without .env: %v", err)
	}
}

// TestLoadDotEnvReturnsParseError 验证 .env 解析错误会由 LoadDotEnv 返回。
func TestLoadDotEnvReturnsParseError(t *testing.T) {
	dir := t.TempDir()
	writeDotEnv(t, dir, "INVALID LINE\n")
	t.Chdir(dir)

	err := config.LoadDotEnv()
	if err == nil || !strings.Contains(err.Error(), "load .env") {
		t.Fatalf("LoadDotEnv parse error = %v, want wrapped load .env error", err)
	}
}

// TestLoadDotEnvFeedsMigrateURLFromDBVariables 验证 .env 中的 DB_* 变量可构造迁移 URL。
func TestLoadDotEnvFeedsMigrateURLFromDBVariables(t *testing.T) {
	for _, key := range []string{"DB_HOST", "DB_PORT", "DB_USERNAME", "DB_PASSWORD", "DB_DATABASE", "MYSQL_MIGRATE_URL"} {
		unsetEnvForTest(t, key)
	}
	const password = "synthetic+pass%word"
	dir := t.TempDir()
	writeDotEnv(t, dir, strings.Join([]string{
		"MYSQL_MIGRATE_URL=mysql://ignored:ignored@tcp(wrong:1234)/wrong",
		"DB_HOST=synthetic-host",
		"DB_PORT=3308",
		"DB_USERNAME=synthetic-user",
		"DB_PASSWORD=" + password,
		"DB_DATABASE=synthetic-db",
	}, "\n")+"\n")
	t.Chdir(dir)

	if err := config.LoadDotEnv(); err != nil {
		t.Fatalf("LoadDotEnv: %v", err)
	}
	migrateURL, err := config.MySQLMigrateURLFromEnv(os.Getenv)
	if err != nil {
		t.Fatalf("MySQLMigrateURLFromEnv: %v", err)
	}
	if strings.Contains(migrateURL, "wrong") {
		t.Fatal("migrate URL must be built from DB_* instead of MYSQL_MIGRATE_URL")
	}
	parsed, err := mysqlDriver.ParseDSN(strings.TrimPrefix(migrateURL, "mysql://"))
	if err != nil {
		t.Fatalf("migrate ParseDSN: %v", err)
	}
	decoded, err := url.QueryUnescape(parsed.Passwd)
	if err != nil {
		t.Fatalf("QueryUnescape: %v", err)
	}
	if decoded != password || parsed.User != "synthetic-user" || parsed.Addr != "synthetic-host:3308" || parsed.DBName != "synthetic-db" {
		t.Fatalf("unexpected migrate URL values: user=%q addr=%q db=%q", parsed.User, parsed.Addr, parsed.DBName)
	}
}
