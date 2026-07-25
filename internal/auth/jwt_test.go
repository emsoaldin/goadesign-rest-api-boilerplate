package auth_test

import (
	"testing"
	"time"

	"github.com/emsoaldin/goadesign-rest-api-boilerplate/internal/auth"
	"github.com/emsoaldin/goadesign-rest-api-boilerplate/internal/config"
	"github.com/emsoaldin/goadesign-rest-api-boilerplate/internal/domain"
	"github.com/google/uuid"
)

func TestTokenManagerGenerateAndValidate(t *testing.T) {
	tm := auth.NewTokenManager(config.JWTConfig{
		Secret:   "test-secret",
		Issuer:   "test-issuer",
		Audience: "test-audience",
		TTL:      time.Hour,
	})

	user := &domain.User{
		ID:    uuid.New(),
		Email: "jane.doe@example.com",
	}

	token, expiresIn, err := tm.Generate(user)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}
	if expiresIn != 3600 {
		t.Fatalf("expiresIn=%d, want 3600", expiresIn)
	}

	claims, err := tm.Validate(token)
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if claims.Subject != user.ID.String() {
		t.Fatalf("subject=%q, want %q", claims.Subject, user.ID.String())
	}
	if claims.Email != user.Email {
		t.Fatalf("email=%q, want %q", claims.Email, user.Email)
	}
	if len(claims.Scopes) != 2 {
		t.Fatalf("scopes=%v, want 2 scopes", claims.Scopes)
	}
}

func TestTokenManagerRejectsTamperedToken(t *testing.T) {
	tm := auth.NewTokenManager(config.JWTConfig{
		Secret:   "test-secret",
		Issuer:   "test-issuer",
		Audience: "test-audience",
		TTL:      time.Hour,
	})

	user := &domain.User{ID: uuid.New(), Email: "a@b.com"}
	token, _, err := tm.Generate(user)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	other := auth.NewTokenManager(config.JWTConfig{
		Secret:   "other-secret",
		Issuer:   "test-issuer",
		Audience: "test-audience",
		TTL:      time.Hour,
	})
	if _, err := other.Validate(token); err == nil {
		t.Fatal("expected validation error for wrong secret")
	}
}

func TestPasswordHasher(t *testing.T) {
	h := auth.NewPasswordHasher()
	hash, err := h.Hash("Str0ngP@ssw0rd")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if !h.Compare(hash, "Str0ngP@ssw0rd") {
		t.Fatal("expected password to match")
	}
	if h.Compare(hash, "wrong-password") {
		t.Fatal("expected password mismatch")
	}
}
