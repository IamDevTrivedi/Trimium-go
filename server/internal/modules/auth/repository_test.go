package auth

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/database"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/middleware"
)

func newClosedRedis(t *testing.T) *database.Redis {
	t.Helper()

	store, mr := newTestRedisWithServer(t)
	mr.Close()
	return store
}

func requireLowerHex24(t *testing.T, id string) {
	t.Helper()

	if len(id) != 24 {
		t.Fatalf("expected 24-char id, got %q (len %d)", id, len(id))
	}
	for _, r := range id {
		isHex := (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f')
		if !isHex {
			t.Fatalf("expected lowercase hex id, got %q", id)
		}
	}
}

func requireErrContains(t *testing.T, err error, wantSub string) {
	t.Helper()

	if err == nil {
		t.Fatalf("expected error containing %q, got nil", wantSub)
	}
	if !strings.Contains(err.Error(), wantSub) {
		t.Fatalf("expected error %q to contain %q", err.Error(), wantSub)
	}
}

func TestNewRepository(t *testing.T) {
	if repo := NewRepository(nil, nil, nil); repo == nil {
		t.Fatal("expected NewRepository to return a non-nil repository")
	}
}

func TestObjectIDFromHex(t *testing.T) {
	const validLower = "65f1c2a3b4d5e6f7a8b9c0d1"

	tests := []struct {
		name    string
		input   string
		wantHex string
		wantErr bool
	}{
		{name: "valid lowercase hex", input: validLower, wantHex: validLower},
		{name: "valid uppercase hex", input: strings.ToUpper(validLower), wantHex: validLower},
		{name: "empty", input: "", wantErr: true},
		{name: "too short", input: "65f1c2a3", wantErr: true},
		{name: "too long", input: validLower + "00", wantErr: true},
		{name: "non-hex character", input: "65f1c2a3b4d5e6f7a8b9c0dg", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, err := objectIDFromHex(tt.input)
			if tt.wantErr {
				requireErrContains(t, err, "auth: parse object id:")
				if !id.IsZero() {
					t.Errorf("expected zero ObjectID on error, got %v", id)
				}
				return
			}
			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
			if id.Hex() != tt.wantHex {
				t.Errorf("expected hex %q, got %q", tt.wantHex, id.Hex())
			}
		})
	}
}

func TestNewSessionID(t *testing.T) {
	repo := NewRepository(nil, nil, nil)
	first := repo.NewSessionID()
	second := repo.NewSessionID()

	requireLowerHex24(t, first)
	requireLowerHex24(t, second)
	if first == second {
		t.Errorf("expected unique session ids, both were %q", first)
	}
}

func TestNewRefreshTokenID(t *testing.T) {
	repo := NewRepository(nil, nil, nil)
	first := repo.NewRefreshTokenID()
	second := repo.NewRefreshTokenID()

	requireLowerHex24(t, first)
	requireLowerHex24(t, second)
	if first == second {
		t.Errorf("expected unique refresh token ids, both were %q", first)
	}
}

