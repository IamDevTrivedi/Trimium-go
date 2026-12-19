package root

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/response"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

type mockService struct {
	info  *AppInfo
	err   error
	calls int
}

func (m *mockService) GetAppInfo(context.Context) (*AppInfo, error) {
	m.calls++
	return m.info, m.err
}

func TestHandler_HandleRoot(t *testing.T) {
	tests := []struct {
		name         string
		service      *mockService
		wantStatus   int
		wantSuccess  bool
		wantMsg      string
		wantMetadata any
	}{
		{
			name:         "returns welcome envelope with app info",
			service:      &mockService{info: &AppInfo{Name: "Trimium API", Version: "1.0.0", Status: "ok"}},
			wantStatus:   http.StatusOK,
			wantSuccess:  true,
			wantMsg:      "Welcome to Trimium API",
			wantMetadata: map[string]any{"name": "Trimium API", "version": "1.0.0", "status": "ok"},
		},
		{
			name:         "returns error envelope when service fails",
			service:      &mockService{err: errors.New("boom")},
			wantStatus:   http.StatusInternalServerError,
			wantSuccess:  false,
			wantMsg:      "App is not working",
			wantMetadata: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()
			router.GET("/test", NewHandler(tt.service).HandleRoot)

			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test", nil))

			if w.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d: %s", tt.wantStatus, w.Code, w.Body.String())
			}

			var got response.Response
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatalf("failed to parse response JSON: %v", err)
			}
			if got.Success != tt.wantSuccess {
				t.Errorf("expected success %v, got %v", tt.wantSuccess, got.Success)
			}
			if got.Msg != tt.wantMsg {
				t.Errorf("expected msg %q, got %q", tt.wantMsg, got.Msg)
			}
			if got.Timestamp <= 0 {
				t.Errorf("expected positive timestamp, got %d", got.Timestamp)
			}
			if tt.wantMetadata == nil {
				if got.Metadata != nil {
					t.Errorf("expected nil metadata, got %v", got.Metadata)
				}
			} else {
				metadata, ok := got.Metadata.(map[string]any)
				if !ok {
					t.Fatalf("expected object metadata, got %v", got.Metadata)
				}
				want, ok := tt.wantMetadata.(map[string]any)
				if !ok {
					t.Fatalf("expected want metadata to be a map, got %v", tt.wantMetadata)
				}
				for k, v := range want {
					if metadata[k] != v {
						t.Errorf("expected metadata[%q]=%v, got %v", k, v, metadata[k])
					}
				}
			}
		})
	}
}

func TestNewHandler(t *testing.T) {
	if h := NewHandler(&mockService{}); h == nil {
		t.Fatal("expected NewHandler to return a non-nil handler")
	}
}
