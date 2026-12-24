// Command server starts the HTTP service.
package main

import (
	"context"
	"fmt"
	"github.com/nixwai/xy-go-gin-server/app/bootstrap"
	"github.com/nixwai/xy-go-gin-server/app/config"
	"github.com/nixwai/xy-go-gin-server/app/router"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fatal(err)
	}
	db, err := bootstrap.OpenDB(cfg)
	if err != nil {
		fatal(err)
	}
	if db != nil {
		sqlDB, closeErr := db.DB()
		if closeErr == nil {
			defer sqlDB.Close()
		}
	}
	deps, err := bootstrap.NewDeps(cfg, db)
	if err != nil {
		fatal(err)
	}
	application, err := router.New(deps)
	if err != nil {
		fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := application.Run(ctx); err != nil {
		fatal(err)
	}
}
func fatal(err error) {
	slog.Error("server failed", "error", err)
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