func TestRepository_InvalidObjectIDs(t *testing.T) {
	repo := NewRepository(nil, nil, nil)
	validID := bson.NewObjectID().Hex()
	const badID = "not-an-object-id"

	tests := []struct {
		name string
		call func() error
	}{
		{
			name: "GetUserByID",
			call: func() error { _, err := repo.GetUserByID(t.Context(), badID); return err },
		},
		{
			name: "GetMFAByUserID",
			call: func() error { _, err := repo.GetMFAByUserID(t.Context(), badID); return err },
		},
		{
			name: "StoreMFADevice",
			call: func() error { return repo.StoreMFADevice(t.Context(), badID, mfa{}) },
		},
		{
			name: "MarkMFAVerified",
			call: func() error { _, err := repo.MarkMFAVerified(t.Context(), badID, 1, nil); return err },
		},
		{
			name: "DeleteMFA",
			call: func() error { _, err := repo.DeleteMFA(t.Context(), badID); return err },
		},
		{
			name: "DeleteMFAByRecoveryCode",
			call: func() error { _, err := repo.DeleteMFAByRecoveryCode(t.Context(), badID, "hash"); return err },
		},
		{
			name: "GetSessionByID",
			call: func() error { _, err := repo.GetSessionByID(t.Context(), badID); return err },
		},
		{
			name: "CreateRefreshToken invalid id",
			call: func() error {
				return repo.CreateRefreshToken(t.Context(), refreshToken{ID: badID, SessionID: validID})
			},
		},
		{
			name: "CreateRefreshToken invalid session id",
			call: func() error {
				return repo.CreateRefreshToken(t.Context(), refreshToken{ID: validID, SessionID: badID})
			},
		},
		{
			name: "CreateSession invalid id",
			call: func() error {
				return repo.CreateSession(t.Context(), session{ID: badID, UserID: validID})
			},
		},
		{
			name: "CreateSession invalid user id",
			call: func() error {
				return repo.CreateSession(t.Context(), session{ID: validID, UserID: badID})
			},
		},
		{
			name: "MarkRefreshTokenReplaced",
			call: func() error { return repo.MarkRefreshTokenReplaced(t.Context(), "hash", badID) },
		},
		{
			name: "RevokeSession",
			call: func() error { return repo.RevokeSession(t.Context(), badID, 1, sessionRevokedReasonLogout) },
		},
		{
			name: "RevokeUserSession invalid user id",
			call: func() error {
				_, err := repo.RevokeUserSession(t.Context(), badID, validID, 1, sessionRevokedReasonUserRevoked)
				return err
			},
		},
		{
			name: "RevokeUserSession invalid session id",
			call: func() error {
				_, err := repo.RevokeUserSession(t.Context(), validID, badID, 1, sessionRevokedReasonUserRevoked)
				return err
			},
		},
		{
			name: "RevokeOtherUserSessions invalid user id",
			call: func() error {
				_, err := repo.RevokeOtherUserSessions(t.Context(), badID, validID, 1, sessionRevokedReasonUserRevoked)
				return err
			},
		},
		{
			name: "RevokeOtherUserSessions invalid keep session id",
			call: func() error {
				_, err := repo.RevokeOtherUserSessions(t.Context(), validID, badID, 1, sessionRevokedReasonUserRevoked)
				return err
			},
		},
		{
			name: "RevokeUserSessions",
			call: func() error {
				_, err := repo.RevokeUserSessions(t.Context(), badID, 1, sessionRevokedReasonPasswordChange)
				return err
			},
		},
		{
			name: "UpdateSessionLastActiveAt",
			call: func() error { return repo.UpdateSessionLastActiveAt(t.Context(), badID, 1) },
		},
		{
			name: "ListActiveSessions",
			call: func() error { _, _, err := repo.ListActiveSessions(t.Context(), badID, 1, 0, 10); return err },
		},
		{
			name: "ListPreviousSessions",
			call: func() error { _, err := repo.ListPreviousSessions(t.Context(), badID, 1, 3); return err },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireErrContains(t, tt.call(), "auth: parse object id:")
		})
	}
}

