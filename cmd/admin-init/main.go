// Command admin-init creates or updates the root administrator.
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/nixwai/xy-go-gin-server/app/config"
	"github.com/nixwai/xy-go-gin-server/app/database"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/security"
	"golang.org/x/term"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9._-]{3,64}$`)

func main() {
	if err := config.LoadDotEnv(); err != nil {
		fail(err)
	}
	reader := bufio.NewReader(os.Stdin)
	username := strings.TrimSpace(prompt(reader, "管理员用户名: "))
	if !usernamePattern.MatchString(username) {
		fail(fmt.Errorf("管理员用户名必须为 3-64 位，且只能包含字母、数字、点、下划线和短横线"))
	}
	password := passwordPrompt(reader, "管理员密码: ")
	confirmation := passwordPrompt(reader, "确认密码: ")
	if password != confirmation {
		fail(fmt.Errorf("两次输入的密码不一致"))
	}
	hash, salt, err := security.HashPassword(password)
	if err != nil {
		fail(err)
	}
	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		host, port := os.Getenv("DB_HOST"), os.Getenv("DB_PORT")
		username, database := os.Getenv("DB_USERNAME"), os.Getenv("DB_DATABASE")
		if host == "" || port == "" || username == "" || database == "" {
			fail(errors.New("MYSQL_DSN or DB_HOST/DB_PORT/DB_USERNAME/DB_DATABASE is required"))
		}
		dsn = config.MySQLDSN(username, os.Getenv("DB_PASSWORD"), host, port, database)
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fail(err)
	}
	var current model.Admin
	query := database.Handle(context.Background(), db).Where("username = ?", username).First(&current)
	if query.Error != nil && !errors.Is(query.Error, gorm.ErrRecordNotFound) {
		fail(query.Error)
	}
	if errors.Is(query.Error, gorm.ErrRecordNotFound) {
		current = model.Admin{Username: username, PasswordHash: hash, PasswordSalt: salt, IsActive: true, IsRoot: true}
		if err := db.Create(&current).Error; err != nil {
			fail(err)
		}
	} else {
		if err := db.Model(&model.Admin{}).Where("id = ?", current.ID).Updates(map[string]any{"password_hash": hash, "password_salt": salt, "is_active": true, "is_root": true, "deleted_at": nil}).Error; err != nil {
			fail(err)
		}
	}
	fmt.Printf("根管理员 %s 已就绪，ID=%d\n", current.Username, current.ID)
}

func prompt(reader *bufio.Reader, label string) string {
	fmt.Print(label)
	value, _ := reader.ReadString('\n')
	return strings.TrimSpace(value)
}

func passwordPrompt(reader *bufio.Reader, label string) string {
	if term.IsTerminal(int(os.Stdin.Fd())) {
		return hiddenPrompt(label)
	}
	return prompt(reader, label)
}

func hiddenPrompt(label string) string {
	fmt.Print(label)
	value, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		fail(err)
	}
	return strings.TrimSpace(string(value))
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
