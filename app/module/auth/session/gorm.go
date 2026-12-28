package session

import (
	"context"
	"errors"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/database"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/auth/contract"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// GormSessionStore 通过共享数据库上下文持久化刷新令牌会话。
type GormSessionStore struct{ db *gorm.DB }

// NewGormSessionStore 创建基于 GORM 的会话存储。
func NewGormSessionStore(db *gorm.DB) *GormSessionStore { return &GormSessionStore{db: db} }

// Create 将刷新令牌会话写入对应角色的表。
func (s *GormSessionStore) Create(ctx context.Context, session *model.Session) (*model.Session, error) {
	if session == nil {
		return nil, errors.New("会话不能为空")
	}
	switch session.Role {
	case middleware.Admin:
		value := model.AdminSession{AdminID: session.SubjectID, SessionFamilyID: session.SessionFamilyID, TokenHash: session.TokenHash, ExpiresAt: session.ExpiresAt}
		if err := sessionDB(ctx, s.db).Create(&value).Error; err != nil {
			return nil, err
		}
		return fromAdminSession(value), nil
	case middleware.User:
		value := model.UserSession{UserID: session.SubjectID, SessionFamilyID: session.SessionFamilyID, TokenHash: session.TokenHash, ExpiresAt: session.ExpiresAt}
		if err := sessionDB(ctx, s.db).Create(&value).Error; err != nil {
			return nil, err
		}
		return fromUserSession(value), nil
	default:
		return nil, errors.New("会话角色无效")
	}
}

// FindByTokenHash 在单个角色表中按刷新令牌摘要查询会话。
func (s *GormSessionStore) FindByTokenHash(ctx context.Context, role, tokenHash string) (*model.Session, error) {
	switch role {
	case middleware.Admin:
		var value model.AdminSession
		err := sessionDB(ctx, s.db).Where("token_hash = ?", tokenHash).First(&value).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		return fromAdminSession(value), nil
	case middleware.User:
		var value model.UserSession
		err := sessionDB(ctx, s.db).Where("token_hash = ?", tokenHash).First(&value).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		return fromUserSession(value), nil
	default:
		return nil, nil
	}
}

// Rotate 在单个事务中消费旧会话并创建替代会话。
func (s *GormSessionStore) Rotate(ctx context.Context, role string, sessionID uint64, replacement *model.Session, now time.Time) (contract.RotationStatus, error) {
	if replacement == nil || replacement.Role != role {
		return contract.RotationMissing, errors.New("替代会话无效")
	}
	status := contract.RotationMissing
	err := sessionTransaction(ctx, s.db, func(txctx context.Context, tx *gorm.DB) error {
		switch role {
		case middleware.Admin:
			var current model.AdminSession
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&current, sessionID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					status = contract.RotationMissing
					return nil
				}
				return err
			}
			if current.RevokedAt != nil {
				status = contract.RotationReplayed
				return nil
			}
			if !current.ExpiresAt.After(now) {
				current.RevokedAt = timePtr(now)
				current.LastUsedAt = timePtr(now)
				current.UpdatedAt = now
				if err := tx.Save(&current).Error; err != nil {
					return err
				}
				status = contract.RotationExpired
				return nil
			}
			next := model.AdminSession{AdminID: replacement.SubjectID, SessionFamilyID: replacement.SessionFamilyID, TokenHash: replacement.TokenHash, ExpiresAt: replacement.ExpiresAt}
			if err := tx.Create(&next).Error; err != nil {
				return err
			}
			current.RevokedAt = timePtr(now)
			current.LastUsedAt = timePtr(now)
			current.ReplacedBySessionID = &next.ID
			current.UpdatedAt = now
			if err := tx.Save(&current).Error; err != nil {
				return err
			}
			status = contract.RotationRotated
			return nil
		case middleware.User:
			var current model.UserSession
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&current, sessionID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					status = contract.RotationMissing
					return nil
				}
				return err
			}
			if current.RevokedAt != nil {
				status = contract.RotationReplayed
				return nil
			}
			if !current.ExpiresAt.After(now) {
				current.RevokedAt = timePtr(now)
				current.LastUsedAt = timePtr(now)
				current.UpdatedAt = now
				if err := tx.Save(&current).Error; err != nil {
					return err
				}
				status = contract.RotationExpired
				return nil
			}
			next := model.UserSession{UserID: replacement.SubjectID, SessionFamilyID: replacement.SessionFamilyID, TokenHash: replacement.TokenHash, ExpiresAt: replacement.ExpiresAt}
			if err := tx.Create(&next).Error; err != nil {
				return err
			}
			current.RevokedAt = timePtr(now)
			current.LastUsedAt = timePtr(now)
			current.ReplacedBySessionID = &next.ID
			current.UpdatedAt = now
			if err := tx.Save(&current).Error; err != nil {
				return err
			}
			status = contract.RotationRotated
			return nil
		default:
			status = contract.RotationMissing
			return nil
		}
	})
	return status, err
}

