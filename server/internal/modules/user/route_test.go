package user

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/middleware"
)

type callRecorder struct {
	calls []string
}

func (r *callRecorder) step(name string) gin.HandlerFunc {
	return func(c *gin.Context) {
		r.calls = append(r.calls, name)
		c.Next()
	}
}

func (r *callRecorder) HandleGetProfile(c *gin.Context) {
	r.calls = append(r.calls, "get profile")
	c.Status(http.StatusNoContent)
}

func (r *callRecorder) HandleUpdateProfile(c *gin.Context) {
	r.calls = append(r.calls, "update profile")
	c.Status(http.StatusNoContent)
}

func noopMiddleware(*gin.Context) {}

func TestRegisterRoutes_WiresMiddlewareAndHandlers(t *testing.T) {
	tests := []struct {
		method    string
		wantCalls []string
	}{
		{
			method:    http.MethodGet,
			wantCalls: []string{"me limiter", "auth guard", "get profile"},
		},
		{
			method:    http.MethodPatch,
			wantCalls: []string{"update me limiter", "auth guard", "update profile"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.method, func(t *testing.T) {
			rec := &callRecorder{}
			router := gin.New()
			RegisterRoutes(router, rec.step("me limiter"), rec.step("update me limiter"), rec.step("auth guard"), rec)

			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), tt.method, "/api/v1/user/me", http.NoBody))

			if w.Code != http.StatusNoContent {
				t.Fatalf("expected status %d, got %d: %s", http.StatusNoContent, w.Code, w.Body.String())
			}
			if !slices.Equal(rec.calls, tt.wantCalls) {
				t.Errorf("expected calls %v, got %v", tt.wantCalls, rec.calls)
			}
		})
	}
}

func TestRegisterRoutes_RegistersExpectedRoutes(t *testing.T) {
	router := gin.New()
	RegisterRoutes(router, noopMiddleware, noopMiddleware, noopMiddleware, &callRecorder{})

	routes := router.Routes()
	got := make([]string, 0, len(routes))
	for _, route := range routes {
		got = append(got, route.Method+" "+route.Path)
	}
	slices.Sort(got)

	want := []string{http.MethodGet + " /api/v1/user/me", http.MethodPatch + " /api/v1/user/me"}
	if !slices.Equal(got, want) {
		t.Errorf("expected routes %v, got %v", want, got)
	}
}

func TestRegister_RoutesCarryTheirOwnLimiter(t *testing.T) {
	tests := []struct {
		method  string
		wantKey string
	}{
		{
			method:  http.MethodGet,
			wantKey: "rl:user:me:203.0.113.7",
		},
		{
			method:  http.MethodPatch,
			wantKey: "rl:user:me:update:203.0.113.7",
		},
	}

	for _, tt := range tests {
		t.Run(tt.method, func(t *testing.T) {
			store := newTestRedis(t)

			router := gin.New()
			router.Use(middleware.RequestID(), middleware.RequestIP())
			Register(router, func(c *gin.Context) {
				c.AbortWithStatus(http.StatusTeapot)
			}, store, nil, nil)

			w := serveLimitedRequest(t, router, tt.method, "/api/v1/user/me")

			if w.Code != http.StatusTeapot {
				t.Fatalf("expected status %d, got %d: %s", http.StatusTeapot, w.Code, w.Body.String())
			}

			requireRedisKeys(t, store, tt.wantKey)
		})
	}
}
