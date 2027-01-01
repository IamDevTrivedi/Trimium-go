//go:build e2e

package e2e

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/middleware"
)

const (
	defaultMongoURI      = "mongodb://root:root@127.0.0.1:15002/?authSource=admin&directConnection=true" // #nosec G101 -- local docker-compose test credential
	defaultRedisHost     = "127.0.0.1"
	defaultRedisPort     = 15001
	defaultSMTPHost      = "127.0.0.1"
	defaultSMTPPort      = 15003
	defaultMailpitURL    = "http://127.0.0.1:15004"
	defaultS3Endpoint    = "http://127.0.0.1:15008"
	defaultS3Region      = "us-east-1"
	defaultS3AccessKeyID = "seaweedfs-local-access-key"
	defaultS3SecretKey   = "seaweedfs-local-secret-key" // #nosec G101 -- local docker-compose test credential

	defaultFrontendAppURL    = "http://localhost:3001"
	defaultFrontendLanderURL = "http://localhost:3000"
	defaultUserAgent         = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 TrimiumE2E/1.0"
	defaultFromEmail         = "no-reply@trimium.test"
	defaultEmailTimeout      = 10 * time.Second
	refreshCookieName        = "refresh_token"
)

var (
	apiBinaryPath         string
	emailWorkerBinaryPath string
)

func TestMain(m *testing.M) {
	code, err := runTestMain(m)
	if err != nil {
		fmt.Fprintf(os.Stderr, "e2e setup failed: %v\n", err)
		os.Exit(1)
	}
	os.Exit(code)
}

func runTestMain(m *testing.M) (int, error) {
	apiBinaryPath = strings.TrimSpace(os.Getenv("E2E_API_BIN"))
	emailWorkerBinaryPath = strings.TrimSpace(os.Getenv("E2E_EMAILWORKER_BIN"))

	var buildDir string
	if apiBinaryPath == "" || emailWorkerBinaryPath == "" {
		var err error
		buildDir, err = os.MkdirTemp("", "trimium-e2e-bins-*")
		if err != nil {
			return 0, fmt.Errorf("create temp bin dir: %w", err)
		}
		defer func() { _ = os.RemoveAll(buildDir) }()

		srvDir := serverRootDir()
		if apiBinaryPath == "" {
			out := filepath.Join(buildDir, "api")
			if err := buildBinary(srvDir, "./cmd/api", out); err != nil {
				return 0, fmt.Errorf("build api: %w", err)
			}
			apiBinaryPath = out
		}
		if emailWorkerBinaryPath == "" {
			out := filepath.Join(buildDir, "emailworker")
			if err := buildBinary(srvDir, "./cmd/emailworker", out); err != nil {
				return 0, fmt.Errorf("build emailworker: %w", err)
			}
			emailWorkerBinaryPath = out
		}
	}

	var err error
	apiBinaryPath, err = filepath.Abs(apiBinaryPath)
	if err != nil {
		return 0, fmt.Errorf("resolve E2E_API_BIN: %w", err)
	}
	emailWorkerBinaryPath, err = filepath.Abs(emailWorkerBinaryPath)
	if err != nil {
		return 0, fmt.Errorf("resolve E2E_EMAILWORKER_BIN: %w", err)
	}

	return m.Run(), nil
}

func buildBinary(serverDir, pkg, outPath string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	cmd := exec.CommandContext(ctx, "go", "build", "-o", outPath, pkg) // #nosec G204 -- fixed package paths under server/
	cmd.Dir = serverDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func serverRootDir() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		panic("e2e: failed to locate harness_test.go")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), ".."))
}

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

func randomHex(t *testing.T, numBytes int) string {
	t.Helper()
	buf := make([]byte, numBytes)
	if _, err := rand.Read(buf); err != nil {
		t.Fatalf("e2e: random bytes: %v", err)
	}
	return hex.EncodeToString(buf)
}

func freePort(t *testing.T) int {
	t.Helper()
	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("e2e: allocate free port: %v", err)
	}
	defer func() { _ = ln.Close() }()

	tcpAddr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("e2e: unexpected listener address type %T", ln.Addr())
	}
	return tcpAddr.Port
}

