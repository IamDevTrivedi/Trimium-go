//go:build integration

package database

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

const (
	intgDefaultMongoURI      = "mongodb://root:root@127.0.0.1:15002/?authSource=admin" // #nosec G101 -- local docker-compose test credential
	intgDefaultRedisHost     = "127.0.0.1"
	intgDefaultRedisPort     = 15001
	intgDefaultS3Endpoint    = "http://127.0.0.1:15008"
	intgDefaultS3Region      = "us-east-1"
	intgDefaultS3AccessKeyID = "seaweedfs-local-access-key"
	intgDefaultS3SecretKey   = "seaweedfs-local-secret-key" // #nosec G101 -- local docker-compose test credential
)

func intgEnvOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func intgEnvIntOr(key string, fallback int) int {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func intgRandomHex(t *testing.T, numBytes int) string {
	t.Helper()
	buf := make([]byte, numBytes)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

func intgFallbackPhotoPath(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("failed to locate current test file")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "data", "assets", "fallback-profile-photo.webp")
}

func TestNewMongo_Integration(t *testing.T) {
	dbName := "trimium_test_" + intgRandomHex(t, 6)
	store, err := NewMongo(t.Context(), MongoOptions{
		URI:            intgEnvOr("TEST_MONGO_URI", intgDefaultMongoURI),
		Database:       dbName,
		MaxPoolSize:    10,
		MinPoolSize:    1,
		ConnectTimeout: 5 * time.Second,
		PingTimeout:    5 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewMongo failed: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = store.DB().Drop(ctx)
		_ = store.Close(ctx)
	})

	if err := store.Ping(t.Context()); err != nil {
		t.Fatalf("Ping failed: %v", err)
	}

	// Verify all 5 indexes declared in mongoIndexes exist with the right uniqueness.
	for _, want := range mongoIndexes {
		cur, err := store.Collection(want.collection).Indexes().List(t.Context())
		if err != nil {
			t.Fatalf("list indexes for %s: %v", want.collection, err)
		}
		var docs []struct {
			Key    bson.D `bson:"key"`
			Unique bool   `bson:"unique"`
		}
		if err := cur.All(t.Context(), &docs); err != nil {
			t.Fatalf("decode indexes for %s: %v", want.collection, err)
		}

		found := false
		for _, doc := range docs {
			if len(doc.Key) != len(want.keys) {
				continue
			}
			match := true
			for i, elem := range want.keys {
				gotElem := doc.Key[i]
				if gotElem.Key != elem.Key {
					match = false
					break
				}
				wantVal, wantOK := elem.Value.(int)
				if !wantOK {
					match = false
					break
				}
				if num, ok := gotElem.Value.(int32); !ok || int(num) != wantVal {
					match = false
					break
				}
			}
			if !match {
				continue
			}
			if doc.Unique != want.unique {
				t.Errorf("collection %s index %v: expected unique=%v, got %v", want.collection, want.keys, want.unique, doc.Unique)
			}
			found = true
			break
		}
		if !found {
			t.Errorf("collection %s missing expected index %v (got %v)", want.collection, want.keys, docs)
		}
	}

	// Re-running ensureIndexes must be idempotent.
	if err := ensureIndexes(t.Context(), store.DB()); err != nil {
		t.Fatalf("second ensureIndexes call failed: %v", err)
	}

	// Duplicate key checks on every unique index.
	t.Run("duplicate key rejected", func(t *testing.T) {
		dupCases := []struct {
			name       string
			collection string
			first      bson.M
			second     bson.M
		}{
			{
				name:       "users email",
				collection: UsersCollection,
				first:      bson.M{"email": "dup@example.com", "username": "user_one"},
				second:     bson.M{"email": "dup@example.com", "username": "user_two"},
			},
			{
				name:       "users username",
				collection: UsersCollection,
				first:      bson.M{"email": "one@example.com", "username": "dup_user"},
				second:     bson.M{"email": "two@example.com", "username": "dup_user"},
			},
			{
				name:       "mfa user_id",
				collection: MFACollection,
				first:      bson.M{"user_id": bson.NewObjectID()},
				second:     nil,
			},
			{
				name:       "refresh_tokens token_hash",
				collection: RefreshTokensCollection,
				first:      bson.M{"token_hash": "hash-" + intgRandomHex(t, 4)},
				second:     nil,
			},
		}

		for _, tc := range dupCases {
			t.Run(tc.name, func(t *testing.T) {
				coll := store.Collection(tc.collection)
				if _, err := coll.InsertOne(t.Context(), tc.first); err != nil {
					t.Fatalf("insert first doc: %v", err)
				}
				second := tc.second
				if second == nil {
					second = bson.M{}
					for k, v := range tc.first {
						second[k] = v
					}
				}
				_, err := coll.InsertOne(t.Context(), second)
				if !mongo.IsDuplicateKeyError(err) {
					t.Fatalf("expected duplicate key error, got %v", err)
				}
			})
		}
	})
}

func TestNewRedis_Integration(t *testing.T) {
	store, err := NewRedis(t.Context(), RedisOptions{
		Host:         intgEnvOr("TEST_REDIS_HOST", intgDefaultRedisHost),
		Port:         intgEnvIntOr("TEST_REDIS_PORT", intgDefaultRedisPort),
		DB:           0,
		PoolSize:     10,
		MinIdleConns: 1,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		PingTimeout:  5 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewRedis failed: %v", err)
	}

	key := "test:database:" + intgRandomHex(t, 6)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = store.Client().Del(ctx, key).Err()
		_ = store.Close()
	})

	if err := store.Ping(t.Context()); err != nil {
		t.Fatalf("Ping failed: %v", err)
	}

	if err := store.Client().Set(t.Context(), key, "hello", 10*time.Second).Err(); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	got, err := store.Client().Get(t.Context(), key).Result()
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got != "hello" {
		t.Errorf("expected value %q, got %q", "hello", got)
	}

	ttl, err := store.Client().TTL(t.Context(), key).Result()
	if err != nil {
		t.Fatalf("TTL failed: %v", err)
	}
	if ttl <= 0 || ttl > 10*time.Second {
		t.Errorf("expected TTL in (0, 10s], got %v", ttl)
	}

	if err := store.Client().Del(t.Context(), key).Err(); err != nil {
		t.Fatalf("Del failed: %v", err)
	}
	if _, err := store.Client().Get(t.Context(), key).Result(); !errors.Is(err, redis.Nil) {
		t.Errorf("expected redis.Nil after delete, got %v", err)
	}

	if err := store.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	if err := store.Ping(t.Context()); err == nil {
		t.Error("expected Ping to fail after Close")
	}
}

