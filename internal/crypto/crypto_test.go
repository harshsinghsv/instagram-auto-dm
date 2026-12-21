package crypto

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

func TestTokenCipherRoundTrip(t *testing.T) {
	keyHex := strings.Repeat("ab", 32)
	c, err := NewTokenCipher(keyHex)
	if err != nil {
		t.Fatalf("unexpected init error: %v", err)
	}
	if !c.Enabled() {
		t.Fatal("expected cipher to be enabled")
	}

	plain := "IGQVJ_super_secret_access_token_12345"
	enc, err := c.Encrypt(plain)
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}
	if enc == plain || !strings.HasPrefix(enc, "enc:v1:") {
		t.Fatalf("expected encrypted payload with prefix, got %q", enc)
	}

	dec, err := c.Decrypt(enc)
	if err != nil {
		t.Fatalf("decrypt failed: %v", err)
	}
	if dec != plain {
		t.Fatalf("expected %q, got %q", plain, dec)
	}

	// Wrong key must fail decryption
	other, _ := NewTokenCipher(strings.Repeat("cd", 32))
	if _, err := other.Decrypt(enc); err == nil {
		t.Fatal("expected decrypt with wrong key to fail")
	}
}

func TestVerifyMetaSignature(t *testing.T) {
	secret := "my-meta-app-secret"
	body := []byte(`{"object":"instagram","entry":[]}`)

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	validSig := "sha256=" + hex.EncodeToString(mac.Sum(nil))

	if !VerifyMetaSignature(secret, body, validSig) {
		t.Fatal("expected valid signature to pass")
	}
	if VerifyMetaSignature(secret, body, "sha256=deadbeef") {
		t.Fatal("expected bogus signature to fail")
	}
	if VerifyMetaSignature(secret, append(body, 'x'), validSig) {
		t.Fatal("expected tampered body to fail")
	}
	if VerifyMetaSignature("", body, validSig) {
		t.Fatal("expected empty secret to fail")
	}
}
