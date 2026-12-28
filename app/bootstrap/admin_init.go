package bootstrap

import (
	"context"
	"errors"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"gorm.io/gorm"
)

// AdminInitInput contains the root credentials written by admin-init.
type AdminInitInput struct {
	Username     string
	PasswordHash string
	PasswordSalt string
}

// InitializeAdmin creates or restores the root administrator, default operator role, and non-root bindings.
func InitializeAdmin(ctx context.Context, db *gorm.DB, input AdminInitInput) (*model.Admin, error) {
	var current model.Admin
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var operator model.Role
		query := tx.Where("code = ?", "operator").First(&operator)
		if errors.Is(query.Error, gorm.ErrRecordNotFound) {
			description := "默认普通管理员角色"
			operator = model.Role{Code: "operator", Name: "普通管理员", Description: &description, IsActive: true, IsSystem: true, IsProtected: true}
			if err := tx.Create(&operator).Error; err != nil {
				return err
			}
		} else if query.Error != nil {
			return query.Error
		} else if err := tx.Model(&model.Role{}).Where("id = ?", operator.ID).Updates(map[string]any{
			"is_active": true, "is_system": true, "is_protected": true, "deleted_at": nil,
		}).Error; err != nil {
			return err
		}

		var admins []model.Admin
		if err := tx.Where("is_root = ? AND deleted_at IS NULL", false).Find(&admins).Error; err != nil {
			return err
		}
		for _, admin := range admins {
			var relation model.AdminRoleAssignment
			relationQuery := tx.Where("admin_id = ? AND role_id = ?", admin.ID, operator.ID).First(&relation)
			if errors.Is(relationQuery.Error, gorm.ErrRecordNotFound) {
				if err := tx.Create(&model.AdminRoleAssignment{AdminID: admin.ID, RoleID: operator.ID}).Error; err != nil {
					return err
				}
				continue
			}
			if relationQuery.Error != nil {
				return relationQuery.Error
			}
		}

		query = tx.Where("username = ?", input.Username).First(&current)
		if errors.Is(query.Error, gorm.ErrRecordNotFound) {
			current = model.Admin{Username: input.Username, PasswordHash: input.PasswordHash, PasswordSalt: input.PasswordSalt, IsActive: true, IsRoot: true}
			return tx.Create(&current).Error
		}
		if query.Error != nil {
			return query.Error
		}
		return tx.Model(&model.Admin{}).Where("id = ?", current.ID).Updates(map[string]any{
			"password_hash": input.PasswordHash,
			"password_salt": input.PasswordSalt,
			"is_active":     true,
			"is_root":       true,
			"deleted_at":    nil,
		}).Error
	})
	if err != nil {
		return nil, err
	}
	var restored model.Admin
	if err := db.WithContext(ctx).Where("id = ?", current.ID).First(&restored).Error; err != nil {
		return nil, err
	}
	return &restored, nil
}
