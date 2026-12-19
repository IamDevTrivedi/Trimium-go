package crypto

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestNewAccessToken(t *testing.T) {
	const (
		userID    = "user-123"
		sessionID = "sess-456"
		secret    = "0123456789abcdef0123456789abcdef"
		ttl       = 15 * time.Minute
	)

	before := time.Now().Truncate(time.Second)
	signed, err := NewAccessToken(userID, sessionID, secret, ttl)
	after := time.Now().Truncate(time.Second)
	if err != nil {
		t.Fatalf("NewAccessToken failed: %v", err)
	}

	parts := strings.Split(signed, ".")
	if len(parts) != 3 {
		t.Fatalf("expected 3 dot-separated parts, got %d: %q", len(parts), signed)
	}

	header, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		t.Fatalf("decode JWT header: %v", err)
	}
	const wantHeader = `{"alg":"HS256","typ":"JWT"}`
	if string(header) != wantHeader {
		t.Errorf("expected header %s, got %s", wantHeader, string(header))
	}

	claims, err := VerifyAccessToken(signed, secret)
	if err != nil {
		t.Fatalf("VerifyAccessToken failed: %v", err)
	}
	if claims.Subject != userID {
		t.Errorf("expected sub %q, got %q", userID, claims.Subject)
	}
	if claims.SessionID != sessionID {
		t.Errorf("expected sid %q, got %q", sessionID, claims.SessionID)
	}
	if claims.IssuedAt == nil {
		t.Fatal("expected non-nil iat claim")
	}
	if claims.IssuedAt.Before(before) || claims.IssuedAt.After(after) {
		t.Errorf("expected iat between %v and %v, got %v", before, after, claims.IssuedAt.Time)
	}
	if claims.ExpiresAt == nil {
		t.Fatal("expected non-nil exp claim")
	}
	wantExpMin := before.Add(ttl)
	wantExpMax := after.Add(ttl)
	if claims.ExpiresAt.Before(wantExpMin) || claims.ExpiresAt.After(wantExpMax) {
		t.Errorf("expected exp between %v and %v, got %v", wantExpMin, wantExpMax, claims.ExpiresAt.Time)
	}
}

func TestVerifyAccessToken_EmptySubjectAndSessionID(t *testing.T) {
	// Finding 7: VerifyAccessToken does not require sub or sid claims today.
	const secret = "0123456789abcdef0123456789abcdef"
	now := time.Now()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Minute)),
	}).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	claims, err := VerifyAccessToken(token, secret)
	if err != nil {
		t.Fatalf("expected nil error for token without sub/sid (finding 7), got %v", err)
	}
	if claims.Subject != "" || claims.SessionID != "" {
		t.Errorf("expected empty sub and sid, got sub=%q sid=%q", claims.Subject, claims.SessionID)
	}
}

func TestVerifyAccessToken_Rejects(t *testing.T) {
	const (
		secret = "0123456789abcdef0123456789abcdef"
		other  = "fedcba9876543210fedcba9876543210"
	)

	validToken, err := NewAccessToken("user-1", "sess-1", secret, time.Minute)
	if err != nil {
		t.Fatalf("NewAccessToken valid failed: %v", err)
	}
	parts := strings.Split(validToken, ".")
	alteredPayload := base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"admin","sid":"sess-1","exp":9999999999}`))
	alteredToken := parts[0] + "." + alteredPayload + "." + parts[2]

	expiredNegative, err := NewAccessToken("user-1", "sess-1", secret, -time.Second)
	if err != nil {
		t.Fatalf("NewAccessToken expiredNegative failed: %v", err)
	}
	expiredZero, err := NewAccessToken("user-1", "sess-1", secret, 0)
	if err != nil {
		t.Fatalf("NewAccessToken expiredZero failed: %v", err)
	}

	noneToken, err := jwt.NewWithClaims(jwt.SigningMethodNone, AccessTokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "user-1",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
		},
		SessionID: "sess-1",
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("sign none token: %v", err)
	}

	hs512Token, err := jwt.NewWithClaims(jwt.SigningMethodHS512, AccessTokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "user-1",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
		},
		SessionID: "sess-1",
	}).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign HS512 token: %v", err)
	}

	tests := []struct {
		name   string
		token  string
		secret string
	}{
		{name: "empty", token: "", secret: secret},
		{name: "garbage", token: "not-a-jwt", secret: secret},
		{name: "two parts", token: parts[0] + "." + parts[1], secret: secret},
		{name: "altered payload", token: alteredToken, secret: secret},
		{name: "other secret", token: validToken, secret: other},
		{name: "expired negative ttl", token: expiredNegative, secret: secret},
		{name: "expired zero ttl", token: expiredZero, secret: secret},
		{name: "alg none", token: noneToken, secret: secret},
		{name: "HS512 with same secret", token: hs512Token, secret: secret},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := VerifyAccessToken(tt.token, tt.secret)
			if !errors.Is(err, ErrAccessTokenInvalid) {
				t.Errorf("expected ErrAccessTokenInvalid, got %v", err)
			}
		})
	}
}