// writeEmptyMMDB writes a minimal valid empty MaxMind GeoLite2-City DB file and verifies
// middleware.NewGeoResolver opens it cleanly.
func writeEmptyMMDB(t *testing.T, dir string) string {
	t.Helper()

	var buf bytes.Buffer
	// Search tree: node_count=1, record_size=24. Both left and right records point to 1 (not found).
	buf.Write([]byte{0x00, 0x00, 0x01, 0x00, 0x00, 0x01})
	// 16-byte data section separator (empty data section).
	buf.Write(make([]byte, 16))
	// Metadata marker.
	buf.Write([]byte("\xab\xcd\xefMaxMind.com"))

	// Metadata map with 8 entries.
	buf.WriteByte(byte((7 << 5) | 8))
	mmdbUTF8(&buf, "binary_format_major_version")
	buf.Write([]byte{0xA1, 0x02}) // uint16(2)
	mmdbUTF8(&buf, "binary_format_minor_version")
	buf.WriteByte(0xA0) // uint16(0)
	mmdbUTF8(&buf, "build_epoch")
	buf.Write([]byte{0x00, 0x02}) // extended type 9 (uint64), 0 bytes
	mmdbUTF8(&buf, "database_type")
	mmdbUTF8(&buf, "GeoLite2-City")
	mmdbUTF8(&buf, "ip_version")
	buf.Write([]byte{0xA1, 0x06}) // uint16(6)
	mmdbUTF8(&buf, "languages")
	buf.Write([]byte{0x01, 0x04}) // extended type 11 (array), 1 element
	mmdbUTF8(&buf, "en")
	mmdbUTF8(&buf, "node_count")
	buf.Write([]byte{0xC1, 0x01}) // uint32(1)
	mmdbUTF8(&buf, "record_size")
	buf.Write([]byte{0xA1, 0x18}) // uint16(24)

	dbPath := filepath.Join(dir, "GeoLite2-City.mmdb")
	if err := os.WriteFile(dbPath, buf.Bytes(), 0o600); err != nil {
		t.Fatalf("e2e: write empty mmdb: %v", err)
	}

	geo, err := middleware.NewGeoResolver(middleware.GeoResolverConfig{DBPath: dbPath})
	if err != nil {
		t.Fatalf("e2e: open generated mmdb with NewGeoResolver: %v", err)
	}
	if err := geo.Close(); err != nil {
		t.Fatalf("e2e: close generated mmdb: %v", err)
	}

	return dbPath
}

func mmdbUTF8(buf *bytes.Buffer, s string) {
	if len(s) >= 29 {
		panic("e2e: mmdbUTF8 only supports strings shorter than 29 bytes")
	}
	buf.WriteByte(byte((2 << 5) | (len(s) & 0x1f))) // #nosec G115 -- len(s) < 29 checked above and masked to 5 bits
	buf.WriteString(s)
}

func copyFallbackProfilePhoto(t *testing.T, workDir string) string {
	t.Helper()
	src := filepath.Join(serverRootDir(), "data", "assets", "fallback-profile-photo.webp")
	data, err := os.ReadFile(src) // #nosec G304 -- fixed asset path under server/data/assets
	if err != nil {
		t.Fatalf("e2e: read fallback profile photo: %v", err)
	}
	dstDir := filepath.Join(workDir, "data", "assets")
	if err := os.MkdirAll(dstDir, 0o750); err != nil {
		t.Fatalf("e2e: mkdir assets dir: %v", err)
	}
	dst := filepath.Join(dstDir, "fallback-profile-photo.webp")
	if err := os.WriteFile(dst, data, 0o600); err != nil { // #nosec G703 -- dst is inside t.TempDir()
		t.Fatalf("e2e: write fallback profile photo: %v", err)
	}
	return dst
}

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

type managedProc struct {
	name    string
	cmd     *exec.Cmd
	cancel  context.CancelFunc
	stdout  *syncBuffer
	stderr  *syncBuffer
	exited  chan struct{}
	exitErr error
}

