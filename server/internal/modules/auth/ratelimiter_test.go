package auth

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

	store, _ := newTestRedisWithServer(t)
	return store
}

func newTestRedisWithServer(t *testing.T) (*database.Redis, *miniredis.Miniredis) {
	t.Helper()

	mr := miniredis.RunT(t)
	port, err := strconv.Atoi(mr.Addr()[len("127.0.0.1:"):])
	if err != nil {
		t.Fatalf("failed to parse miniredis port: %v", err)
	}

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

	return store, mr
}

type authRateLimiters struct {
	signUpInit                 gin.HandlerFunc
	signUpVerify               gin.HandlerFunc
	signUpCreate               gin.HandlerFunc
	signUpUsernameAvailability gin.HandlerFunc
	signIn                     gin.HandlerFunc
	signInWithMFA              gin.HandlerFunc
	refresh                    gin.HandlerFunc
	signOutMe                  gin.HandlerFunc
	signOutSession             gin.HandlerFunc
	signOutEmail               gin.HandlerFunc
	signOutOthers              gin.HandlerFunc
	sessions                   gin.HandlerFunc
	changePassword             gin.HandlerFunc
	mfaInit                    gin.HandlerFunc
	mfaVerify                  gin.HandlerFunc
	mfaOff                     gin.HandlerFunc
	mfaForgot                  gin.HandlerFunc
	mfaState                   gin.HandlerFunc
	resetPasswordInit          gin.HandlerFunc
	resetPasswordVerify        gin.HandlerFunc
	resetPasswordComplete      gin.HandlerFunc
}

func collectRateLimiters(store *database.Redis) authRateLimiters {
	signUpInit, signUpVerify, signUpCreate, signUpUsernameAvailability,
		signIn, signInWithMFA, refresh,
		signOutMe, signOutSession, signOutEmail, signOutOthers,
		sessions, changePassword,
		mfaInit, mfaVerify, mfaOff, mfaForgot, mfaState,
		resetPasswordInit, resetPasswordVerify, resetPasswordComplete := NewRateLimiters(store)

	return authRateLimiters{
		signUpInit:                 signUpInit,
		signUpVerify:               signUpVerify,
		signUpCreate:               signUpCreate,
		signUpUsernameAvailability: signUpUsernameAvailability,
		signIn:                     signIn,
		signInWithMFA:              signInWithMFA,
		refresh:                    refresh,
		signOutMe:                  signOutMe,
		signOutSession:             signOutSession,
		signOutEmail:               signOutEmail,
		signOutOthers:              signOutOthers,
		sessions:                   sessions,
		changePassword:             changePassword,
		mfaInit:                    mfaInit,
		mfaVerify:                  mfaVerify,
		mfaOff:                     mfaOff,
		mfaForgot:                  mfaForgot,
		mfaState:                   mfaState,
		resetPasswordInit:          resetPasswordInit,
		resetPasswordVerify:        resetPasswordVerify,
		resetPasswordComplete:      resetPasswordComplete,
	}
}

type rateLimiterCase struct {
	name  string
	pick  func(authRateLimiters) gin.HandlerFunc
	limit int
	key   string
}

