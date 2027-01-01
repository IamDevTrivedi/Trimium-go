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

func (r *callRecorder) HandleCreateProfilePhotoUploadURL(c *gin.Context) {
	r.calls = append(r.calls, "create profile photo upload url")
	c.Status(http.StatusNoContent)
}

func (r *callRecorder) HandleConfirmProfilePhoto(c *gin.Context) {
	r.calls = append(r.calls, "confirm profile photo")
	c.Status(http.StatusNoContent)
}

func noopMiddleware(*gin.Context) {}

func TestRegisterRoutes_WiresMiddlewareAndHandlers(t *testing.T) {
	tests := []struct {
		method    string
		path      string
		wantCalls []string
	}{
		{
			method:    http.MethodGet,
			path:      "/api/v1/user/me",
			wantCalls: []string{"me limiter", "auth guard", "get profile"},
		},
		{
			method:    http.MethodPatch,
			path:      "/api/v1/user/me",
			wantCalls: []string{"update me limiter", "auth guard", "update profile"},
		},
		{
			method:    http.MethodPost,
			path:      "/api/v1/user/profile-photo/upload-url",
			wantCalls: []string{"create profile photo upload url limiter", "auth guard", "create profile photo upload url"},
		},
		{
			method:    http.MethodPost,
			path:      "/api/v1/user/profile-photo/confirm",
			wantCalls: []string{"confirm profile photo limiter", "auth guard", "confirm profile photo"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			rec := &callRecorder{}
			router := gin.New()
			RegisterRoutes(
				router,
				RateLimiters{
					Me:                          rec.step("me limiter"),
					UpdateMe:                    rec.step("update me limiter"),
					CreateProfilePhotoUploadURL: rec.step("create profile photo upload url limiter"),
					ConfirmProfilePhoto:         rec.step("confirm profile photo limiter"),
				},
				rec.step("auth guard"),
				rec,
			)

			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, http.NoBody))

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
	RegisterRoutes(router, RateLimiters{Me: noopMiddleware, UpdateMe: noopMiddleware, CreateProfilePhotoUploadURL: noopMiddleware, ConfirmProfilePhoto: noopMiddleware}, noopMiddleware, &callRecorder{})

	routes := router.Routes()
	got := make([]string, 0, len(routes))
	for _, route := range routes {
		got = append(got, route.Method+" "+route.Path)
	}
	slices.Sort(got)

	want := []string{
		http.MethodGet + " /api/v1/user/me",
		http.MethodPatch + " /api/v1/user/me",
		http.MethodPost + " /api/v1/user/profile-photo/confirm",
		http.MethodPost + " /api/v1/user/profile-photo/upload-url",
	}
	if !slices.Equal(got, want) {
		t.Errorf("expected routes %v, got %v", want, got)
	}
}

func TestRegister_RoutesCarryTheirOwnLimiter(t *testing.T) {
	tests := []struct {
		method  string
		path    string
		wantKey string
	}{
		{
			method:  http.MethodGet,
			path:    "/api/v1/user/me",
			wantKey: "rl:user:me:203.0.113.7",
		},
		{
			method:  http.MethodPatch,
			path:    "/api/v1/user/me",
			wantKey: "rl:user:me:update:203.0.113.7",
		},
		{
			method:  http.MethodPost,
			path:    "/api/v1/user/profile-photo/upload-url",
			wantKey: "rl:user:profile-photo:upload-url:203.0.113.7",
		},
		{
			method:  http.MethodPost,
			path:    "/api/v1/user/profile-photo/confirm",
			wantKey: "rl:user:profile-photo:confirm:203.0.113.7",
		},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			store := newTestRedis(t)

			router := gin.New()
			router.Use(middleware.RequestID(), middleware.RequestIP())
			Register(router, func(c *gin.Context) {
				c.AbortWithStatus(http.StatusTeapot)
			}, store, nil, nil, nil)

			w := serveLimitedRequest(t, router, tt.method, tt.path)

			if w.Code != http.StatusTeapot {
				t.Fatalf("expected status %d, got %d: %s", http.StatusTeapot, w.Code, w.Body.String())
			}

			requireRedisKeys(t, store, tt.wantKey)
		})
	}
}
