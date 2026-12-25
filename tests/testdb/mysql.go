// Package testdb opens and migrates an isolated MySQL database for integration tests.
package testdb

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/nixwai/xy-go-gin-server/app/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Open resets the schema of the MySQL database named by XY_TEST_MYSQL_DSN.
// Tests are skipped when the environment variable is absent.
func Open(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("XY_TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("XY_TEST_MYSQL_DSN is not set; skipping MySQL integration test")
	}
	parsed, err := mysqlDriver.ParseDSN(dsn)
	if err != nil {
		t.Fatalf("parse XY_TEST_MYSQL_DSN: %v", err)
	}
	host, port, err := net.SplitHostPort(parsed.Addr)
	if err != nil {
		t.Fatalf("parse MySQL address %q: %v", parsed.Addr, err)
	}
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve testdb helper path")
	}
	migrationsDir := filepath.Join(filepath.Dir(currentFile), "..", "..", "migrations")
	sourceURL := "file://" + filepath.ToSlash(migrationsDir)
	migrateURL := config.MySQLMigrateURL(parsed.User, parsed.Passwd, host, port, parsed.DBName)
	migrator, err := migrate.New(sourceURL, migrateURL)
	if err != nil {
		t.Fatalf("open migrator: %v", err)
	}
	if err := migrator.Drop(); err != nil && !errors.Is(err, migrate.ErrNilVersion) && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatalf("drop MySQL schema: %v", err)
	}
	// Drop removes every table including schema_migrations; reopen so the driver recreates it before Up.
	if _, err := migrator.Close(); err != nil {
		t.Fatalf("close dropped migrator: %v", err)
	}
	migrator, err = migrate.New(sourceURL, migrateURL)
	if err != nil {
		t.Fatalf("reopen migrator: %v", err)
	}
	if err := migrator.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatalf("apply MySQL migrations: %v", err)
	}
	_, _ = migrator.Close()
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open GORM MySQL: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("resolve sql.DB: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	return db
}
