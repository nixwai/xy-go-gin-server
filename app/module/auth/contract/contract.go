package contract

import (
	"context"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	userdto "github.com/nixwai/xy-go-gin-server/app/module/user/dto"
)

// AdminFinder 提供认证所需的管理员查询能力。
type AdminFinder interface {
	// FindByID 按 ID 查询管理员；不存在时返回 nil。
	FindByID(ctx context.Context, id string) (*model.Admin, error)
	// FindByUsername 按用户名查询管理员；不存在时返回 nil。
	FindByUsername(ctx context.Context, username string) (*model.Admin, error)
}

// UserCreateInput 是认证共用的用户创建输入。
type UserCreateInput = userdto.CreateInput

// WechatIdentityInput 是认证共用的微信身份写入输入。
type WechatIdentityInput = userdto.WechatIdentityInput

// UserStore 提供认证所需的用户持久化能力。
type UserStore interface {
	// FindByID 按 ID 查询用户；不存在时返回 nil。
	FindByID(ctx context.Context, id string) (*model.User, error)
	// FindByOpenID 按微信 open ID 查询用户；不存在时返回 nil。
	FindByOpenID(ctx context.Context, openID string) (*model.User, error)
	// Create 创建用户并返回写入后的记录。
	Create(ctx context.Context, input UserCreateInput) (*model.User, error)
	// UpsertWechat 按 open ID 创建或更新用户。
	UpsertWechat(ctx context.Context, input WechatIdentityInput) (*model.User, error)
}

// WechatIdentity 是微信登录码交换后的可信身份。
type WechatIdentity struct {
	OpenID  string
	UnionID string
}

// WechatProvider 用一次性微信登录码交换用户身份。
type WechatProvider interface {
	// ExchangeCode 用一次性登录码交换微信身份。
	ExchangeCode(ctx context.Context, code string) (WechatIdentity, error)
}

// PasswordTransport 提供管理员登录所需的 RSA-OAEP 密码传输能力。
type PasswordTransport interface {
	// PublicKey 返回管理员登录使用的 PEM 公钥。
	PublicKey() string
	// DecryptPassword 解密 RSA-OAEP-SHA256 密码密文。
	DecryptPassword(ciphertext string) (string, error)
}

// RotationStatus 描述刷新令牌原子轮换的结果。
type RotationStatus string

const (
	// RotationRotated 表示旧令牌已被消费并生成替代会话。
	RotationRotated RotationStatus = "rotated"
	// RotationMissing 表示未找到待轮换会话。
	RotationMissing RotationStatus = "missing"
	// RotationExpired 表示待轮换会话已过期，未生成替代会话。
	RotationExpired RotationStatus = "expired"
	// RotationReplayed 表示检测到已撤销会话的令牌重放。
	RotationReplayed RotationStatus = "replayed"
)

// SessionStore 提供刷新令牌会话的持久化能力。
type SessionStore interface {
	// Create 保存一条刷新令牌会话并返回写入后的记录。
	Create(ctx context.Context, session *model.Session) (*model.Session, error)
	// FindByTokenHash 在指定角色表中按令牌摘要查询会话，包含已撤销记录。
	FindByTokenHash(ctx context.Context, role, tokenHash string) (*model.Session, error)
	// Rotate 原子消费旧会话并创建替代会话，返回轮换结果。
	Rotate(ctx context.Context, role string, sessionID uint64, replacement *model.Session, now time.Time) (RotationStatus, error)
	// RevokeByTokenHash 撤销指定角色表中匹配摘要的会话，并返回是否找到该会话。
	RevokeByTokenHash(ctx context.Context, role, tokenHash string, now time.Time) (bool, error)
	// RevokeByFamily 撤销指定角色和令牌族下的全部有效会话。
	RevokeByFamily(ctx context.Context, role, familyID string, now time.Time) error
	// RevokeBySubject 撤销指定角色下某个账号的全部有效会话。
	RevokeBySubject(ctx context.Context, role string, subjectID uint64, now time.Time) error
	// DeleteExpiredFamilies 删除超过保留截止时间且无有效会话的令牌族，返回删除的会话数。
	DeleteExpiredFamilies(ctx context.Context, now, cutoff time.Time, limit int) (int, error)
}
