package config

import (
	"fmt"
	"net/url"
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
