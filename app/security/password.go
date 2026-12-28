package security

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"golang.org/x/crypto/scrypt"
)

const (
	passwordMinLength = 8
	passwordMaxLength = 72
	scryptN           = 16_384
	scryptR           = 8
	scryptP           = 1
	scryptSaltLength  = 16
	scryptKeyLength   = 64
)

var (
	// ErrInvalidPassword 表示密码不符合登录口令要求。
	ErrInvalidPassword = errors.New("密码不符合要求")
	// ErrInvalidPasswordHash 表示存储的密码哈希或盐格式无效。
	ErrInvalidPasswordHash = errors.New("密码哈希格式无效")
)

// ValidatePassword 校验密码的 UTF-16 长度以及必需的 ASCII 字符类别。
func ValidatePassword(password string) error {
	length := ginext.UTF16Length(password)
	if length < passwordMinLength || length > passwordMaxLength {
		return ErrInvalidPassword
	}
	hasLetter, hasDigit := false, false
	for _, char := range password {
		if char >= 'A' && char <= 'Z' || char >= 'a' && char <= 'z' {
			hasLetter = true
		}
		if char >= '0' && char <= '9' {
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return ErrInvalidPassword
	}
	return nil
}

// HashPassword 生成 scrypt 密码哈希和独立随机盐，并返回对应的持久化字段。
func HashPassword(password string) (hash string, salt string, err error) {
	if err := ValidatePassword(password); err != nil {
		return "", "", err
	}
	rawSalt := make([]byte, scryptSaltLength)
	if _, err := rand.Read(rawSalt); err != nil {
		return "", "", errors.New("生成密码盐失败")
	}
	derived, err := scrypt.Key([]byte(password), rawSalt, scryptN, scryptR, scryptP, scryptKeyLength)
	if err != nil {
		return "", "", errors.New("生成密码哈希失败")
	}
	return hex.EncodeToString(derived), hex.EncodeToString(rawSalt), nil
}

// VerifyPassword 校验密码是否与存储的 scrypt 哈希和盐匹配。
func VerifyPassword(password, encodedHash, encodedSalt string) bool {
	expected, err := hex.DecodeString(encodedHash)
	if err != nil || len(expected) != scryptKeyLength {
		return false
	}
	salt, err := hex.DecodeString(encodedSalt)
	if err != nil || len(salt) != scryptSaltLength {
		return false
	}
	derived, err := scrypt.Key([]byte(password), salt, scryptN, scryptR, scryptP, scryptKeyLength)
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(derived, expected) == 1
}
