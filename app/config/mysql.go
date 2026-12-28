package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
)

const mysqlConnectionParams = "charset=utf8mb4&parseTime=True&loc=UTC"

// MySQLDSN 构造 go-sql-driver 使用的 DSN，并保留该驱动对原始口令的处理方式。
func MySQLDSN(username, password, host, port, database string) string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?%s", username, password, host, port, url.PathEscape(database), mysqlConnectionParams)
}

// MySQLMigrateURL 构造 golang-migrate 使用的 MySQL URL；该库会对用户名和口令解码一次。
func MySQLMigrateURL(username, password, host, port, database string) string {
	return fmt.Sprintf("mysql://%s:%s@tcp(%s:%s)/%s?%s", url.QueryEscape(username), url.QueryEscape(password), host, port, url.PathEscape(database), mysqlConnectionParams)
}

// MySQLMigrateURLFromEnv 根据 DB_* 环境变量构造迁移 URL。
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
