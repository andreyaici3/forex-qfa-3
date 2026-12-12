package token

import (
	"testing"
	"time"

	"github.com/andreyaici3/forex-qfa-3/internal/auth/model"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const testSecret = "this-is-a-test-secret-with-more-than-32-bytes"

func newTestManager(t *testing.T) *JWTManager {
	t.Helper()

	manager, err := NewJWTManager(testSecret, 15*time.Minute)
	if err != nil {
		t.Fatalf("create JWT manager: %v", err)
	}

	return manager
}

func TestJWTManagerGenerateAndValidate(t *testing.T) {
	manager := newTestManager(t)

	user := &model.User{
		ID:   uuid.New(),
		Role: model.RoleMember,
	}

	tokenString, err := manager.Generate(user)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	claims, err := manager.Validate(tokenString)
	if err != nil {
		t.Fatalf("validate token: %v", err)
	}

	if claims.Subject != user.ID.String() {
		t.Errorf("expected subject %q, got %q", user.ID, claims.Subject)
	}

	if claims.Role != model.RoleMember {
		t.Errorf("expected role %q, got %q", model.RoleMember, claims.Role)
	}

	if claims.ExpiresAt == nil {
		t.Error("expected expiration claim")
	}
}

func TestJWTManagerRejectsInvalidSignature(t *testing.T) {
	manager := newTestManager(t)

	user := &model.User{
		ID:   uuid.New(),
		Role: model.RoleMember,
	}

	tokenString, err := manager.Generate(user)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	anotherManager, err := NewJWTManager(
		"another-test-secret-with-more-than-32-bytes",
		15*time.Minute,
	)
	if err != nil {
		t.Fatalf("create another manager: %v", err)
	}

	if _, err := anotherManager.Validate(tokenString); err == nil {
		t.Fatal("expected invalid signature error")
	}
}

func TestJWTManagerRejectsExpiredToken(t *testing.T) {
	manager := newTestManager(t)

	now := time.Now()

	claims := Claims{
		Role: model.RoleMember,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   uuid.NewString(),
			ID:        uuid.NewString(),
			IssuedAt:  jwt.NewNumericDate(now.Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(now.Add(-1 * time.Hour)),
		},
	}

	tokenString := signTestToken(t, manager, claims)

	if _, err := manager.Validate(tokenString); err == nil {
		t.Fatal("expected expired token error")
	}
}

func TestJWTManagerRejectsInvalidRole(t *testing.T) {
	manager := newTestManager(t)

	claims := Claims{
		Role: model.Role("superadmin"),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   uuid.NewString(),
			ID:        uuid.NewString(),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
		},
	}

	tokenString := signTestToken(t, manager, claims)

	if _, err := manager.Validate(tokenString); err == nil {
		t.Fatal("expected invalid role error")
	}
}

func TestNewJWTManagerRejectsInvalidConfig(t *testing.T) {
	tests := []struct {
		name   string
		secret string
		ttl    time.Duration
	}{
		{
			name:   "secret too short",
			secret: "short",
			ttl:    15 * time.Minute,
		},
		{
			name:   "invalid TTL",
			secret: testSecret,
			ttl:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewJWTManager(tt.secret, tt.ttl); err == nil {
				t.Fatal("expected configuration error")
			}
		})
	}
}

func signTestToken(t *testing.T, manager *JWTManager, claims Claims) string {
	t.Helper()

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(manager.secret)
	if err != nil {
		t.Fatalf("sign test token: %v", err)
	}

	return tokenString
}
