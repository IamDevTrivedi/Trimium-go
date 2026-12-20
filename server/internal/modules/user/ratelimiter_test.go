package user

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/database"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/middleware"
)

const testRemoteAddr = "203.0.113.7:4321"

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

type rateLimiterCase struct {
	name  string
	pick  func(meRL, updateMeRL, createProfilePhotoUploadURLRL, confirmProfilePhotoRL gin.HandlerFunc) gin.HandlerFunc
	limit int
	key   string
}

func rateLimiterCases() []rateLimiterCase {
	return []rateLimiterCase{
		{
			name: "me",
			pick: func(meRL, _, _, _ gin.HandlerFunc) gin.HandlerFunc {
				return meRL
			},
			limit: meRateLimitPerMinute,
			key:   "rl:user:me:203.0.113.7",
		},
		{
			name: "update me",
			pick: func(_, updateMeRL, _, _ gin.HandlerFunc) gin.HandlerFunc {
				return updateMeRL
			},
			limit: updateMeRateLimitPerMinute,
			key:   "rl:user:me:update:203.0.113.7",
		},
		{
			name: "create profile photo upload url",
			pick: func(_, _, createProfilePhotoUploadURLRL, _ gin.HandlerFunc) gin.HandlerFunc {
				return createProfilePhotoUploadURLRL
			},
			limit: createProfilePhotoUploadURLRateLimitPerMinute,
			key:   "rl:user:profile-photo:upload-url:203.0.113.7",
		},
		{
			name: "confirm profile photo",
			pick: func(_, _, _, confirmProfilePhotoRL gin.HandlerFunc) gin.HandlerFunc {
				return confirmProfilePhotoRL
			},
			limit: confirmProfilePhotoRateLimitPerMinute,
			key:   "rl:user:profile-photo:confirm:203.0.113.7",
		},
	}
}

func newLimitedRouter(limiter gin.HandlerFunc) *gin.Engine {
	router := gin.New()
	router.Use(middleware.RequestID(), middleware.RequestIP())
	router.GET("/test", limiter, func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	return router
}

func serveLimitedRequest(t *testing.T, router *gin.Engine, method, path string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), method, path, http.NoBody)
	req.RemoteAddr = testRemoteAddr

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	return w
}

func requireRedisKeys(t *testing.T, store *database.Redis, want ...string) {
	t.Helper()

	keys, err := store.Client().Keys(t.Context(), "*").Result()
	if err != nil {
		t.Fatalf("expected to list the keys of redis, got %v", err)
	}
	slices.Sort(keys)

	if !slices.Equal(keys, want) {
		t.Errorf("expected keys %v, got %v", want, keys)
	}
}

func TestNewRateLimiters(t *testing.T) {
	meRL, updateMeRL, createProfilePhotoUploadURLRL, confirmProfilePhotoRL := NewRateLimiters(newTestRedis(t))

	if meRL == nil || updateMeRL == nil || createProfilePhotoUploadURLRL == nil || confirmProfilePhotoRL == nil {
		t.Fatal("expected NewRateLimiters to return four non-nil rate limiters")
	}
}

func TestRateLimiter_EnforceLimit(t *testing.T) {
	for _, tt := range rateLimiterCases() {
		t.Run(tt.name, func(t *testing.T) {
			store := newTestRedis(t)
			meRL, updateMeRL, createProfilePhotoUploadURLRL, confirmProfilePhotoRL := NewRateLimiters(store)
			router := newLimitedRouter(tt.pick(meRL, updateMeRL, createProfilePhotoUploadURLRL, confirmProfilePhotoRL))

			for i := 1; i <= tt.limit+1; i++ {
				w := serveLimitedRequest(t, router, http.MethodGet, "/test")

				if i <= tt.limit {
					if w.Code != http.StatusNoContent {
						t.Fatalf("request %d: expected status %d, got %d", i, http.StatusNoContent, w.Code)
					}
					continue
				}
				if w.Code != http.StatusTooManyRequests {
					t.Fatalf("request %d: expected status %d after exceeding the limit, got %d",
						i, http.StatusTooManyRequests, w.Code)
				}
			}

			requireRedisKeys(t, store, tt.key)
		})
	}
}

func TestRateLimiter_Keys(t *testing.T) {
	for _, tt := range rateLimiterCases() {
		t.Run(tt.name, func(t *testing.T) {
			store := newTestRedis(t)
			meRL, updateMeRL, createProfilePhotoUploadURLRL, confirmProfilePhotoRL := NewRateLimiters(store)
			router := newLimitedRouter(tt.pick(meRL, updateMeRL, createProfilePhotoUploadURLRL, confirmProfilePhotoRL))

			w := serveLimitedRequest(t, router, http.MethodGet, "/test")

			if w.Code != http.StatusNoContent {
				t.Fatalf("expected status %d, got %d", http.StatusNoContent, w.Code)
			}

			requireRedisKeys(t, store, tt.key)
		})
	}
}
