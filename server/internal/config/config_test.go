package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func resetConfigState() {
	cached = nil
	loadErr = nil
	once = sync.Once{}
}

func validEnvValues(t *testing.T) map[string]string {
	t.Helper()

	filesDir := t.TempDir()
	fallbackPhotoPath := filepath.Join(filesDir, "fallback-profile-photo.webp")
	geoDBPath := filepath.Join(filesDir, "GeoLite2-City.mmdb")
	writeFile(t, fallbackPhotoPath, "fake-webp")
	writeFile(t, geoDBPath, "fake-mmdb")

	return map[string]string{
		// Application
		"APP_ENV":              "development",
		"PORT":                 "8080",
		"BACKEND_URL":          "http://localhost:8080",
		"FRONTEND_LANDER_URL":  "http://localhost:3000",
		"FRONTEND_APP_URL":     "http://localhost:3001",
		"CORS_ALLOWED_ORIGINS": "http://localhost:3001,http://localhost:3000",

		// Security
		"ACCESS_TOKEN_SECRET":  "access-token-secret-for-config-tests",
		"MFA_ENCRYPTION_KEY":   "a2tra2tra2tra2tra2tra2tra2tra2tra2tra2tra2s=",
		"EMAIL_SIGNOUT_SECRET": "access-token-secret-signout-config-tests",

		// SMTP
		"SMTP_HOST":     "127.0.0.1",
		"SMTP_PORT":     "587",
		"SMTP_USERNAME": "smtp-user",
		"SMTP_PASSWORD": "smtp-password",
		"FROM_EMAIL":    "noreply@example.com",

		// MongoDB
		"MONGO_URI":             "mongodb://localhost:27017",
		"MONGO_DATABASE":        "trimium",
		"MONGO_MAX_POOL_SIZE":   "10",
		"MONGO_MIN_POOL_SIZE":   "2",
		"MONGO_CONNECT_TIMEOUT": "5s",
		"MONGO_PING_TIMEOUT":    "3s",

		// Redis & Queue
		"REDIS_HOST":           "127.0.0.1",
		"REDIS_PORT":           "6379",
		"REDIS_USERNAME":       "",
		"REDIS_PASSWORD":       "",
		"REDIS_DB":             "0",
		"ASYNQ_CONCURRENCY":    "10",
		"REDIS_POOL_SIZE":      "10",
		"REDIS_MIN_IDLE_CONNS": "2",
		"REDIS_DIAL_TIMEOUT":   "5s",
		"REDIS_READ_TIMEOUT":   "3s",
		"REDIS_WRITE_TIMEOUT":  "3s",
		"REDIS_PING_TIMEOUT":   "2s",

		// S3
		"S3_ENDPOINT":                "http://localhost:5008",
		"S3_REGION":                  "us-east-1",
		"S3_BUCKET":                  "local-app-bucket",
		"AWS_ACCESS_KEY_ID":          "seaweedfs-local-access-key",
		"AWS_SECRET_ACCESS_KEY":      "seaweedfs-local-secret-key",
		"S3_FORCE_PATH_STYLE":        "true",
		"S3_PUBLIC_BASE_URL":         "http://localhost:5008/local-app-bucket",
		"S3_PRESIGN_EXPIRES_SECONDS": "300",
		"S3_CORS_ALLOWED_ORIGINS":    "http://localhost:3001,http://localhost:3000",
		"S3_PING_TIMEOUT":            "5s",

		// Files
		"FALLBACK_PROFILE_PHOTO_PATH": fallbackPhotoPath,
		"GEOIP_DB_PATH":               geoDBPath,
	}
}

func setValidEnv(t *testing.T) {
	t.Helper()

	for key, value := range validEnvValues(t) {
		t.Setenv(key, value)
	}
}

