// Command admin-init creates or updates the root administrator and default operator role.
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
	if err := security.ValidatePassword(password); err != nil {
		fail(errors.New("密码必须为 8-72 位且同时包含字母和数字"))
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
	err = db.WithContext(context.Background()).Transaction(func(tx *gorm.DB) error {
		operator, err := ensureOperatorRole(tx)
		if err != nil {
			return err
		}
		if err := bindOperatorToNonRootAdmins(tx, operator.ID); err != nil {
			return err
		}
		query := tx.Where("username = ? AND deleted_at IS NULL", username).First(&current)
		if query.Error != nil && !errors.Is(query.Error, gorm.ErrRecordNotFound) {
			return query.Error
		}
		if errors.Is(query.Error, gorm.ErrRecordNotFound) {
			current = model.Admin{Username: username, PasswordHash: hash, PasswordSalt: salt, IsActive: true, IsRoot: true}
			return tx.Create(&current).Error
		}
		return tx.Model(&model.Admin{}).Where("id = ?", current.ID).Updates(map[string]any{
			"password_hash": hash,
			"password_salt": salt,
			"is_active":     true,
			"is_root":       true,
			"deleted_at":    nil,
		}).Error
	})
	if err != nil {
		fail(err)
	}
	fmt.Printf("根管理员 %s 已就绪，ID=%d\n", current.Username, current.ID)
}

func ensureOperatorRole(tx *gorm.DB) (*model.Role, error) {
	var role model.Role
	err := tx.Where("code = ? AND deleted_at IS NULL", "operator").First(&role).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		description := "默认普通管理员角色"
		role = model.Role{Code: "operator", Name: "普通管理员", Description: &description, IsActive: true, IsSystem: true, IsProtected: true}
		if err := tx.Create(&role).Error; err != nil {
			return nil, err
		}
		return &role, nil
	}
	if err != nil {
		return nil, err
	}
	if err := tx.Model(&model.Role{}).Where("id = ?", role.ID).Updates(map[string]any{
		"is_active":    true,
		"is_system":    true,
		"is_protected": true,
		"deleted_at":   nil,
	}).Error; err != nil {
		return nil, err
	}
	role.IsActive, role.IsSystem, role.IsProtected = true, true, true
	role.DeletedAt = nil
	return &role, nil
}

func bindOperatorToNonRootAdmins(tx *gorm.DB, roleID uint64) error {
	var admins []model.Admin
	if err := tx.Where("is_root = ? AND deleted_at IS NULL", false).Find(&admins).Error; err != nil {
		return err
	}
	for _, admin := range admins {
		var relation model.AdminRoleAssignment
		err := tx.Where("admin_id = ? AND role_id = ?", admin.ID, roleID).First(&relation).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := tx.Create(&model.AdminRoleAssignment{AdminID: admin.ID, RoleID: roleID}).Error; err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
	}
	return nil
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
