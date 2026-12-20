package crypto

import (
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func FuzzVerifyAccessToken(f *testing.F) {
	const seedKey = "0123456789abcdef0123456789abcdef"

	validToken, err := NewAccessToken("user-123", "sess-456", seedKey, time.Minute)
	if err != nil {
		f.Fatalf("seed NewAccessToken failed: %v", err)
	}
	parts := strings.Split(validToken, ".")

	f.Add("", seedKey, "user-1", "sess-1")
	f.Add("not-a-jwt", seedKey, "user-1", "sess-1")
	f.Add(parts[0]+"."+parts[1], seedKey, "", "")
	f.Add(validToken, seedKey, "user-123", "sess-456")
	f.Add(validToken, "wrong-key", "user-123", "sess-456")
	f.Add("eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJzdWIiOiJ1c2VyLTEiLCJzaWQiOiJzZXNzLTEifQ.", seedKey, "user-1", "sess-1")
	f.Add(validToken, "", "user-unicode-世界", "sess-unicode-🔐")

	f.Fuzz(func(t *testing.T, token, key, userID, sessionID string) {
		_, err := VerifyAccessToken(token, key)
		if err != nil && !errors.Is(err, ErrAccessTokenInvalid) {
			t.Errorf("expected ErrAccessTokenInvalid, got %v", err)
		}

		// encoding/json replaces invalid UTF-8 with U+FFFD, so only assert exact
		// claim equality when both inputs are valid UTF-8 strings.
		minted, err := NewAccessToken(userID, sessionID, key, time.Minute)
		if err != nil {
			t.Fatalf("NewAccessToken failed: %v", err)
		}

		claims, err := VerifyAccessToken(minted, key)
		if err != nil {
			t.Fatalf("VerifyAccessToken rejected freshly minted token: %v", err)
		}

		if utf8.ValidString(userID) && claims.Subject != userID {
			t.Errorf("subject mismatch: got %q, want %q", claims.Subject, userID)
		}
		if utf8.ValidString(sessionID) && claims.SessionID != sessionID {
			t.Errorf("session id mismatch: got %q, want %q", claims.SessionID, sessionID)
		}
	})
}
