package request

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func benchmarkBindJSON(b *testing.B, body []byte) {
	b.Helper()
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.POST("/test", func(c *gin.Context) {
		var dst samplePayload
		if !BindJSON(c, &dst) {
			b.Fatalf("BindJSON returned false, status=%d", c.Writer.Status())
		}
	})

	req := httptest.NewRequestWithContext(b.Context(), http.MethodPost, "/test", nil)
	req.Header.Set("Content-Type", "application/json")
	var reader bytes.Reader

	b.SetBytes(int64(len(body)))

	for b.Loop() {
		reader.Reset(body)
		req.Body = io.NopCloser(&reader)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
	}
}

func BenchmarkBindJSON_Small(b *testing.B) {
	benchmarkBindJSON(b, []byte(`{"name":"trimium"}`))
}

func BenchmarkBindJSON_NearLimit(b *testing.B) {
	const (
		prefix = `{"name":"`
		suffix = `"}`
	)
	valueLen := int(MaxJSONBodyBytes) - len(prefix) - len(suffix)
	body := []byte(prefix + strings.Repeat("a", valueLen) + suffix)

	benchmarkBindJSON(b, body)
}
