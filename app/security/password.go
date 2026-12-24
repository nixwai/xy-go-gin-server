package security

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

const (
	passwordMinLength   = 8
	passwordMaxLength   = 72
	argonVersion        = 19
	argonMemory         = 64 * 1024
	argonIterations     = 3
	argonParallelism    = 1
	argonSaltLength     = 16
	argonKeyLength      = 32
	argonMaxMemory      = 256 * 1024
	argonMaxIterations  = 10
	argonMaxParallelism = 8
	argonMaxKeyLength   = 64
)

var (
	// ErrInvalidPassword indicates that a password does not satisfy the login password policy.
	ErrInvalidPassword = errors.New("密码不符合要求")
	// ErrInvalidPasswordHash indicates that a stored password hash is not a supported PHC value.
	ErrInvalidPasswordHash = errors.New("密码哈希格式无效")
)

// ValidatePassword checks the password length and required ASCII character classes.
func ValidatePassword(password string) error {
	length := utf8.RuneCountInString(password)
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

// HashPassword creates an Argon2id PHC-formatted password hash with a random salt.
func HashPassword(password string) (string, error) {
	if err := ValidatePassword(password); err != nil {
		return "", err
	}
	salt := make([]byte, argonSaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("生成密码盐失败: %w", err)
	}
	derived := argon2.IDKey([]byte(password), salt, argonIterations, argonMemory, argonParallelism, argonKeyLength)
	return strings.Join([]string{
		"$argon2id$v=" + strconv.Itoa(argonVersion),
		"m=" + strconv.Itoa(argonMemory) + ",t=" + strconv.Itoa(argonIterations) + ",p=" + strconv.Itoa(argonParallelism),
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(derived),
	}, "$"), nil
}

// VerifyPassword verifies a password against an Argon2id PHC-formatted hash.
func VerifyPassword(password, encodedHash string) bool {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v=19" {
		return false
	}
	params, ok := parseParameters(parts[3])
	if !ok || params.memory == 0 || params.memory > argonMaxMemory || params.iterations == 0 || params.iterations > argonMaxIterations || params.parallelism == 0 || params.parallelism > argonMaxParallelism || params.keyLength == 0 || params.keyLength > argonMaxKeyLength {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) == 0 {
		return false
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(expected) == 0 {
		return false
	}
	derived := argon2.IDKey([]byte(password), salt, params.iterations, params.memory, params.parallelism, params.keyLength)
	return subtle.ConstantTimeCompare(derived, expected) == 1
}

type argonParameters struct {
	memory      uint32
	iterations  uint32
	parallelism uint8
	keyLength   uint32
}

func parseParameters(value string) (argonParameters, bool) {
	var result argonParameters
	for _, part := range strings.Split(value, ",") {
		keyValue := strings.SplitN(part, "=", 2)
		if len(keyValue) != 2 {
			return argonParameters{}, false
		}
		number, err := strconv.ParseUint(keyValue[1], 10, 32)
		if err != nil {
			return argonParameters{}, false
		}
		switch keyValue[0] {
		case "m":
			result.memory = uint32(number)
		case "t":
			result.iterations = uint32(number)
		case "p":
			if number > 255 {
				return argonParameters{}, false
			}
			result.parallelism = uint8(number)
		case "l":
			result.keyLength = uint32(number)
		default:
			return argonParameters{}, false
		}
	}
	if result.keyLength == 0 {
		result.keyLength = argonKeyLength
	}
	return result, true
}