func startProcess(t *testing.T, name, binPath, workDir string, env []string) *managedProc {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, binPath) // #nosec G204 -- executes compiled api/emailworker test binary
	cmd.Dir = workDir
	cmd.Env = env

	stdout := &syncBuffer{}
	stderr := &syncBuffer{}
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	if err := cmd.Start(); err != nil {
		cancel()
		t.Fatalf("e2e: start %s (%s): %v", name, binPath, err)
	}

	p := &managedProc{
		name:   name,
		cmd:    cmd,
		cancel: cancel,
		stdout: stdout,
		stderr: stderr,
		exited: make(chan struct{}),
	}
	go func() {
		p.exitErr = cmd.Wait()
		close(p.exited)
	}()
	return p
}

func (p *managedProc) stop() {
	if p == nil || p.cmd == nil || p.cmd.Process == nil {
		return
	}
	_ = p.cmd.Process.Signal(syscall.SIGTERM)
	select {
	case <-p.exited:
	case <-time.After(8 * time.Second):
		p.cancel()
		<-p.exited
	}
	p.cancel()
}

func (p *managedProc) logs() string {
	return fmt.Sprintf("=== %s stdout ===\n%s\n=== %s stderr ===\n%s",
		p.name, p.stdout.String(), p.name, p.stderr.String())
}

