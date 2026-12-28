package dto

// RefreshKind identifies the account type expected by a refresh endpoint.
type RefreshKind string

const (
	RefreshKindAdmin RefreshKind = "admin"
	RefreshKindUser  RefreshKind = "user"
)

// PublicKeyResponse contains the RSA public key used by administrator login.
type PublicKeyResponse struct {
	PublicKey string `json:"publicKey"`
}

// AdminLoginRequest contains administrator credentials.
type AdminLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// RefreshRequest contains a refresh token.
type RefreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

// WechatLoginRequest contains a WeChat login code and optional profile fields.
type WechatLoginRequest struct {
	Code      string  `json:"code"`
	Nickname  string  `json:"nickname"`
	AvatarURL *string `json:"avatarUrl"`
}

// DevelopmentLoginRequest contains an optional development nickname.
type DevelopmentLoginRequest struct {
	Nickname string `json:"nickname"`
}

// TokenResponse is returned by login and refresh endpoints.
type TokenResponse struct {
	AccessToken           string         `json:"accessToken"`
	RefreshToken          string         `json:"refreshToken"`
	TokenType             string         `json:"tokenType"`
	AccessTokenExpiresIn  int64          `json:"accessTokenExpiresIn"`
	RefreshTokenExpiresIn int64          `json:"refreshTokenExpiresIn"`
	Admin                 *AdminResponse `json:"admin,omitempty"`
	User                  *UserResponse  `json:"user,omitempty"`
}

// AdminResponse is the public administrator identity returned after authentication.
type AdminResponse struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	IsRoot   bool   `json:"isRoot"`
	Role     string `json:"role"`
}

// UserResponse is the public user identity returned after authentication.
type UserResponse struct {
	ID        string  `json:"id"`
	Nickname  *string `json:"nickname"`
	AvatarURL *string `json:"avatarUrl"`
	Role      string  `json:"role"`
}
