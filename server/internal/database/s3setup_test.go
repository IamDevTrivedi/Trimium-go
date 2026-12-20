package database

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
)

type fakeS3Request struct {
	method             string
	path               string
	query              url.Values
	body               string
	contentType        string
	contentDisposition string
}

type fakeS3 struct {
	mu       sync.Mutex
	respond  func(fakeS3Request) int
	requests []fakeS3Request
}

type httpStatusError struct {
	status int
}

func (e *httpStatusError) Error() string {
	return fmt.Sprintf("http status %d", e.status)
}

func (e *httpStatusError) HTTPStatusCode() int {
	return e.status
}

func newFakeS3(t *testing.T, region string, respond func(fakeS3Request) int) (*fakeS3, *S3) {
	t.Helper()

	fake := &fakeS3{respond: respond}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		status := fake.record(fakeS3Request{
			method:             r.Method,
			path:               r.URL.Path,
			query:              r.URL.Query(),
			body:               string(body),
			contentType:        r.Header.Get("Content-Type"),
			contentDisposition: r.Header.Get("Content-Disposition"),
		})

		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)

	return fake, newTestS3Store(srv.URL, region)
}

func (f *fakeS3) record(req fakeS3Request) int {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.requests = append(f.requests, req)
	if f.respond == nil {
		return http.StatusOK
	}

	return f.respond(req)
}

func (f *fakeS3) sent() []fakeS3Request {
	f.mu.Lock()
	defer f.mu.Unlock()

	return append([]fakeS3Request(nil), f.requests...)
}

func statusByMethod(statuses map[string]int) func(fakeS3Request) int {
	return func(req fakeS3Request) int {
		if status, ok := statuses[req.method]; ok {
			return status
		}
		return http.StatusOK
	}
}

func statusUnless(rejected func(fakeS3Request) bool) func(fakeS3Request) int {
	return func(req fakeS3Request) int {
		if rejected != nil && rejected(req) {
			return http.StatusForbidden
		}
		return http.StatusOK
	}
}

func requireFakeS3Requests(t *testing.T, fake *fakeS3, want []fakeS3Request) {
	t.Helper()

	got := fake.sent()
	if len(got) != len(want) {
		t.Fatalf("expected %d requests, got %d: %+v", len(want), len(got), got)
	}
	for i := range want {
		if got[i].method != want[i].method || got[i].path != want[i].path {
			t.Errorf("expected request %d to be %s %s, got %s %s", i, want[i].method, want[i].path, got[i].method, got[i].path)
		}
	}
}

func requireEqualJSON(t *testing.T, got, want string) {
	t.Helper()

	var gotValue, wantValue any
	if err := json.Unmarshal([]byte(got), &gotValue); err != nil {
		t.Fatalf("expected valid JSON, got %q: %v", got, err)
	}
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatalf("failed to parse the expected JSON: %v", err)
	}
	if !reflect.DeepEqual(gotValue, wantValue) {
		t.Errorf("expected JSON %s, got %s", want, got)
	}
}