func TestNewS3_Integration(t *testing.T) {
	bucket := "test-bucket-" + intgRandomHex(t, 6)
	endpoint := strings.TrimRight(intgEnvOr("TEST_S3_ENDPOINT", intgDefaultS3Endpoint), "/")
	region := intgEnvOr("TEST_S3_REGION", intgDefaultS3Region)
	accessKey := intgEnvOr("TEST_AWS_ACCESS_KEY_ID", intgDefaultS3AccessKeyID)
	secretKey := intgEnvOr("TEST_AWS_SECRET_ACCESS_KEY", intgDefaultS3SecretKey)
	origin := "http://localhost:3001"
	fallbackPath := intgFallbackPhotoPath(t)

	opts := S3Options{
		Endpoint:                 endpoint,
		Region:                   region,
		Bucket:                   bucket,
		AccessKeyID:              accessKey,
		SecretAccessKey:          secretKey,
		ForcePathStyle:           true,
		PublicPrefix:             "public/",
		PublicBaseURL:            endpoint + "/" + bucket,
		PresignExpires:           5 * time.Minute,
		CORSAllowedOrigins:       []string{origin},
		FallbackProfilePhotoPath: fallbackPath,
		PingTimeout:              5 * time.Second,
	}

	store, err := NewS3(t.Context(), opts)
	if err != nil {
		t.Fatalf("NewS3 failed: %v", err)
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		raw := s3.New(s3.Options{
			Region:       region,
			BaseEndpoint: aws.String(endpoint),
			UsePathStyle: true,
			Credentials:  credentials.NewStaticCredentialsProvider(accessKey, secretKey, ""),
		})
		out, err := raw.ListObjectsV2(ctx, &s3.ListObjectsV2Input{Bucket: aws.String(bucket)})
		if err == nil && len(out.Contents) > 0 {
			objs := make([]types.ObjectIdentifier, 0, len(out.Contents))
			for _, obj := range out.Contents {
				objs = append(objs, types.ObjectIdentifier{Key: obj.Key})
			}
			_, _ = raw.DeleteObjects(ctx, &s3.DeleteObjectsInput{
				Bucket: aws.String(bucket),
				Delete: &types.Delete{Objects: objs},
			})
		}
		_, _ = raw.DeleteBucket(ctx, &s3.DeleteBucketInput{Bucket: aws.String(bucket)})
	})

	if err := store.Ping(t.Context()); err != nil {
		t.Fatalf("Ping failed: %v", err)
	}

	policyOut, err := store.Client().GetBucketPolicy(t.Context(), &s3.GetBucketPolicyInput{
		Bucket: aws.String(bucket),
	})
	if err != nil {
		t.Fatalf("GetBucketPolicy failed: %v", err)
	}
	policy := aws.ToString(policyOut.Policy)
	if !strings.Contains(policy, bucket) || !strings.Contains(policy, "public/") {
		t.Errorf("unexpected bucket policy: %s", policy)
	}

	corsOut, err := store.Client().GetBucketCors(t.Context(), &s3.GetBucketCorsInput{
		Bucket: aws.String(bucket),
	})
	if err != nil {
		t.Fatalf("GetBucketCors failed: %v", err)
	}
	if len(corsOut.CORSRules) != 1 {
		t.Fatalf("expected 1 CORS rule, got %d", len(corsOut.CORSRules))
	}
	rule := corsOut.CORSRules[0]
	if !slices.Contains(rule.AllowedOrigins, origin) {
		t.Errorf("expected CORS AllowedOrigins to contain %q, got %v", origin, rule.AllowedOrigins)
	}
	if !slices.Contains(rule.ExposeHeaders, "ETag") {
		t.Errorf("expected CORS ExposeHeaders to contain ETag, got %v", rule.ExposeHeaders)
	}
	if aws.ToInt32(rule.MaxAgeSeconds) != corsMaxAgeSeconds {
		t.Errorf("expected CORS MaxAgeSeconds=%d, got %d", corsMaxAgeSeconds, aws.ToInt32(rule.MaxAgeSeconds))
	}

	key := store.PublicPrefix() + fallbackProfilePhotoObjectName
	headOut, err := store.Client().HeadObject(t.Context(), &s3.HeadObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		t.Fatalf("HeadObject %q failed: %v", key, err)
	}
	if aws.ToString(headOut.ContentType) != fallbackProfilePhotoContentType {
		t.Errorf("expected ContentType %q, got %q", fallbackProfilePhotoContentType, aws.ToString(headOut.ContentType))
	}
	if aws.ToString(headOut.ContentDisposition) != "inline" {
		t.Errorf("expected ContentDisposition %q, got %q", "inline", aws.ToString(headOut.ContentDisposition))
	}

	// Second NewS3 against the existing bucket must succeed idempotently.
	second, err := NewS3(t.Context(), opts)
	if err != nil {
		t.Fatalf("second NewS3 call failed: %v", err)
	}
	if err := second.Ping(t.Context()); err != nil {
		t.Fatalf("second Ping failed: %v", err)
	}
}
