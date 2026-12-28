package template

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/database"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/middleware"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

func newTestRedis(t *testing.T) *database.Redis {
	t.Helper()

	mr := miniredis.RunT(t)
	port, _ := strconv.Atoi(mr.Addr()[len("127.0.0.1:"):])

	store, err := database.NewRedis(t.Context(), database.RedisOptions{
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

func TestNewRepository(t *testing.T) {
	if repo := NewRepository(nil, nil, nil); repo == nil {
		t.Fatal("expected NewRepository to return a non-nil repository")
	}
}

func TestNewService(t *testing.T) {
	if svc := NewService(nil, nil); svc == nil {
		t.Fatal("expected NewService to return a non-nil service")
	}
}

func TestNewHandler(t *testing.T) {
	if h := NewHandler(nil); h == nil {
		t.Fatal("expected NewHandler to return a non-nil handler")
	}
}

func TestNewRateLimiter(t *testing.T) {
	store := newTestRedis(t)

	rl := NewRateLimiters(store)
	if rl.Index == nil {
		t.Fatal("expected NewRateLimiter to return a non-nil rate limiter")
	}

	router := gin.New()
	router.Use(middleware.RequestIP())
	router.GET("/test", rl.Index, func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test", nil)
	req.RemoteAddr = "203.0.113.7:4321"

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d: %s", http.StatusNoContent, w.Code, w.Body.String())
	}

	const wantKey = "rl:template:index:203.0.113.7"

	tracked, err := store.Client().Exists(t.Context(), wantKey).Result()
	if err != nil {
		t.Fatalf("failed to look up the rate limit key: %v", err)
	}
	if tracked != 1 {
		t.Errorf("expected 1 rate limit key %s, got %d", wantKey, tracked)
	}
}

func TestRegisterRoutes(t *testing.T) {
	router := gin.New()

	RegisterRoutes(router, RateLimiters{}, nil)

	if got := len(router.Routes()); got != 0 {
		t.Errorf("expected 0 routes, got %d: %+v", got, router.Routes())
	}
}
