package auth

import (
	"context"
	"errors"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/database"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// GormSessionStore persists refresh-token sessions through the shared database context.
type GormSessionStore struct{ db *gorm.DB }

// NewGormSessionStore constructs a GORM-backed session store.
func NewGormSessionStore(db *gorm.DB) *GormSessionStore { return &GormSessionStore{db: db} }

// Create inserts a refresh-token session into the role-specific table.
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

// FindByTokenHash finds a session by its stored refresh-token digest within one role table.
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

// Rotate consumes one session and creates its replacement in one transaction.
func (s *GormSessionStore) Rotate(ctx context.Context, role string, sessionID uint64, replacement *model.Session, now time.Time) (RotationStatus, error) {
	if replacement == nil || replacement.Role != role {
		return RotationMissing, errors.New("替代会话无效")
	}
	status := RotationMissing
	err := sessionTransaction(ctx, s.db, func(txctx context.Context, tx *gorm.DB) error {
		switch role {
		case middleware.Admin:
			var current model.AdminSession
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&current, sessionID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					status = RotationMissing
					return nil
				}
				return err
			}
			if current.RevokedAt != nil {
				status = RotationReplayed
				return nil
			}
			if !current.ExpiresAt.After(now) {
				current.RevokedAt = timePtr(now)
				current.LastUsedAt = timePtr(now)
				current.UpdatedAt = now
				if err := tx.Save(&current).Error; err != nil {
					return err
				}
				status = RotationExpired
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
			status = RotationRotated
			return nil
		case middleware.User:
			var current model.UserSession
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&current, sessionID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					status = RotationMissing
					return nil
				}
				return err
			}
			if current.RevokedAt != nil {
				status = RotationReplayed
				return nil
			}
			if !current.ExpiresAt.After(now) {
				current.RevokedAt = timePtr(now)
				current.LastUsedAt = timePtr(now)
				current.UpdatedAt = now
				if err := tx.Save(&current).Error; err != nil {
					return err
				}
				status = RotationExpired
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
			status = RotationRotated
			return nil
		default:
			status = RotationMissing
			return nil
		}
	})
	return status, err
}

// RevokeByTokenHash revokes one refresh token digest idempotently within one role table.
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

// RevokeByFamily revokes every active session in one role-specific family.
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

// RevokeBySubject revokes all active sessions for one account in its role table.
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

// DeleteExpiredFamilies removes families with no active session after the retention cutoff from both tables.
func (s *GormSessionStore) DeleteExpiredFamilies(ctx context.Context, now, cutoff time.Time, limit int) (int, error) {
	if limit <= 0 {
		return 0, nil
	}
	var admins []model.AdminSession
	if err := sessionDB(ctx, s.db).Find(&admins).Error; err != nil {
		return 0, err
	}
	var users []model.UserSession
	if err := sessionDB(ctx, s.db).Find(&users).Error; err != nil {
		return 0, err
	}
	type familyGroup struct {
		role     string
		familyID string
		latest   time.Time
		active   bool
	}
	groups := map[string]*familyGroup{}
	record := func(role, family string, revoked *time.Time, expires time.Time) {
		key := role + "\x00" + family
		group := groups[key]
		if group == nil {
			group = &familyGroup{role: role, familyID: family}
			groups[key] = group
		}
		if revoked == nil && expires.After(now) {
			group.active = true
		}
		if expires.After(group.latest) {
			group.latest = expires
		}
	}
	for _, item := range admins {
		record(middleware.Admin, item.SessionFamilyID, item.RevokedAt, item.ExpiresAt)
	}
	for _, item := range users {
		record(middleware.User, item.SessionFamilyID, item.RevokedAt, item.ExpiresAt)
	}
	deleted := 0
	err := sessionTransaction(ctx, s.db, func(txctx context.Context, tx *gorm.DB) error {
		for _, role := range []string{middleware.Admin, middleware.User} {
			remaining := limit
			for _, group := range groups {
				if group.role != role || group.active || group.latest.After(cutoff) {
					continue
				}
				var result *gorm.DB
				if role == middleware.Admin {
					result = tx.Where("session_family_id = ? AND expires_at <= ?", group.familyID, cutoff).Delete(&model.AdminSession{})
				} else {
					result = tx.Where("session_family_id = ? AND expires_at <= ?", group.familyID, cutoff).Delete(&model.UserSession{})
				}
				if result.Error != nil {
					return result.Error
				}
				deleted += int(result.RowsAffected)
				remaining--
				if remaining == 0 {
					break
				}
			}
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
