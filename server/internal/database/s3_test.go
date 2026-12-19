package database

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func writeFallbackProfilePhoto(t *testing.T) string {
	t.Helper()

	assetPath := filepath.Join(t.TempDir(), "fallback-profile-photo.webp")
	if err := os.WriteFile(assetPath, []byte("webp-bytes"), 0o600); err != nil {
		t.Fatalf("write fallback asset: %v", err)
	}

	return assetPath
}

func validS3Options(t *testing.T, endpoint string) S3Options {
	t.Helper()

	return S3Options{
		Endpoint:                 endpoint,
		Region:                   "us-east-1",
		Bucket:                   "local-app-bucket",
		AccessKeyID:              "test-access-key",
		SecretAccessKey:          "test-secret-key",
		ForcePathStyle:           true,
		PublicPrefix:             "public/",
		PublicBaseURL:            "http://localhost:5008/local-app-bucket",
		PresignExpires:           5 * time.Minute,
		CORSAllowedOrigins:       []string{"http://localhost:3001"},
		FallbackProfilePhotoPath: writeFallbackProfilePhoto(t),
		PingTimeout:              2 * time.Second,
	}
}

func TestNewS3_Validation(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*S3Options)
		wantErr string
	}{
		{
			name:    "invalid endpoint url",
			mutate:  func(o *S3Options) { o.Endpoint = "not-a-url" },
			wantErr: "s3: invalid endpoint",
		},
		{
			name:    "empty region",
			mutate:  func(o *S3Options) { o.Region = "" },
			wantErr: "s3: region is required",
		},
		{
			name:    "empty bucket",
			mutate:  func(o *S3Options) { o.Bucket = "" },
			wantErr: "s3: bucket name is required",
		},
		{
			name:    "empty access key id",
			mutate:  func(o *S3Options) { o.AccessKeyID = "" },
			wantErr: "s3: access key id is required",
		},
		{
			name:    "empty secret access key",
			mutate:  func(o *S3Options) { o.SecretAccessKey = "" },
			wantErr: "s3: secret access key is required",
		},
		{
			name:    "empty public prefix",
			mutate:  func(o *S3Options) { o.PublicPrefix = "/" },
			wantErr: "s3: public prefix is required",
		},
		{
			name:    "empty public base url",
			mutate:  func(o *S3Options) { o.PublicBaseURL = "" },
			wantErr: "s3: public base url is required",
		},
		{
			name:    "invalid public base url",
			mutate:  func(o *S3Options) { o.PublicBaseURL = "ftp://example.com" },
			wantErr: "s3: invalid public base url",
		},
		{
			name:    "zero presign expires",
			mutate:  func(o *S3Options) { o.PresignExpires = 0 },
			wantErr: "s3: presign expires 0s must be greater than zero",
		},
		{
			name:    "empty cors origins",
			mutate:  func(o *S3Options) { o.CORSAllowedOrigins = nil },
			wantErr: "s3: cors allowed origins are required",
		},
		{
			name:    "invalid cors origin",
			mutate:  func(o *S3Options) { o.CORSAllowedOrigins = []string{"not-a-url"} },
			wantErr: "s3: invalid cors origin",
		},
		{
			name:    "empty fallback asset path",
			mutate:  func(o *S3Options) { o.FallbackProfilePhotoPath = "" },
			wantErr: "s3: fallback profile photo path is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := validS3Options(t, "http://127.0.0.1:1")
			tt.mutate(&opts)

			store, err := NewS3(context.Background(), opts)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tt.wantErr, err.Error())
			}
			if store != nil {
				t.Fatalf("expected nil *S3 on error, got %+v", store)
			}
		})
	}
}

func TestRenderPublicBucketPolicy(t *testing.T) {
	policy, err := renderPublicBucketPolicy("my-bucket", "public/")
	if err != nil {
		t.Fatalf("renderPublicBucketPolicy() error = %v", err)
	}

	var parsed struct {
		Version   string `json:"Version"`
		Statement []struct {
			Sid       string `json:"Sid"`
			Effect    string `json:"Effect"`
			Principal string `json:"Principal"`
			Action    string `json:"Action"`
			Resource  string `json:"Resource"`
		} `json:"Statement"`
	}
	if err := json.Unmarshal([]byte(policy), &parsed); err != nil {
		t.Fatalf("unmarshal policy JSON: %v", err)
	}
	if len(parsed.Statement) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(parsed.Statement))
	}
	stmt := parsed.Statement[0]
	if stmt.Effect != "Allow" || stmt.Principal != "*" || stmt.Action != "s3:GetObject" {
		t.Errorf("unexpected statement: %+v", stmt)
	}
	if stmt.Resource != "arn:aws:s3:::my-bucket/public/*" {
		t.Errorf("Resource = %q, want %q", stmt.Resource, "arn:aws:s3:::my-bucket/public/*")
	}
}