func TestEnsureBucketSetup(t *testing.T) {
	head := fakeS3Request{method: http.MethodHead, path: "/local-app-bucket"}
	write := fakeS3Request{method: http.MethodPut, path: "/local-app-bucket"}
	headPhoto := fakeS3Request{method: http.MethodHead, path: "/local-app-bucket/public/profile_photo/fallback-profile-photo"}

	tests := []struct {
		name         string
		rejected     func(fakeS3Request) bool
		wantErr      string
		wantRequests []fakeS3Request
	}{
		{
			name:         "runs every step",
			wantRequests: []fakeS3Request{head, write, write, write, headPhoto},
		},
		{
			name: "stops when the bucket cannot be ensured",
			rejected: func(req fakeS3Request) bool {
				return req.method == http.MethodHead && req.path == head.path
			},
			wantErr:      "ensure bucket: ",
			wantRequests: []fakeS3Request{head},
		},
		{
			name: "stops when the public policy is rejected",
			rejected: func(req fakeS3Request) bool {
				return req.query.Has("policy")
			},
			wantErr:      "attach public policy: ",
			wantRequests: []fakeS3Request{head, write},
		},
		{
			name: "stops when cors is rejected",
			rejected: func(req fakeS3Request) bool {
				return req.query.Has("cors")
			},
			wantErr:      "apply cors: ",
			wantRequests: []fakeS3Request{head, write, write},
		},
		{
			name: "stops when the fallback photo cannot be ensured",
			rejected: func(req fakeS3Request) bool {
				return req.path == headPhoto.path
			},
			wantErr:      "ensure fallback profile photo: ",
			wantRequests: []fakeS3Request{head, write, write, write, headPhoto},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake, store := newFakeS3(t, "us-east-1", statusUnless(tt.rejected))
			opts := S3Options{
				CORSAllowedOrigins:       []string{"http://localhost:3001"},
				FallbackProfilePhotoPath: writeFallbackProfilePhoto(t),
			}

			err := ensureBucketSetup(t.Context(), store, opts)

			requireFakeS3Requests(t, fake, tt.wantRequests)

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("expected nil error, got %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("expected error containing %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

func TestEnsureBucketExists(t *testing.T) {
	head := fakeS3Request{method: http.MethodHead, path: "/local-app-bucket"}
	create := fakeS3Request{method: http.MethodPut, path: "/local-app-bucket"}

	tests := []struct {
		name           string
		region         string
		statuses       map[string]int
		wantErr        bool
		wantRequests   []fakeS3Request
		wantCreateBody string
	}{
		{
			name:         "bucket exists",
			region:       "us-east-1",
			wantRequests: []fakeS3Request{head},
		},
		{
			name:         "bucket missing in us-east-1",
			region:       "us-east-1",
			statuses:     map[string]int{http.MethodHead: http.StatusNotFound},
			wantRequests: []fakeS3Request{head, create},
		},
		{
			name:           "bucket missing in another region",
			region:         "eu-west-1",
			statuses:       map[string]int{http.MethodHead: http.StatusNotFound},
			wantRequests:   []fakeS3Request{head, create},
			wantCreateBody: "<LocationConstraint>eu-west-1</LocationConstraint>",
		},
		{
			name:         "head rejected",
			region:       "us-east-1",
			statuses:     map[string]int{http.MethodHead: http.StatusForbidden},
			wantErr:      true,
			wantRequests: []fakeS3Request{head},
		},
		{
			name:         "create rejected",
			region:       "us-east-1",
			statuses:     map[string]int{http.MethodHead: http.StatusNotFound, http.MethodPut: http.StatusForbidden},
			wantErr:      true,
			wantRequests: []fakeS3Request{head, create},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake, store := newFakeS3(t, tt.region, statusByMethod(tt.statuses))

			err := ensureBucketExists(t.Context(), store)

			requireFakeS3Requests(t, fake, tt.wantRequests)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
			if len(tt.wantRequests) != 2 {
				return
			}

			body := fake.sent()[1].body
			if !strings.Contains(body, tt.wantCreateBody) {
				t.Errorf("expected create bucket body to contain %q, got %q", tt.wantCreateBody, body)
			}
			if tt.wantCreateBody == "" && body != "" {
				t.Errorf("expected an empty create bucket body, got %q", body)
			}
		})
	}
}

func TestRenderPublicBucketPolicy_ReplacesPlaceholders(t *testing.T) {
	tests := []struct {
		name         string
		bucket       string
		publicPrefix string
		want         string
	}{
		{
			name:         "bucket and prefix",
			bucket:       "my-bucket",
			publicPrefix: "public/",
			want:         "arn:aws:s3:::my-bucket/public/*",
		},
		{
			name:         "bucket with dots and a nested prefix",
			bucket:       "app.assets.example.com",
			publicPrefix: "static/public/",
			want:         "arn:aws:s3:::app.assets.example.com/static/public/*",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policy, err := renderPublicBucketPolicy(tt.bucket, tt.publicPrefix)
			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
			if strings.Contains(policy, "__BUCKET__") || strings.Contains(policy, "__PUBLIC_PREFIX__") {
				t.Error("expected no placeholder left in the policy")
			}
			if !strings.Contains(policy, tt.want) {
				t.Errorf("expected policy to contain %q, got %s", tt.want, policy)
			}
		})
	}
}

// Pin: the bucket name and the public prefix are substituted into the policy text without escaping, so a quote in either makes the render fail instead of being escaped.
func TestRenderPublicBucketPolicy_InvalidJSON(t *testing.T) {
	tests := []struct {
		name         string
		bucket       string
		publicPrefix string
	}{
		{name: "bucket name with a quote", bucket: `my"bucket`, publicPrefix: "public/"},
		{name: "public prefix with a quote", bucket: "my-bucket", publicPrefix: `pub"lic/`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policy, err := renderPublicBucketPolicy(tt.bucket, tt.publicPrefix)
			if err == nil {
				t.Fatalf("expected error, got nil policy %s", policy)
			}
			if err.Error() != "rendered s3 policy is invalid JSON" {
				t.Errorf("expected error %q, got %q", "rendered s3 policy is invalid JSON", err.Error())
			}
		})
	}
}

func TestApplyPublicBucketPolicy(t *testing.T) {
	const wantPolicy = `{"Version":"2012-10-17","Statement":[{"Sid":"AllowPublicReadOnPublicPrefix","Effect":"Allow","Principal":"*","Action":"s3:GetObject","Resource":"arn:aws:s3:::local-app-bucket/public/*"}]}`

	tests := []struct {
		name     string
		statuses map[string]int
		wantErr  bool
	}{
		{name: "stores the rendered policy"},
		{name: "rejected", statuses: map[string]int{http.MethodPut: http.StatusForbidden}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake, store := newFakeS3(t, "us-east-1", statusByMethod(tt.statuses))

			err := applyPublicBucketPolicy(t.Context(), store)

			requireFakeS3Requests(t, fake, []fakeS3Request{{method: http.MethodPut, path: "/local-app-bucket"}})

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}

			sent := fake.sent()
			if !sent[0].query.Has("policy") {
				t.Errorf("expected the policy query parameter, got %q", sent[0].query.Encode())
			}
			requireEqualJSON(t, sent[0].body, wantPolicy)
		})
	}
}