func rateLimiterCases() []rateLimiterCase {
	return []rateLimiterCase{
		{
			name:  "signup init",
			pick:  func(rl authRateLimiters) gin.HandlerFunc { return rl.signUpInit },
			limit: signUpInitRateLimitPerMinute,
			key:   "rl:auth:signup:init:203.0.113.7",
		},
		{
			name:  "signup verify",
			pick:  func(rl authRateLimiters) gin.HandlerFunc { return rl.signUpVerify },
			limit: signUpVerifyRateLimitPerMinute,
			key:   "rl:auth:signup:verify:203.0.113.7",
		},
		{
			name:  "signup create",
			pick:  func(rl authRateLimiters) gin.HandlerFunc { return rl.signUpCreate },
			limit: signUpCreateRateLimitPerMinute,
			key:   "rl:auth:signup:create:203.0.113.7",
		},
		{
			name:  "signup username availability",
			pick:  func(rl authRateLimiters) gin.HandlerFunc { return rl.signUpUsernameAvailability },
			limit: signUpUsernameAvailabilityRateLimitPerMinute,
			key:   "rl:auth:signup:username-availability:203.0.113.7",
		},
		{
			name:  "signin",
			pick:  func(rl authRateLimiters) gin.HandlerFunc { return rl.signIn },
			limit: signInRateLimitPerMinute,
			key:   "rl:auth:signin:203.0.113.7",
		},
		{
			name:  "signin with mfa",
			pick:  func(rl authRateLimiters) gin.HandlerFunc { return rl.signInWithMFA },
			limit: signInWithMFARateLimitPerMinute,
			key:   "rl:auth:signin:with-mfa:203.0.113.7",
		},
		{
			name:  "refresh",
			pick:  func(rl authRateLimiters) gin.HandlerFunc { return rl.refresh },
			limit: refreshRateLimitPerMinute,
			key:   "rl:auth:refresh:203.0.113.7",
		},
		{
			name:  "signout me",
			pick:  func(rl authRateLimiters) gin.HandlerFunc { return rl.signOutMe },
			limit: signOutMeRateLimitPerMinute,
			key:   "rl:auth:signout:me:203.0.113.7",
		},
		{
			name:  "signout session",
			pick:  func(rl authRateLimiters) gin.HandlerFunc { return rl.signOutSession },
			limit: signOutSessionRateLimitPerMinute,
			key:   "rl:auth:signout:session:203.0.113.7",
		},
		{
			name:  "signout email",
			pick:  func(rl authRateLimiters) gin.HandlerFunc { return rl.signOutEmail },
			limit: signOutEmailRateLimitPerMinute,
			key:   "rl:auth:signout:email:203.0.113.7",
		},
		{
			name:  "signout others",
			pick:  func(rl authRateLimiters) gin.HandlerFunc { return rl.signOutOthers },
			limit: signOutOthersRateLimitPerMinute,
			key:   "rl:auth:signout:others:203.0.113.7",
		},
		{
			name:  "sessions",
			pick:  func(rl authRateLimiters) gin.HandlerFunc { return rl.sessions },
			limit: sessionsRateLimitPerMinute,
			key:   "rl:auth:sessions:203.0.113.7",
		},
		{
			name:  "change password",
			pick:  func(rl authRateLimiters) gin.HandlerFunc { return rl.changePassword },
			limit: changePasswordRateLimitPerMinute,
			key:   "rl:auth:change-password:203.0.113.7",
		},
		{
			name:  "mfa init",
			pick:  func(rl authRateLimiters) gin.HandlerFunc { return rl.mfaInit },
			limit: mfaInitRateLimitPerMinute,
			key:   "rl:auth:mfa:init:203.0.113.7",
		},
		{
			name:  "mfa verify",
			pick:  func(rl authRateLimiters) gin.HandlerFunc { return rl.mfaVerify },
			limit: mfaVerifyRateLimitPerMinute,
			key:   "rl:auth:mfa:verify:203.0.113.7",
		},
		{
			name:  "mfa off",
			pick:  func(rl authRateLimiters) gin.HandlerFunc { return rl.mfaOff },
			limit: mfaOffRateLimitPerMinute,
			key:   "rl:auth:mfa:off:203.0.113.7",
		},
		{
			name:  "mfa forgot",
			pick:  func(rl authRateLimiters) gin.HandlerFunc { return rl.mfaForgot },
			limit: mfaForgotRateLimitPerMinute,
			key:   "rl:auth:mfa:forgot:203.0.113.7",
		},
		{
			name:  "mfa state",
			pick:  func(rl authRateLimiters) gin.HandlerFunc { return rl.mfaState },
			limit: mfaStateRateLimitPerMinute,
			key:   "rl:auth:mfa:state:203.0.113.7",
		},
		{
			name:  "reset password init",
			pick:  func(rl authRateLimiters) gin.HandlerFunc { return rl.resetPasswordInit },
			limit: resetPasswordInitRateLimitPerMinute,
			key:   "rl:auth:reset-password:init:203.0.113.7",
		},
		{
			name:  "reset password verify",
			pick:  func(rl authRateLimiters) gin.HandlerFunc { return rl.resetPasswordVerify },
			limit: resetPasswordVerifyRateLimitPerMinute,
			key:   "rl:auth:reset-password:verify:203.0.113.7",
		},
		{
			name:  "reset password complete",
			pick:  func(rl authRateLimiters) gin.HandlerFunc { return rl.resetPasswordComplete },
			limit: resetPasswordCompleteRateLimitPerMinute,
			key:   "rl:auth:reset-password:complete:203.0.113.7",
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
		t.Fatalf("expected to list redis keys, got %v", err)
	}
	slices.Sort(keys)

	if !slices.Equal(keys, want) {
		t.Errorf("expected keys %v, got %v", want, keys)
	}
}

func TestNewRateLimiters(t *testing.T) {
	limiters := collectRateLimiters(newTestRedis(t))
	for _, tt := range rateLimiterCases() {
		if tt.pick(limiters) == nil {
			t.Errorf("expected %s limiter to be non-nil", tt.name)
		}
	}
}

func TestRateLimiter_EnforceLimit(t *testing.T) {
	for _, tt := range rateLimiterCases() {
		t.Run(tt.name, func(t *testing.T) {
			store := newTestRedis(t)
			router := newLimitedRouter(tt.pick(collectRateLimiters(store)))

			for i := 1; i <= tt.limit+1; i++ {
				w := serveLimitedRequest(t, router, http.MethodGet, "/test")
				if i <= tt.limit {
					if w.Code != http.StatusNoContent {
						t.Fatalf("request %d: expected status %d, got %d", i, http.StatusNoContent, w.Code)
					}
					continue
				}
				if w.Code != http.StatusTooManyRequests {
					t.Fatalf("request %d: expected status %d after exceeding limit %d, got %d",
						i, http.StatusTooManyRequests, tt.limit, w.Code)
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
			router := newLimitedRouter(tt.pick(collectRateLimiters(store)))

			w := serveLimitedRequest(t, router, http.MethodGet, "/test")
			if w.Code != http.StatusNoContent {
				t.Fatalf("expected status %d, got %d", http.StatusNoContent, w.Code)
			}

			requireRedisKeys(t, store, tt.key)
		})
	}
}
