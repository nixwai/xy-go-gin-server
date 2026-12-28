package session

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/auth/contract"
)

// MemorySessionStore 是用于测试和无数据库模式的并发安全刷新令牌存储。
type MemorySessionStore struct {
	mu       sync.Mutex
	nextID   uint64
	sessions map[uint64]model.Session
}

// NewMemorySessionStore 创建空的内存会话存储。
func NewMemorySessionStore() *MemorySessionStore {
	return &MemorySessionStore{sessions: make(map[uint64]model.Session)}
}

// Create 保存会话副本并分配内存 ID。
func (s *MemorySessionStore) Create(_ context.Context, session *model.Session) (*model.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if session == nil {
		return nil, errors.New("会话不能为空")
	}
	s.nextID++
	now := time.Now().UTC()
	value := *session
	value.ID = s.nextID
	value.CreatedAt = now
	value.UpdatedAt = now
	s.sessions[value.ID] = value
	return copySession(value), nil
}

// FindByTokenHash 在单个角色内返回匹配会话的副本，包括已撤销会话以便检测重放。
func (s *MemorySessionStore) FindByTokenHash(_ context.Context, role, tokenHash string) (*model.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, item := range s.sessions {
		if item.Role == role && item.TokenHash == tokenHash {
			return copySession(item), nil
		}
	}
	return nil, nil
}

// Rotate 原子地消费旧会话并创建替代会话。
func (s *MemorySessionStore) Rotate(_ context.Context, role string, sessionID uint64, replacement *model.Session, now time.Time) (contract.RotationStatus, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.sessions[sessionID]
	if !ok || current.Role != role {
		return contract.RotationMissing, nil
	}
	if current.RevokedAt != nil {
		return contract.RotationReplayed, nil
	}
	if !current.ExpiresAt.After(now) {
		value := now
		current.RevokedAt = &value
		current.LastUsedAt = &value
		current.UpdatedAt = now
		s.sessions[sessionID] = current
		return contract.RotationExpired, nil
	}
	s.nextID++
	next := *replacement
	next.ID = s.nextID
	next.Role = role
	next.CreatedAt = now
	next.UpdatedAt = now
	s.sessions[next.ID] = next
	replaced := next.ID
	current.RevokedAt = timePointer(now)
	current.LastUsedAt = timePointer(now)
	current.ReplacedBySessionID = &replaced
	current.UpdatedAt = now
	s.sessions[sessionID] = current
	return contract.RotationRotated, nil
}

// RevokeByTokenHash 在单个角色内撤销匹配令牌，并保持幂等。
func (s *MemorySessionStore) RevokeByTokenHash(_ context.Context, role, tokenHash string, now time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, item := range s.sessions {
		if item.Role == role && item.TokenHash == tokenHash {
			if item.RevokedAt == nil {
				item.RevokedAt = timePointer(now)
				item.LastUsedAt = timePointer(now)
				item.UpdatedAt = now
				s.sessions[id] = item
			}
			return true, nil
		}
	}
	return false, nil
}

// RevokeByFamily 撤销单个角色的指定令牌族内的全部有效会话。
func (s *MemorySessionStore) RevokeByFamily(_ context.Context, role, familyID string, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, item := range s.sessions {
		if item.Role == role && item.SessionFamilyID == familyID && item.RevokedAt == nil {
			item.RevokedAt = timePointer(now)
			item.LastUsedAt = timePointer(now)
			item.UpdatedAt = now
			s.sessions[id] = item
		}
	}
	return nil
}

// RevokeBySubject 撤销单个账号和角色对应的全部会话。
func (s *MemorySessionStore) RevokeBySubject(_ context.Context, role string, subjectID uint64, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, item := range s.sessions {
		if item.Role == role && item.SubjectID == subjectID && item.RevokedAt == nil {
			item.RevokedAt = timePointer(now)
			item.LastUsedAt = timePointer(now)
			item.UpdatedAt = now
			s.sessions[id] = item
		}
	}
	return nil
}

// DeleteExpiredFamilies 删除保留截止时间后已完全失效的令牌族。
func (s *MemorySessionStore) DeleteExpiredFamilies(_ context.Context, now, cutoff time.Time, limit int) (int, error) {
	if limit <= 0 {
		return 0, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	families := make(map[string][]model.Session)
	for _, item := range s.sessions {
		key := item.Role + "\x00" + item.SessionFamilyID
		families[key] = append(families[key], item)
	}
	deleted := 0
	for _, role := range []string{"admin", "user"} {
		remaining := limit
		for key, items := range families {
			if !strings.HasPrefix(key, role+"\x00") {
				continue
			}
			active := false
			latest := time.Time{}
			for _, item := range items {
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
			for _, item := range items {
				delete(s.sessions, item.ID)
				deleted++
			}
			remaining--
			if remaining == 0 {
				break
			}
		}
	}
	return deleted, nil
}

func copySession(value model.Session) *model.Session { copy := value; return &copy }

func timePointer(value time.Time) *time.Time { return &value }