func TestRepository_SignUpCID(t *testing.T) {
	store, mr := newTestRedisWithServer(t)
	repo := NewRepository(store, nil, nil)
	const cid = "cid-123"
	record := signUpCID{Email: "jane@example.com", IP: "203.0.113.7", UA: "Firefox on Linux"}

	t.Run("unknown cid returns nil", func(t *testing.T) {
		got, err := repo.GetSignUpCID(t.Context(), "missing")
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if got != nil {
			t.Fatalf("expected nil record, got %+v", got)
		}
	})

	t.Run("unknown verified cid returns nil", func(t *testing.T) {
		got, err := repo.GetVerifiedSignUpCID(t.Context(), "missing")
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if got != nil {
			t.Fatalf("expected nil record, got %+v", got)
		}
	})

	t.Run("store, inspect JSON and TTL, read, verify, delete", func(t *testing.T) {
		if err := repo.StoreSignUpCID(t.Context(), cid, record, accountVerificationTTL); err != nil {
			t.Fatalf("StoreSignUpCID: %v", err)
		}

		rawKey := nonVerifiedCIDKeyPrefix + cid
		raw, err := mr.Get(rawKey)
		if err != nil {
			t.Fatalf("expected key %q in redis: %v", rawKey, err)
		}
		var doc map[string]any
		if err := json.Unmarshal([]byte(raw), &doc); err != nil {
			t.Fatalf("parse stored JSON: %v", err)
		}
		wantDoc := map[string]any{"email": record.Email, "IP": record.IP, "UA": record.UA}
		if !reflect.DeepEqual(doc, wantDoc) {
			t.Errorf("expected stored JSON %v, got %v", wantDoc, doc)
		}
		if ttl := mr.TTL(rawKey); ttl != accountVerificationTTL {
			t.Errorf("expected TTL %v, got %v", accountVerificationTTL, ttl)
		}

		got, err := repo.GetSignUpCID(t.Context(), cid)
		if err != nil {
			t.Fatalf("GetSignUpCID: %v", err)
		}
		if got == nil || *got != record {
			t.Fatalf("expected record %+v, got %+v", record, got)
		}

		if err := repo.MarkSignUpCIDVerified(t.Context(), cid, record, accountCreationTTL); err != nil {
			t.Fatalf("MarkSignUpCIDVerified: %v", err)
		}
		if mr.Exists(rawKey) {
			t.Errorf("expected non-verified key %q to be deleted", rawKey)
		}
		verifiedKey := verifiedCIDKeyPrefix + cid
		if ttl := mr.TTL(verifiedKey); ttl != accountCreationTTL {
			t.Errorf("expected verified TTL %v, got %v", accountCreationTTL, ttl)
		}

		gotVerified, err := repo.GetVerifiedSignUpCID(t.Context(), cid)
		if err != nil {
			t.Fatalf("GetVerifiedSignUpCID: %v", err)
		}
		if gotVerified == nil || *gotVerified != record {
			t.Fatalf("expected verified record %+v, got %+v", record, gotVerified)
		}

		if err := repo.DeleteVerifiedSignUpCID(t.Context(), cid); err != nil {
			t.Fatalf("DeleteVerifiedSignUpCID: %v", err)
		}
		if mr.Exists(verifiedKey) {
			t.Errorf("expected verified key %q to be deleted", verifiedKey)
		}
		if err := repo.DeleteVerifiedSignUpCID(t.Context(), cid); err != nil {
			t.Fatalf("expected second DeleteVerifiedSignUpCID to be idempotent, got %v", err)
		}
	})

	t.Run("damaged JSON returns unmarshal error", func(t *testing.T) {
		_ = mr.Set(nonVerifiedCIDKeyPrefix+"bad", "{")
		_, err := repo.GetSignUpCID(t.Context(), "bad")
		requireErrContains(t, err, "auth: unmarshal signup cid:")

		_ = mr.Set(verifiedCIDKeyPrefix+"bad", "{")
		_, err = repo.GetVerifiedSignUpCID(t.Context(), "bad")
		requireErrContains(t, err, "auth: unmarshal verified signup cid:")
	})
}