type testEnv struct {
	baseURL string
	mailpit *mailpitClient
	apiProc *managedProc
	wrkProc *managedProc
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()

	mongoURI := envOr("TEST_MONGO_URI", defaultMongoURI)
	redisHost := envOr("TEST_REDIS_HOST", defaultRedisHost)
	redisPort := envIntOr("TEST_REDIS_PORT", defaultRedisPort)
	smtpHost := envOr("TEST_SMTP_HOST", defaultSMTPHost)
	smtpPort := envIntOr("TEST_SMTP_PORT", defaultSMTPPort)
	mailpitURL := strings.TrimRight(envOr("TEST_MAILPIT_URL", defaultMailpitURL), "/")
	s3Endpoint := strings.TrimRight(envOr("TEST_S3_ENDPOINT", defaultS3Endpoint), "/")
	s3Region := envOr("TEST_S3_REGION", defaultS3Region)
	s3AccessKey := envOr("TEST_AWS_ACCESS_KEY_ID", defaultS3AccessKeyID)
	s3SecretKey := envOr("TEST_AWS_SECRET_ACCESS_KEY", defaultS3SecretKey)

	mongoDBName := "trimium_e2e_" + randomHex(t, 6)
	s3Bucket := "e2e-bucket-" + randomHex(t, 6)
	port := freePort(t)
	baseURL := fmt.Sprintf("http://127.0.0.1:%d", port)

	workDir := t.TempDir()
	// config.Get loads .env.development when APP_ENV=development; keep it empty so
	// only our explicit subprocess env is used and secureCookies stays false on plain HTTP.
	if err := os.WriteFile(filepath.Join(workDir, ".env.development"), nil, 0o600); err != nil {
		t.Fatalf("e2e: create dummy .env.development: %v", err)
	}
	fallbackPhotoPath := copyFallbackProfilePhoto(t, workDir)
	geoDBPath := writeEmptyMMDB(t, workDir)

	rdb := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%d", redisHost, redisPort),
		DB:   0,
	})
	if err := rdb.FlushDB(t.Context()).Err(); err != nil {
		_ = rdb.Close()
		t.Fatalf("e2e: flush redis before test: %v", err)
	}

	mp := newMailpitClient(mailpitURL)
	mp.clear(t)

	accessSecret := randomHex(t, 32)
	mfaKey := randomHex(t, 32)
	emailSignOutSecret := randomHex(t, 32)

	env := []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + workDir,
		"TMPDIR=" + os.TempDir(),
		"APP_ENV=development",
		"PORT=" + strconv.Itoa(port),
		"FRONTEND_APP_URL=" + defaultFrontendAppURL,
		"FRONTEND_LANDER_URL=" + defaultFrontendLanderURL,
		"BACKEND_URL=" + baseURL,
		"CORS_ALLOWED_ORIGINS=" + defaultFrontendAppURL + "," + defaultFrontendLanderURL,
		"ACCESS_TOKEN_SECRET=" + accessSecret,
		"MFA_ENCRYPTION_KEY=" + mfaKey,
		"EMAIL_SIGNOUT_SECRET=" + emailSignOutSecret,
		"SMTP_HOST=" + smtpHost,
		"SMTP_PORT=" + strconv.Itoa(smtpPort),
		"SMTP_USERNAME=",
		"SMTP_PASSWORD=",
		"FROM_EMAIL=" + defaultFromEmail,
		"MONGO_URI=" + mongoURI,
		"MONGO_DATABASE=" + mongoDBName,
		"MONGO_MAX_POOL_SIZE=10",
		"MONGO_MIN_POOL_SIZE=1",
		"MONGO_CONNECT_TIMEOUT=5s",
		"MONGO_PING_TIMEOUT=5s",
		"REDIS_HOST=" + redisHost,
		"REDIS_PORT=" + strconv.Itoa(redisPort),
		"REDIS_USERNAME=",
		"REDIS_PASSWORD=",
		"REDIS_DB=0",
		"REDIS_POOL_SIZE=10",
		"REDIS_MIN_IDLE_CONNS=1",
		"REDIS_DIAL_TIMEOUT=5s",
		"REDIS_READ_TIMEOUT=5s",
		"REDIS_WRITE_TIMEOUT=5s",
		"REDIS_PING_TIMEOUT=5s",
		"ASYNQ_CONCURRENCY=4",
		"S3_ENDPOINT=" + s3Endpoint,
		"S3_REGION=" + s3Region,
		"S3_BUCKET=" + s3Bucket,
		"AWS_ACCESS_KEY_ID=" + s3AccessKey,
		"AWS_SECRET_ACCESS_KEY=" + s3SecretKey,
		"S3_FORCE_PATH_STYLE=true",
		"S3_PUBLIC_BASE_URL=" + s3Endpoint + "/" + s3Bucket,
		"S3_PRESIGN_EXPIRES_SECONDS=300",
		"S3_CORS_ALLOWED_ORIGINS=" + defaultFrontendAppURL,
		"S3_PING_TIMEOUT=5s",
		"FALLBACK_PROFILE_PHOTO_PATH=" + fallbackPhotoPath,
		"GEOIP_DB_PATH=" + geoDBPath,
	}

	apiProc := startProcess(t, "api", apiBinaryPath, workDir, env)
	wrkProc := startProcess(t, "emailworker", emailWorkerBinaryPath, workDir, env)

	e := &testEnv{
		baseURL: baseURL,
		mailpit: mp,
		apiProc: apiProc,
		wrkProc: wrkProc,
	}

	t.Cleanup(func() {
		if t.Failed() {
			t.Logf("%s\n%s", apiProc.logs(), wrkProc.logs())
		}
		apiProc.stop()
		wrkProc.stop()

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if mClient, err := mongo.Connect(options.Client().ApplyURI(mongoURI)); err == nil {
			_ = mClient.Database(mongoDBName).Drop(ctx)
			_ = mClient.Disconnect(ctx)
		}

		rawS3 := s3.New(s3.Options{
			Region:       s3Region,
			BaseEndpoint: aws.String(s3Endpoint),
			UsePathStyle: true,
			Credentials:  credentials.NewStaticCredentialsProvider(s3AccessKey, s3SecretKey, ""),
		})
		if out, err := rawS3.ListObjectsV2(ctx, &s3.ListObjectsV2Input{Bucket: aws.String(s3Bucket)}); err == nil && len(out.Contents) > 0 {
			objs := make([]types.ObjectIdentifier, 0, len(out.Contents))
			for _, obj := range out.Contents {
				objs = append(objs, types.ObjectIdentifier{Key: obj.Key})
			}
			_, _ = rawS3.DeleteObjects(ctx, &s3.DeleteObjectsInput{
				Bucket: aws.String(s3Bucket),
				Delete: &types.Delete{Objects: objs},
			})
		}
		_, _ = rawS3.DeleteBucket(ctx, &s3.DeleteBucketInput{Bucket: aws.String(s3Bucket)})

		_ = rdb.FlushDB(ctx).Err()
		_ = rdb.Close()

		mp.clearBestEffort(ctx)
	})

	e.waitReady(t)
	return e
}

