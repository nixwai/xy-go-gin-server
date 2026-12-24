package auth

import (
	"context"
	"errors"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/database"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// GormSessionStore persists refresh-token sessions through the shared database context.
type GormSessionStore struct{ db *gorm.DB }

// NewGormSessionStore constructs a GORM-backed session store.
func NewGormSessionStore(db *gorm.DB) *GormSessionStore { return &GormSessionStore{db: db} }

// Create inserts a refresh-token session.
func (s *GormSessionStore) Create(ctx context.Context, session *model.Session) (*model.Session, error) {
	if session == nil {
		return nil, errors.New("会话不能为空")
	}
	value := *session
	if err := sessionDB(ctx, s.db).Create(&value).Error; err != nil {
		return nil, err
	}
	return &value, nil
}

// FindByTokenHash finds a session by its stored refresh-token digest.
func (s *GormSessionStore) FindByTokenHash(ctx context.Context, tokenHash string) (*model.Session, error) {
	var value model.Session
	err := sessionDB(ctx, s.db).Where("token_hash = ?", tokenHash).First(&value).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &value, nil
}

// Rotate consumes one session and creates its replacement in one transaction.
func (s *GormSessionStore) Rotate(ctx context.Context, sessionID uint64, replacement *model.Session, now time.Time) (RotationStatus, error) {
	if replacement == nil {
		return RotationMissing, errors.New("替代会话不能为空")
	}
	status := RotationMissing
	err := sessionTransaction(ctx, s.db, func(txctx context.Context, tx *gorm.DB) error {

		var current model.Session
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
			if err := tx.Save(&current).Error; err != nil {
				return err
			}
			status = RotationExpired
			return nil
		}
		next := *replacement
		next.ID = 0
		next.CreatedAt = now
		next.UpdatedAt = now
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
	})
	return status, err
}

// RevokeByTokenHash revokes one refresh token digest idempotently.
func (s *GormSessionStore) RevokeByTokenHash(ctx context.Context, tokenHash string, now time.Time) (bool, error) {
	var current model.Session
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
}

// RevokeByFamily revokes every active session in one family.
func (s *GormSessionStore) RevokeByFamily(ctx context.Context, familyID string, now time.Time) error {
	return sessionDB(ctx, s.db).Model(&model.Session{}).Where("session_family_id = ? AND revoked_at IS NULL", familyID).Updates(map[string]any{"revoked_at": now, "last_used_at": now}).Error
}

// RevokeBySubject revokes all active sessions for an account and role.
func (s *GormSessionStore) RevokeBySubject(ctx context.Context, role string, subjectID uint64, now time.Time) error {
	return sessionDB(ctx, s.db).Model(&model.Session{}).Where("role = ? AND subject_id = ? AND revoked_at IS NULL", role, subjectID).Updates(map[string]any{"revoked_at": now, "last_used_at": now}).Error
}

// DeleteExpiredFamilies removes families with no active session after the retention cutoff.
func (s *GormSessionStore) DeleteExpiredFamilies(ctx context.Context, now, cutoff time.Time, limit int) (int, error) {
	if limit <= 0 {
		return 0, nil
	}
	var items []model.Session
	if err := sessionDB(ctx, s.db).Find(&items).Error; err != nil {
		return 0, err
	}
	families := make(map[string][]model.Session)
	for _, item := range items {
		families[item.SessionFamilyID] = append(families[item.SessionFamilyID], item)
	}
	deleted := 0
	err := sessionTransaction(ctx, s.db, func(txctx context.Context, tx *gorm.DB) error {
		for family, group := range families {
			active := false
			latest := time.Time{}
			for _, item := range group {
				if item.RevokedAt == nil && item.ExpiresAt.After(now) {
					active = true
				}
				if item.ExpiresAt.After(latest) {
					latest = item.ExpiresAt
				}
			}
			if active || latest.After(cutoff) {
				continue
			}
			result := tx.Where("session_family_id = ? AND expires_at <= ?", family, cutoff).Delete(&model.Session{})
			if result.Error != nil {
				return result.Error
			}
			deleted += int(result.RowsAffected)
			limit--
			if limit == 0 {
				break
			}
		}
		return nil
	})
	return deleted, err
}

func timePtr(value time.Time) *time.Time { return &value }

func sessionDB(ctx context.Context, db *gorm.DB) *gorm.DB { return database.Handle(ctx, db) }
func sessionTransaction(ctx context.Context, db *gorm.DB, work func(context.Context, *gorm.DB) error) error {
	return database.Transaction(ctx, db, func(txctx context.Context) error { return work(txctx, database.Handle(txctx, db)) })
}