func TestApplyPublicBucketPolicy_InvalidBucketName(t *testing.T) {
	fake, store := newFakeS3(t, "us-east-1", nil)
	store.bucket = `my"bucket`

	err := applyPublicBucketPolicy(t.Context(), store)

	if err == nil {
		t.Fatal("expected error for a bucket name that breaks the policy, got nil")
	}
	if err.Error() != "rendered s3 policy is invalid JSON" {
		t.Errorf("expected error %q, got %q", "rendered s3 policy is invalid JSON", err.Error())
	}
	if got := fake.sent(); len(got) != 0 {
		t.Errorf("expected no request to be sent, got %+v", got)
	}
}

func TestApplyBucketCORS(t *testing.T) {
	origins := []string{"http://localhost:3001", "http://localhost:3000"}
	wantParts := []string{
		"<AllowedOrigin>http://localhost:3001</AllowedOrigin>",
		"<AllowedOrigin>http://localhost:3000</AllowedOrigin>",
		"<AllowedMethod>GET</AllowedMethod>",
		"<AllowedMethod>PUT</AllowedMethod>",
		"<AllowedMethod>POST</AllowedMethod>",
		"<AllowedMethod>HEAD</AllowedMethod>",
		"<AllowedMethod>DELETE</AllowedMethod>",
		"<AllowedHeader>*</AllowedHeader>",
		"<ExposeHeader>ETag</ExposeHeader>",
		"<MaxAgeSeconds>3000</MaxAgeSeconds>",
	}

	tests := []struct {
		name     string
		statuses map[string]int
		wantErr  bool
	}{
		{name: "stores one rule with every origin and method"},
		{name: "rejected", statuses: map[string]int{http.MethodPut: http.StatusForbidden}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake, store := newFakeS3(t, "us-east-1", statusByMethod(tt.statuses))

			err := applyBucketCORS(t.Context(), store, origins)

			requireFakeS3Requests(t, fake, []fakeS3Request{{method: http.MethodPut, path: "/local-app-bucket"}})

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}

			sent := fake.sent()
			if !sent[0].query.Has("cors") {
				t.Errorf("expected the cors query parameter, got %q", sent[0].query.Encode())
			}
			for _, part := range wantParts {
				if !strings.Contains(sent[0].body, part) {
					t.Errorf("expected CORS body to contain %s, got %s", part, sent[0].body)
				}
			}
			if got := strings.Count(sent[0].body, "<CORSRule>"); got != 1 {
				t.Errorf("expected 1 CORS rule, got %d: %s", got, sent[0].body)
			}
		})
	}
}

