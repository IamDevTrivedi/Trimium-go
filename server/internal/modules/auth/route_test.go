package auth

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
)

type stubHandler struct{}

func (stubHandler) HandleSignUpInit(*gin.Context)          {}
func (stubHandler) HandleSignUpVerify(*gin.Context)        {}
func (stubHandler) HandleCreateUser(*gin.Context)          {}
func (stubHandler) HandleResetPasswordInit(*gin.Context)   {}
func (stubHandler) HandleResetPasswordVerify(*gin.Context) {}
func (stubHandler) HandleResetPassword(*gin.Context)       {}

func noopRateLimiter(*gin.Context) {}

func TestRegisterRoutes(t *testing.T) {
	router := gin.New()
	RegisterRoutes(
		router,
		noopRateLimiter,
		noopRateLimiter,
		noopRateLimiter,
		noopRateLimiter,
		noopRateLimiter,
		noopRateLimiter,
		stubHandler{},
	)

	want := map[string]bool{
		"/api/v1/auth/signup/init":           true,
		"/api/v1/auth/signup/verify":         true,
		"/api/v1/auth/signup/create":         true,
		"/api/v1/auth/reset-password/init":   true,
		"/api/v1/auth/reset-password/verify": true,
		"/api/v1/auth/reset-password/reset":  true,
	}

	got := make(map[string]bool, len(router.Routes()))
	for _, route := range router.Routes() {
		if route.Method != http.MethodPost {
			t.Errorf("expected POST route for %q, got %q", route.Path, route.Method)
		}
		got[route.Path] = true
	}

	for path := range want {
		if !got[path] {
			t.Errorf("expected route %q to be registered, got routes %v", path, got)
		}
	}
	if len(got) != len(want) {
		t.Errorf("expected exactly %d routes, got %d: %v", len(want), len(got), got)
	}
}