func (e *testEnv) waitReady(t *testing.T) {
	t.Helper()

	paths := []string{
		"/api/v1/healthz",
		"/api/v1/healthz/redis",
		"/api/v1/healthz/mongo",
		"/api/v1/healthz/s3",
	}
	client := &http.Client{Timeout: 2 * time.Second}
	deadline := time.Now().Add(30 * time.Second)

	for time.Now().Before(deadline) {
		select {
		case <-e.apiProc.exited:
			t.Fatalf("e2e: api exited prematurely (%v)\n%s", e.apiProc.exitErr, e.apiProc.logs())
		case <-e.wrkProc.exited:
			t.Fatalf("e2e: emailworker exited prematurely (%v)\n%s", e.wrkProc.exitErr, e.wrkProc.logs())
		default:
		}

		allOK := true
		for _, path := range paths {
			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, e.baseURL+path, nil)
			if err != nil {
				t.Fatalf("e2e: build health request: %v", err)
			}
			resp, err := client.Do(req)
			if err != nil {
				allOK = false
				break
			}
			_ = resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				allOK = false
				break
			}
		}
		if allOK {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}

	t.Fatalf("e2e: api health checks did not turn 200 within timeout\n%s\n%s", e.apiProc.logs(), e.wrkProc.logs())
}

type apiEnvelope[T any] struct {
	Success   bool   `json:"success"`
	Timestamp int64  `json:"timestamp"`
	Msg       string `json:"msg"`
	Metadata  T      `json:"metadata"`
}

type apiClient struct {
	baseURL   string
	client    *http.Client
	jar       http.CookieJar
	userAgent string
}

func newAPIClient(t *testing.T, baseURL string) *apiClient {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("e2e: create cookie jar: %v", err)
	}
	return &apiClient{
		baseURL: baseURL,
		client: &http.Client{
			Jar:     jar,
			Timeout: 15 * time.Second,
		},
		jar:       jar,
		userAgent: defaultUserAgent,
	}
}

type httpResult struct {
	status  int
	headers http.Header
	cookies []*http.Cookie
	body    []byte
}

func (c *apiClient) do(t *testing.T, method, path string, body any, headers map[string]string) httpResult {
	t.Helper()

	var reader io.Reader
	hasJSON := false
	if body != nil {
		switch v := body.(type) {
		case []byte:
			reader = bytes.NewReader(v)
			hasJSON = true
		case string:
			reader = strings.NewReader(v)
			hasJSON = true
		default:
			raw, err := json.Marshal(body)
			if err != nil {
				t.Fatalf("e2e: marshal %s %s body: %v", method, path, err)
			}
			reader = bytes.NewReader(raw)
			hasJSON = true
		}
	}

	req, err := http.NewRequestWithContext(t.Context(), method, c.baseURL+path, reader)
	if err != nil {
		t.Fatalf("e2e: build %s %s request: %v", method, path, err)
	}
	if hasJSON {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		t.Fatalf("e2e: %s %s failed: %v", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("e2e: read %s %s body: %v", method, path, err)
	}
	return httpResult{
		status:  resp.StatusCode,
		headers: resp.Header.Clone(),
		cookies: resp.Cookies(),
		body:    raw,
	}
}

func (c *apiClient) authCookie(t *testing.T) *http.Cookie {
	t.Helper()
	u, err := url.Parse(c.baseURL + "/api/v1/auth/refresh")
	if err != nil {
		t.Fatalf("e2e: parse cookie url: %v", err)
	}
	for _, ck := range c.jar.Cookies(u) {
		if ck.Name == refreshCookieName {
			return ck
		}
	}
	return nil
}

func decodeEnvelope[T any](t *testing.T, res httpResult) apiEnvelope[T] {
	t.Helper()
	var env apiEnvelope[T]
	if err := json.Unmarshal(res.body, &env); err != nil {
		t.Fatalf("e2e: decode json envelope (status %d, body %q): %v", res.status, string(res.body), err)
	}
	return env
}

func requireStatus(t *testing.T, res httpResult, want int) {
	t.Helper()
	if res.status != want {
		t.Fatalf("unexpected HTTP status: got %d, want %d; body=%s", res.status, want, string(res.body))
	}
}

func bearerHeader(accessToken string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + accessToken}
}

