package root

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRegisterRoutes(t *testing.T) {
	router := gin.New()
	RegisterRoutes(router, RateLimiters{Index: noopRateLimiter}, stubHandler{})

	routes := router.Routes()
	if len(routes) != 1 {
		t.Fatalf("expected exactly 1 route, got %d: %v", len(routes), routes)
	}

	route := routes[0]
	if route.Method != http.MethodGet {
		t.Errorf("expected GET route, got %q", route.Method)
	}
	if route.Path != "/api/v1" {
		t.Errorf("expected path %q, got %q", "/api/v1", route.Path)
	}
}

func noopRateLimiter(*gin.Context) {}

type stubHandler struct{}

func (stubHandler) HandleRoot(*gin.Context) {}
