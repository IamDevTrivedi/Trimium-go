package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/crypto"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/response"
)

const (
	authGuardTestUserID        = "0123456789abcdef01234567"
	authGuardTestSessionID     = "0123456789abcdef01234568"
	authGuardSigningKey        = "auth-guard-access-token-secret-for-tests"
	authGuardForeignSigningKey = "auth-guard-other-access-token-secret"
)

type authGuardProbe struct {
	ran       bool
	userID    string
	sessionID string
}

func newAuthGuardToken(t *testing.T, secret string, ttl time.Duration) string {
	t.Helper()

	token, err := crypto.NewAccessToken(authGuardTestUserID, authGuardTestSessionID, secret, ttl)
	if err != nil {
		t.Fatalf("failed to sign access token: %v", err)
	}

	return token
}

func serveAuthGuardRequest(t *testing.T, client redis.UniversalClient, authorization string, probe *authGuardProbe) *httptest.ResponseRecorder {
	t.Helper()

	router := gin.New()
	router.GET("/test", AuthGuard(AuthGuardConfig{AccessTokenSecret: authGuardSigningKey, Client: client}), func(c *gin.Context) {
		probe.ran = true
		probe.userID = GetRequestUserID(c)
		probe.sessionID = GetRequestSessionID(c)
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", authorization)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	return w
}

func requireAuthGuardRejection(t *testing.T, w *httptest.ResponseRecorder, wantStatus int, wantMsg string) {
	t.Helper()

	if w.Code != wantStatus {
		t.Fatalf("expected status %d, got %d: %s", wantStatus, w.Code, w.Body.String())
	}

	var got response.Response
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to parse response JSON: %v", err)
	}
	if got.Success {
		t.Error("expected success false")
	}
	if got.Msg != wantMsg {
		t.Errorf("expected msg %q, got %q", wantMsg, got.Msg)
	}
}

func TestRevokedSessionKey(t *testing.T) {
	want := "session:revoked:" + authGuardTestSessionID

	if got := RevokedSessionKey(authGuardTestSessionID); got != want {
		t.Errorf("expected revoked session key %q, got %q", want, got)
	}
}

func TestAuthGuard_PanicsOnInvalidConfig(t *testing.T) {
	tests := []struct {
		name   string
		config AuthGuardConfig
		want   string
	}{
		{
			name:   "empty access token secret",
			config: AuthGuardConfig{},
			want:   "middleware: AuthGuard requires an access token secret",
		},
		{
			name:   "nil redis client",
			config: AuthGuardConfig{AccessTokenSecret: authGuardSigningKey},
			want:   "middleware: AuthGuard requires a Redis client",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				recovered := recover()
				if recovered == nil {
					t.Fatal("expected AuthGuard to panic")
				}

				message, ok := recovered.(string)
				if !ok {
					t.Fatalf("expected string panic, got %T", recovered)
				}
				if message != tt.want {
					t.Errorf("expected panic message %q, got %q", tt.want, message)
				}
			}()

			AuthGuard(tt.config)
		})
	}
}

func TestAuthGuard(t *testing.T) {
	valid := newAuthGuardToken(t, authGuardSigningKey, time.Minute)
	expired := newAuthGuardToken(t, authGuardSigningKey, -time.Minute)
	foreign := newAuthGuardToken(t, authGuardForeignSigningKey, time.Minute)

	const missing = "Access token is missing"
	const invalid = "Access token is invalid or expired"

	tests := []struct {
		name          string
		authorization string
		revoked       bool
		wantMsg       string
	}{
		{name: "no authorization header", authorization: "", wantMsg: missing},
		{name: "other scheme", authorization: "Basic " + valid, wantMsg: missing},
		{name: "lowercase scheme", authorization: "bearer " + valid, wantMsg: missing},
		{name: "scheme without a token", authorization: "Bearer", wantMsg: missing},
		{name: "scheme with an empty token", authorization: "Bearer ", wantMsg: missing},
		{name: "malformed token", authorization: "Bearer not-a-token", wantMsg: invalid},
		{name: "expired token", authorization: "Bearer " + expired, wantMsg: invalid},
		{name: "token signed with another secret", authorization: "Bearer " + foreign, wantMsg: invalid},
		{name: "revoked session", authorization: "Bearer " + valid, revoked: true, wantMsg: invalid},
		{name: "valid token", authorization: "Bearer " + valid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, _ := newRateLimiterRedis(t)
			if tt.revoked {
				if err := client.Set(t.Context(), RevokedSessionKey(authGuardTestSessionID), 1, time.Minute).Err(); err != nil {
					t.Fatalf("failed to revoke session: %v", err)
				}
			}

			probe := &authGuardProbe{}
			w := serveAuthGuardRequest(t, client, tt.authorization, probe)

			if tt.wantMsg == "" {
				if w.Code != http.StatusNoContent {
					t.Fatalf("expected status %d, got %d: %s", http.StatusNoContent, w.Code, w.Body.String())
				}
				if !probe.ran {
					t.Fatal("expected the handler behind AuthGuard to run")
				}
				if probe.userID != authGuardTestUserID {
					t.Errorf("expected user id %q, got %q", authGuardTestUserID, probe.userID)
				}
				if probe.sessionID != authGuardTestSessionID {
					t.Errorf("expected session id %q, got %q", authGuardTestSessionID, probe.sessionID)
				}
				return
			}

			if probe.ran {
				t.Error("expected the handler behind AuthGuard not to run")
			}
			requireAuthGuardRejection(t, w, http.StatusUnauthorized, tt.wantMsg)
		})
	}
}

func TestAuthGuard_RedisUnavailable(t *testing.T) {
	client, mr := newRateLimiterRedis(t)
	mr.Close()

	probe := &authGuardProbe{}
	w := serveAuthGuardRequest(t, client, "Bearer "+newAuthGuardToken(t, authGuardSigningKey, time.Minute), probe)

	if probe.ran {
		t.Error("expected the handler behind AuthGuard not to run")
	}
	requireAuthGuardRejection(t, w, http.StatusInternalServerError, "Failed to authenticate the request")
}

func TestGetRequestUserID(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	if got := GetRequestUserID(c); got != "" {
		t.Errorf("expected empty user id without middleware, got %q", got)
	}

	c.Set(ReqUserIDKey, 42)
	if got := GetRequestUserID(c); got != "" {
		t.Errorf("expected empty user id for a non-string value, got %q", got)
	}

	c.Set(ReqUserIDKey, authGuardTestUserID)
	if got := GetRequestUserID(c); got != authGuardTestUserID {
		t.Errorf("expected user id %q, got %q", authGuardTestUserID, got)
	}
}

func TestGetRequestSessionID(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	if got := GetRequestSessionID(c); got != "" {
		t.Errorf("expected empty session id without middleware, got %q", got)
	}

	c.Set(ReqSessionIDKey, 42)
	if got := GetRequestSessionID(c); got != "" {
		t.Errorf("expected empty session id for a non-string value, got %q", got)
	}

	c.Set(ReqSessionIDKey, authGuardTestSessionID)
	if got := GetRequestSessionID(c); got != authGuardTestSessionID {
		t.Errorf("expected session id %q, got %q", authGuardTestSessionID, got)
	}
}