func TestEnsureFallbackProfilePhoto(t *testing.T) {
	head := fakeS3Request{method: http.MethodHead, path: "/local-app-bucket/public/profile_photo/fallback-profile-photo"}
	put := fakeS3Request{method: http.MethodPut, path: "/local-app-bucket/public/profile_photo/fallback-profile-photo"}

	tests := []struct {
		name         string
		statuses     map[string]int
		assetMissing bool
		wantErr      string
		wantRequests []fakeS3Request
	}{
		{
			name:         "object exists",
			wantRequests: []fakeS3Request{head},
		},
		{
			name:         "object missing",
			statuses:     map[string]int{http.MethodHead: http.StatusNotFound},
			wantRequests: []fakeS3Request{head, put},
		},
		{
			name:         "head rejected",
			statuses:     map[string]int{http.MethodHead: http.StatusForbidden},
			wantErr:      `head object "public/profile_photo/fallback-profile-photo"`,
			wantRequests: []fakeS3Request{head},
		},
		{
			name:         "asset missing",
			statuses:     map[string]int{http.MethodHead: http.StatusNotFound},
			assetMissing: true,
			wantErr:      `read "`,
			wantRequests: []fakeS3Request{head},
		},
		{
			name:         "put rejected",
			statuses:     map[string]int{http.MethodHead: http.StatusNotFound, http.MethodPut: http.StatusForbidden},
			wantErr:      `put object "public/profile_photo/fallback-profile-photo"`,
			wantRequests: []fakeS3Request{head, put},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wantErr := tt.wantErr
			assetPath := filepath.Join(t.TempDir(), "fallback-profile-photo.webp")
			if tt.assetMissing {
				wantErr = fmt.Sprintf("read %q: ", assetPath)
			} else {
				assetPath = writeFallbackProfilePhoto(t)
			}

			fake, store := newFakeS3(t, "us-east-1", statusByMethod(tt.statuses))

			err := ensureFallbackProfilePhoto(t.Context(), store, assetPath)

			requireFakeS3Requests(t, fake, tt.wantRequests)

			if wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", wantErr)
				}
				if !strings.Contains(err.Error(), wantErr) {
					t.Errorf("expected error containing %q, got %q", wantErr, err.Error())
				}
				if tt.assetMissing && !errors.Is(err, os.ErrNotExist) {
					t.Errorf("expected errors.Is(err, fs.ErrNotExist), got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
			if len(tt.wantRequests) != 2 {
				return
			}

			sent := fake.sent()[1]
			if sent.body != "webp-bytes" {
				t.Errorf("expected body %q, got %q", "webp-bytes", sent.body)
			}
			if sent.contentType != "image/webp" {
				t.Errorf("expected content type %q, got %q", "image/webp", sent.contentType)
			}
			if sent.contentDisposition != "inline" {
				t.Errorf("expected content disposition %q, got %q", "inline", sent.contentDisposition)
			}
		})
	}
}

func TestIsS3NotFound(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "typed not found", err: &types.NotFound{}, want: true},
		{name: "wrapped typed not found", err: fmt.Errorf("wrap: %w", &types.NotFound{}), want: true},
		{name: "not found code", err: &smithy.GenericAPIError{Code: "NotFound"}, want: true},
		{name: "no such bucket code", err: &smithy.GenericAPIError{Code: "NoSuchBucket"}, want: true},
		{name: "no such key code", err: &smithy.GenericAPIError{Code: "NoSuchKey"}, want: true},
		{
			name: "operation error around no such bucket",
			err: &smithy.OperationError{
				ServiceID:     "S3",
				OperationName: "HeadBucket",
				Err:           &smithy.GenericAPIError{Code: "NoSuchBucket"},
			},
			want: true,
		},
		{name: "http 404", err: &httpStatusError{status: http.StatusNotFound}, want: true},
		{name: "access denied code", err: &smithy.GenericAPIError{Code: "AccessDenied"}, want: false},
		{name: "http 403", err: &httpStatusError{status: http.StatusForbidden}, want: false},
		{name: "plain error", err: errors.New("boom"), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsS3NotFound(tt.err); got != tt.want {
				t.Errorf("expected IsS3NotFound %v, got %v", tt.want, got)
			}
		})
	}
}