func chdirToTemp(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	t.Chdir(dir)
	return dir
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func unsetEnv(t *testing.T, key string) {
	t.Helper()

	oldValue, existed := os.LookupEnv(key)
	if err := os.Unsetenv(key); err != nil {
		t.Fatalf("unset %s: %v", key, err)
	}

	t.Cleanup(func() {
		if existed {
			_ = os.Setenv(key, oldValue)
			return
		}
		_ = os.Unsetenv(key)
	})
}

func TestLoad_DevelopmentSuccess(t *testing.T) {
	resetConfigState()
	setValidEnv(t)
	dir := chdirToTemp(t)
	writeFile(t, filepath.Join(dir, ".env.development"), "")

	cfg, err := load()
	if err != nil {
		t.Fatalf("load() error = %v", err)
	}

	if cfg.AppEnv != "development" {
		t.Errorf("AppEnv = %q, want %q", cfg.AppEnv, "development")
	}
	if cfg.Port != 8080 {
		t.Errorf("Port = %d, want %d", cfg.Port, 8080)
	}
	if cfg.BackendURL != "http://localhost:8080" {
		t.Errorf("BackendURL = %q, want %q", cfg.BackendURL, "http://localhost:8080")
	}
	if cfg.FrontendLanderURL != "http://localhost:3000" {
		t.Errorf("FrontendLanderURL = %q, want %q", cfg.FrontendLanderURL, "http://localhost:3000")
	}
	if cfg.FrontendAppURL != "http://localhost:3001" {
		t.Errorf("FrontendAppURL = %q, want %q", cfg.FrontendAppURL, "http://localhost:3001")
	}
	if len(cfg.CORSAllowedOrigins) != 2 || cfg.CORSAllowedOrigins[0] != "http://localhost:3001" || cfg.CORSAllowedOrigins[1] != "http://localhost:3000" {
		t.Errorf("CORSAllowedOrigins = %#v, want [http://localhost:3001 http://localhost:3000]", cfg.CORSAllowedOrigins)
	}
	if cfg.MongoConnectTimeout != 5*time.Second {
		t.Errorf("MongoConnectTimeout = %v, want %v", cfg.MongoConnectTimeout, 5*time.Second)
	}
	if cfg.MongoPingTimeout != 3*time.Second {
		t.Errorf("MongoPingTimeout = %v, want %v", cfg.MongoPingTimeout, 3*time.Second)
	}
	if cfg.RedisReadTimeout != 3*time.Second {
		t.Errorf("RedisReadTimeout = %v, want %v", cfg.RedisReadTimeout, 3*time.Second)
	}
	if cfg.RedisWriteTimeout != 3*time.Second {
		t.Errorf("RedisWriteTimeout = %v, want %v", cfg.RedisWriteTimeout, 3*time.Second)
	}
	if cfg.RedisPingTimeout != 2*time.Second {
		t.Errorf("RedisPingTimeout = %v, want %v", cfg.RedisPingTimeout, 2*time.Second)
	}
	if cfg.S3Endpoint != "http://localhost:5008" {
		t.Errorf("S3Endpoint = %q, want %q", cfg.S3Endpoint, "http://localhost:5008")
	}
	if cfg.S3Region != "us-east-1" {
		t.Errorf("S3Region = %q, want %q", cfg.S3Region, "us-east-1")
	}
	if cfg.S3Bucket != "local-app-bucket" {
		t.Errorf("S3Bucket = %q, want %q", cfg.S3Bucket, "local-app-bucket")
	}
	if !cfg.S3ForcePathStyle {
		t.Error("S3ForcePathStyle = false, want true")
	}
	if cfg.S3PublicBaseURL != "http://localhost:5008/local-app-bucket" {
		t.Errorf("S3PublicBaseURL = %q, want %q", cfg.S3PublicBaseURL, "http://localhost:5008/local-app-bucket")
	}
	if cfg.S3PresignExpiresSeconds != 300 {
		t.Errorf("S3PresignExpiresSeconds = %d, want %d", cfg.S3PresignExpiresSeconds, 300)
	}
	if len(cfg.S3CORSAllowedOrigins) != 2 || cfg.S3CORSAllowedOrigins[0] != "http://localhost:3001" || cfg.S3CORSAllowedOrigins[1] != "http://localhost:3000" {
		t.Errorf("S3CORSAllowedOrigins = %#v, want [http://localhost:3001 http://localhost:3000]", cfg.S3CORSAllowedOrigins)
	}
	if cfg.S3PingTimeout != 5*time.Second {
		t.Errorf("S3PingTimeout = %v, want %v", cfg.S3PingTimeout, 5*time.Second)
	}
	if cfg.FallbackProfilePhotoPath == "" {
		t.Error("FallbackProfilePhotoPath = empty, want file path")
	}
	if cfg.GeoIPDBPath == "" {
		t.Error("GeoIPDBPath = empty, want file path")
	}
}

func TestLoad_S3EmptyEndpointAndFalsePathStyleAllowed(t *testing.T) {
	resetConfigState()
	setValidEnv(t)
	t.Setenv("APP_ENV", "production")
	t.Setenv("S3_ENDPOINT", "")
	t.Setenv("S3_FORCE_PATH_STYLE", "false")
	chdirToTemp(t)

	cfg, err := load()
	if err != nil {
		t.Fatalf("load() error = %v", err)
	}
	if cfg.S3Endpoint != "" {
		t.Errorf("S3Endpoint = %q, want empty", cfg.S3Endpoint)
	}
	if cfg.S3ForcePathStyle {
		t.Error("S3ForcePathStyle = true, want false")
	}
}

func TestLoad_RequiredFilePaths(t *testing.T) {
	tests := []struct {
		name string
		key  string
	}{
		{name: "missing fallback profile photo path", key: "FALLBACK_PROFILE_PHOTO_PATH"},
		{name: "missing geoip db path", key: "GEOIP_DB_PATH"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetConfigState()
			setValidEnv(t)
			t.Setenv("APP_ENV", "production")
			unsetEnv(t, tt.key)
			chdirToTemp(t)

			cfg, err := load()
			if cfg != nil {
				t.Fatalf("load() cfg = %#v, want nil", cfg)
			}
			if err == nil {
				t.Fatal("load() error = nil, want error")
			}
			if !strings.Contains(err.Error(), "config parse") || !strings.Contains(err.Error(), tt.key) {
				t.Errorf("load() error = %q, want config parse error mentioning %q", err, tt.key)
			}
		})
	}
}

