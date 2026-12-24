// Command migrate applies or reverts versioned MySQL migrations.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/nixwai/xy-go-gin-server/app/config"
)

func main() {
	if len(os.Args) != 2 || (os.Args[1] != "up" && os.Args[1] != "down") {
		fmt.Fprintln(os.Stderr, "usage: go run ./cmd/migrate [up|down]")
		os.Exit(2)
	}
	url := os.Getenv("MYSQL_MIGRATE_URL")
	if url == "" {
		url = buildURLFromEnv()
	}
	if url == "" {
		fail(errors.New("MYSQL_MIGRATE_URL is required"))
	}
	m, err := migrate.New("file://migrations", url)
	if err != nil {
		fail(err)
	}
	defer m.Close()
	if os.Args[1] == "up" {
		err = m.Up()
		if errors.Is(err, migrate.ErrNoChange) {
			fmt.Println("no migrations to apply")
			return
		}
	} else {
		err = m.Steps(-1)
	}
	if err != nil {
		fail(err)
	}
	fmt.Println("migration completed")
}
func buildURLFromEnv() string {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USERNAME")
	password := os.Getenv("DB_PASSWORD")
	database := os.Getenv("DB_DATABASE")
	if host == "" || port == "" || user == "" || database == "" {
		return ""
	}
	return config.MySQLMigrateURL(user, password, host, port, database)
}
func fail(err error) { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
