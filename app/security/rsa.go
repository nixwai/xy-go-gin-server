package security

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"strings"
	"unicode/utf8"
)

// ErrPasswordDecrypt indicates that an RSA-OAEP password payload could not be decrypted.
var ErrPasswordDecrypt = errors.New("密码解密失败")

// PasswordTransport decrypts client password payloads and exposes the matching public key.
type PasswordTransport struct {
	privateKey *rsa.PrivateKey
	publicKey  string
}

// NewPasswordTransport parses a PEM or Base64 DER RSA private key.
func NewPasswordTransport(encodedPrivateKey string) (*PasswordTransport, error) {
	privateKey, err := parsePrivateKey(encodedPrivateKey)
	if err != nil {
		return nil, err
	}
	publicDER, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return nil, errors.New("导出 RSA 公钥失败")
	}
	return &PasswordTransport{privateKey: privateKey, publicKey: string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: publicDER}))}, nil
}

// PublicKey returns the PKIX PEM public key paired with the private key.
func (p *PasswordTransport) PublicKey() string {
	if p == nil {
		return ""
	}
	return p.publicKey
}

// DecryptPassword decrypts a Base64 RSA-OAEP-SHA256 ciphertext.
func (p *PasswordTransport) DecryptPassword(ciphertext string) (string, error) {
	if p == nil || p.privateKey == nil {
		return "", ErrPasswordDecrypt
	}
	encrypted, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil || len(encrypted) != p.privateKey.Size() {
		return "", ErrPasswordDecrypt
	}
	plaintext, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, p.privateKey, encrypted, nil)
	if err != nil || len(plaintext) == 0 || !utf8.Valid(plaintext) {
		return "", ErrPasswordDecrypt
	}
	return string(plaintext), nil
}

func parsePrivateKey(encoded string) (*rsa.PrivateKey, error) {
	raw := []byte(strings.TrimSpace(encoded))
	if block, _ := pem.Decode(raw); block != nil {
		raw = block.Bytes
	} else {
		decoded, err := base64.StdEncoding.DecodeString(string(raw))
		if err != nil {
			return nil, errors.New("RSA 私钥格式无效")
		}
		raw = decoded
	}
	if key, err := x509.ParsePKCS8PrivateKey(raw); err == nil {
		if rsaKey, ok := key.(*rsa.PrivateKey); ok && rsaKey.N.BitLen() == 2048 {
			return rsaKey, nil
		}
	}
	if key, err := x509.ParsePKCS1PrivateKey(raw); err == nil && key.N.BitLen() == 2048 {
		return key, nil
	}
	return nil, errors.New("RSA 私钥格式无效")
}