func TestLoad_FilePathValidationRejectsMissingAndDirectory(t *testing.T) {
	missingFile := filepath.Join(t.TempDir(), "does-not-exist")
	dirPath := t.TempDir()

	tests := []struct {
		name      string
		key       string
		value     string
		wantField string
	}{
		{name: "fallback photo missing file", key: "FALLBACK_PROFILE_PHOTO_PATH", value: missingFile, wantField: "FallbackProfilePhotoPath"},
		{name: "fallback photo is directory", key: "FALLBACK_PROFILE_PHOTO_PATH", value: dirPath, wantField: "FallbackProfilePhotoPath"},
		{name: "geoip db missing file", key: "GEOIP_DB_PATH", value: missingFile, wantField: "GeoIPDBPath"},
		{name: "geoip db is directory", key: "GEOIP_DB_PATH", value: dirPath, wantField: "GeoIPDBPath"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetConfigState()
			setValidEnv(t)
			t.Setenv("APP_ENV", "production")
			t.Setenv(tt.key, tt.value)
			chdirToTemp(t)

			cfg, err := load()
			if cfg != nil {
				t.Fatalf("load() cfg = %#v, want nil", cfg)
			}
			if err == nil {
				t.Fatal("load() error = nil, want error")
			}
			if !strings.Contains(err.Error(), tt.wantField) || !strings.Contains(err.Error(), "file") {
				t.Errorf("load() error = %q, want error mentioning %q and %q", err, tt.wantField, "file")
			}
		})
	}
}

func TestLoad_TrimsCORSOrigins(t *testing.T) {
	resetConfigState()
	setValidEnv(t)
	t.Setenv("APP_ENV", "production")
	t.Setenv("CORS_ALLOWED_ORIGINS", " http://localhost:3001 , http://localhost:3000 ")
	t.Setenv("S3_CORS_ALLOWED_ORIGINS", " http://localhost:3001 , http://localhost:3000 ")
	chdirToTemp(t)

	cfg, err := load()
	if err != nil {
		t.Fatalf("load() error = %v", err)
	}

	want := []string{"http://localhost:3001", "http://localhost:3000"}
	if len(cfg.CORSAllowedOrigins) != len(want) || cfg.CORSAllowedOrigins[0] != want[0] || cfg.CORSAllowedOrigins[1] != want[1] {
		t.Errorf("CORSAllowedOrigins = %#v, want %#v", cfg.CORSAllowedOrigins, want)
	}
	if len(cfg.S3CORSAllowedOrigins) != len(want) || cfg.S3CORSAllowedOrigins[0] != want[0] || cfg.S3CORSAllowedOrigins[1] != want[1] {
		t.Errorf("S3CORSAllowedOrigins = %#v, want %#v", cfg.S3CORSAllowedOrigins, want)
	}
}