func TestNewS3_BucketSetupAndOperations(t *testing.T) {
	var (
		mu             sync.Mutex
		bucketExists   bool
		storedPolicy   string
		storedCORS     string
		objects        = make(map[string]string)
		uploadedPhotos int
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		q := r.URL.Query()
		path := strings.TrimPrefix(r.URL.Path, "/")

		switch {
		case path == "local-app-bucket" && r.Method == http.MethodHead:
			if !bucketExists {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusOK)

		case path == "local-app-bucket" && q.Has("policy") && r.Method == http.MethodPut:
			body, _ := io.ReadAll(r.Body)
			storedPolicy = string(body)
			w.WriteHeader(http.StatusNoContent)

		case path == "local-app-bucket" && q.Has("cors") && r.Method == http.MethodPut:
			body, _ := io.ReadAll(r.Body)
			storedCORS = string(body)
			w.WriteHeader(http.StatusOK)

		case path == "local-app-bucket" && r.Method == http.MethodPut:
			bucketExists = true
			w.WriteHeader(http.StatusOK)

		case strings.HasPrefix(path, "local-app-bucket/"):
			key := strings.TrimPrefix(path, "local-app-bucket/")
			switch r.Method {
			case http.MethodHead:
				val, ok := objects[key]
				if !ok {
					w.WriteHeader(http.StatusNotFound)
					return
				}
				w.Header().Set("Content-Length", "10")
				_ = val
				w.WriteHeader(http.StatusOK)
			case http.MethodPut:
				body, _ := io.ReadAll(r.Body)
				objects[key] = string(body)
				if key == "public/fallback-profile-photo" {
					uploadedPhotos++
				}
				w.WriteHeader(http.StatusOK)
			case http.MethodGet:
				val, ok := objects[key]
				if !ok {
					w.WriteHeader(http.StatusNotFound)
					return
				}
				w.WriteHeader(http.StatusOK)
				_, _ = io.WriteString(w, val)
			case http.MethodDelete:
				delete(objects, key)
				w.WriteHeader(http.StatusNoContent)
			default:
				w.WriteHeader(http.StatusMethodNotAllowed)
			}

		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	opts := validS3Options(t, srv.URL)
	opts.PublicPrefix = "/public"

	store, err := NewS3(t.Context(), opts)
	if err != nil {
		t.Fatalf("NewS3() error = %v", err)
	}

	if store.Client() == nil || store.PresignClient() == nil {
		t.Fatal("expected non-nil S3 and presign clients")
	}
	if store.Bucket() != "local-app-bucket" {
		t.Errorf("Bucket() = %q, want %q", store.Bucket(), "local-app-bucket")
	}
	if store.Region() != "us-east-1" {
		t.Errorf("Region() = %q, want %q", store.Region(), "us-east-1")
	}
	if store.PublicPrefix() != "public/" {
		t.Errorf("PublicPrefix() = %q, want %q", store.PublicPrefix(), "public/")
	}
	if store.PublicBaseURL() != "http://localhost:5008/local-app-bucket" {
		t.Errorf("PublicBaseURL() = %q, want %q", store.PublicBaseURL(), "http://localhost:5008/local-app-bucket")
	}
	if store.PresignExpires() != 5*time.Minute {
		t.Errorf("PresignExpires() = %v, want %v", store.PresignExpires(), 5*time.Minute)
	}

	mu.Lock()
	if !bucketExists {
		t.Error("expected bucket to be created")
	}
	if !strings.Contains(storedPolicy, "arn:aws:s3:::local-app-bucket/public/*") {
		t.Errorf("unexpected storedPolicy: %s", storedPolicy)
	}
	if !strings.Contains(storedCORS, "http://localhost:3001") {
		t.Errorf("unexpected storedCORS: %s", storedCORS)
	}
	if objects["public/fallback-profile-photo"] != "webp-bytes" || uploadedPhotos != 1 {
		t.Errorf("unexpected fallback upload state: val=%q count=%d", objects["public/fallback-profile-photo"], uploadedPhotos)
	}
	mu.Unlock()

	// Re-running NewS3 when bucket and fallback object already exist should skip re-upload.
	if _, err := NewS3(t.Context(), opts); err != nil {
		t.Fatalf("second NewS3() error = %v", err)
	}
	mu.Lock()
	if uploadedPhotos != 1 {
		t.Errorf("expected fallback photo not to be re-uploaded, count=%d", uploadedPhotos)
	}
	mu.Unlock()
}

func TestNewS3_Unreachable(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping in -short mode: dials an unreachable local port")
	}

	opts := validS3Options(t, "http://127.0.0.1:1")
	opts.PingTimeout = 250 * time.Millisecond

	store, err := NewS3(context.Background(), opts)
	if err == nil {
		t.Fatal("expected error for unreachable S3 endpoint, got nil")
	}
	if !strings.Contains(err.Error(), "s3: bucket setup:") {
		t.Fatalf("expected error containing %q, got %q", "s3: bucket setup:", err.Error())
	}
	if store != nil {
		t.Fatalf("expected nil *S3 on error, got %+v", store)
	}
}

func TestNewS3_PingFailsAfterSetup(t *testing.T) {
	var mu sync.Mutex
	bucketHeads := 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		if r.Method == http.MethodHead && r.URL.Path == "/local-app-bucket" {
			bucketHeads++
			if bucketHeads > 1 {
				w.WriteHeader(http.StatusForbidden)
				return
			}
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	store, err := NewS3(t.Context(), validS3Options(t, srv.URL))
	if err == nil {
		t.Fatal("expected error when the bucket stops answering after the setup, got nil")
	}
	if !strings.Contains(err.Error(), "s3: ping: ") {
		t.Fatalf("expected error containing %q, got %q", "s3: ping: ", err.Error())
	}
	if store != nil {
		t.Fatalf("expected nil *S3 on error, got %+v", store)
	}

	mu.Lock()
	defer mu.Unlock()
	if bucketHeads != 2 {
		t.Errorf("expected the bucket to be pinged twice, got %d", bucketHeads)
	}
}

func newTestS3Store(endpoint, region string) *S3 {
	awsCfg := aws.Config{
		Region:      region,
		Credentials: credentials.NewStaticCredentialsProvider("test-access-key", "test-secret-key", ""),
	}

	return &S3{
		client: s3.NewFromConfig(awsCfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(endpoint)
			o.UsePathStyle = true
			o.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
			o.ResponseChecksumValidation = aws.ResponseChecksumValidationWhenRequired
		}),
		bucket:       "local-app-bucket",
		region:       region,
		publicPrefix: "public/",
	}
}

func TestNormalizeS3Prefix(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr string
	}{
		{name: "name without slashes", raw: "public", want: "public/"},
		{name: "name with a trailing slash", raw: "public/", want: "public/"},
		{name: "name wrapped in slashes", raw: "/public/", want: "public/"},
		{name: "name with spaces", raw: " public/ ", want: "public/"},
		{name: "nested path", raw: "/static/public/", want: "static/public/"},
		{name: "empty", raw: "", wantErr: "s3: public prefix is required"},
		{name: "spaces only", raw: "   ", wantErr: "s3: public prefix is required"},
		{name: "slash only", raw: "/", wantErr: "s3: public prefix is required"},
		{name: "slashes only", raw: "///", wantErr: "s3: public prefix is required"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeS3Prefix(tt.raw)

			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error %q, got nil", tt.wantErr)
				}
				if err.Error() != tt.wantErr {
					t.Errorf("expected error %q, got %q", tt.wantErr, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
			if got != tt.want {
				t.Errorf("expected prefix %q, got %q", tt.want, got)
			}
		})
	}
}

