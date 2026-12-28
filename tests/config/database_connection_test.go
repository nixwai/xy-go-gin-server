package config_test

import (
	"net/url"
	"strings"
	"testing"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/nixwai/xy-go-gin-server/app/config"
)

// TestDatabaseConnectionBuildersPreserveSpecialPasswords 验证数据库连接构造器保留密码中的特殊字符。
func TestDatabaseConnectionBuildersPreserveSpecialPasswords(t *testing.T) {
	passwords := []string{
		"simplePass123",
		"p+ss%word",
		"p@ss:word/with?all#chars&eq=and%2B",
		"space password",
		"literal%2Bplus+percent%25",
		"unicode-密码-123",
	}
	for _, password := range passwords {
		t.Run(password, func(t *testing.T) {
			dsn := config.MySQLDSN("xy_app", password, "mysql", "3306", "app")
			parsedDSN, err := mysqlDriver.ParseDSN(dsn)
			if err != nil {
				t.Fatalf("ParseDSN(%q): %v", dsn, err)
			}
			if parsedDSN.User != "xy_app" || parsedDSN.Passwd != password || parsedDSN.Addr != "mysql:3306" || parsedDSN.DBName != "app" {
				t.Fatalf("unexpected app DSN parse: user=%q password=%q addr=%q db=%q", parsedDSN.User, parsedDSN.Passwd, parsedDSN.Addr, parsedDSN.DBName)
			}
			if !parsedDSN.ParseTime || parsedDSN.Loc.String() != "UTC" {
				t.Fatalf("unexpected app time settings: parseTime=%v loc=%v", parsedDSN.ParseTime, parsedDSN.Loc)
			}

			migrateURL := config.MySQLMigrateURL("xy_app", password, "mysql", "3306", "app")
			if !strings.HasPrefix(migrateURL, "mysql://") || !strings.Contains(migrateURL, "loc=UTC") {
				t.Fatalf("unexpected migrate URL shape: %q", migrateURL)
			}
			parsedMigrate, err := mysqlDriver.ParseDSN(strings.TrimPrefix(migrateURL, "mysql://"))
			if err != nil {
				t.Fatalf("migrate ParseDSN(%q): %v", migrateURL, err)
			}
			decoded, err := url.QueryUnescape(parsedMigrate.Passwd)
			if err != nil {
				t.Fatalf("QueryUnescape(%q): %v", parsedMigrate.Passwd, err)
			}
			if decoded != password {
				t.Fatalf("migrate password = %q, want raw %q", decoded, password)
			}
			if parsedMigrate.User != "xy_app" || parsedMigrate.Addr != "mysql:3306" || parsedMigrate.DBName != "app" || !parsedMigrate.ParseTime || parsedMigrate.Loc.String() != "UTC" {
				t.Fatalf("unexpected migrate DSN parse: user=%q db=%q loc=%v", parsedMigrate.User, parsedMigrate.DBName, parsedMigrate.Loc)
			}
		})
	}
}

// TestConfigLoadBuildsRawAppDSN 验证配置加载生成的原始应用 DSN。
func TestConfigLoadBuildsRawAppDSN(t *testing.T) {
	const password = "p@ss:word/with?all#chars&eq=and%2B+space "
	env := testEnvironment(t)
	env["DB_HOST"] = "mysql"
	env["DB_PORT"] = "3306"
	env["DB_USERNAME"] = "xy_app"
	env["DB_PASSWORD"] = password
	env["DB_DATABASE"] = "app"

	cfg, err := config.LoadFrom(t.TempDir(), env)
	if err != nil {
		t.Fatal(err)
	}
	parsedDSN, err := mysqlDriver.ParseDSN(cfg.Database.DSN)
	if err != nil {
		t.Fatalf("app DSN parse: %v", err)
	}
	if parsedDSN.Passwd != password || parsedDSN.Loc.String() != "UTC" {
		t.Fatalf("app DSN password/loc = %q/%v", parsedDSN.Passwd, parsedDSN.Loc)
	}
}

// TestMigrateURLFromEnvUsesDBConfigAndIgnoresRemovedMigrateURL 验证迁移 URL 使用 DB_* 配置并忽略已移除的迁移变量。
func TestMigrateURLFromEnvUsesDBConfigAndIgnoresRemovedMigrateURL(t *testing.T) {
	const password = "p+ss%word@:/?#&eq=and%2B"
	values := map[string]string{
		"MYSQL_MIGRATE_URL": "mysql://ignored:ignored@tcp(wrong:1234)/wrong",
		"DB_HOST":           "mysql",
		"DB_PORT":           "3306",
		"DB_USERNAME":       "xy_app",
		"DB_PASSWORD":       password,
		"DB_DATABASE":       "app",
	}
	migrateURL, err := config.MySQLMigrateURLFromEnv(func(key string) string { return values[key] })
	if err != nil {
		t.Fatal(err)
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
	if decoded != password || parsed.User != "xy_app" || parsed.Addr != "mysql:3306" || parsed.DBName != "app" || parsed.Loc.String() != "UTC" {
		t.Fatal("migrate URL does not preserve DB_* connection values")
	}
}

// TestMigrateURLFromEnvRequiresDBVariables 验证构造迁移 URL 时缺少必要 DB_* 变量会返回错误。
func TestMigrateURLFromEnvRequiresDBVariables(t *testing.T) {
	values := map[string]string{
		"MYSQL_MIGRATE_URL": "mysql://ignored:ignored@tcp(wrong:3306)/wrong",
	}
	_, err := config.MySQLMigrateURLFromEnv(func(key string) string { return values[key] })
	if err == nil || !strings.Contains(err.Error(), "DB_HOST") || strings.Contains(err.Error(), "MYSQL_MIGRATE_URL") {
		t.Fatalf("unexpected error: %v", err)
	}
}