// RevokeByTokenHash 在单个角色表中幂等撤销指定刷新令牌摘要。
func (s *GormSessionStore) RevokeByTokenHash(ctx context.Context, role, tokenHash string, now time.Time) (bool, error) {
	switch role {
	case middleware.Admin:
		var current model.AdminSession
		tx := sessionDB(ctx, s.db).Where("token_hash = ?", tokenHash).First(&current)
		if errors.Is(tx.Error, gorm.ErrRecordNotFound) {
			return false, nil
		}
		if tx.Error != nil {
			return false, tx.Error
		}
		if current.RevokedAt != nil {
			return true, nil
		}
		return true, sessionDB(ctx, s.db).Model(&current).Updates(map[string]any{"revoked_at": now, "last_used_at": now}).Error
	case middleware.User:
		var current model.UserSession
		tx := sessionDB(ctx, s.db).Where("token_hash = ?", tokenHash).First(&current)
		if errors.Is(tx.Error, gorm.ErrRecordNotFound) {
			return false, nil
		}
		if tx.Error != nil {
			return false, tx.Error
		}
		if current.RevokedAt != nil {
			return true, nil
		}
		return true, sessionDB(ctx, s.db).Model(&current).Updates(map[string]any{"revoked_at": now, "last_used_at": now}).Error
	default:
		return false, nil
	}
}

// RevokeByFamily 撤销单个角色下指定令牌族的全部有效会话。
func (s *GormSessionStore) RevokeByFamily(ctx context.Context, role, familyID string, now time.Time) error {
	switch role {
	case middleware.Admin:
		return sessionDB(ctx, s.db).Model(&model.AdminSession{}).Where("session_family_id = ? AND revoked_at IS NULL", familyID).Updates(map[string]any{"revoked_at": now, "last_used_at": now}).Error
	case middleware.User:
		return sessionDB(ctx, s.db).Model(&model.UserSession{}).Where("session_family_id = ? AND revoked_at IS NULL", familyID).Updates(map[string]any{"revoked_at": now, "last_used_at": now}).Error
	default:
		return nil
	}
}

// RevokeBySubject 撤销指定账号在其角色表中的全部有效会话。
func (s *GormSessionStore) RevokeBySubject(ctx context.Context, role string, subjectID uint64, now time.Time) error {
	switch role {
	case middleware.Admin:
		return sessionDB(ctx, s.db).Model(&model.AdminSession{}).Where("admin_id = ? AND revoked_at IS NULL", subjectID).Updates(map[string]any{"revoked_at": now, "last_used_at": now}).Error
	case middleware.User:
		return sessionDB(ctx, s.db).Model(&model.UserSession{}).Where("user_id = ? AND revoked_at IS NULL", subjectID).Updates(map[string]any{"revoked_at": now, "last_used_at": now}).Error
	default:
		return nil
	}
}

// DeleteExpiredFamilies 从管理员和用户会话表中删除在保留截止时间后无有效会话的令牌族。
func (s *GormSessionStore) DeleteExpiredFamilies(ctx context.Context, now, cutoff time.Time, limit int) (int, error) {
	if limit <= 0 {
		return 0, nil
	}
	deleted := 0
	err := sessionTransaction(ctx, s.db, func(txctx context.Context, tx *gorm.DB) error {
		for _, role := range []string{middleware.Admin, middleware.User} {
			type familyRow struct {
				SessionFamilyID string `gorm:"column:session_family_id"`
			}
			query := tx.Model(&model.AdminSession{})
			if role == middleware.User {
				query = tx.Model(&model.UserSession{})
			}
			var rows []familyRow
			if err := query.Select("session_family_id").
				Group("session_family_id").
				Having("MAX(expires_at) <= ?", cutoff).
				Having("SUM(CASE WHEN revoked_at IS NULL AND expires_at > ? THEN 1 ELSE 0 END) = 0", now).
				Order("MIN(id) ASC").
				Limit(limit).
				Scan(&rows).Error; err != nil {
				return err
			}
			families := make([]string, 0, len(rows))
			for _, row := range rows {
				if row.SessionFamilyID != "" {
					families = append(families, row.SessionFamilyID)
				}
			}
			if len(families) == 0 {
				continue
			}
			var result *gorm.DB
			if role == middleware.Admin {
				result = tx.Where("session_family_id IN ?", families).Delete(&model.AdminSession{})
			} else {
				result = tx.Where("session_family_id IN ?", families).Delete(&model.UserSession{})
			}
			if result.Error != nil {
				return result.Error
			}
			deleted += int(result.RowsAffected)
		}
		return nil
	})
	return deleted, err
}

func fromAdminSession(value model.AdminSession) *model.Session {
	return &model.Session{ID: value.ID, SubjectID: value.AdminID, Role: middleware.Admin, SessionFamilyID: value.SessionFamilyID, TokenHash: value.TokenHash, ExpiresAt: value.ExpiresAt, RevokedAt: value.RevokedAt, ReplacedBySessionID: value.ReplacedBySessionID, CreatedAt: value.CreatedAt, UpdatedAt: value.UpdatedAt, LastUsedAt: value.LastUsedAt}
}
func fromUserSession(value model.UserSession) *model.Session {
	return &model.Session{ID: value.ID, SubjectID: value.UserID, Role: middleware.User, SessionFamilyID: value.SessionFamilyID, TokenHash: value.TokenHash, ExpiresAt: value.ExpiresAt, RevokedAt: value.RevokedAt, ReplacedBySessionID: value.ReplacedBySessionID, CreatedAt: value.CreatedAt, UpdatedAt: value.UpdatedAt, LastUsedAt: value.LastUsedAt}
}

func timePtr(value time.Time) *time.Time { return &value }

func sessionDB(ctx context.Context, db *gorm.DB) *gorm.DB { return database.Handle(ctx, db) }
func sessionTransaction(ctx context.Context, db *gorm.DB, work func(context.Context, *gorm.DB) error) error {
	return database.Transaction(ctx, db, func(txctx context.Context) error { return work(txctx, database.Handle(txctx, db)) })
}
