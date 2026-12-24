// Command admin-init creates or updates the root administrator.
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"github.com/nixwai/xy-go-gin-server/app/database"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/security"
	"golang.org/x/term"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"os"
	"strings"
	"syscall"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	username := prompt(reader, "管理员用户名: ")
	password := prompt(reader, "管理员密码: ")
	confirmation := prompt(reader, "确认密码: ")
	if password != confirmation {
		fail(fmt.Errorf("两次输入的密码不一致"))
	}
	hash, err := security.HashPassword(password)
	if err != nil {
		fail(err)
	}
	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		fail(fmt.Errorf("MYSQL_DSN is required"))
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fail(err)
	}
	var current model.Admin
	query := database.Handle(context.Background(), db).Where("username = ?", strings.TrimSpace(username)).First(&current)
	if query.Error != nil && !errors.Is(query.Error, gorm.ErrRecordNotFound) {
		fail(query.Error)
	}
	if errors.Is(query.Error, gorm.ErrRecordNotFound) {
		current = model.Admin{Username: strings.TrimSpace(username), PasswordHash: hash, IsActive: true, IsRoot: true}
		if err := db.Create(&current).Error; err != nil {
			fail(err)
		}
	} else {
		if err := db.Model(&model.Admin{}).Where("id = ?", current.ID).Updates(map[string]any{"password_hash": hash, "is_active": true, "is_root": true, "deleted_at": nil}).Error; err != nil {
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
func hiddenPrompt(label string) string {
	fmt.Print(label)
	value, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	if err != nil {
		fail(err)
	}
	return strings.TrimSpace(string(value))
}

func fail(err error) { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
