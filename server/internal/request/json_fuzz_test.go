package request

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func FuzzBindJSON(f *testing.F) {
	gin.SetMode(gin.TestMode)

	const (
		jsonPrefix     = `{"name":"`
		jsonSuffix     = `"}`
		maxFuzzBodyLen = 64 * 1024
	)

	// Verify the > MaxJSONBodyBytes boundary once outside the fuzz loop so f.Fuzz
	// avoids allocating 1 MiB+ buffers on every iteration.
	checkOversized := func(label string, body []byte) {
		router := gin.New()
		var ok bool
		router.POST("/test", func(c *gin.Context) {
			var dst struct {
				Name string `json:"name"`
			}
			ok = BindJSON(c, &dst)
		})

		req := httptest.NewRequestWithContext(f.Context(), http.MethodPost, "/test", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if ok || w.Code != http.StatusRequestEntityTooLarge {
			f.Fatalf("%s oversized body: ok=%v status=%d, want ok=false status=%d", label, ok, w.Code, http.StatusRequestEntityTooLarge)
		}
	}

	oversizedValueLen := int(MaxJSONBodyBytes) - len(jsonPrefix) - len(jsonSuffix) + 1
	checkOversized("json-string", []byte(jsonPrefix+strings.Repeat("a", oversizedValueLen)+jsonSuffix))
	checkOversized("whitespace", bytes.Repeat([]byte(" "), int(MaxJSONBodyBytes)+1))

	router := gin.New()
	router.POST("/test", func(c *gin.Context) {
		var dst struct {
			Name string `json:"name"`
		}
		if BindJSON(c, &dst) {
			c.Status(http.StatusOK)
		}
	})

	f.Add([]byte(``))
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"name":"trimium"}`))
	f.Add([]byte(`{"name":`))
	f.Add([]byte(`null`))
	f.Add([]byte(`[]`))
	f.Add([]byte(`{"name":123}`))
	f.Add([]byte(`"\u0000\u001f"`))

	f.Fuzz(func(t *testing.T, body []byte) {
		if len(body) > maxFuzzBodyLen {
			body = body[:maxFuzzBodyLen]
		}

		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/test", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK && w.Code != http.StatusBadRequest && w.Code != http.StatusRequestEntityTooLarge {
			t.Errorf("unexpected status %d for body len %d", w.Code, len(body))
		}
	})
}