func TestLoad_ProductionWithoutEnvFile(t *testing.T) {
	resetConfigState()
	setValidEnv(t)
	t.Setenv("APP_ENV", "production")
	chdirToTemp(t)

	cfg, err := load()
	if err != nil {
		t.Fatalf("load() error = %v", err)
	}
	if cfg.AppEnv != "production" {
		t.Errorf("AppEnv = %q, want %q", cfg.AppEnv, "production")
	}
}

func TestLoad_ReadsValuesFromDevelopmentEnvFile(t *testing.T) {
	resetConfigState()

	values := validEnvValues(t)
	values["APP_ENV"] = "development"

	dir := chdirToTemp(t)
	var envFile strings.Builder
	for key, value := range values {
		fmt.Fprintf(&envFile, "%s=%s\n", key, value)
	}
	writeFile(t, filepath.Join(dir, ".env.development"), envFile.String())

	t.Setenv("APP_ENV", "development")
	for key := range values {
		if key == "APP_ENV" {
			continue
		}
		unsetEnv(t, key)
	}

	cfg, err := load()
	if err != nil {
		t.Fatalf("load() error = %v", err)
	}

	if cfg.Port != 8080 {
		t.Errorf("Port = %d, want %d", cfg.Port, 8080)
	}
	if cfg.MongoDatabase != "trimium" {
		t.Errorf("MongoDatabase = %q, want %q", cfg.MongoDatabase, "trimium")
	}
}

func TestLoad_InvalidAppEnv(t *testing.T) {
	tests := []struct {
		name   string
		appEnv string
	}{
		{name: "empty", appEnv: ""},
		{name: "unknown", appEnv: "staging"},
		{name: "wrong case", appEnv: "Production"},
		{name: "short form", appEnv: "prod"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetConfigState()
			setValidEnv(t)
			t.Setenv("APP_ENV", tt.appEnv)
			chdirToTemp(t)

			cfg, err := load()
			if cfg != nil {
				t.Fatalf("load() cfg = %#v, want nil", cfg)
			}
			if err == nil {
				t.Fatal("load() error = nil, want error")
			}
			if !strings.Contains(err.Error(), "APP_ENV must be exactly 'production' or 'development'") {
				t.Errorf("load() error = %q, want APP_ENV validation error", err)
			}
		})
	}
}

func TestLoad_EnvFileErrors(t *testing.T) {
	t.Run("development file missing", func(t *testing.T) {
		resetConfigState()
		setValidEnv(t)
		t.Setenv("APP_ENV", "development")
		chdirToTemp(t)

		cfg, err := load()
		if cfg != nil {
			t.Fatalf("load() cfg = %#v, want nil", cfg)
		}
		if err == nil {
			t.Fatal("load() error = nil, want error")
		}
		if !strings.Contains(err.Error(), "failed to load environment file .env.development") {
			t.Errorf("load() error = %q, want env file error", err)
		}
	})

	t.Run("production file malformed", func(t *testing.T) {
		resetConfigState()
		setValidEnv(t)
		t.Setenv("APP_ENV", "production")
		dir := chdirToTemp(t)
		writeFile(t, filepath.Join(dir, ".env.production"), "BAD$KEY=value\n")

		cfg, err := load()
		if cfg != nil {
			t.Fatalf("load() cfg = %#v, want nil", cfg)
		}
		if err == nil {
			t.Fatal("load() error = nil, want error")
		}
		if !strings.Contains(err.Error(), "failed to load environment file .env.production") {
			t.Errorf("load() error = %q, want env file error", err)
		}
	})
}