func TestRepository_ResetRID(t *testing.T) {
	store, mr := newTestRedisWithServer(t)
	repo := NewRepository(store, nil, nil)
	const rid = "rid-456"
	record := resetRID{Email: "jane@example.com", IP: "203.0.113.7", UA: "Chrome on Linux"}

	t.Run("unknown rid returns nil", func(t *testing.T) {
		got, err := repo.GetResetRID(t.Context(), "missing")
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if got != nil {
			t.Fatalf("expected nil record, got %+v", got)
		}
	})

	t.Run("unknown verified rid returns nil", func(t *testing.T) {
		got, err := repo.GetVerifiedResetRID(t.Context(), "missing")
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if got != nil {
			t.Fatalf("expected nil record, got %+v", got)
		}
	})

	t.Run("store, inspect JSON and TTL, read, verify, delete", func(t *testing.T) {
		if err := repo.StoreResetRID(t.Context(), rid, record, passwordResetVerificationTTL); err != nil {
			t.Fatalf("StoreResetRID: %v", err)
		}

		rawKey := nonVerifiedRIDKeyPrefix + rid
		raw, err := mr.Get(rawKey)
		if err != nil {
			t.Fatalf("expected key %q in redis: %v", rawKey, err)
		}
		var doc map[string]any
		if err := json.Unmarshal([]byte(raw), &doc); err != nil {
			t.Fatalf("parse stored JSON: %v", err)
		}
		wantDoc := map[string]any{"email": record.Email, "IP": record.IP, "UA": record.UA}
		if !reflect.DeepEqual(doc, wantDoc) {
			t.Errorf("expected stored JSON %v, got %v", wantDoc, doc)
		}
		if ttl := mr.TTL(rawKey); ttl != passwordResetVerificationTTL {
			t.Errorf("expected TTL %v, got %v", passwordResetVerificationTTL, ttl)
		}

		got, err := repo.GetResetRID(t.Context(), rid)
		if err != nil {
			t.Fatalf("GetResetRID: %v", err)
		}
		if got == nil || *got != record {
			t.Fatalf("expected record %+v, got %+v", record, got)
		}

		if err := repo.MarkResetRIDVerified(t.Context(), rid, record, passwordResetCompletionTTL); err != nil {
			t.Fatalf("MarkResetRIDVerified: %v", err)
		}
		if mr.Exists(rawKey) {
			t.Errorf("expected non-verified key %q to be deleted", rawKey)
		}
		verifiedKey := verifiedRIDKeyPrefix + rid
		if ttl := mr.TTL(verifiedKey); ttl != passwordResetCompletionTTL {
			t.Errorf("expected verified TTL %v, got %v", passwordResetCompletionTTL, ttl)
		}

		gotVerified, err := repo.GetVerifiedResetRID(t.Context(), rid)
		if err != nil {
			t.Fatalf("GetVerifiedResetRID: %v", err)
		}
		if gotVerified == nil || *gotVerified != record {
			t.Fatalf("expected verified record %+v, got %+v", record, gotVerified)
		}

		if err := repo.DeleteVerifiedResetRID(t.Context(), rid); err != nil {
			t.Fatalf("DeleteVerifiedResetRID: %v", err)
		}
		if mr.Exists(verifiedKey) {
			t.Errorf("expected verified key %q to be deleted", verifiedKey)
		}
		if err := repo.DeleteVerifiedResetRID(t.Context(), rid); err != nil {
			t.Fatalf("expected second DeleteVerifiedResetRID to be idempotent, got %v", err)
		}
	})

	t.Run("damaged JSON returns unmarshal error", func(t *testing.T) {
		_ = mr.Set(nonVerifiedRIDKeyPrefix+"bad", "{")
		_, err := repo.GetResetRID(t.Context(), "bad")
		requireErrContains(t, err, "auth: unmarshal reset rid:")

		_ = mr.Set(verifiedRIDKeyPrefix+"bad", "{")
		_, err = repo.GetVerifiedResetRID(t.Context(), "bad")
		requireErrContains(t, err, "auth: unmarshal verified reset rid:")
	})
}

func TestRepository_SetPasswordResetEmailCooldown(t *testing.T) {
	store, mr := newTestRedisWithServer(t)
	repo := NewRepository(store, nil, nil)
	const email = "jane@example.com"

	allowed, err := repo.SetPasswordResetEmailCooldown(t.Context(), email, passwordResetEmailCooldown)
	if err != nil {
		t.Fatalf("first call: %v", err)
	}
	if !allowed {
		t.Fatal("expected first call to allow reset email")
	}
	if ttl := mr.TTL(passwordResetEmailCooldownKeyPrefix + email); ttl != passwordResetEmailCooldown {
		t.Errorf("expected TTL %v, got %v", passwordResetEmailCooldown, ttl)
	}

	allowed, err = repo.SetPasswordResetEmailCooldown(t.Context(), email, passwordResetEmailCooldown)
	if err != nil {
		t.Fatalf("second call: %v", err)
	}
	if allowed {
		t.Fatal("expected second call within cooldown to be denied")
	}

	mr.FastForward(passwordResetEmailCooldown)

	allowed, err = repo.SetPasswordResetEmailCooldown(t.Context(), email, passwordResetEmailCooldown)
	if err != nil {
		t.Fatalf("call after ttl: %v", err)
	}
	if !allowed {
		t.Fatal("expected call after cooldown TTL to allow reset email")
	}
}

