package security_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"testing"

	"github.com/nixwai/xy-go-gin-server/app/security"
)

// TestPasswordTransportUsesRSAOAEPWithSHA256 验证密码传输使用 RSA-OAEP-SHA256。
func TestPasswordTransportUsesRSAOAEPWithSHA256(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	privatePEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	transport, err := security.NewPasswordTransport(string(privatePEM))
	if err != nil {
		t.Fatal(err)
	}
	publicDER, err := x509.ParsePKIXPublicKey(mustDecodePEM(t, transport.PublicKey()))
	if err != nil {
		t.Fatal(err)
	}
	publicKey := publicDER.(*rsa.PublicKey)
	encrypted, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, publicKey, []byte("Password123"), nil)
	if err != nil {
		t.Fatal(err)
	}
	plaintext, err := transport.DecryptPassword(encodeBase64(encrypted))
	if err != nil {
		t.Fatal(err)
	}
	if plaintext != "Password123" {
		t.Fatalf("plaintext = %q", plaintext)
	}
}

func mustDecodePEM(t *testing.T, value string) []byte {
	t.Helper()
	block, _ := pem.Decode([]byte(value))
	if block == nil {
		t.Fatal("expected PEM public key")
	}
	return block.Bytes
}

func encodeBase64(value []byte) string {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	output := make([]byte, 0, (len(value)+2)/3*4)
	for i := 0; i < len(value); i += 3 {
		var n uint32 = uint32(value[i]) << 16
		count := 1
		if i+1 < len(value) {
			n |= uint32(value[i+1]) << 8
			count++
		}
		if i+2 < len(value) {
			n |= uint32(value[i+2])
			count++
		}
		output = append(output, alphabet[(n>>18)&63], alphabet[(n>>12)&63])
		if count > 1 {
			output = append(output, alphabet[(n>>6)&63])
		} else {
			output = append(output, '=')
		}
		if count > 2 {
			output = append(output, alphabet[n&63])
		} else {
			output = append(output, '=')
		}
	}
	return string(output)
}
