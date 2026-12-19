//go:build integration

package testutil

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/database"
)

const (
	defaultMongoURI      = "mongodb://root:root@127.0.0.1:15002/?authSource=admin" // #nosec G101 -- local docker-compose test credential
	defaultRedisHost     = "127.0.0.1"
	defaultRedisPort     = 15001
	defaultSMTPHost      = "127.0.0.1"
	defaultSMTPPort      = 15003
	defaultMailpitURL    = "http://127.0.0.1:15004"
	defaultS3Endpoint    = "http://127.0.0.1:15008"
	defaultS3Region      = "us-east-1"
	defaultS3AccessKeyID = "seaweedfs-local-access-key"
	defaultS3SecretKey   = "seaweedfs-local-secret-key" // #nosec G101 -- local docker-compose test credential
)

// Env helpers match server/docker-compose.test.yml defaults.
func MongoURI() string      { return envOr("TEST_MONGO_URI", defaultMongoURI) }
func RedisHost() string     { return envOr("TEST_REDIS_HOST", defaultRedisHost) }
func RedisPort() int        { return envIntOr("TEST_REDIS_PORT", defaultRedisPort) }
func SMTPHost() string      { return envOr("TEST_SMTP_HOST", defaultSMTPHost) }
func SMTPPort() int         { return envIntOr("TEST_SMTP_PORT", defaultSMTPPort) }
func MailpitURL() string    { return envOr("TEST_MAILPIT_URL", defaultMailpitURL) }
func S3Endpoint() string    { return envOr("TEST_S3_ENDPOINT", defaultS3Endpoint) }
func S3Region() string      { return envOr("TEST_S3_REGION", defaultS3Region) }
func S3AccessKeyID() string { return envOr("TEST_AWS_ACCESS_KEY_ID", defaultS3AccessKeyID) }
func S3SecretKey() string   { return envOr("TEST_AWS_SECRET_ACCESS_KEY", defaultS3SecretKey) }

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envIntOr(key string, fallback int) int {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func RandomHex(t *testing.T, numBytes int) string {
	t.Helper()
	buf := make([]byte, numBytes)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

// FallbackProfilePhotoPath resolves server/data/assets/fallback-profile-photo.webp regardless of package cwd.
func FallbackProfilePhotoPath(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("testutil: failed to locate current file")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "data", "assets", "fallback-profile-photo.webp")
}

// NewMongo creates an isolated MongoDB database with all application indexes ensured and drops it in t.Cleanup.
func NewMongo(t *testing.T) *database.Mongo {
	t.Helper()

	dbName := "trimium_test_" + RandomHex(t, 6)
	store, err := database.NewMongo(t.Context(), database.MongoOptions{
		URI:            MongoURI(),
		Database:       dbName,
		MaxPoolSize:    10,
		MinPoolSize:    1,
		ConnectTimeout: 5 * time.Second,
		PingTimeout:    5 * time.Second,
	})
	if err != nil {
		t.Fatalf("testutil: connect mongo: %v", err)
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = store.DB().Drop(ctx)
		_ = store.Close(ctx)
	})

	return store
}

// NewRedis connects to the test Redis instance and flushes DB 0 before returning and in t.Cleanup.
func NewRedis(t *testing.T) *database.Redis {
	t.Helper()

	store, err := database.NewRedis(t.Context(), database.RedisOptions{
		Host:         RedisHost(),
		Port:         RedisPort(),
		DB:           0,
		PoolSize:     10,
		MinIdleConns: 1,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		PingTimeout:  5 * time.Second,
	})
	if err != nil {
		t.Fatalf("testutil: connect redis: %v", err)
	}

	if err := store.Client().FlushDB(t.Context()).Err(); err != nil {
		_ = store.Close()
		t.Fatalf("testutil: flush redis: %v", err)
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = store.Client().FlushDB(ctx).Err()
		_ = store.Close()
	})

	return store
}

