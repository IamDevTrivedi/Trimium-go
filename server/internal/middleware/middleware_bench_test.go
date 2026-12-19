package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func BenchmarkCORS_AllowedOrigin(b *testing.B) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(CORS(CORSConfig{AllowedOrigins: []string{"https://app.trimium.example", "https://admin.trimium.example"}}))
	router.GET("/ping", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequestWithContext(b.Context(), http.MethodGet, "/ping", nil)
	req.Header.Set("Origin", "https://app.trimium.example")

	for b.Loop() {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
	}
}

func BenchmarkCORS_DisallowedOrigin(b *testing.B) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(CORS(CORSConfig{AllowedOrigins: []string{"https://app.trimium.example", "https://admin.trimium.example"}}))
	router.GET("/ping", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequestWithContext(b.Context(), http.MethodOptions, "/ping", nil)
	req.Header.Set("Origin", "https://evil.example")
	req.Header.Set("Access-Control-Request-Method", http.MethodGet)

	for b.Loop() {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
	}
}

func BenchmarkParseUA(b *testing.B) {
	const rawUA = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"

	for b.Loop() {
		_ = parseUA(rawUA)
	}
}

func BenchmarkResolveIP(b *testing.B) {
	const rawIP = "203.0.113.10"

	for b.Loop() {
		_ = resolveIP(rawIP)
	}
}

func BenchmarkRateLimiter_Miniredis(b *testing.B) {
	gin.SetMode(gin.TestMode)

	mr := miniredis.RunT(b)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	b.Cleanup(func() {
		if err := client.Close(); err != nil && !errors.Is(err, redis.ErrClosed) {
			b.Errorf("close redis client: %v", err)
		}
	})

	router := gin.New()
	router.Use(
		RequestID(),
		RateLimiter(RateLimiterConfig{
			Client: client,
			Limit:  1_000_000_000,
			Window: time.Minute,
			KeyGen: func(*gin.Context) string {
				return "bench-client"
			},
		}),
	)
	router.GET("/ping", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequestWithContext(b.Context(), http.MethodGet, "/ping", nil)

	for b.Loop() {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
	}
}
