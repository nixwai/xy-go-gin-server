package dto

// RefreshKind 标识刷新接口期望的账号类型。
type RefreshKind string

const (
	// RefreshKindAdmin 表示管理员刷新令牌。
	RefreshKindAdmin RefreshKind = "admin"
	// RefreshKindUser 表示普通用户刷新令牌。
	RefreshKindUser RefreshKind = "user"
)

// PublicKeyResponse 保存管理员登录使用的 RSA 公钥。
type PublicKeyResponse struct {
	PublicKey string `json:"publicKey"`
}

// AdminLoginRequest 保存管理员登录凭据。
type AdminLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// RefreshRequest 保存刷新令牌。
type RefreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

// WechatLoginRequest 保存微信登录码和可选资料字段。
type WechatLoginRequest struct {
	Code      string  `json:"code"`
	Nickname  string  `json:"nickname"`
	AvatarURL *string `json:"avatarUrl"`
}

// DevelopmentLoginRequest 保存可选的开发登录昵称。
type DevelopmentLoginRequest struct {
	Nickname string `json:"nickname"`
}

// TokenResponse 是登录和刷新接口返回的令牌响应。
type TokenResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	TokenType    string `json:"tokenType"`
	// AccessTokenExpiresIn 是访问令牌有效期，单位为秒。
	AccessTokenExpiresIn int64 `json:"accessTokenExpiresIn"`
	// RefreshTokenExpiresIn 是刷新令牌有效期，单位为秒。
	RefreshTokenExpiresIn int64          `json:"refreshTokenExpiresIn"`
	Admin                 *AdminResponse `json:"admin,omitempty"`
	User                  *UserResponse  `json:"user,omitempty"`
}

// AdminResponse 是认证后返回的公开管理员身份。
type AdminResponse struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	IsRoot   bool   `json:"isRoot"`
	Role     string `json:"role"`
}

// UserResponse 是认证后返回的公开用户身份。
type UserResponse struct {
	ID        string  `json:"id"`
	Nickname  *string `json:"nickname"`
	AvatarURL *string `json:"avatarUrl"`
	Role      string  `json:"role"`
}