func TestRepository_BlockSessions(t *testing.T) {
	store, mr := newTestRedisWithServer(t)
	repo := &repository{redis: store}

	if err := repo.blockSessions(t.Context()); err != nil {
		t.Fatalf("empty call: %v", err)
	}
	requireRedisKeys(t, store)

	ids := []string{"65f1c2a3b4d5e6f7a8b9c0d1", "65f1c2a3b4d5e6f7a8b9c0d2"}
	if err := repo.blockSessions(t.Context(), ids...); err != nil {
		t.Fatalf("blockSessions: %v", err)
	}

	for _, id := range ids {
		key := middleware.RevokedSessionKey(id)
		val, err := mr.Get(key)
		if err != nil {
			t.Fatalf("expected key %q: %v", key, err)
		}
		if val != "1" {
			t.Errorf("expected value %q for %q, got %q", "1", key, val)
		}
		if ttl := mr.TTL(key); ttl != accessTokenExpiry {
			t.Errorf("expected TTL %v for %q, got %v", accessTokenExpiry, key, ttl)
		}
	}
}

func TestRepository_RedisUnavailable(t *testing.T) {
	store := newClosedRedis(t)
	repo := &repository{redis: store}

	tests := []struct {
		name    string
		call    func() error
		wantSub string
	}{
		{
			name:    "blockSessions",
			call:    func() error { return repo.blockSessions(t.Context(), "65f1c2a3b4d5e6f7a8b9c0d1") },
			wantSub: "auth: block revoked sessions:",
		},
		{
			name:    "StoreSignUpCID",
			call:    func() error { return repo.StoreSignUpCID(t.Context(), "c", signUpCID{}, time.Minute) },
			wantSub: "auth: store signup cid:",
		},
		{
			name:    "GetSignUpCID",
			call:    func() error { _, err := repo.GetSignUpCID(t.Context(), "c"); return err },
			wantSub: "auth: get signup cid:",
		},
		{
			name:    "MarkSignUpCIDVerified",
			call:    func() error { return repo.MarkSignUpCIDVerified(t.Context(), "c", signUpCID{}, time.Minute) },
			wantSub: "auth: mark signup cid verified:",
		},
		{
			name:    "GetVerifiedSignUpCID",
			call:    func() error { _, err := repo.GetVerifiedSignUpCID(t.Context(), "c"); return err },
			wantSub: "auth: get verified signup cid:",
		},
		{
			name:    "DeleteVerifiedSignUpCID",
			call:    func() error { return repo.DeleteVerifiedSignUpCID(t.Context(), "c") },
			wantSub: "auth: delete verified signup cid:",
		},
		{
			name:    "StoreResetRID",
			call:    func() error { return repo.StoreResetRID(t.Context(), "r", resetRID{}, time.Minute) },
			wantSub: "auth: store reset rid:",
		},
		{
			name:    "GetResetRID",
			call:    func() error { _, err := repo.GetResetRID(t.Context(), "r"); return err },
			wantSub: "auth: get reset rid:",
		},
		{
			name:    "MarkResetRIDVerified",
			call:    func() error { return repo.MarkResetRIDVerified(t.Context(), "r", resetRID{}, time.Minute) },
			wantSub: "auth: mark reset rid verified:",
		},
		{
			name:    "GetVerifiedResetRID",
			call:    func() error { _, err := repo.GetVerifiedResetRID(t.Context(), "r"); return err },
			wantSub: "auth: get verified reset rid:",
		},
		{
			name:    "DeleteVerifiedResetRID",
			call:    func() error { return repo.DeleteVerifiedResetRID(t.Context(), "r") },
			wantSub: "auth: delete verified reset rid:",
		},
		{
			name: "SetPasswordResetEmailCooldown",
			call: func() error {
				_, err := repo.SetPasswordResetEmailCooldown(t.Context(), "a@b.com", time.Minute)
				return err
			},
			wantSub: "auth: set password reset email cooldown:",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireErrContains(t, tt.call(), tt.wantSub)
		})
	}
}
