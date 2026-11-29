package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"

	"server/internal/database"
)

func newTestRepository(t *testing.T) (*repository, *database.Redis) {
	t.Helper()

	mr := miniredis.RunT(t)
	store, err := database.NewRedis(context.Background(), database.RedisOptions{
		Host:         "127.0.0.1",
		Port:         portOfRedisAddr(mr.Addr()),
		PoolSize:     5,
		MinIdleConns: 0,
		DialTimeout:  time.Second,
		ReadTimeout:  time.Second,
		WriteTimeout: time.Second,
		PingTimeout:  time.Second,
	})
	if err != nil {
		t.Fatalf("failed to connect to miniredis: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	return &repository{redis: store}, store
}

func TestNewRepository(t *testing.T) {
	if repo := NewRepository(nil, nil); repo == nil {
		t.Fatal("expected NewRepository to return a non-nil repository")
	}
}

func TestRepository_SignUpOTPRoundTrip(t *testing.T) {
	repo, _ := newTestRepository(t)
	ctx := t.Context()

	if _, err := repo.GetSignUpOTP(ctx, "user@example.com"); !errors.Is(err, ErrSignUpOTPNotFound) {
		t.Fatalf("expected ErrSignUpOTPNotFound for missing record, got %v", err)
	}

	want := signUpOTP{OTP: "ABC123", Attempts: 1, Status: notVerified}
	if err := repo.StoreSignUpOTP(ctx, "user@example.com", want, time.Hour); err != nil {
		t.Fatalf("expected nil store error, got %v", err)
	}

	got, err := repo.GetSignUpOTP(ctx, "user@example.com")
	if err != nil {
		t.Fatalf("expected nil get error, got %v", err)
	}
	if *got != want {
		t.Errorf("expected record %+v, got %+v", want, *got)
	}
}

func TestRepository_GetSignUpOTP_MissingRecord(t *testing.T) {
	repo, _ := newTestRepository(t)

	got, err := repo.GetSignUpOTP(t.Context(), "missing@example.com")
	if !errors.Is(err, ErrSignUpOTPNotFound) {
		t.Fatalf("expected ErrSignUpOTPNotFound, got %v", err)
	}
	if got != nil {
		t.Errorf("expected nil record, got %+v", got)
	}
}

func TestRepository_GetSignUpOTP_MalformedPayload(t *testing.T) {
	repo, store := newTestRepository(t)
	ctx := t.Context()

	if err := store.Client().Set(ctx, signUpOTPKeyPrefix+"user@example.com", "{not-json", time.Hour).Err(); err != nil {
		t.Fatalf("failed to seed malformed record: %v", err)
	}

	got, err := repo.GetSignUpOTP(ctx, "user@example.com")
	if err == nil || !strings.Contains(err.Error(), "unmarshal signup otp") {
		t.Fatalf("expected unmarshal error, got %v", err)
	}
	if got != nil {
		t.Errorf("expected nil record on error, got %+v", got)
	}
}

func TestRepository_UpdateSignUpOTP_PreservesTTL(t *testing.T) {
	repo, store := newTestRepository(t)
	ctx := t.Context()

	if err := repo.StoreSignUpOTP(ctx, "user@example.com", signUpOTP{OTP: "ABC123"}, time.Hour); err != nil {
		t.Fatalf("expected nil store error, got %v", err)
	}

	if err := repo.UpdateSignUpOTP(ctx, "user@example.com", signUpOTP{OTP: "ABC123", Attempts: 1}); err != nil {
		t.Fatalf("expected nil update error, got %v", err)
	}

	ttl, err := store.Client().TTL(ctx, signUpOTPKeyPrefix+"user@example.com").Result()
	if err != nil {
		t.Fatalf("failed to read ttl: %v", err)
	}
	if ttl <= 0 || ttl > time.Hour {
		t.Errorf("expected update to keep the original ttl, got %v", ttl)
	}

	got, err := repo.GetSignUpOTP(ctx, "user@example.com")
	if err != nil {
		t.Fatalf("expected nil get error, got %v", err)
	}
	if got.Attempts != 1 {
		t.Errorf("expected attempts 1 after update, got %d", got.Attempts)
	}
}

func TestRepository_DeleteSignUpOTP(t *testing.T) {
	repo, _ := newTestRepository(t)
	ctx := t.Context()

	if err := repo.StoreSignUpOTP(ctx, "user@example.com", signUpOTP{OTP: "ABC123"}, time.Hour); err != nil {
		t.Fatalf("expected nil store error, got %v", err)
	}

	if err := repo.DeleteSignUpOTP(ctx, "user@example.com"); err != nil {
		t.Fatalf("expected nil delete error, got %v", err)
	}

	if _, err := repo.GetSignUpOTP(ctx, "user@example.com"); !errors.Is(err, ErrSignUpOTPNotFound) {
		t.Errorf("expected ErrSignUpOTPNotFound after delete, got %v", err)
	}
}

func TestRepository_ResetPasswordOTPRoundTrip(t *testing.T) {
	repo, _ := newTestRepository(t)
	ctx := t.Context()

	if _, err := repo.GetResetPasswordOTP(ctx, "user@example.com"); !errors.Is(err, ErrResetPasswordOTPNotFound) {
		t.Fatalf("expected ErrResetPasswordOTPNotFound for missing record, got %v", err)
	}

	want := resetPasswordOTP{OTP: "XYZ789", Attempts: 2, Status: verified}
	if err := repo.StoreResetPasswordOTP(ctx, "user@example.com", want, 30*time.Minute); err != nil {
		t.Fatalf("expected nil store error, got %v", err)
	}

	got, err := repo.GetResetPasswordOTP(ctx, "user@example.com")
	if err != nil {
		t.Fatalf("expected nil get error, got %v", err)
	}
	if *got != want {
		t.Errorf("expected record %+v, got %+v", want, *got)
	}

	if err := repo.UpdateResetPasswordOTP(ctx, "user@example.com", resetPasswordOTP{OTP: "XYZ789", Attempts: 3}); err != nil {
		t.Fatalf("expected nil update error, got %v", err)
	}

	got, err = repo.GetResetPasswordOTP(ctx, "user@example.com")
	if err != nil {
		t.Fatalf("expected nil get error after update, got %v", err)
	}
	if got.Attempts != 3 {
		t.Errorf("expected attempts 3 after update, got %d", got.Attempts)
	}

	if err := repo.DeleteResetPasswordOTP(ctx, "user@example.com"); err != nil {
		t.Fatalf("expected nil delete error, got %v", err)
	}
	if _, err := repo.GetResetPasswordOTP(ctx, "user@example.com"); !errors.Is(err, ErrResetPasswordOTPNotFound) {
		t.Errorf("expected ErrResetPasswordOTPNotFound after delete, got %v", err)
	}
}

func TestRepository_GetResetPasswordOTP_MalformedPayload(t *testing.T) {
	repo, store := newTestRepository(t)
	ctx := t.Context()

	if err := store.Client().Set(ctx, resetPasswordOTPKeyPrefix+"user@example.com", "{not-json", time.Hour).Err(); err != nil {
		t.Fatalf("failed to seed malformed record: %v", err)
	}

	got, err := repo.GetResetPasswordOTP(ctx, "user@example.com")
	if err == nil || !strings.Contains(err.Error(), "unmarshal reset password otp") {
		t.Fatalf("expected unmarshal error, got %v", err)
	}
	if got != nil {
		t.Errorf("expected nil record on error, got %+v", got)
	}
}
