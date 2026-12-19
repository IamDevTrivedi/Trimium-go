package request

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/response"
)

type samplePayload struct {
	Name string `json:"name"`
}

func runBindJSONTest(t *testing.T, body []byte) (*httptest.ResponseRecorder, samplePayload, bool) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	var (
		got samplePayload
		ok  bool
	)

	router := gin.New()
	router.POST("/test", func(c *gin.Context) {
		ok = BindJSON(c, &got)
		if ok {
			response.Success(c, "ok", got)
		}
	})

	var req *http.Request
	if body == nil {
		req = httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/test", nil)
		req.Body = nil
	} else {
		req = httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/test", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w, got, ok
}

func decodeEnvelope(t *testing.T, w *httptest.ResponseRecorder) response.Response {
	t.Helper()
	var env response.Response
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("failed to decode response body %q: %v", w.Body.String(), err)
	}
	return env
}

func TestBindJSON_Valid(t *testing.T) {
	w, got, ok := runBindJSONTest(t, []byte(`{"name":"trimium"}`))
	if !ok {
		t.Fatal("BindJSON() = false, want true")
	}
	if got.Name != "trimium" {
		t.Errorf("Name = %q, want %q", got.Name, "trimium")
	}
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
}

func TestBindJSON_AtExactLimit(t *testing.T) {
	prefix := `{"name":"`
	suffix := `"}`
	valueLen := int(MaxJSONBodyBytes) - len(prefix) - len(suffix)
	body := []byte(prefix + strings.Repeat("a", valueLen) + suffix)

	w, got, ok := runBindJSONTest(t, body)
	if !ok {
		t.Fatalf("BindJSON() = false at exact limit (%d bytes), want true (status=%d, body=%s)", len(body), w.Code, w.Body.String())
	}
	if len(got.Name) != valueLen {
		t.Errorf("len(Name) = %d, want %d", len(got.Name), valueLen)
	}
}

func TestBindJSON_TooLarge(t *testing.T) {
	prefix := `{"name":"`
	suffix := `"}`
	valueLen := int(MaxJSONBodyBytes) - len(prefix) - len(suffix) + 1
	body := []byte(prefix + strings.Repeat("a", valueLen) + suffix)

	w, _, ok := runBindJSONTest(t, body)
	if ok {
		t.Fatal("BindJSON() = true, want false")
	}
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusRequestEntityTooLarge)
	}
	env := decodeEnvelope(t, w)
	if env.Success {
		t.Error("expected success=false")
	}
	if env.Msg != "Request body too large" {
		t.Errorf("msg = %q, want %q", env.Msg, "Request body too large")
	}
}

func TestBindJSON_InvalidJSON(t *testing.T) {
	w, _, ok := runBindJSONTest(t, []byte(`{"name":`))
	if ok {
		t.Fatal("BindJSON() = true, want false")
	}
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusBadRequest)
	}
	env := decodeEnvelope(t, w)
	if env.Success {
		t.Error("expected success=false")
	}
	if env.Msg != "Invalid request body" {
		t.Errorf("msg = %q, want %q", env.Msg, "Invalid request body")
	}
}

func TestBindJSON_NilBody(t *testing.T) {
	w, _, ok := runBindJSONTest(t, nil)
	if ok {
		t.Fatal("BindJSON() = true, want false")
	}
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusBadRequest)
	}
}
