package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
)

const encPrefix = "enc:v1:"

// TokenCipher encrypts and decrypts stored Instagram access tokens with AES-256-GCM.
// If no key is provided (local dev), tokens pass through unencrypted with a clear warning at startup.
type TokenCipher struct {
	aead cipher.AEAD
}

func NewTokenCipher(hexKey string) (*TokenCipher, error) {
	if strings.TrimSpace(hexKey) == "" {
		return &TokenCipher{}, nil
	}
	key, err := hex.DecodeString(hexKey)
	if err != nil || len(key) != 32 {
		return nil, errors.New("encryption key must be 32 bytes hex-encoded")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("aes cipher init: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("gcm init: %w", err)
	}
	return &TokenCipher{aead: aead}, nil
}

func (tc *TokenCipher) Enabled() bool {
	return tc != nil && tc.aead != nil
}

func (tc *TokenCipher) Encrypt(plaintext string) (string, error) {
	if !tc.Enabled() || plaintext == "" {
		return plaintext, nil
	}
	nonce := make([]byte, tc.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}
	sealed := tc.aead.Seal(nonce, nonce, []byte(plaintext), nil)
	return encPrefix + base64.StdEncoding.EncodeToString(sealed), nil
}

func (tc *TokenCipher) Decrypt(ciphertext string) (string, error) {
	if !strings.HasPrefix(ciphertext, encPrefix) {
		return ciphertext, nil
	}
	if !tc.Enabled() {
		return "", errors.New("cannot decrypt token: TOKEN_ENC_KEY is not configured")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(ciphertext, encPrefix))
	if err != nil {
		return "", fmt.Errorf("decode token: %w", err)
	}
	nonceSize := tc.aead.NonceSize()
	if len(raw) < nonceSize {
		return "", errors.New("encrypted token payload is truncated")
	}
	nonce, body := raw[:nonceSize], raw[nonceSize:]
	plain, err := tc.aead.Open(nil, nonce, body, nil)
	if err != nil {
		return "", fmt.Errorf("decrypt token: %w", err)
	}
	return string(plain), nil
}

// VerifyMetaSignature validates Meta's X-Hub-Signature-256 header using constant-time HMAC-SHA256.
func VerifyMetaSignature(appSecret string, rawBody []byte, headerValue string) bool {
	if appSecret == "" || !strings.HasPrefix(headerValue, "sha256=") {
		return false
	}
	sigHex := strings.TrimPrefix(headerValue, "sha256=")
	expected, err := hex.DecodeString(sigHex)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(appSecret))
	mac.Write(rawBody)
	actual := mac.Sum(nil)
	return hmac.Equal(actual, expected)
}

// RandomSlug returns a URL-safe short random identifier for tracked redirect links.
func RandomSlug(numBytes int) (string, error) {
	if numBytes < 3 {
		numBytes = 5
	}
	buf := make([]byte, numBytes)
	if _, err := io.ReadFull(rand.Reader, buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}
