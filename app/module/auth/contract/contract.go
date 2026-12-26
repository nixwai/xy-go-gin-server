package contract

import (
	"context"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	userdto "github.com/nixwai/xy-go-gin-server/app/module/user/dto"
)

// AdminFinder is the narrow administrator lookup contract used by authentication.
type AdminFinder interface {
	FindByID(ctx context.Context, id string) (*model.Admin, error)
	FindByUsername(ctx context.Context, username string) (*model.Admin, error)
}

// UserCreateInput is the user creation input shared with authentication.
type UserCreateInput = userdto.CreateInput

// WechatIdentityInput is the WeChat upsert input shared with authentication.
type WechatIdentityInput = userdto.WechatIdentityInput

// UserStore is the narrow user persistence contract used by authentication.
type UserStore interface {
	FindByID(ctx context.Context, id string) (*model.User, error)
	FindByOpenID(ctx context.Context, openID string) (*model.User, error)
	Create(ctx context.Context, input UserCreateInput) (*model.User, error)
	UpsertWechat(ctx context.Context, input WechatIdentityInput) (*model.User, error)
}

// WechatIdentity is the trusted identity returned by a WeChat code exchange.
type WechatIdentity struct {
	OpenID  string
	UnionID string
}

// WechatProvider exchanges a one-time WeChat login code for an identity.
type WechatProvider interface {
	ExchangeCode(ctx context.Context, code string) (WechatIdentity, error)
}

// PasswordTransport is the narrow RSA-OAEP transport contract used by admin login.
type PasswordTransport interface {
	PublicKey() string
	DecryptPassword(ciphertext string) (string, error)
}

// RotationStatus describes the outcome of an atomic refresh-token rotation.
type RotationStatus string

const (
	RotationRotated  RotationStatus = "rotated"
	RotationMissing  RotationStatus = "missing"
	RotationExpired  RotationStatus = "expired"
	RotationReplayed RotationStatus = "replayed"
)

// SessionStore is the persistence contract for refresh-token sessions.
type SessionStore interface {
	Create(ctx context.Context, session *model.Session) (*model.Session, error)
	FindByTokenHash(ctx context.Context, role, tokenHash string) (*model.Session, error)
	Rotate(ctx context.Context, role string, sessionID uint64, replacement *model.Session, now time.Time) (RotationStatus, error)
	RevokeByTokenHash(ctx context.Context, role, tokenHash string, now time.Time) (bool, error)
	RevokeByFamily(ctx context.Context, role, familyID string, now time.Time) error
	RevokeBySubject(ctx context.Context, role string, subjectID uint64, now time.Time) error
	DeleteExpiredFamilies(ctx context.Context, now, cutoff time.Time, limit int) (int, error)
}
