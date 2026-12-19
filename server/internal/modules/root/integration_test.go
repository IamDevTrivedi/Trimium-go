//go:build integration

package root

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/middleware"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/queue"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/response"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/testutil"
)

func TestRegister_Integration(t *testing.T) {
	redisStore := testutil.NewRedis(t)
	mongoStore := testutil.NewMongo(t)
	s3Store := testutil.NewS3(t)

	asynqClient := asynq.NewClient(asynq.RedisClientOpt{
		Addr: fmt.Sprintf("%s:%d", testutil.RedisHost(), testutil.RedisPort()),
		DB:   0,
	})
	t.Cleanup(func() { _ = asynqClient.Close() })

	router := gin.New()
	router.Use(middleware.RequestID(), middleware.RequestIP())
	Register(router, redisStore, mongoStore, s3Store, queue.New(asynqClient))

	doGet := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1", nil)
		req.RemoteAddr = "203.0.113.10:12345"
		router.ServeHTTP(w, req)
		return w
	}

	w1 := doGet()
	if w1.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", w1.Code, w1.Body.String())
	}
	if ct := w1.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("expected Content-Type %q, got %q", "application/json; charset=utf-8", ct)
	}
	if got := w1.Header().Get("X-RateLimit-Limit"); got != "60" {
		t.Errorf("expected X-RateLimit-Limit=60, got %q", got)
	}
	if got := w1.Header().Get("X-RateLimit-Remaining"); got != "59" {
		t.Errorf("expected X-RateLimit-Remaining=59, got %q", got)
	}

	var env response.Response
	if err := json.Unmarshal(w1.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !env.Success {
		t.Errorf("expected success=true, got false")
	}
	if env.Msg != "Welcome to Trimium API" {
		t.Errorf("expected msg %q, got %q", "Welcome to Trimium API", env.Msg)
	}
	if env.Timestamp <= 0 {
		t.Errorf("expected positive timestamp, got %d", env.Timestamp)
	}
	wantMeta := map[string]any{
		"name":    "Trimium API",
		"version": "1.0.0",
		"status":  "ok",
	}
	if !reflect.DeepEqual(env.Metadata, wantMeta) {
		t.Errorf("expected metadata %v, got %v", wantMeta, env.Metadata)
	}

	// Second request decrements the real Redis sliding-window counter.
	w2 := doGet()
	if w2.Code != http.StatusOK {
		t.Fatalf("second request: expected status 200, got %d", w2.Code)
	}
	if got := w2.Header().Get("X-RateLimit-Remaining"); got != "58" {
		t.Errorf("expected X-RateLimit-Remaining=58 on second request, got %q", got)
	}

	count, err := redisStore.Client().ZCard(t.Context(), "rl:root:index:203.0.113.10").Result()
	if err != nil {
		t.Fatalf("ZCard failed: %v", err)
	}
	if count != 2 {
		t.Errorf("expected Redis rate-limit key cardinality 2, got %d", count)
	}
}