func TestLoad_ParseErrors(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{name: "invalid int", key: "PORT", value: "not-a-number"},
		{name: "invalid smtp port", key: "SMTP_PORT", value: "not-a-number"},
		{name: "invalid redis port", key: "REDIS_PORT", value: "not-a-number"},
		{name: "invalid uint", key: "MONGO_MAX_POOL_SIZE", value: "-1"},
		{name: "invalid duration", key: "MONGO_CONNECT_TIMEOUT", value: "soon"},
		{name: "empty required variable", key: "MONGO_DATABASE", value: ""},
		{name: "empty aws access key id", key: "AWS_ACCESS_KEY_ID", value: ""},
		{name: "invalid s3 bool", key: "S3_FORCE_PATH_STYLE", value: "maybe"},
		{name: "invalid s3 presign int", key: "S3_PRESIGN_EXPIRES_SECONDS", value: "abc"},
		{name: "empty s3 bucket", key: "S3_BUCKET", value: ""},
		{name: "invalid s3 ping timeout", key: "S3_PING_TIMEOUT", value: "soon"},
		{name: "empty fallback profile photo path", key: "FALLBACK_PROFILE_PHOTO_PATH", value: ""},
		{name: "empty geoip db path", key: "GEOIP_DB_PATH", value: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetConfigState()
			setValidEnv(t)
			t.Setenv("APP_ENV", "production")
			chdirToTemp(t)
			t.Setenv(tt.key, tt.value)

			cfg, err := load()
			if cfg != nil {
				t.Fatalf("load() cfg = %#v, want nil", cfg)
			}
			if err == nil {
				t.Fatal("load() error = nil, want error")
			}
			if !strings.Contains(err.Error(), "config parse") {
				t.Errorf("load() error = %q, want parse error", err)
			}
		})
	}
}

