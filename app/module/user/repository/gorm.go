package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/database"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/user/dto"
	"gorm.io/gorm"
)

// GormRepository persists users with GORM.
type GormRepository struct{ db *gorm.DB }

// NewGormRepository constructs a GORM-backed user repository.
func NewGormRepository(db *gorm.DB) *GormRepository { return &GormRepository{db: db} }

// FindByID returns a non-deleted user.
func (r *GormRepository) FindByID(ctx context.Context, id string) (*model.User, error) {
	var value model.User
	tx := userDB(ctx, r.db).Where("id = ? AND deleted_at IS NULL", strings.TrimSpace(id)).First(&value)
	if errors.Is(tx.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if tx.Error != nil {
		return nil, tx.Error
	}
	return &value, nil
}

// FindByOpenID returns a non-deleted WeChat identity.
func (r *GormRepository) FindByOpenID(ctx context.Context, openID string) (*model.User, error) {
	var value model.User
	tx := userDB(ctx, r.db).Where("open_id = ? AND deleted_at IS NULL", openID).First(&value)
	if errors.Is(tx.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if tx.Error != nil {
		return nil, tx.Error
	}
	return &value, nil
}

// Create inserts a user record.
func (r *GormRepository) Create(ctx context.Context, input dto.CreateInput) (*model.User, error) {
	value := model.User{OpenID: input.OpenID, UnionID: input.UnionID, Nickname: input.Nickname, AvatarURL: input.AvatarURL, IsActive: input.IsActive, LastLoginAt: input.LastLoginAt}
	if err := userDB(ctx, r.db).Create(&value).Error; err != nil {
		return nil, err
	}
	return &value, nil
}

// UpsertWechat creates or updates a user by open ID.
func (r *GormRepository) UpsertWechat(ctx context.Context, input dto.WechatIdentityInput) (*model.User, error) {
	loginAt := input.LastLoginAt
	if loginAt == nil {
		now := time.Now().UTC()
		loginAt = &now
	}
	var result model.User
	err := userDB(ctx, r.db).Transaction(func(tx *gorm.DB) error {
		query := tx.Where("open_id = ? AND deleted_at IS NULL", input.OpenID).First(&result)
		if query.Error == nil {
			changes := map[string]any{"last_login_at": loginAt}
			if input.UnionID != nil {
				changes["union_id"] = input.UnionID
			}
			if input.Nickname != nil {
				changes["nickname"] = input.Nickname
			}
			if input.AvatarURL != nil {
				changes["avatar_url"] = input.AvatarURL
			}
			return tx.Model(&result).Updates(changes).Error
		}
		if !errors.Is(query.Error, gorm.ErrRecordNotFound) {
			return query.Error
		}
		openID := input.OpenID
		result = model.User{OpenID: &openID, UnionID: input.UnionID, Nickname: input.Nickname, AvatarURL: input.AvatarURL, IsActive: true, LastLoginAt: loginAt}
		return tx.Create(&result).Error
	})
	if err != nil {
		if !database.IsDuplicate(err) {
			return nil, err
		}
		current, lookupErr := r.FindByOpenID(ctx, input.OpenID)
		if lookupErr != nil {
			return nil, lookupErr
		}
		if current == nil {
			return nil, err
		}
		changes := map[string]any{"last_login_at": loginAt}
		if input.UnionID != nil {
			changes["union_id"] = input.UnionID
		}
		if input.Nickname != nil {
			changes["nickname"] = input.Nickname
		}
		if input.AvatarURL != nil {
			changes["avatar_url"] = input.AvatarURL
		}
		if updateErr := userDB(ctx, r.db).Model(current).Updates(changes).Error; updateErr != nil {
			return nil, updateErr
		}
		return r.FindByOpenID(ctx, input.OpenID)
	}
	return &result, nil
}

// List returns filtered users ordered by creation time and identifier.
func (r *GormRepository) List(ctx context.Context, query dto.ListQuery) ([]model.User, int64, error) {
	db := userDB(ctx, r.db).Where("deleted_at IS NULL")
	if value := strings.TrimSpace(query.ID); value != "" {
		db = db.Where("CAST(id AS CHAR) LIKE ?", "%"+value+"%")
	}
	if value := strings.TrimSpace(query.OpenID); value != "" {
		db = db.Where("open_id LIKE ?", "%"+value+"%")
	}
	if value := strings.TrimSpace(query.UnionID); value != "" {
		db = db.Where("union_id LIKE ?", "%"+value+"%")
	}
	if value := strings.TrimSpace(query.Nickname); value != "" {
		db = db.Where("nickname LIKE ?", "%"+value+"%")
	}
	if query.IsActive != nil {
		db = db.Where("is_active = ?", *query.IsActive)
	}
	var total int64
	if err := db.Model(&model.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page := query.Page
	if page < 1 {
		page = 1
	}
	size := query.PageSize
	if size < 1 {
		size = 20
	}
	var items []model.User
	if err := db.Order("gmt_create DESC").Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// Update changes selected fields of a non-deleted user.
func (r *GormRepository) Update(ctx context.Context, id string, changes map[string]any) (*model.User, error) {
	tx := userDB(ctx, r.db).Model(&model.User{}).Where("id = ? AND deleted_at IS NULL", strings.TrimSpace(id)).Updates(changes)
	if tx.Error != nil {
		return nil, tx.Error
	}
	if tx.RowsAffected == 0 {
		return nil, errors.New("用户不存在")
	}
	return r.FindByID(ctx, id)
}

func userDB(ctx context.Context, db *gorm.DB) *gorm.DB { return database.Handle(ctx, db) }
