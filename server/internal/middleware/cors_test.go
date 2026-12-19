package middleware

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/gin-gonic/gin"
)

func newCORSTestRouter(allowedOrigins []string, nextCalled *bool) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(CORS(CORSConfig{AllowedOrigins: allowedOrigins}))
	router.GET("/test", func(c *gin.Context) {
		*nextCalled = true
		c.Status(http.StatusOK)
	})
	router.OPTIONS("/test", func(c *gin.Context) {
		*nextCalled = true
		c.Status(http.StatusOK)
	})
	return router
}

func TestCORS_NoOrigin(t *testing.T) {
	var called bool
	router := newCORSTestRouter([]string{"http://localhost:3001"}, &called)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if !called {
		t.Fatal("expected next handler to be called")
	}
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("Access-Control-Allow-Origin = %q, want empty", got)
	}
	if !slices.Contains(w.Header().Values("Vary"), "Origin") {
		t.Errorf("Vary = %#v, want to contain Origin", w.Header().Values("Vary"))
	}
}

func TestCORS_AllowedOrigin(t *testing.T) {
	tests := []struct {
		name           string
		allowedOrigins []string
		requestOrigin  string
	}{
		{
			name:           "exact match",
			allowedOrigins: []string{"http://localhost:3001", "http://localhost:3000"},
			requestOrigin:  "http://localhost:3001",
		},
		{
			name:           "trailing slash and spaces in config normalized",
			allowedOrigins: []string{" http://localhost:3001/ "},
			requestOrigin:  "http://localhost:3001",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var called bool
			router := newCORSTestRouter(tt.allowedOrigins, &called)

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test", nil)
			req.Header.Set("Origin", tt.requestOrigin)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if !called {
				t.Fatal("expected next handler to be called")
			}
			if w.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
			}
			if got := w.Header().Get("Access-Control-Allow-Origin"); got != tt.requestOrigin {
				t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, tt.requestOrigin)
			}
			if got := w.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
				t.Errorf("Access-Control-Allow-Credentials = %q, want %q", got, "true")
			}
			if got := w.Header().Get("Access-Control-Expose-Headers"); got != corsExposedHeaders {
				t.Errorf("Access-Control-Expose-Headers = %q, want %q", got, corsExposedHeaders)
			}
			if !slices.Contains(w.Header().Values("Vary"), "Origin") {
				t.Errorf("Vary = %#v, want to contain Origin", w.Header().Values("Vary"))
			}
		})
	}
}

func TestCORS_AllowedPreflight(t *testing.T) {
	var called bool
	router := newCORSTestRouter([]string{"http://localhost:3001"}, &called)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodOptions, "/test", nil)
	req.Header.Set("Origin", "http://localhost:3001")
	req.Header.Set("Access-Control-Request-Method", http.MethodPatch)
	req.Header.Set("Access-Control-Request-Headers", "Authorization, Content-Type")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if called {
		t.Fatal("expected preflight request to be aborted before next handler")
	}
	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusNoContent)
	}
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:3001" {
		t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, "http://localhost:3001")
	}
	if got := w.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Errorf("Access-Control-Allow-Credentials = %q, want %q", got, "true")
	}
	if got := w.Header().Get("Access-Control-Allow-Methods"); got != corsAllowedMethods {
		t.Errorf("Access-Control-Allow-Methods = %q, want %q", got, corsAllowedMethods)
	}
	if got := w.Header().Get("Access-Control-Allow-Headers"); got != corsAllowedHeaders {
		t.Errorf("Access-Control-Allow-Headers = %q, want %q", got, corsAllowedHeaders)
	}
	if got := w.Header().Get("Access-Control-Max-Age"); got != corsMaxAgeSeconds {
		t.Errorf("Access-Control-Max-Age = %q, want %q", got, corsMaxAgeSeconds)
	}
	vary := w.Header().Values("Vary")
	for _, want := range []string{"Origin", "Access-Control-Request-Method", "Access-Control-Request-Headers"} {
		if !slices.Contains(vary, want) {
			t.Errorf("Vary = %#v, want to contain %q", vary, want)
		}
	}
}

func TestCORS_DisallowedOrigin(t *testing.T) {
	t.Run("simple request omits cors headers", func(t *testing.T) {
		var called bool
		router := newCORSTestRouter([]string{"http://localhost:3001"}, &called)

		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test", nil)
		req.Header.Set("Origin", "http://evil.example.com")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if !called {
			t.Fatal("expected next handler to be called")
		}
		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
		}
		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Errorf("Access-Control-Allow-Origin = %q, want empty", got)
		}
		if got := w.Header().Get("Access-Control-Allow-Credentials"); got != "" {
			t.Errorf("Access-Control-Allow-Credentials = %q, want empty", got)
		}
		if !slices.Contains(w.Header().Values("Vary"), "Origin") {
			t.Errorf("Vary = %#v, want to contain Origin", w.Header().Values("Vary"))
		}
	})

	t.Run("preflight request returns 403", func(t *testing.T) {
		var called bool
		router := newCORSTestRouter([]string{"http://localhost:3001"}, &called)

		req := httptest.NewRequestWithContext(t.Context(), http.MethodOptions, "/test", nil)
		req.Header.Set("Origin", "http://evil.example.com")
		req.Header.Set("Access-Control-Request-Method", http.MethodPost)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if called {
			t.Fatal("expected preflight request to be aborted before next handler")
		}
		if w.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want %d", w.Code, http.StatusForbidden)
		}
		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Errorf("Access-Control-Allow-Origin = %q, want empty", got)
		}
		vary := w.Header().Values("Vary")
		for _, want := range []string{"Origin", "Access-Control-Request-Method", "Access-Control-Request-Headers"} {
			if !slices.Contains(vary, want) {
				t.Errorf("Vary = %#v, want to contain %q", vary, want)
			}
		}
	})
}
