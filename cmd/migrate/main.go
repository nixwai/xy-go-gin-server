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
	if err := config.LoadDotEnv(); err != nil {
		fail(err)
	}
	url, err := config.MySQLMigrateURLFromEnv(os.Getenv)
	if err != nil {
		fail(err)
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

func fail(err error) { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
