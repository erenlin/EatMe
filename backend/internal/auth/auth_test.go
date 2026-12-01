package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secret = []byte("test-secret")

func TestIssueAndParseRoundTrip(t *testing.T) {
	tok, err := IssueToken(secret, 42, "ava")
	if err != nil {
		t.Fatalf("IssueToken: %v", err)
	}

	claims, err := ParseToken(secret, tok)
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}
	if claims.UserID != 42 || claims.Username != "ava" {
		t.Fatalf("got user %d %q, want 42 \"ava\"", claims.UserID, claims.Username)
	}

	ttl := claims.ExpiresAt.Sub(claims.IssuedAt.Time)
	if ttl != TokenTTL {
		t.Fatalf("token lifetime = %v, want %v", ttl, TokenTTL)
	}
}

func TestParseTokenRejects(t *testing.T) {
	sign := func(method jwt.SigningMethod, key any, c Claims) string {
		s, err := jwt.NewWithClaims(method, c).SignedString(key)
		if err != nil {
			t.Fatalf("signing: %v", err)
		}
		return s
	}
	valid := func(userID int) Claims {
		return Claims{
			UserID:   userID,
			Username: "ava",
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			},
		}
	}

	good, _ := IssueToken(secret, 1, "ava")
	expired := valid(1)
	expired.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute))
	noExpiry := valid(1)
	noExpiry.ExpiresAt = nil

	tests := []struct {
		name  string
		token string
	}{
		{"wrong secret", sign(jwt.SigningMethodHS256, []byte("other-secret"), valid(1))},
		{"expired", sign(jwt.SigningMethodHS256, secret, expired)},
		{"no expiry claim", sign(jwt.SigningMethodHS256, secret, noExpiry)},
		{"missing user id", sign(jwt.SigningMethodHS256, secret, valid(0))},
		{"other HMAC algorithm", sign(jwt.SigningMethodHS512, secret, valid(1))},
		{"unsigned (alg none)", sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, valid(1))},
		{"tampered payload", good[:len(good)-2] + "xx"},
		{"garbage", "not-a-jwt"},
		{"empty", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims, err := ParseToken(secret, tt.token)
			if err == nil {
				t.Fatalf("expected an error, got claims %+v", claims)
			}
			if claims.UserID != 0 || claims.Username != "" {
				t.Fatalf("expected empty claims on error, got %+v", claims)
			}
		})
	}
}
