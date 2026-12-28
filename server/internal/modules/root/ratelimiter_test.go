package root

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/database"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/middleware"
)

func newTestRedis(t *testing.T) *database.Redis {
	t.Helper()

	mr := miniredis.RunT(t)
	port, _ := strconv.Atoi(mr.Addr()[len("127.0.0.1:"):])

	store, err := database.NewRedis(context.Background(), database.RedisOptions{
		Host:         "127.0.0.1",
		Port:         port,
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

func TestNewRateLimiters(t *testing.T) {
	if rl := NewRateLimiters(newTestRedis(t)); rl.Index == nil {
		t.Fatal("expected NewRateLimiters to return a non-nil rate limiter")
	}
}

func TestRateLimiter_EnforceLimit(t *testing.T) {
	rl := NewRateLimiters(newTestRedis(t))

	router := gin.New()
	// The sliding window counts unique request IDs, so every request must
	// carry one for the limit to ever be reached.
	router.Use(middleware.RequestID())
	router.GET("/test", rl.Index, func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	limited := false
	for i := 1; i <= rateLimitPerMinute+1; i++ {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test", nil))

		if i <= rateLimitPerMinute && w.Code != http.StatusOK {
			t.Fatalf("request %d: expected status %d, got %d: %s", i, http.StatusOK, w.Code, w.Body.String())
		}
		if i == rateLimitPerMinute+1 {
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
