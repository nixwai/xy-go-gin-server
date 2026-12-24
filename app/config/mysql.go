package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
)

const mysqlConnectionParams = "charset=utf8mb4&parseTime=True&loc=UTC"

// MySQLDSN builds a go-sql-driver DSN while keeping the raw password semantics of that driver.
func MySQLDSN(username, password, host, port, database string) string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?%s", username, password, host, port, url.PathEscape(database), mysqlConnectionParams)
}

// MySQLMigrateURL builds a golang-migrate MySQL URL; golang-migrate URL-decodes user and password once.
func MySQLMigrateURL(username, password, host, port, database string) string {
	return fmt.Sprintf("mysql://%s:%s@tcp(%s:%s)/%s?%s", url.QueryEscape(username), url.QueryEscape(password), host, port, url.PathEscape(database), mysqlConnectionParams)
}

// MySQLMigrateURLFromEnv builds a migration URL from DB_* values.
func MySQLMigrateURLFromEnv(lookup func(string) string) (string, error) {
	if lookup == nil {
		lookup = os.Getenv
	}
	host := lookup("DB_HOST")
	port := lookup("DB_PORT")
	username := lookup("DB_USERNAME")
	database := lookup("DB_DATABASE")
	if host == "" || port == "" || username == "" || database == "" {
		return "", errors.New("DB_HOST, DB_PORT, DB_USERNAME and DB_DATABASE are required")
	}
	return MySQLMigrateURL(username, lookup("DB_PASSWORD"), host, port, database), nil
}