func findCookie(cookies []*http.Cookie, name string) *http.Cookie {
	for _, ck := range cookies {
		if ck.Name == name {
			return ck
		}
	}
	return nil
}

func jwtSessionID(t *testing.T, token string) string {
	t.Helper()
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("e2e: malformed JWT with %d segments", len(parts))
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("e2e: decode JWT payload: %v", err)
	}
	var claims struct {
		SID string `json:"sid"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		t.Fatalf("e2e: unmarshal JWT payload: %v", err)
	}
	if claims.SID == "" {
		t.Fatal("e2e: JWT payload missing sid claim")
	}
	return claims.SID
}

type mailpitMessage struct {
	ID      string
	Subject string
	To      []string
	HTML    string
	Text    string
}

type mailpitClient struct {
	baseURL string
	client  *http.Client
}

func newMailpitClient(baseURL string) *mailpitClient {
	return &mailpitClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 5 * time.Second},
	}
}

func (m *mailpitClient) clear(t *testing.T) {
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

func (m *mailpitClient) clearBestEffort(ctx context.Context) {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, m.baseURL+"/api/v1/messages", nil)
	if err != nil {
		return
	}
	resp, err := m.client.Do(req)
	if err != nil {
		return
	}
	_ = resp.Body.Close()
}

func (m *mailpitClient) waitForMessage(t *testing.T, to, subjectSubstr string) mailpitMessage {
	t.Helper()

	deadline := time.Now().Add(defaultEmailTimeout)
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

	t.Fatalf("mailpit: timed out after %v waiting for email to %q with subject containing %q", defaultEmailTimeout, to, subjectSubstr)
	return mailpitMessage{}
}

func (m *mailpitClient) countMessages(t *testing.T, to, subjectSubstr string) int {
	t.Helper()
	msgs, err := m.listMessages(t.Context())
	if err != nil {
		t.Fatalf("mailpit: list messages: %v", err)
	}
	count := 0
	for _, summary := range msgs {
		if strings.Contains(summary.Subject, subjectSubstr) && hasAddress(summary.To, to) {
			count++
		}
	}
	return count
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

func (m *mailpitClient) listMessages(ctx context.Context) ([]mailpitSummary, error) {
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

func (m *mailpitClient) getMessage(ctx context.Context, id string) (mailpitMessage, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.baseURL+"/api/v1/message/"+url.PathEscape(id), nil)
	if err != nil {
		return mailpitMessage{}, err
	}
	resp, err := m.client.Do(req)
	if err != nil {
		return mailpitMessage{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return mailpitMessage{}, fmt.Errorf("mailpit detail status %d", resp.StatusCode)
	}
	var detail mailpitDetailResp
	if err := json.NewDecoder(resp.Body).Decode(&detail); err != nil {
		return mailpitMessage{}, err
	}
	to := make([]string, 0, len(detail.To))
	for _, a := range detail.To {
		to = append(to, a.Address)
	}
	return mailpitMessage{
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

func extractQueryParam(t *testing.T, body, param string) string {
	t.Helper()
	re := regexp.MustCompile(`[?&]` + regexp.QuoteMeta(param) + `=([A-Za-z0-9._~-]+)`)
	matches := re.FindStringSubmatch(body)
	if len(matches) < 2 {
		t.Fatalf("mailpit: query param %q not found in email body", param)
	}
	return matches[1]
}

func TestEmptyMMDB(t *testing.T) {
	dbPath := writeEmptyMMDB(t, t.TempDir())
	geo, err := middleware.NewGeoResolver(middleware.GeoResolverConfig{DBPath: dbPath})
	if err != nil {
		t.Fatalf("open generated mmdb: %v", err)
	}
	defer func() { _ = geo.Close() }()

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	c.Set(middleware.ReqIPKey, "81.2.69.142")
	middleware.RequestGeo(geo)(c)

	if got := middleware.GetStringRequestLocation(c); got != "Unknown Location" {
		t.Fatalf("unexpected location from empty mmdb: got %q, want %q", got, "Unknown Location")
	}
}
