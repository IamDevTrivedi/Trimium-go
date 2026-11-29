package auth

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"

	"server/internal/database"
	"server/internal/middleware"
)

func newRateLimitTestRedis(t *testing.T) *database.Redis {
	t.Helper()

	mr := miniredis.RunT(t)
	store, err := database.NewRedis(context.Background(), database.RedisOptions{
		Host:         "127.0.0.1",
		Port:         portOfRedisAddr(mr.Addr()),
		PoolSize:     5,
		MinIdleConns: 0,
		DialTimeout:  time.Second,
		ReadTimeout:  time.Second,
		WriteTimeout: time.Second,
		PingTimeout:  time.Second,
	})
	if err != nil {
		t.Fatalf("failed to connect to miniredis: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	return store
}

func portOfRedisAddr(addr string) int {
	_, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return 0
	}
	port, _ := strconv.Atoi(portStr)
	return port
}

func TestNewRateLimiters(t *testing.T) {
	store := newRateLimitTestRedis(t)

	signUpInitRL, signUpVerifyRL, signUpCreateRL, resetInitRL, resetVerifyRL, resetRL :=
		NewRateLimiters(store)

	for name, rl := range map[string]gin.HandlerFunc{
		"signUpInitRL":          signUpInitRL,
		"signUpVerifyRL":        signUpVerifyRL,
		"signUpCreateRL":        signUpCreateRL,
		"resetPasswordInitRL":   resetInitRL,
		"resetPasswordVerifyRL": resetVerifyRL,
		"resetPasswordRL":       resetRL,
	} {
		if rl == nil {
			t.Errorf("expected %s to be a non-nil rate limiter", name)
		}
	}
}

func TestRateLimiters_EnforceLimit(t *testing.T) {
	store := newRateLimitTestRedis(t)

	signUpInitRL, _, _, _, _, _ := NewRateLimiters(store)

	router := gin.New()
	// The sliding window counts unique request IDs, so every request must
	// carry one for the limit to ever be reached.
	router.Use(middleware.RequestID())
	router.POST("/test", signUpInitRL, func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	const limit = signUpInitRateLimitPerMinute

	limited := false
	for i := 1; i <= limit+1; i++ {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/test", nil))

		if i <= limit && w.Code != http.StatusOK {
			t.Fatalf("request %d: expected status %d, got %d: %s", i, http.StatusOK, w.Code, w.Body.String())
		}
		if i == limit+1 {
			if w.Code != http.StatusTooManyRequests {
				t.Fatalf("request %d: expected status %d after exceeding the limit, got %d",
					i, http.StatusTooManyRequests, w.Code)
			}
			limited = true
		}
	}

	if !limited {
		t.Error("expected the rate limiter to eventually reject requests")
	}
}
