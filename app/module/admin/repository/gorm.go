package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/database"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/admin/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/admin/dto"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type GormRepository struct{ db *gorm.DB }

// NewGormRepository creates a GORM-backed administrator repository.
func NewGormRepository(db *gorm.DB) *GormRepository { return &GormRepository{db: db} }

func (r *GormRepository) FindByID(ctx context.Context, id uint64) (*model.Admin, error) {
	var item model.Admin
	if err := database.Handle(ctx, r.db).Where("id = ? AND deleted_at IS NULL", id).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *GormRepository) FindByUsername(ctx context.Context, username string) (*model.Admin, error) {
	var item model.Admin
	if err := database.Handle(ctx, r.db).Where("username = ? AND deleted_at IS NULL", username).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *GormRepository) FindByUsernameIncludingDeleted(ctx context.Context, username string) (*model.Admin, error) {
	var item model.Admin
	if err := database.Handle(ctx, r.db).Where("username = ?", username).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *GormRepository) List(ctx context.Context, query dto.ListQuery) ([]model.Admin, int64, error) {
	db := database.Handle(ctx, r.db).Model(&model.Admin{}).Where("deleted_at IS NULL")
	if value := strings.TrimSpace(query.ID); value != "" {
		db = db.Where("CAST(id AS CHAR) LIKE ?", "%"+value+"%")
	}
	if value := strings.TrimSpace(query.Username); value != "" {
		db = db.Where("username LIKE ?", "%"+value+"%")
	}
	if query.IsActive != nil {
		db = db.Where("is_active = ?", *query.IsActive)
	}
	if query.IsRoot != nil {
		db = db.Where("is_root = ?", *query.IsRoot)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.Admin
	if err := db.Order("gmt_create DESC").Order("id DESC").Offset((query.Page - 1) * query.PageSize).Limit(query.PageSize).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *GormRepository) Create(ctx context.Context, item *model.Admin) (*model.Admin, error) {
	if err := database.Handle(ctx, r.db).Create(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

func (r *GormRepository) Update(ctx context.Context, id uint64, patch contract.AdminPatch) (*model.Admin, error) {
	updates := map[string]any{}
	if patch.Username != nil {
		updates["username"] = *patch.Username
	} else if patch.UsernameNull {
		updates["username"] = nil
	}
	if patch.PasswordHash != nil {
		updates["password_hash"] = *patch.PasswordHash
	}
	if patch.PasswordSalt != nil {
		updates["password_salt"] = *patch.PasswordSalt
	}
	if patch.IsActive != nil {
		updates["is_active"] = *patch.IsActive
	} else if patch.IsActiveNull {
		updates["is_active"] = nil
	}
	if patch.IsRoot != nil {
		updates["is_root"] = *patch.IsRoot
	} else if patch.IsRootNull {
		updates["is_root"] = nil
	}
	if len(updates) == 0 {
		return r.FindByID(ctx, id)
	}
	if err := database.Handle(ctx, r.db).Model(&model.Admin{}).Where("id = ? AND deleted_at IS NULL", id).Updates(updates).Error; err != nil {
		return nil, err
	}
	return r.FindByID(ctx, id)
}

func (r *GormRepository) Restore(ctx context.Context, id uint64, patch contract.AdminPatch) (*model.Admin, error) {
	updates := map[string]any{"deleted_at": nil}
	if patch.Username != nil {
		updates["username"] = *patch.Username
	}
	if patch.PasswordHash != nil {
		updates["password_hash"] = *patch.PasswordHash
	}
	if patch.PasswordSalt != nil {
		updates["password_salt"] = *patch.PasswordSalt
	}
	if patch.IsActive != nil {
		updates["is_active"] = *patch.IsActive
	}
	if patch.IsRoot != nil {
		updates["is_root"] = *patch.IsRoot
	}
	if err := database.Handle(ctx, r.db).Model(&model.Admin{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return nil, err
	}
	var item model.Admin
	if err := database.Handle(ctx, r.db).Where("id = ?", id).First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *GormRepository) SoftDelete(ctx context.Context, id uint64) error {
	now := time.Now().UTC()
	return database.Transaction(ctx, r.db, func(txctx context.Context) error {
		db := database.Handle(txctx, r.db)
		if err := db.Model(&model.Admin{}).Where("id = ? AND deleted_at IS NULL", id).Updates(map[string]any{"deleted_at": now, "is_active": false}).Error; err != nil {
			return err
		}
		return db.Where("admin_id = ?", id).Delete(&model.AdminRoleAssignment{}).Error
	})
}

func (r *GormRepository) CountActiveRoots(ctx context.Context) (int64, error) {
	var count int64
	err := database.Handle(ctx, r.db).Model(&model.Admin{}).Where("deleted_at IS NULL AND is_active = ? AND is_root = ?", true, true).Count(&count).Error
	return count, err
}

func (r *GormRepository) ListRoleIDs(ctx context.Context, adminID uint64) ([]uint64, error) {
	var items []model.AdminRoleAssignment
	if err := database.Handle(ctx, r.db).Where("admin_id = ?", adminID).Order("role_id ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	ids := make([]uint64, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.RoleID)
	}
	return ids, nil
}

func (r *GormRepository) ListRoleIDsByAdminIDs(ctx context.Context, adminIDs []uint64) (map[uint64][]uint64, error) {
	result := make(map[uint64][]uint64)
	if len(adminIDs) == 0 {
		return result, nil
	}
	var items []model.AdminRoleAssignment
	if err := database.Handle(ctx, r.db).Where("admin_id IN ?", adminIDs).Order("admin_id ASC").Order("role_id ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	for _, item := range items {
		result[item.AdminID] = append(result[item.AdminID], item.RoleID)
	}
	return result, nil
}

func (r *GormRepository) ListNonRootIDs(ctx context.Context) ([]uint64, error) {
	var ids []uint64
	err := database.Handle(ctx, r.db).Model(&model.Admin{}).Where("deleted_at IS NULL AND is_root = ?", false).Pluck("id", &ids).Error
	return ids, err
}

func (r *GormRepository) BindRole(ctx context.Context, adminID, roleID uint64) error {
	return database.Handle(ctx, r.db).Create(&model.AdminRoleAssignment{AdminID: adminID, RoleID: roleID}).Error
}

func (r *GormRepository) UnbindRole(ctx context.Context, adminID, roleID uint64) error {
	return database.Handle(ctx, r.db).Where("admin_id = ? AND role_id = ?", adminID, roleID).Delete(&model.AdminRoleAssignment{}).Error
}

// Transaction runs administrator mutations inside the shared database transaction.
func (r *GormRepository) Transaction(ctx context.Context, work func(context.Context, contract.Repository) error) error {
	return database.Transaction(ctx, r.db, func(txctx context.Context) error {
		return work(txctx, r)
	})
}

// RootTransaction serializes last-active-root checks with a row-level lock in MySQL.
func (r *GormRepository) RootTransaction(ctx context.Context, work func(context.Context, contract.Repository) error) error {
	return database.Transaction(ctx, r.db, func(txctx context.Context) error {
		var ids []uint64
		if err := database.Handle(txctx, r.db).Model(&model.Admin{}).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("deleted_at IS NULL AND is_active = ? AND is_root = ?", true, true).
			Order("id ASC").Pluck("id", &ids).Error; err != nil {
			return err
		}
		return work(txctx, r)
	})
}
