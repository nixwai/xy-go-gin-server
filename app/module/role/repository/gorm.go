package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/database"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/role/dto"
	"gorm.io/gorm"
)

// GormRepository 使用 GORM 持久化角色及角色权限关联。
type GormRepository struct{ db *gorm.DB }

// NewGormRepository 创建基于 GORM 的角色仓储。
func NewGormRepository(db *gorm.DB) *GormRepository { return &GormRepository{db: db} }

// List 按筛选条件分页查询未删除角色并填充权限投影。
func (r *GormRepository) List(ctx context.Context, query dto.ListQuery) ([]model.Role, int64, error) {
	db := database.Handle(ctx, r.db).Model(&model.Role{}).Where("deleted_at IS NULL")
	if query.Code != "" {
		db = db.Where("code LIKE ?", "%"+strings.TrimSpace(query.Code)+"%")
	}
	if query.Name != "" {
		db = db.Where("name LIKE ?", "%"+strings.TrimSpace(query.Name)+"%")
	}
	if query.IsActive != nil {
		db = db.Where("is_active = ?", *query.IsActive)
	}
	if query.IsSystem != nil {
		db = db.Where("is_system = ?", *query.IsSystem)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.Role
	if err := db.Order("gmt_create DESC").Order("id DESC").Offset((query.Page - 1) * query.PageSize).Limit(query.PageSize).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	if err := r.fillPermissionIDs(ctx, items); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// FindByID 返回未删除角色及权限投影；不存在时返回 nil。
func (r *GormRepository) FindByID(ctx context.Context, id uint64) (*model.Role, error) {
	var item model.Role
	if err := database.Handle(ctx, r.db).Where("id = ? AND deleted_at IS NULL", id).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	if err := r.fillPermissionIDs(ctx, []model.Role{item}); err != nil {
		return nil, err
	}
	return &item, nil
}

// FindByIDs 按输入顺序返回未删除角色及权限投影。
func (r *GormRepository) FindByIDs(ctx context.Context, ids []uint64) ([]model.Role, error) {
	if len(ids) == 0 {
		return []model.Role{}, nil
	}
	var items []model.Role
	if err := database.Handle(ctx, r.db).Where("id IN ? AND deleted_at IS NULL", ids).Find(&items).Error; err != nil {
		return nil, err
	}
	if err := r.fillPermissionIDs(ctx, items); err != nil {
		return nil, err
	}
	byID := make(map[uint64]model.Role, len(items))
	for _, item := range items {
		byID[item.ID] = item
	}
	result := make([]model.Role, 0, len(ids))
	for _, id := range ids {
		if item, ok := byID[id]; ok {
			result = append(result, item)
		}
	}
	return result, nil
}

// FindByCode 按编码返回未删除角色及权限投影；不存在时返回 nil。
func (r *GormRepository) FindByCode(ctx context.Context, code string) (*model.Role, error) {
	var item model.Role
	if err := database.Handle(ctx, r.db).Where("code = ? AND deleted_at IS NULL", code).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	if err := r.fillPermissionIDs(ctx, []model.Role{item}); err != nil {
		return nil, err
	}
	return &item, nil
}

// FindByCodeIncludingDeleted 按编码查询角色，包含已软删除记录。
func (r *GormRepository) FindByCodeIncludingDeleted(ctx context.Context, code string) (*model.Role, error) {
	var item model.Role
	if err := database.Handle(ctx, r.db).Where("code = ?", code).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

// Create 创建角色并返回写入后的记录。
func (r *GormRepository) Create(ctx context.Context, item *model.Role) (*model.Role, error) {
	if err := database.Handle(ctx, r.db).Create(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

// Restore 清除软删除标记并应用变更字段，返回恢复后的记录。
func (r *GormRepository) Restore(ctx context.Context, id uint64, changes map[string]any) (*model.Role, error) {
	updates := make(map[string]any, len(changes)+1)
	for key, value := range changes {
		updates[key] = value
	}
	updates["deleted_at"] = nil
	if err := database.Handle(ctx, r.db).Model(&model.Role{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return nil, err
	}
	var item model.Role
	if err := database.Handle(ctx, r.db).Where("id = ?", id).First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

// Update 更新未删除角色并返回最新记录。
func (r *GormRepository) Update(ctx context.Context, id uint64, changes map[string]any) (*model.Role, error) {
	if err := database.Handle(ctx, r.db).Model(&model.Role{}).Where("id = ? AND deleted_at IS NULL", id).Updates(changes).Error; err != nil {
		return nil, err
	}
	return r.FindByID(ctx, id)
}

// SoftDelete 标记角色已删除、停用并移除权限及管理员角色关联。
func (r *GormRepository) SoftDelete(ctx context.Context, id uint64) error {
	now := time.Now().UTC()
	return database.Transaction(ctx, r.db, func(txctx context.Context) error {
		db := database.Handle(txctx, r.db)
		if err := db.Model(&model.Role{}).Where("id = ? AND deleted_at IS NULL", id).Updates(map[string]any{"deleted_at": now, "is_active": false}).Error; err != nil {
			return err
		}
		if err := db.Where("role_id = ?", id).Delete(&model.RolePermissionAssignment{}).Error; err != nil {
			return err
		}
		return db.Where("role_id = ?", id).Delete(&model.AdminRoleAssignment{}).Error
	})
}

// BindPermissions 在事务中为角色批量写入权限关联。
func (r *GormRepository) BindPermissions(ctx context.Context, roleID uint64, permissionIDs []uint64) error {
	return database.Transaction(ctx, r.db, func(txctx context.Context) error {
		db := database.Handle(txctx, r.db)
		for _, id := range permissionIDs {
			if err := db.Create(&model.RolePermissionAssignment{RoleID: roleID, PermissionID: id}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// UnbindPermissions 批量移除角色权限关联。
func (r *GormRepository) UnbindPermissions(ctx context.Context, roleID uint64, permissionIDs []uint64) error {
	return database.Handle(ctx, r.db).Where("role_id = ? AND permission_id IN ?", roleID, permissionIDs).Delete(&model.RolePermissionAssignment{}).Error
}
func (r *GormRepository) fillPermissionIDs(ctx context.Context, items []model.Role) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]uint64, 0)
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	var relations []model.RolePermissionAssignment
	if err := database.Handle(ctx, r.db).Where("role_id IN ?", ids).Order("id ASC").Find(&relations).Error; err != nil {
		return err
	}
	byRole := make(map[uint64][]uint64)
	for _, item := range relations {
		byRole[item.RoleID] = append(byRole[item.RoleID], item.PermissionID)
	}
	for i := range items {
		items[i].PermissionIDs = byRole[items[i].ID]
	}
	return nil
}
