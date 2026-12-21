package auth

import (
	"testing"
	"time"
)

func TestJWTSignAndVerify(t *testing.T) {
	mgr := NewManager([]byte("0123456789abcdef0123456789abcdef"), time.Hour)

	tok, err := mgr.Sign(42, "harsh@example.com")
	if err != nil {
		t.Fatalf("sign failed: %v", err)
	}

	claims, err := mgr.VerifyHeader("Bearer " + tok)
	if err != nil {
		t.Fatalf("verify failed: %v", err)
	}
	if claims.UserID != 42 || claims.Email != "harsh@example.com" {
		t.Fatalf("unexpected claims: %+v", claims)
	}

	if _, err := mgr.VerifyHeader(tok); err == nil {
		t.Fatal("expected missing Bearer scheme to fail")
	}
	other := NewManager([]byte("fedcba9876543210fedcba9876543210"), time.Hour)
	if _, err := other.VerifyHeader("Bearer " + tok); err == nil {
		t.Fatal("expected wrong secret to fail")
	}
}