func TestValidateOptionalHTTPURL(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr string
	}{
		{name: "empty", raw: "", want: ""},
		{name: "spaces only", raw: "   ", want: ""},
		{name: "trimmed", raw: "  http://127.0.0.1:8333  ", want: "http://127.0.0.1:8333"},
		{name: "trailing slash removed", raw: "http://127.0.0.1:8333/", want: "http://127.0.0.1:8333"},
		{name: "uppercase scheme kept as written", raw: "HTTP://Example.com", want: "HTTP://Example.com"},
		{name: "https with a path", raw: "https://s3.example.com/bucket/", want: "https://s3.example.com/bucket"},
		{name: "no scheme", raw: "example.com", wantErr: `s3: invalid endpoint "example.com"`},
		{name: "unsupported scheme", raw: "ftp://example.com", wantErr: `s3: invalid endpoint "ftp://example.com"`},
		{name: "no host", raw: "http://", wantErr: `s3: invalid endpoint "http://"`},
		{name: "path without a host", raw: "http:///path", wantErr: `s3: invalid endpoint "http:///path"`},
		{name: "protocol relative", raw: "//host/path", wantErr: `s3: invalid endpoint "//host/path"`},
		{name: "space in the host", raw: "http://a b", wantErr: `s3: invalid endpoint "http://a b"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validateOptionalHTTPURL(tt.raw, "endpoint")

			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error %q, got nil", tt.wantErr)
				}
				if err.Error() != tt.wantErr {
					t.Errorf("expected error %q, got %q", tt.wantErr, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
			if got != tt.want {
				t.Errorf("expected url %q, got %q", tt.want, got)
			}
		})
	}
}

func TestValidateRequiredHTTPURL(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		label   string
		want    string
		wantErr string
	}{
		{name: "empty", raw: "", label: "public base url", wantErr: "s3: public base url is required"},
		{name: "spaces only", raw: "   ", label: "public base url", wantErr: "s3: public base url is required"},
		{name: "trimmed", raw: "  http://localhost:5008  ", label: "public base url", want: "http://localhost:5008"},
		{
			name:  "trailing slashes removed",
			raw:   "http://localhost:5008/local-app-bucket///",
			label: "public base url",
			want:  "http://localhost:5008/local-app-bucket",
		},
		{name: "uppercase scheme kept as written", raw: "HTTP://Example.com/", label: "public base url", want: "HTTP://Example.com"},
		{name: "no scheme", raw: "not-a-url", label: "cors origin", wantErr: `s3: invalid cors origin "not-a-url"`},
		{name: "unsupported scheme", raw: "ftp://example.com", label: "public base url", wantErr: `s3: invalid public base url "ftp://example.com"`},
		{name: "no host", raw: "http://", label: "public base url", wantErr: `s3: invalid public base url "http://"`},
		{name: "space in the host", raw: "http://a b", label: "public base url", wantErr: `s3: invalid public base url "http://a b"`},
		{
			name:    "raw value is reported untrimmed",
			raw:     "  not-a-url  ",
			label:   "public base url",
			wantErr: `s3: invalid public base url "  not-a-url  "`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validateRequiredHTTPURL(tt.raw, tt.label)

			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error %q, got nil", tt.wantErr)
				}
				if err.Error() != tt.wantErr {
					t.Errorf("expected error %q, got %q", tt.wantErr, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
			if got != tt.want {
				t.Errorf("expected url %q, got %q", tt.want, got)
			}
		})
	}
}

func TestS3_Ping(t *testing.T) {
	tests := []struct {
		name           string
		status         int
		wantErr        bool
		wantIsNotFound bool
	}{
		{name: "bucket exists", status: http.StatusOK},
		{name: "bucket missing", status: http.StatusNotFound, wantErr: true, wantIsNotFound: true},
		{name: "access denied", status: http.StatusForbidden, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
			}))
			t.Cleanup(srv.Close)

			err := newTestS3Store(srv.URL, "us-east-1").Ping(t.Context())

			if !tt.wantErr {
				if err != nil {
					t.Fatalf("expected nil error, got %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if got := isS3NotFound(err); got != tt.wantIsNotFound {
				t.Errorf("expected isS3NotFound %v, got %v: %v", tt.wantIsNotFound, got, err)
			}
		})
	}

	t.Run("endpoint closed", func(t *testing.T) {
		if testing.Short() {
			t.Skip("skipping in -short mode: dials an unreachable local port")
		}

		srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		srv.Close()

		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		defer cancel()

		if err := newTestS3Store(srv.URL, "us-east-1").Ping(ctx); err == nil {
			t.Fatal("expected error for a closed endpoint, got nil")
		}
	})
}
