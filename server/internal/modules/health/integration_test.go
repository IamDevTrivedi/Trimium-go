//go:build integration

package health

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/database"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/middleware"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/queue"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/response"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/testutil"
)

func intgRequireEnvelope(t *testing.T, w *httptest.ResponseRecorder, wantStatus int, wantSuccess bool, wantMsg string, wantMeta any) {
	t.Helper()

	if w.Code != wantStatus {
		t.Fatalf("expected status %d, got %d: %s", wantStatus, w.Code, w.Body.String())
	}
	var env response.Response
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if env.Success != wantSuccess {
		t.Errorf("expected success=%v, got %v", wantSuccess, env.Success)
	}
	if env.Msg != wantMsg {
		t.Errorf("expected msg %q, got %q", wantMsg, env.Msg)
	}
	if env.Timestamp <= 0 {
		t.Errorf("expected positive timestamp, got %d", env.Timestamp)
	}
	if !reflect.DeepEqual(env.Metadata, wantMeta) {
		t.Errorf("expected metadata %v, got %v", wantMeta, env.Metadata)
	}
}

func intgNewQueue(t *testing.T) queue.Queue {
	t.Helper()
	client := asynq.NewClient(asynq.RedisClientOpt{
		Addr: fmt.Sprintf("%s:%d", testutil.RedisHost(), testutil.RedisPort()),
		DB:   0,
	})
	t.Cleanup(func() { _ = client.Close() })
	return queue.New(client)
}

func TestRegister_Integration(t *testing.T) {
	redisStore := testutil.NewRedis(t)
	mongoStore := testutil.NewMongo(t)
	s3Store := testutil.NewS3(t)
	q := intgNewQueue(t)

	t.Run("all health routes return 200", func(t *testing.T) {
		router := gin.New()
		router.Use(middleware.RequestID(), middleware.RequestIP())
		Register(router, redisStore, mongoStore, s3Store, q)

		cases := []struct {
			path    string
			wantMsg string
		}{
			{path: "/api/v1/healthz", wantMsg: "App is working"},
			{path: "/api/v1/healthz/redis", wantMsg: "Redis is working"},
			{path: "/api/v1/healthz/mongo", wantMsg: "Mongo is working"},
			{path: "/api/v1/healthz/s3", wantMsg: "S3 is working"},
		}

		for _, tc := range cases {
			t.Run(tc.path, func(t *testing.T) {
				w := httptest.NewRecorder()
				req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.path, nil)
				req.RemoteAddr = "203.0.113.20:5555"
				router.ServeHTTP(w, req)

				intgRequireEnvelope(t, w, http.StatusOK, true, tc.wantMsg, map[string]any{"status": "ok"})
			})
		}
	})

	t.Run("closed redis returns 503", func(t *testing.T) {
		closedRedis, err := database.NewRedis(t.Context(), database.RedisOptions{
			Host:         testutil.RedisHost(),
			Port:         testutil.RedisPort(),
			DB:           0,
			PoolSize:     5,
			MinIdleConns: 0,
			DialTimeout:  5 * time.Second,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 5 * time.Second,
			PingTimeout:  5 * time.Second,
		})
		if err != nil {
			t.Fatalf("connect redis: %v", err)
		}
		if err := closedRedis.Close(); err != nil {
			t.Fatalf("close redis: %v", err)
		}

		router := gin.New()
		router.Use(middleware.RequestID(), middleware.RequestIP())
		Register(router, closedRedis, mongoStore, s3Store, q)

		w := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/healthz/redis", nil)
		req.RemoteAddr = "203.0.113.21:5555"
		router.ServeHTTP(w, req)

		intgRequireEnvelope(t, w, http.StatusServiceUnavailable, false, "Redis is not working", nil)
	})

	t.Run("closed mongo returns 503", func(t *testing.T) {
		closedMongo, err := database.NewMongo(t.Context(), database.MongoOptions{
			URI:            testutil.MongoURI(),
			Database:       "trimium_test_closed_" + testutil.RandomHex(t, 4),
			MaxPoolSize:    5,
			MinPoolSize:    0,
			ConnectTimeout: 5 * time.Second,
			PingTimeout:    5 * time.Second,
		})
		if err != nil {
			t.Fatalf("connect mongo: %v", err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		_ = closedMongo.DB().Drop(ctx)
		if err := closedMongo.Close(ctx); err != nil {
			t.Fatalf("close mongo: %v", err)
		}

		router := gin.New()
		router.Use(middleware.RequestID(), middleware.RequestIP())
		Register(router, redisStore, closedMongo, s3Store, q)

		w := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/healthz/mongo", nil)
		req.RemoteAddr = "203.0.113.22:5555"
		router.ServeHTTP(w, req)

		intgRequireEnvelope(t, w, http.StatusServiceUnavailable, false, "Mongo is not working", nil)
	})

	t.Run("deleted s3 bucket returns 503", func(t *testing.T) {
		deletedS3 := testutil.NewS3(t)
		raw := s3.New(s3.Options{
			Region:       testutil.S3Region(),
			BaseEndpoint: aws.String(strings.TrimRight(testutil.S3Endpoint(), "/")),
			UsePathStyle: true,
			Credentials:  credentials.NewStaticCredentialsProvider(testutil.S3AccessKeyID(), testutil.S3SecretKey(), ""),
		})
		out, err := raw.ListObjectsV2(t.Context(), &s3.ListObjectsV2Input{Bucket: aws.String(deletedS3.Bucket())})
		if err != nil {
			t.Fatalf("list objects: %v", err)
		}
		if len(out.Contents) > 0 {
			objs := make([]types.ObjectIdentifier, 0, len(out.Contents))
			for _, obj := range out.Contents {
				objs = append(objs, types.ObjectIdentifier{Key: obj.Key})
			}
			if _, err := raw.DeleteObjects(t.Context(), &s3.DeleteObjectsInput{
				Bucket: aws.String(deletedS3.Bucket()),
				Delete: &types.Delete{Objects: objs},
			}); err != nil {
				t.Fatalf("delete objects: %v", err)
			}
		}
		if _, err := raw.DeleteBucket(t.Context(), &s3.DeleteBucketInput{Bucket: aws.String(deletedS3.Bucket())}); err != nil {
			t.Fatalf("delete bucket: %v", err)
		}

		router := gin.New()
		router.Use(middleware.RequestID(), middleware.RequestIP())
		Register(router, redisStore, mongoStore, deletedS3, q)

		w := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/healthz/s3", nil)
		req.RemoteAddr = "203.0.113.23:5555"
		router.ServeHTTP(w, req)

		intgRequireEnvelope(t, w, http.StatusServiceUnavailable, false, "S3 is not working", nil)
	})
}