// NewS3 creates an isolated SeaweedFS bucket via database.NewS3 and empties + deletes it in t.Cleanup.
func NewS3(t *testing.T) *database.S3 {
	t.Helper()

	bucket := "test-bucket-" + RandomHex(t, 6)
	endpoint := strings.TrimRight(S3Endpoint(), "/")
	region := S3Region()
	accessKey := S3AccessKeyID()
	secretKey := S3SecretKey()

	store, err := database.NewS3(t.Context(), database.S3Options{
		Endpoint:                 endpoint,
		Region:                   region,
		Bucket:                   bucket,
		AccessKeyID:              accessKey,
		SecretAccessKey:          secretKey,
		ForcePathStyle:           true,
		PublicPrefix:             "public/",
		PublicBaseURL:            endpoint + "/" + bucket,
		PresignExpires:           5 * time.Minute,
		CORSAllowedOrigins:       []string{"http://localhost:3001"},
		FallbackProfilePhotoPath: FallbackProfilePhotoPath(t),
		PingTimeout:              5 * time.Second,
	})
	if err != nil {
		t.Fatalf("testutil: init s3: %v", err)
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

	return store
}

// MailpitMessage represents a full email retrieved from Mailpit's REST API.
type MailpitMessage struct {
	ID      string
	Subject string
	To      []string
	HTML    string
	Text    string
}

// MailpitClient polls and clears the test Mailpit instance.
type MailpitClient struct {
	baseURL string
	client  *http.Client
}

func NewMailpitClient() *MailpitClient {
	return &MailpitClient{
		baseURL: strings.TrimRight(MailpitURL(), "/"),
		client:  &http.Client{Timeout: 5 * time.Second},
	}
}

func (m *MailpitClient) Clear(t *testing.T) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodDelete, m.baseURL+"/api/v1/messages", nil)
	if err != nil {
		t.Fatalf("mailpit: build clear request: %v", err)
	}
	resp, err := m.client.Do(req)
	if err != nil {
		t.Fatalf("mailpit: clear messages: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("mailpit: clear messages status %d", resp.StatusCode)
	}
}

func (m *MailpitClient) WaitForMessage(t *testing.T, to, subjectSubstr string, timeout time.Duration) MailpitMessage {
	t.Helper()

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		msgs, err := m.listMessages(t.Context())
		if err == nil {
			for _, summary := range msgs {
				if !strings.Contains(summary.Subject, subjectSubstr) {
					continue
				}
				if !hasAddress(summary.To, to) {
					continue
				}
				full, err := m.getMessage(t.Context(), summary.ID)
				if err == nil {
					return full
				}
			}
		}
		time.Sleep(100 * time.Millisecond)
	}

	t.Fatalf("mailpit: timed out after %v waiting for email to %q with subject containing %q", timeout, to, subjectSubstr)
	return MailpitMessage{}
}

type mailpitAddr struct {
	Address string `json:"Address"`
}

type mailpitSummary struct {
	ID      string        `json:"ID"`
	Subject string        `json:"Subject"`
	To      []mailpitAddr `json:"To"`
}

type mailpitListResp struct {
	Messages []mailpitSummary `json:"messages"`
}

type mailpitDetailResp struct {
	ID      string        `json:"ID"`
	Subject string        `json:"Subject"`
	To      []mailpitAddr `json:"To"`
	HTML    string        `json:"HTML"`
	Text    string        `json:"Text"`
}

func (m *MailpitClient) listMessages(ctx context.Context) ([]mailpitSummary, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.baseURL+"/api/v1/messages", nil)
	if err != nil {
		return nil, err
	}
	resp, err := m.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("mailpit list status %d", resp.StatusCode)
	}
	var out mailpitListResp
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out.Messages, nil
}

func (m *MailpitClient) getMessage(ctx context.Context, id string) (MailpitMessage, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.baseURL+"/api/v1/message/"+url.PathEscape(id), nil)
	if err != nil {
		return MailpitMessage{}, err
	}
	resp, err := m.client.Do(req)
	if err != nil {
		return MailpitMessage{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return MailpitMessage{}, fmt.Errorf("mailpit detail status %d", resp.StatusCode)
	}
	var detail mailpitDetailResp
	if err := json.NewDecoder(resp.Body).Decode(&detail); err != nil {
		return MailpitMessage{}, err
	}
	to := make([]string, 0, len(detail.To))
	for _, a := range detail.To {
		to = append(to, a.Address)
	}
	return MailpitMessage{
		ID:      detail.ID,
		Subject: detail.Subject,
		To:      to,
		HTML:    detail.HTML,
		Text:    detail.Text,
	}, nil
}

func hasAddress(addrs []mailpitAddr, want string) bool {
	for _, a := range addrs {
		if strings.EqualFold(a.Address, want) {
			return true
		}
	}
	return false
}

// ExtractQueryParam parses a URL query parameter (e.g. cid, rid, signature) from an HTML email body.
func ExtractQueryParam(t *testing.T, body, param string) string {
	t.Helper()
	re := regexp.MustCompile(`[?&]` + regexp.QuoteMeta(param) + `=([A-Za-z0-9._~-]+)`)
	matches := re.FindStringSubmatch(body)
	if len(matches) < 2 {
		t.Fatalf("mailpit: query param %q not found in email body", param)
	}
	return matches[1]
}