func TestLoad_ValidationErrors(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		value   string
		wantSub []string
	}{
		{name: "port too low", key: "PORT", value: "0", wantSub: []string{"Port", "min"}},
		{name: "port too high", key: "PORT", value: "65536", wantSub: []string{"Port", "max"}},
		{name: "invalid backend url", key: "BACKEND_URL", value: "not-a-url", wantSub: []string{"BackendURL", "http_url"}},
		{name: "invalid frontend lander url", key: "FRONTEND_LANDER_URL", value: "ftp://example.com", wantSub: []string{"FrontendLanderURL", "http_url"}},
		{name: "invalid frontend app url", key: "FRONTEND_APP_URL", value: "example.com", wantSub: []string{"FrontendAppURL", "http_url"}},
		{name: "invalid smtp host", key: "SMTP_HOST", value: "not a host!", wantSub: []string{"SMTPHost"}},
		{name: "smtp port too low", key: "SMTP_PORT", value: "0", wantSub: []string{"SMTPPort", "min"}},
		{name: "invalid from email", key: "FROM_EMAIL", value: "not-an-email", wantSub: []string{"FromEmail", "email"}},
		{name: "invalid mongo uri", key: "MONGO_URI", value: "not a uri", wantSub: []string{"MongoURI", "uri"}},
		{name: "mongo max pool zero", key: "MONGO_MAX_POOL_SIZE", value: "0", wantSub: []string{"MongoMaxPoolSize", "min"}},
		{name: "mongo min pool above max", key: "MONGO_MIN_POOL_SIZE", value: "11", wantSub: []string{"MongoMinPoolSize", "ltefield"}},
		{name: "mongo connect timeout zero", key: "MONGO_CONNECT_TIMEOUT", value: "0s", wantSub: []string{"MongoConnectTimeout", "gt"}},
		{name: "mongo ping timeout negative", key: "MONGO_PING_TIMEOUT", value: "-1s", wantSub: []string{"MongoPingTimeout", "gt"}},
		{name: "redis host empty", key: "REDIS_HOST", value: "", wantSub: []string{"REDIS_HOST"}},
		{name: "redis port too low", key: "REDIS_PORT", value: "0", wantSub: []string{"RedisPort", "min"}},
		{name: "redis port too high", key: "REDIS_PORT", value: "65536", wantSub: []string{"RedisPort", "max"}},
		{name: "asynq concurrency zero", key: "ASYNQ_CONCURRENCY", value: "0", wantSub: []string{"AsynqConcurrency", "min"}},
		{name: "asynq concurrency negative", key: "ASYNQ_CONCURRENCY", value: "-1", wantSub: []string{"AsynqConcurrency", "min"}},
		{name: "redis pool zero", key: "REDIS_POOL_SIZE", value: "0", wantSub: []string{"RedisPoolSize", "min"}},
		{name: "redis min idle above pool", key: "REDIS_MIN_IDLE_CONNS", value: "11", wantSub: []string{"RedisMinIdleConns", "ltefield"}},
		{name: "redis dial timeout zero", key: "REDIS_DIAL_TIMEOUT", value: "0s", wantSub: []string{"RedisDialTimeout", "gt"}},
		{name: "redis read timeout zero", key: "REDIS_READ_TIMEOUT", value: "0s", wantSub: []string{"RedisReadTimeout", "gt"}},
		{name: "redis write timeout zero", key: "REDIS_WRITE_TIMEOUT", value: "0s", wantSub: []string{"RedisWriteTimeout", "gt"}},
		{name: "redis ping timeout zero", key: "REDIS_PING_TIMEOUT", value: "0s", wantSub: []string{"RedisPingTimeout", "gt"}},
		// REDIS_DB upper-bound: validate:"min=0,max=15" — 16 must be rejected.
		{name: "redis db too high", key: "REDIS_DB", value: "16", wantSub: []string{"RedisDB", "max"}},
		{name: "redis db negative", key: "REDIS_DB", value: "-1", wantSub: []string{"RedisDB", "min"}},
		{name: "invalid s3 endpoint", key: "S3_ENDPOINT", value: "not-a-url", wantSub: []string{"S3Endpoint", "http_url"}},
		{name: "invalid s3 public base url", key: "S3_PUBLIC_BASE_URL", value: "ftp://example.com", wantSub: []string{"S3PublicBaseURL", "http_url"}},
		{name: "s3 presign expires zero", key: "S3_PRESIGN_EXPIRES_SECONDS", value: "0", wantSub: []string{"S3PresignExpiresSeconds", "min"}},
		{name: "empty cors allowed origins", key: "CORS_ALLOWED_ORIGINS", value: "", wantSub: []string{"CORS_ALLOWED_ORIGINS"}},
		{name: "invalid cors allowed origin", key: "CORS_ALLOWED_ORIGINS", value: "http://localhost:3001,not-a-url", wantSub: []string{"CORSAllowedOrigins", "http_url"}},
		{name: "blank cors allowed origin entry", key: "CORS_ALLOWED_ORIGINS", value: "http://localhost:3001, ", wantSub: []string{"CORSAllowedOrigins", "http_url"}},
		{name: "access token secret too short", key: "ACCESS_TOKEN_SECRET", value: "short-access-token-secret", wantSub: []string{"AccessTokenSecret", "min"}},
		{name: "mfa encryption key too short", key: "MFA_ENCRYPTION_KEY", value: "short-mfa-encryption-key", wantSub: []string{"MFAEncryptionKey", "min"}},
		{name: "email signout secret too short", key: "EMAIL_SIGNOUT_SECRET", value: "short-signout-secret", wantSub: []string{"EmailSignOutSecret", "min"}},
		{name: "email signout secret equals access token secret", key: "EMAIL_SIGNOUT_SECRET", value: "access-token-secret-for-config-tests", wantSub: []string{"EmailSignOutSecret", "nefield"}},
		{name: "invalid s3 cors origin", key: "S3_CORS_ALLOWED_ORIGINS", value: "http://localhost:3001,http://localhost:3000.", wantSub: []string{"S3CORSAllowedOrigins", "http_url"}},
		{name: "empty s3 cors origin", key: "S3_CORS_ALLOWED_ORIGINS", value: "http://localhost:3001,", wantSub: []string{"S3CORSAllowedOrigins", "http_url"}},
		{name: "s3 ping timeout zero", key: "S3_PING_TIMEOUT", value: "0s", wantSub: []string{"S3PingTimeout", "gt"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetConfigState()
			setValidEnv(t)
			t.Setenv("APP_ENV", "production")
			chdirToTemp(t)
			t.Setenv(tt.key, tt.value)

			cfg, err := load()
			if cfg != nil {
				t.Fatalf("load() cfg = %#v, want nil", cfg)
			}
			if err == nil {
				t.Fatal("load() error = nil, want error")
			}
			for _, want := range tt.wantSub {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("load() error = %q, want it to contain %q", err, want)
				}
			}
		})
	}
}

