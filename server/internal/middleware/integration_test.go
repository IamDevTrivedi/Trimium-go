//go:build integration

package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/crypto"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/response"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/testutil"
)

const intgAccessSecret = "integration-test-access-secret-32-chars-min" // #nosec G101 -- test fixture

func TestRateLimiter_Integration(t *testing.T) {
	store := testutil.NewRedis(t)

	t.Run("enforces limit headers and sliding window expiry", func(t *testing.T) {
		key := "intg:rl:window:" + testutil.RandomHex(t, 4)
		router := gin.New()
		router.Use(RequestID())
		router.GET("/rl", RateLimiter(RateLimiterConfig{
			Client: store.Client(),
			Limit:  3,
			Window: 300 * time.Millisecond,
			KeyGen: func(_ *gin.Context) string { return key },
		}), func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		for i := range 3 {
			w := httptest.NewRecorder()
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/rl", nil)
			router.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Fatalf("request %d: expected 200, got %d", i+1, w.Code)
			}
			if got := w.Header().Get("X-RateLimit-Limit"); got != "3" {
				t.Errorf("request %d: expected X-RateLimit-Limit=3, got %q", i+1, got)
			}
			wantRem := strconv.Itoa(3 - (i + 1))
			if got := w.Header().Get("X-RateLimit-Remaining"); got != wantRem {
				t.Errorf("request %d: expected X-RateLimit-Remaining=%s, got %q", i+1, wantRem, got)
			}
			if w.Header().Get("X-RateLimit-Reset") == "" {
				t.Errorf("request %d: expected non-empty X-RateLimit-Reset", i+1)
			}
		}

		// Fourth request within the window must be rejected with 429 and Retry-After.
		blocked := httptest.NewRecorder()
		router.ServeHTTP(blocked, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/rl", nil))
		if blocked.Code != http.StatusTooManyRequests {
			t.Fatalf("expected 429, got %d: %s", blocked.Code, blocked.Body.String())
		}
		if got := blocked.Header().Get("X-RateLimit-Remaining"); got != "0" {
			t.Errorf("expected X-RateLimit-Remaining=0, got %q", got)
		}
		retryAfter, err := strconv.Atoi(blocked.Header().Get("Retry-After"))
		if err != nil || retryAfter < 1 {
			t.Errorf("expected Retry-After >= 1, got %q (err=%v)", blocked.Header().Get("Retry-After"), err)
		}
		var env response.Response
		if err := json.Unmarshal(blocked.Body.Bytes(), &env); err != nil {
			t.Fatalf("decode 429 response: %v", err)
		}
		if env.Success || env.Msg != "Rate limit exceeded" {
			t.Errorf("unexpected 429 envelope: %+v", env)
		}

		// Wait for the sliding window to expire and confirm requests are allowed again.
		time.Sleep(400 * time.Millisecond)

		after := httptest.NewRecorder()
		router.ServeHTTP(after, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/rl", nil))
		if after.Code != http.StatusOK {
			t.Fatalf("expected 200 after window expiry, got %d: %s", after.Code, after.Body.String())
		}
		if got := after.Header().Get("X-RateLimit-Remaining"); got != "2" {
			t.Errorf("expected X-RateLimit-Remaining=2 after expiry, got %q", got)
		}
	})

	t.Run("concurrent burst allows exact limit", func(t *testing.T) {
		const limit = 5
		const total = 25
		key := "intg:rl:burst:" + testutil.RandomHex(t, 4)

		router := gin.New()
		router.Use(RequestID())
		router.GET("/burst", RateLimiter(RateLimiterConfig{
			Client: store.Client(),
			Limit:  limit,
			Window: 5 * time.Second,
			KeyGen: func(_ *gin.Context) string { return key },
		}), func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		var allowed atomic.Int64
		var rejected atomic.Int64
		var other atomic.Int64

		var wg sync.WaitGroup
		wg.Add(total)
		start := make(chan struct{})
		for range total {
			go func() {
				defer wg.Done()
				<-start
				w := httptest.NewRecorder()
				req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/burst", nil)
				router.ServeHTTP(w, req)
				switch w.Code {
				case http.StatusOK:
					allowed.Add(1)
				case http.StatusTooManyRequests:
					rejected.Add(1)
				default:
					other.Add(1)
				}
			}()
		}
		close(start)
		wg.Wait()

		if allowed.Load() != limit {
			t.Errorf("expected exactly %d allowed requests, got %d", limit, allowed.Load())
		}
		if rejected.Load() != total-limit {
			t.Errorf("expected exactly %d rejected requests, got %d", total-limit, rejected.Load())
		}
		if other.Load() != 0 {
			t.Errorf("expected 0 unexpected statuses, got %d", other.Load())
		}
	})
}

func TestAuthGuard_Integration(t *testing.T) {
	store := testutil.NewRedis(t)

	const userID = "65f1c2a3b4d5e6f7a8b9c0d1"
	sessionID := "sid-" + testutil.RandomHex(t, 6)

	token, err := crypto.NewAccessToken(userID, sessionID, intgAccessSecret, 5*time.Minute)
	if err != nil {
		t.Fatalf("NewAccessToken failed: %v", err)
	}

	router := gin.New()
	router.GET("/protected", AuthGuard(AuthGuardConfig{
		AccessTokenSecret: intgAccessSecret,
		Client:            store.Client(),
	}), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"user_id":    GetRequestUserID(c),
			"session_id": GetRequestSessionID(c),
		})
	})

	doRequest := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		router.ServeHTTP(w, req)
		return w
	}

	// Unrevoked session passes.
	w := doRequest()
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for unrevoked session, got %d: %s", w.Code, w.Body.String())
	}
	var body struct {
		UserID    string `json:"user_id"`
		SessionID string `json:"session_id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.UserID != userID || body.SessionID != sessionID {
		t.Errorf("expected user_id=%q session_id=%q, got %+v", userID, sessionID, body)
	}

	// Revoked session key in Redis blocks the request with 401.
	if err := store.Client().Set(t.Context(), RevokedSessionKey(sessionID), "1", 350*time.Millisecond).Err(); err != nil {
		t.Fatalf("set revoked session key: %v", err)
	}
	blocked := doRequest()
	if blocked.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for revoked session, got %d: %s", blocked.Code, blocked.Body.String())
	}
	var env response.Response
	if err := json.Unmarshal(blocked.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode 401 response: %v", err)
	}
	if env.Success || env.Msg != "Access token is invalid or expired" {
		t.Errorf("unexpected 401 envelope: %+v", env)
	}

	// Once the revocation key TTL expires, the token is accepted again.
	time.Sleep(450 * time.Millisecond)
	after := doRequest()
	if after.Code != http.StatusOK {
		t.Fatalf("expected 200 after revocation TTL expiry, got %d: %s", after.Code, after.Body.String())
	}
}