func TestLoadEnvFile(t *testing.T) {
	t.Run("loads development file", func(t *testing.T) {
		const key = "CONFIG_TEST_DEVELOPMENT_VALUE"
		unsetEnv(t, key)

		dir := chdirToTemp(t)
		writeFile(t, filepath.Join(dir, ".env.development"), key+"=from-development\n")

		if err := loadEnvFile("development"); err != nil {
			t.Fatalf("loadEnvFile() error = %v", err)
		}
		if got := os.Getenv(key); got != "from-development" {
			t.Errorf("%s = %q, want %q", key, got, "from-development")
		}
	})

	t.Run("loads production file", func(t *testing.T) {
		const key = "CONFIG_TEST_PRODUCTION_VALUE"
		unsetEnv(t, key)

		dir := chdirToTemp(t)
		writeFile(t, filepath.Join(dir, ".env.production"), key+"=from-production\n")

		if err := loadEnvFile("production"); err != nil {
			t.Fatalf("loadEnvFile() error = %v", err)
		}
		if got := os.Getenv(key); got != "from-production" {
			t.Errorf("%s = %q, want %q", key, got, "from-production")
		}
	})

	t.Run("missing development file", func(t *testing.T) {
		chdirToTemp(t)

		err := loadEnvFile("development")
		if err == nil {
			t.Fatal("loadEnvFile() error = nil, want error")
		}
		if !strings.Contains(err.Error(), "failed to load environment file .env.development") {
			t.Errorf("loadEnvFile() error = %q, want env file error", err)
		}
	})

	t.Run("missing production file is allowed", func(t *testing.T) {
		chdirToTemp(t)

		if err := loadEnvFile("production"); err != nil {
			t.Errorf("loadEnvFile() error = %v, want nil", err)
		}
	})

	t.Run("does not override existing environment", func(t *testing.T) {
		const key = "CONFIG_TEST_PRECEDENCE_VALUE"
		t.Setenv(key, "from-environment")

		dir := chdirToTemp(t)
		writeFile(t, filepath.Join(dir, ".env.development"), key+"=from-file\n")

		if err := loadEnvFile("development"); err != nil {
			t.Fatalf("loadEnvFile() error = %v", err)
		}
		if got := os.Getenv(key); got != "from-environment" {
			t.Errorf("%s = %q, want %q", key, got, "from-environment")
		}
	})

	t.Run("malformed production file", func(t *testing.T) {
		dir := chdirToTemp(t)
		writeFile(t, filepath.Join(dir, ".env.production"), "BAD$KEY=value\n")

		err := loadEnvFile("production")
		if err == nil {
			t.Fatal("loadEnvFile() error = nil, want error")
		}
		if !strings.Contains(err.Error(), "failed to load environment file .env.production") {
			t.Errorf("loadEnvFile() error = %q, want env file error", err)
		}
	})
}

func TestGet_CachesConfig(t *testing.T) {
	resetConfigState()
	t.Cleanup(resetConfigState)

	setValidEnv(t)
	t.Setenv("APP_ENV", "production")
	chdirToTemp(t)

	first, err := Get()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if first == nil {
		t.Fatal("Get() config = nil, want config")
	}

	second, err := Get()
	if err != nil {
		t.Fatalf("second Get() error = %v", err)
	}
	if second != first {
		t.Errorf("Get() returned different pointers: %p and %p", first, second)
	}
}

func TestGet_CachesLoadError(t *testing.T) {
	resetConfigState()
	t.Cleanup(resetConfigState)

	setValidEnv(t)
	t.Setenv("APP_ENV", "staging")
	chdirToTemp(t)

	first, firstErr := Get()
	if first != nil {
		t.Fatalf("Get() config = %#v, want nil", first)
	}
	if firstErr == nil {
		t.Fatal("Get() error = nil, want error")
	}

	second, secondErr := Get()
	if second != nil {
		t.Fatalf("second Get() config = %#v, want nil", second)
	}
	if secondErr == nil {
		t.Fatal("second Get() error = nil, want error")
	}
	if secondErr.Error() != firstErr.Error() {
		t.Errorf("second Get() error = %q, want cached error %q", secondErr, firstErr)
	}
}
