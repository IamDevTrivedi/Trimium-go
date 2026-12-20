//go:build integration

package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/database"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/middleware"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/tasks"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/testutil"
)

type recordingQueue struct {
	mu       sync.Mutex
	messages []tasks.EmailPayload
}

func (q *recordingQueue) SendEmail(_ context.Context, payload tasks.EmailPayload) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.messages = append(q.messages, payload)
	return nil
}

func (q *recordingQueue) items() []tasks.EmailPayload {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := make([]tasks.EmailPayload, len(q.messages))
	copy(out, q.messages)
	return out
}

func newIntegrationRepo(t *testing.T) (*repository, *database.Redis, *database.Mongo) {
	t.Helper()

	redisStore := testutil.NewRedis(t)
	mongoStore := testutil.NewMongo(t)
	return &repository{redis: redisStore, mongo: mongoStore}, redisStore, mongoStore
}

func assertRedisTTLInRange(t *testing.T, redisStore *database.Redis, key string, want, tolerance time.Duration) {
	t.Helper()

	ttl, err := redisStore.Client().TTL(t.Context(), key).Result()
	if err != nil {
		t.Fatalf("read TTL for %q: %v", key, err)
	}
	if ttl <= want-tolerance || ttl > want {
		t.Errorf("expected TTL for %q in (%v, %v], got %v", key, want-tolerance, want, ttl)
	}
}

func assertSessionBlocked(t *testing.T, redisStore *database.Redis, sessionID string) {
	t.Helper()

	key := middleware.RevokedSessionKey(sessionID)
	val, err := redisStore.Client().Get(t.Context(), key).Result()
	if err != nil {
		t.Fatalf("expected revoked key %q in redis: %v", key, err)
	}
	if val != "1" {
		t.Errorf("expected value %q for %q, got %q", "1", key, val)
	}
	assertRedisTTLInRange(t, redisStore, key, accessTokenExpiry, 15*time.Second)
}

func assertSessionNotBlocked(t *testing.T, redisStore *database.Redis, sessionID string) {
	t.Helper()

	key := middleware.RevokedSessionKey(sessionID)
	exists, err := redisStore.Client().Exists(t.Context(), key).Result()
	if err != nil {
		t.Fatalf("check existence of %q in redis: %v", key, err)
	}
	if exists != 0 {
		t.Errorf("expected session key %q not to exist in redis", key)
	}
}

func TestRepository_Users_Integration(t *testing.T) {
	repo, _, _ := newIntegrationRepo(t)
	ctx := t.Context()

	t.Run("missing lookups return nil or false", func(t *testing.T) {
		byEmail, err := repo.GetUserByEmail(ctx, "missing@example.com")
		if err != nil {
			t.Fatalf("GetUserByEmail: %v", err)
		}
		if byEmail != nil {
			t.Fatalf("expected nil user, got %+v", byEmail)
		}

		byID, err := repo.GetUserByID(ctx, bson.NewObjectID().Hex())
		if err != nil {
			t.Fatalf("GetUserByID: %v", err)
		}
		if byID != nil {
			t.Fatalf("expected nil user, got %+v", byID)
		}

		exists, err := repo.UsernameExists(ctx, "missing_user")
		if err != nil {
			t.Fatalf("UsernameExists: %v", err)
		}
		if exists {
			t.Fatal("expected missing username not to exist")
		}
	})

	input := user{
		FirstName:    "Jane",
		LastName:     "Doe",
		Email:        "jane@example.com",
		Username:     "janedoe",
		PasswordHash: "hashed-password-1",
		CreatedAt:    1700000000000,
		UpdatedAt:    1700000000000,
	}

	if err := repo.CreateUser(ctx, input); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	gotByEmail, err := repo.GetUserByEmail(ctx, input.Email)
	if err != nil {
		t.Fatalf("GetUserByEmail: %v", err)
	}
	if gotByEmail == nil {
		t.Fatal("expected created user to be found by email")
	}
	if len(gotByEmail.ID) != 24 {
		t.Errorf("expected 24-char ObjectID hex, got %q", gotByEmail.ID)
	}
	want := input
	want.ID = gotByEmail.ID
	want.ProfilePhotoID = database.FallbackProfilePhotoObjectName
	if *gotByEmail != want {
		t.Errorf("GetUserByEmail mismatch: got %+v, want %+v", *gotByEmail, want)
	}

	gotByID, err := repo.GetUserByID(ctx, gotByEmail.ID)
	if err != nil {
		t.Fatalf("GetUserByID: %v", err)
	}
	if gotByID == nil || *gotByID != want {
		t.Fatalf("GetUserByID mismatch: got %+v, want %+v", gotByID, want)
	}

	exists, err := repo.UsernameExists(ctx, input.Username)
	if err != nil {
		t.Fatalf("UsernameExists: %v", err)
	}
	if !exists {
		t.Fatal("expected created username to exist")
	}

	t.Run("duplicate email returns errDuplicateUser", func(t *testing.T) {
		dup := input
		dup.Username = "different_username"
		err := repo.CreateUser(ctx, dup)
		if !errors.Is(err, errDuplicateUser) {
			t.Fatalf("expected errDuplicateUser, got %v", err)
		}
	})

	t.Run("duplicate username returns errDuplicateUser", func(t *testing.T) {
		dup := input
		dup.Email = "other@example.com"
		err := repo.CreateUser(ctx, dup)
		if !errors.Is(err, errDuplicateUser) {
			t.Fatalf("expected errDuplicateUser, got %v", err)
		}
	})

	t.Run("UpdateUserPassword updates existing user and rejects unknown email", func(t *testing.T) {
		const updatedHash = "hashed-password-2"
		const updatedAt = int64(1700000005000)

		if err := repo.UpdateUserPassword(ctx, input.Email, updatedHash, updatedAt); err != nil {
			t.Fatalf("UpdateUserPassword: %v", err)
		}

		updated, err := repo.GetUserByEmail(ctx, input.Email)
		if err != nil {
			t.Fatalf("GetUserByEmail after update: %v", err)
		}
		if updated == nil {
			t.Fatal("expected user after password update")
		}
		if updated.PasswordHash != updatedHash || updated.UpdatedAt != updatedAt {
			t.Errorf("unexpected updated fields: hash=%q updated_at=%d", updated.PasswordHash, updated.UpdatedAt)
		}

		err = repo.UpdateUserPassword(ctx, "nobody@example.com", updatedHash, updatedAt)
		if !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("expected ErrUserNotFound, got %v", err)
		}
	})
}

func TestRepository_MFA_Integration(t *testing.T) {
	repo, _, mongoStore := newIntegrationRepo(t)
	ctx := t.Context()
	userID := bson.NewObjectID().Hex()
	userObjID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		t.Fatalf("parse user id: %v", err)
	}

	got, err := repo.GetMFAByUserID(ctx, userID)
	if err != nil {
		t.Fatalf("GetMFAByUserID missing: %v", err)
	}
	if got != nil {
		t.Fatalf("expected nil mfa, got %+v", got)
	}

	first := mfa{
		DeviceName:      "Phone 1",
		EncryptedSecret: "enc-secret-1",
		CreatedAt:       1700000001000,
	}
	if err := repo.StoreMFADevice(ctx, userID, first); err != nil {
		t.Fatalf("StoreMFADevice insert: %v", err)
	}

	got, err = repo.GetMFAByUserID(ctx, userID)
	if err != nil {
		t.Fatalf("GetMFAByUserID after insert: %v", err)
	}
	if got == nil || *got != first {
		t.Fatalf("expected mfa %+v, got %+v", first, got)
	}

	replaced := mfa{ // #nosec G101 -- test fixture
		DeviceName:      "Phone 2",
		EncryptedSecret: "enc-secret-2",
		CreatedAt:       1700000002000,
	}
	if err := repo.StoreMFADevice(ctx, userID, replaced); err != nil {
		t.Fatalf("StoreMFADevice replace unverified: %v", err)
	}

	got, err = repo.GetMFAByUserID(ctx, userID)
	if err != nil {
		t.Fatalf("GetMFAByUserID after replace: %v", err)
	}
	if got == nil || *got != replaced {
		t.Fatalf("expected replaced mfa %+v, got %+v", replaced, got)
	}

	deleted, err := repo.DeleteMFA(ctx, userID)
	if err != nil {
		t.Fatalf("DeleteMFA unverified: %v", err)
	}
	if deleted {
		t.Fatal("expected DeleteMFA to return false for unverified device")
	}

	const verifiedAt = int64(1700000003000)
	hashes := []string{"hash-a", "hash-b"}

	ok, err := repo.MarkMFAVerified(ctx, userID, verifiedAt, hashes)
	if err != nil {
		t.Fatalf("MarkMFAVerified first: %v", err)
	}
	if !ok {
		t.Fatal("expected first MarkMFAVerified to return true")
	}

	ok, err = repo.MarkMFAVerified(ctx, userID, verifiedAt+1000, []string{"hash-c"})
	if err != nil {
		t.Fatalf("MarkMFAVerified second: %v", err)
	}
	if ok {
		t.Fatal("expected second MarkMFAVerified to return false")
	}

	got, err = repo.GetMFAByUserID(ctx, userID)
	if err != nil {
		t.Fatalf("GetMFAByUserID verified: %v", err)
	}
	if got == nil || got.VerifiedAt != verifiedAt {
		t.Fatalf("expected verified_at=%d, got %+v", verifiedAt, got)
	}

	var rawDoc struct {
		VerifiedAt    int64    `bson:"verified_at"`
		RecoveryCodes []string `bson:"recovery_codes"`
	}
	if err := mongoStore.Collection(database.MFACollection).FindOne(ctx, bson.M{"user_id": userObjID}).Decode(&rawDoc); err != nil {
		t.Fatalf("read raw mfa doc: %v", err)
	}
	if !reflect.DeepEqual(rawDoc.RecoveryCodes, hashes) {
		t.Fatalf("expected recovery_codes %v, got %v", hashes, rawDoc.RecoveryCodes)
	}

	deleted, err = repo.DeleteMFA(ctx, userID)
	if err != nil {
		t.Fatalf("DeleteMFA verified: %v", err)
	}
	if !deleted {
		t.Fatal("expected DeleteMFA to return true for verified device")
	}

	deleted, err = repo.DeleteMFA(ctx, userID)
	if err != nil {
		t.Fatalf("DeleteMFA second: %v", err)
	}
	if deleted {
		t.Fatal("expected second DeleteMFA to return false")
	}

	if err := repo.StoreMFADevice(ctx, userID, first); err != nil {
		t.Fatalf("StoreMFADevice for recovery test: %v", err)
	}
	ok, err = repo.MarkMFAVerified(ctx, userID, verifiedAt, hashes)
	if err != nil || !ok {
		t.Fatalf("MarkMFAVerified for recovery test: ok=%v err=%v", ok, err)
	}

	deleted, err = repo.DeleteMFAByRecoveryCode(ctx, userID, "wrong-hash")
	if err != nil {
		t.Fatalf("DeleteMFAByRecoveryCode wrong hash: %v", err)
	}
	if deleted {
		t.Fatal("expected wrong recovery code to return false")
	}
	if stillThere, err := repo.GetMFAByUserID(ctx, userID); err != nil || stillThere == nil {
		t.Fatalf("expected mfa doc to remain after wrong recovery code: doc=%+v err=%v", stillThere, err)
	}

	deleted, err = repo.DeleteMFAByRecoveryCode(ctx, userID, "hash-a")
	if err != nil {
		t.Fatalf("DeleteMFAByRecoveryCode matching hash: %v", err)
	}
	if !deleted {
		t.Fatal("expected matching recovery code to delete mfa doc")
	}
	if gone, err := repo.GetMFAByUserID(ctx, userID); err != nil || gone != nil {
		t.Fatalf("expected entire mfa doc deleted, got doc=%+v err=%v", gone, err)
	}

	deleted, err = repo.DeleteMFAByRecoveryCode(ctx, userID, "hash-b")
	if err != nil {
		t.Fatalf("DeleteMFAByRecoveryCode second code after deletion: %v", err)
	}
	if deleted {
		t.Fatal("expected second recovery code to fail after entire doc deletion")
	}
}

// Pin: StoreMFADevice filters on user_id only, so it replaces an already-verified device and
// resets verified_at to 0 and recovery_codes to empty. An MFAInit racing MFAVerify can undo the
// verification; the service's ErrMFAAlreadyEnabled check is the only guard today. Once the
// repository filter gains verified_at: 0, invert these assertions.
func TestRepository_StoreMFADeviceOverwritesVerifiedDevice_Integration(t *testing.T) {
	repo, _, mongoStore := newIntegrationRepo(t)
	ctx := t.Context()

	userObjID := bson.NewObjectID()
	userID := userObjID.Hex()

	if err := repo.StoreMFADevice(ctx, userID, mfa{ // #nosec G101 -- test fixture
		DeviceName:      "Phone 1",
		EncryptedSecret: "enc-secret-1",
		CreatedAt:       1700000001000,
	}); err != nil {
		t.Fatalf("StoreMFADevice insert: %v", err)
	}

	hashes := []string{"hash-a", "hash-b"}
	ok, err := repo.MarkMFAVerified(ctx, userID, 1700000003000, hashes)
	if err != nil || !ok {
		t.Fatalf("MarkMFAVerified: ok=%v err=%v", ok, err)
	}

	overwritten := mfa{ // #nosec G101 -- test fixture
		DeviceName:      "Phone Overwrite",
		EncryptedSecret: "enc-secret-3",
		CreatedAt:       1700000004000,
	}
	if err := repo.StoreMFADevice(ctx, userID, overwritten); err != nil {
		t.Fatalf("StoreMFADevice overwrite verified: %v", err)
	}

	got, err := repo.GetMFAByUserID(ctx, userID)
	if err != nil {
		t.Fatalf("GetMFAByUserID after overwrite: %v", err)
	}
	if got == nil || *got != overwritten || got.VerifiedAt != 0 {
		t.Fatalf("expected pinned overwrite behavior %+v with verified_at=0, got %+v", overwritten, got)
	}

	var rawDoc struct {
		VerifiedAt    int64    `bson:"verified_at"`
		RecoveryCodes []string `bson:"recovery_codes"`
	}
	if err := mongoStore.Collection(database.MFACollection).FindOne(ctx, bson.M{"user_id": userObjID}).Decode(&rawDoc); err != nil {
		t.Fatalf("read raw mfa doc after overwrite: %v", err)
	}
	if rawDoc.VerifiedAt != 0 || len(rawDoc.RecoveryCodes) != 0 {
		t.Fatalf("expected pinned overwrite to reset verified_at=0 and clear recovery_codes, got %+v", rawDoc)
	}
}

func TestRepository_Sessions_Integration(t *testing.T) {
	repo, redisStore, _ := newIntegrationRepo(t)
	ctx := t.Context()

	userID := bson.NewObjectID().Hex()
	otherUserID := bson.NewObjectID().Hex()
	const now = int64(1700000100000)

	missing, err := repo.GetSessionByID(ctx, repo.NewSessionID())
	if err != nil {
		t.Fatalf("GetSessionByID missing: %v", err)
	}
	if missing != nil {
		t.Fatalf("expected nil session, got %+v", missing)
	}

	s1 := session{
		ID:           repo.NewSessionID(),
		UserID:       userID,
		UserAgent:    "Firefox on Linux",
		IP:           "203.0.113.1",
		Geolocation:  "London, United Kingdom",
		AbsExpiry:    now + 3600_000,
		CreatedAt:    now - 5000,
		LastActiveAt: now - 4000,
	}
	if err := repo.CreateSession(ctx, s1); err != nil {
		t.Fatalf("CreateSession s1: %v", err)
	}

	got, err := repo.GetSessionByID(ctx, s1.ID)
	if err != nil {
		t.Fatalf("GetSessionByID s1: %v", err)
	}
	if got == nil || *got != s1 {
		t.Fatalf("GetSessionByID mismatch: got %+v, want %+v", got, s1)
	}

	const newLastActive = now - 1000
	if err := repo.UpdateSessionLastActiveAt(ctx, s1.ID, newLastActive); err != nil {
		t.Fatalf("UpdateSessionLastActiveAt: %v", err)
	}
	got, err = repo.GetSessionByID(ctx, s1.ID)
	if err != nil {
		t.Fatalf("GetSessionByID after UpdateSessionLastActiveAt: %v", err)
	}
	if got == nil || got.LastActiveAt != newLastActive {
		t.Fatalf("expected last_active_at=%d, got %+v", newLastActive, got)
	}

	t.Run("RevokeSession preserves first reason and blocks in redis", func(t *testing.T) {
		firstRevokeAt := now - 500
		if err := repo.RevokeSession(ctx, s1.ID, firstRevokeAt, sessionRevokedReasonLogout); err != nil {
			t.Fatalf("RevokeSession first: %v", err)
		}
		if err := repo.RevokeSession(ctx, s1.ID, now, sessionRevokedReasonReuseDetected); err != nil {
			t.Fatalf("RevokeSession second: %v", err)
		}

		got, err := repo.GetSessionByID(ctx, s1.ID)
		if err != nil {
			t.Fatalf("GetSessionByID after revoke: %v", err)
		}
		if got == nil || got.RevokedAt == nil || got.RevokedReason == nil {
			t.Fatalf("expected revoked fields to be set, got %+v", got)
		}
		if *got.RevokedAt != firstRevokeAt || *got.RevokedReason != sessionRevokedReasonLogout {
			t.Errorf("expected first revocation (%d, %q), got (%d, %q)", firstRevokeAt, sessionRevokedReasonLogout, *got.RevokedAt, *got.RevokedReason)
		}
		assertSessionBlocked(t, redisStore, s1.ID)
	})

	t.Run("RevokeUserSession enforces ownership", func(t *testing.T) {
		owned := session{
			ID:           repo.NewSessionID(),
			UserID:       userID,
			UserAgent:    "Chrome on Linux",
			IP:           "203.0.113.2",
			AbsExpiry:    now + 3600_000,
			CreatedAt:    now - 3000,
			LastActiveAt: now - 3000,
		}
		if err := repo.CreateSession(ctx, owned); err != nil {
			t.Fatalf("CreateSession owned: %v", err)
		}

		revoked, err := repo.RevokeUserSession(ctx, otherUserID, owned.ID, now, sessionRevokedReasonUserRevoked)
		if err != nil {
			t.Fatalf("RevokeUserSession wrong owner: %v", err)
		}
		if revoked {
			t.Fatal("expected wrong owner revocation to return false")
		}
		assertSessionNotBlocked(t, redisStore, owned.ID)

		revoked, err = repo.RevokeUserSession(ctx, userID, owned.ID, now, sessionRevokedReasonUserRevoked)
		if err != nil {
			t.Fatalf("RevokeUserSession owner: %v", err)
		}
		if !revoked {
			t.Fatal("expected owner revocation to return true")
		}
		assertSessionBlocked(t, redisStore, owned.ID)

		revoked, err = repo.RevokeUserSession(ctx, userID, owned.ID, now+1000, sessionRevokedReasonLogout)
		if err != nil {
			t.Fatalf("RevokeUserSession already revoked: %v", err)
		}
		if revoked {
			t.Fatal("expected revoking an already-revoked session to return false")
		}
	})

	t.Run("ListActiveSessions and ListPreviousSessions sort, filter, paginate, and cap", func(t *testing.T) {
		listUserID := bson.NewObjectID().Hex()
		otherID := bson.NewObjectID().Hex()

		// Create two sessions sharing the exact same last_active_at to assert _id desc tie-break.
		idA := repo.NewSessionID()
		idB := repo.NewSessionID()
		highTieID, lowTieID := idA, idB
		if idB > idA {
			highTieID, lowTieID = idB, idA
		}

		seed := []session{
			{ID: repo.NewSessionID(), UserID: listUserID, AbsExpiry: now + 10_000, CreatedAt: now - 10, LastActiveAt: now + 300}, // active #1 (newest)
			{ID: highTieID, UserID: listUserID, AbsExpiry: now + 10_000, CreatedAt: now - 10, LastActiveAt: now + 200},           // active #2 (tie, higher _id)
			{ID: lowTieID, UserID: listUserID, AbsExpiry: now + 10_000, CreatedAt: now - 10, LastActiveAt: now + 200},            // active #3 (tie, lower _id)
			{ID: repo.NewSessionID(), UserID: listUserID, AbsExpiry: now + 10_000, CreatedAt: now - 10, LastActiveAt: now + 100}, // active #4 (oldest)
			{ID: repo.NewSessionID(), UserID: listUserID, AbsExpiry: now, CreatedAt: now - 10, LastActiveAt: now + 500},          // expired (abs_expiry == now)
			{ID: repo.NewSessionID(), UserID: listUserID, AbsExpiry: now - 1000, CreatedAt: now - 10, LastActiveAt: now + 450},   // expired
			{ID: repo.NewSessionID(), UserID: listUserID, AbsExpiry: now + 10_000, CreatedAt: now - 10, LastActiveAt: now + 400}, // will revoke
			{ID: repo.NewSessionID(), UserID: listUserID, AbsExpiry: now - 2000, CreatedAt: now - 10, LastActiveAt: now + 350},   // expired #4 (capped out)
			{ID: repo.NewSessionID(), UserID: otherID, AbsExpiry: now + 10_000, CreatedAt: now - 10, LastActiveAt: now + 999},    // different user
		}
		for _, s := range seed {
			if err := repo.CreateSession(ctx, s); err != nil {
				t.Fatalf("CreateSession seed %s: %v", s.ID, err)
			}
		}
		revokedID := seed[6].ID
		if err := repo.RevokeSession(ctx, revokedID, now, sessionRevokedReasonLogout); err != nil {
			t.Fatalf("RevokeSession seed: %v", err)
		}

		page1, total, err := repo.ListActiveSessions(ctx, listUserID, now, 0, 2)
		if err != nil {
			t.Fatalf("ListActiveSessions page 1: %v", err)
		}
		if total != 4 {
			t.Fatalf("expected total=4 active sessions, got %d", total)
		}
		wantPage1 := []string{seed[0].ID, highTieID}
		gotPage1 := []string{page1[0].ID, page1[1].ID}
		if !reflect.DeepEqual(gotPage1, wantPage1) {
			t.Fatalf("page 1 mismatch: got %v, want %v", gotPage1, wantPage1)
		}

		page2, total2, err := repo.ListActiveSessions(ctx, listUserID, now, 2, 2)
		if err != nil {
			t.Fatalf("ListActiveSessions page 2: %v", err)
		}
		if total2 != 4 {
			t.Fatalf("expected total=4 on page 2, got %d", total2)
		}
		wantPage2 := []string{lowTieID, seed[3].ID}
		gotPage2 := []string{page2[0].ID, page2[1].ID}
		if !reflect.DeepEqual(gotPage2, wantPage2) {
			t.Fatalf("page 2 mismatch: got %v, want %v", gotPage2, wantPage2)
		}

		previous, err := repo.ListPreviousSessions(ctx, listUserID, now, 3)
		if err != nil {
			t.Fatalf("ListPreviousSessions: %v", err)
		}
		wantPrevious := []string{seed[4].ID, seed[5].ID, revokedID}
		gotPrevious := make([]string, 0, len(previous))
		for _, s := range previous {
			gotPrevious = append(gotPrevious, s.ID)
		}
		if !reflect.DeepEqual(gotPrevious, wantPrevious) {
			t.Fatalf("ListPreviousSessions mismatch: got %v, want %v", gotPrevious, wantPrevious)
		}
	})

	t.Run("RevokeOtherUserSessions and RevokeUserSessions", func(t *testing.T) {
		bulkUserID := bson.NewObjectID().Hex()
		foreignUserID := bson.NewObjectID().Hex()

		keep := session{ID: repo.NewSessionID(), UserID: bulkUserID, AbsExpiry: now + 10_000, CreatedAt: now, LastActiveAt: now}
		other1 := session{ID: repo.NewSessionID(), UserID: bulkUserID, AbsExpiry: now + 10_000, CreatedAt: now, LastActiveAt: now}
		other2 := session{ID: repo.NewSessionID(), UserID: bulkUserID, AbsExpiry: now + 10_000, CreatedAt: now, LastActiveAt: now}
		foreign := session{ID: repo.NewSessionID(), UserID: foreignUserID, AbsExpiry: now + 10_000, CreatedAt: now, LastActiveAt: now}

		for _, s := range []session{keep, other1, other2, foreign} {
			if err := repo.CreateSession(ctx, s); err != nil {
				t.Fatalf("CreateSession %s: %v", s.ID, err)
			}
		}

		count, err := repo.RevokeOtherUserSessions(ctx, bulkUserID, keep.ID, now, sessionRevokedReasonUserRevoked)
		if err != nil {
			t.Fatalf("RevokeOtherUserSessions: %v", err)
		}
		if count != 2 {
			t.Fatalf("expected 2 other sessions revoked, got %d", count)
		}
		assertSessionNotBlocked(t, redisStore, keep.ID)
		assertSessionBlocked(t, redisStore, other1.ID)
		assertSessionBlocked(t, redisStore, other2.ID)
		assertSessionNotBlocked(t, redisStore, foreign.ID)

		// No other live sessions remain.
		count, err = repo.RevokeOtherUserSessions(ctx, bulkUserID, keep.ID, now, sessionRevokedReasonUserRevoked)
		if err != nil {
			t.Fatalf("RevokeOtherUserSessions second: %v", err)
		}
		if count != 0 {
			t.Fatalf("expected 0 sessions revoked on second call, got %d", count)
		}

		count, err = repo.RevokeUserSessions(ctx, bulkUserID, now+1000, sessionRevokedReasonPasswordChange)
		if err != nil {
			t.Fatalf("RevokeUserSessions: %v", err)
		}
		if count != 1 {
			t.Fatalf("expected 1 remaining session revoked, got %d", count)
		}
		assertSessionBlocked(t, redisStore, keep.ID)
		assertSessionNotBlocked(t, redisStore, foreign.ID)
	})
}

func TestRepository_RefreshTokens_Integration(t *testing.T) {
	repo, _, mongoStore := newIntegrationRepo(t)
	ctx := t.Context()

	missing, err := repo.GetRefreshTokenByHash(ctx, "missing-hash")
	if err != nil {
		t.Fatalf("GetRefreshTokenByHash missing: %v", err)
	}
	if missing != nil {
		t.Fatalf("expected nil refresh token, got %+v", missing)
	}

	token := refreshToken{
		ID:        repo.NewRefreshTokenID(),
		SessionID: repo.NewSessionID(),
		TokenHash: "sha256-token-hash-1", // #nosec G101 -- test fixture
		CreatedAt: 1700000000000,
		ExpiresAt: 1700000600000,
	}
	if err := repo.CreateRefreshToken(ctx, token); err != nil {
		t.Fatalf("CreateRefreshToken: %v", err)
	}

	got, err := repo.GetRefreshTokenByHash(ctx, token.TokenHash)
	if err != nil {
		t.Fatalf("GetRefreshTokenByHash: %v", err)
	}
	if got == nil || *got != token {
		t.Fatalf("GetRefreshTokenByHash mismatch: got %+v, want %+v", got, token)
	}

	const usedAt = int64(1700000010000)
	marked, err := repo.MarkRefreshTokenUsed(ctx, token.TokenHash, usedAt)
	if err != nil {
		t.Fatalf("MarkRefreshTokenUsed first: %v", err)
	}
	if !marked {
		t.Fatal("expected first MarkRefreshTokenUsed to return true")
	}

	marked, err = repo.MarkRefreshTokenUsed(ctx, token.TokenHash, usedAt+5000)
	if err != nil {
		t.Fatalf("MarkRefreshTokenUsed second: %v", err)
	}
	if marked {
		t.Fatal("expected second MarkRefreshTokenUsed to return false")
	}

	got, err = repo.GetRefreshTokenByHash(ctx, token.TokenHash)
	if err != nil {
		t.Fatalf("GetRefreshTokenByHash after use: %v", err)
	}
	if got == nil || got.UsedAt == nil || *got.UsedAt != usedAt {
		t.Fatalf("expected used_at=%d to be preserved, got %+v", usedAt, got)
	}

	replacedBy := repo.NewRefreshTokenID()
	if err := repo.MarkRefreshTokenReplaced(ctx, token.TokenHash, replacedBy); err != nil {
		t.Fatalf("MarkRefreshTokenReplaced: %v", err)
	}

	var doc struct {
		ReplacedBy *bson.ObjectID `bson:"replaced_by"`
	}
	if err := mongoStore.Collection(database.RefreshTokensCollection).FindOne(ctx, bson.M{"token_hash": token.TokenHash}).Decode(&doc); err != nil {
		t.Fatalf("read raw refresh token doc: %v", err)
	}
	if doc.ReplacedBy == nil || doc.ReplacedBy.Hex() != replacedBy {
		t.Fatalf("expected replaced_by=%q, got %v", replacedBy, doc.ReplacedBy)
	}
}

func TestRepository_RedisFlows_Integration(t *testing.T) {
	repo, redisStore, _ := newIntegrationRepo(t)
	ctx := t.Context()

	t.Run("signup CID lifecycle", func(t *testing.T) {
		const cid = "cid-integration-1"
		record := signUpCID{Email: "signup@example.com", IP: "203.0.113.10", UA: "Firefox on Linux"}

		if got, err := repo.GetSignUpCID(ctx, cid); err != nil || got != nil {
			t.Fatalf("expected missing signup cid nil, got %+v err=%v", got, err)
		}
		if err := repo.StoreSignUpCID(ctx, cid, record, accountVerificationTTL); err != nil {
			t.Fatalf("StoreSignUpCID: %v", err)
		}
		assertRedisTTLInRange(t, redisStore, nonVerifiedCIDKeyPrefix+cid, accountVerificationTTL, 10*time.Second)

		got, err := repo.GetSignUpCID(ctx, cid)
		if err != nil || got == nil || *got != record {
			t.Fatalf("GetSignUpCID: got %+v err=%v, want %+v", got, err, record)
		}

		if err := repo.MarkSignUpCIDVerified(ctx, cid, record, accountCreationTTL); err != nil {
			t.Fatalf("MarkSignUpCIDVerified: %v", err)
		}
		if old, err := repo.GetSignUpCID(ctx, cid); err != nil || old != nil {
			t.Fatalf("expected non-verified cid removed, got %+v err=%v", old, err)
		}
		assertRedisTTLInRange(t, redisStore, verifiedCIDKeyPrefix+cid, accountCreationTTL, 10*time.Second)

		gotVerified, err := repo.GetVerifiedSignUpCID(ctx, cid)
		if err != nil || gotVerified == nil || *gotVerified != record {
			t.Fatalf("GetVerifiedSignUpCID: got %+v err=%v, want %+v", gotVerified, err, record)
		}

		if err := repo.DeleteVerifiedSignUpCID(ctx, cid); err != nil {
			t.Fatalf("DeleteVerifiedSignUpCID: %v", err)
		}
		if gone, err := repo.GetVerifiedSignUpCID(ctx, cid); err != nil || gone != nil {
			t.Fatalf("expected verified cid deleted, got %+v err=%v", gone, err)
		}
		if err := repo.DeleteVerifiedSignUpCID(ctx, cid); err != nil {
			t.Fatalf("expected idempotent DeleteVerifiedSignUpCID, got %v", err)
		}
	})

	t.Run("reset RID lifecycle", func(t *testing.T) {
		const rid = "rid-integration-1"
		record := resetRID{Email: "reset@example.com", IP: "203.0.113.11", UA: "Chrome on Linux"}

		if got, err := repo.GetResetRID(ctx, rid); err != nil || got != nil {
			t.Fatalf("expected missing reset rid nil, got %+v err=%v", got, err)
		}
		if err := repo.StoreResetRID(ctx, rid, record, passwordResetVerificationTTL); err != nil {
			t.Fatalf("StoreResetRID: %v", err)
		}
		assertRedisTTLInRange(t, redisStore, nonVerifiedRIDKeyPrefix+rid, passwordResetVerificationTTL, 10*time.Second)

		got, err := repo.GetResetRID(ctx, rid)
		if err != nil || got == nil || *got != record {
			t.Fatalf("GetResetRID: got %+v err=%v, want %+v", got, err, record)
		}

		if err := repo.MarkResetRIDVerified(ctx, rid, record, passwordResetCompletionTTL); err != nil {
			t.Fatalf("MarkResetRIDVerified: %v", err)
		}
		if old, err := repo.GetResetRID(ctx, rid); err != nil || old != nil {
			t.Fatalf("expected non-verified rid removed, got %+v err=%v", old, err)
		}
		assertRedisTTLInRange(t, redisStore, verifiedRIDKeyPrefix+rid, passwordResetCompletionTTL, 10*time.Second)

		gotVerified, err := repo.GetVerifiedResetRID(ctx, rid)
		if err != nil || gotVerified == nil || *gotVerified != record {
			t.Fatalf("GetVerifiedResetRID: got %+v err=%v, want %+v", gotVerified, err, record)
		}

		if err := repo.DeleteVerifiedResetRID(ctx, rid); err != nil {
			t.Fatalf("DeleteVerifiedResetRID: %v", err)
		}
		if gone, err := repo.GetVerifiedResetRID(ctx, rid); err != nil || gone != nil {
			t.Fatalf("expected verified rid deleted, got %+v err=%v", gone, err)
		}
		if err := repo.DeleteVerifiedResetRID(ctx, rid); err != nil {
			t.Fatalf("expected idempotent DeleteVerifiedResetRID, got %v", err)
		}
	})

	t.Run("SetPasswordResetEmailCooldown", func(t *testing.T) {
		const email = "cooldown@example.com"

		allowed, err := repo.SetPasswordResetEmailCooldown(ctx, email, passwordResetEmailCooldown)
		if err != nil {
			t.Fatalf("first SetPasswordResetEmailCooldown: %v", err)
		}
		if !allowed {
			t.Fatal("expected first cooldown call to return true")
		}
		assertRedisTTLInRange(t, redisStore, passwordResetEmailCooldownKeyPrefix+email, passwordResetEmailCooldown, 10*time.Second)

		allowed, err = repo.SetPasswordResetEmailCooldown(ctx, email, passwordResetEmailCooldown)
		if err != nil {
			t.Fatalf("second SetPasswordResetEmailCooldown: %v", err)
		}
		if allowed {
			t.Fatal("expected second cooldown call to return false")
		}
	})

	t.Run("blockSessions writes 15m TTL keys", func(t *testing.T) {
		if err := repo.blockSessions(ctx); err != nil {
			t.Fatalf("empty blockSessions: %v", err)
		}

		ids := []string{repo.NewSessionID(), repo.NewSessionID()}
		if err := repo.blockSessions(ctx, ids...); err != nil {
			t.Fatalf("blockSessions: %v", err)
		}
		for _, id := range ids {
			assertSessionBlocked(t, redisStore, id)
		}
	})
}

func TestRepository_Concurrency_Integration(t *testing.T) {
	repo, _, _ := newIntegrationRepo(t)
	ctx := t.Context()
	const workers = 16

	t.Run("parallel MarkRefreshTokenUsed allows exactly one winner", func(t *testing.T) {
		token := refreshToken{
			ID:        repo.NewRefreshTokenID(),
			SessionID: repo.NewSessionID(),
			TokenHash: "race-refresh-hash-" + testutil.RandomHex(t, 8), // #nosec G101 -- test fixture
			CreatedAt: 1700000000000,
			ExpiresAt: 1700000600000,
		}
		if err := repo.CreateRefreshToken(ctx, token); err != nil {
			t.Fatalf("CreateRefreshToken: %v", err)
		}

		var wins atomic.Int32
		errCh := make(chan error, workers)
		start := make(chan struct{})
		var wg sync.WaitGroup

		for i := range workers {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				<-start
				won, err := repo.MarkRefreshTokenUsed(ctx, token.TokenHash, 1700000010000+int64(idx))
				if err != nil {
					errCh <- err
					return
				}
				if won {
					wins.Add(1)
				}
			}(i)
		}

		close(start)
		wg.Wait()
		close(errCh)

		for err := range errCh {
			t.Errorf("unexpected MarkRefreshTokenUsed error: %v", err)
		}
		if got := wins.Load(); got != 1 {
			t.Fatalf("expected exactly 1 winner, got %d", got)
		}
	})

	t.Run("parallel CreateUser with same email allows exactly one winner", func(t *testing.T) {
		const email = "race@example.com"
		var wins atomic.Int32
		var dupes atomic.Int32
		errCh := make(chan error, workers)
		start := make(chan struct{})
		var wg sync.WaitGroup

		for i := range workers {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				<-start
				err := repo.CreateUser(ctx, user{
					FirstName:    "Race",
					LastName:     "User",
					Email:        email,
					Username:     "race_user_" + testutil.RandomHex(t, 4),
					PasswordHash: "hash",
					CreatedAt:    1700000000000 + int64(idx),
					UpdatedAt:    1700000000000 + int64(idx),
				})
				switch {
				case err == nil:
					wins.Add(1)
				case errors.Is(err, errDuplicateUser):
					dupes.Add(1)
				default:
					errCh <- err
				}
			}(i)
		}

		close(start)
		wg.Wait()
		close(errCh)

		for err := range errCh {
			t.Errorf("unexpected CreateUser error: %v", err)
		}
		if got := wins.Load(); got != 1 {
			t.Fatalf("expected exactly 1 CreateUser winner, got %d", got)
		}
		if got := dupes.Load(); got != workers-1 {
			t.Fatalf("expected %d duplicate errors, got %d", workers-1, got)
		}
	})
}

func performAuthJSON(t *testing.T, router *gin.Engine, method, target string, body any, bearer string) *httptest.ResponseRecorder {
	t.Helper()

	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode request body: %v", err)
		}
	}

	req := httptest.NewRequestWithContext(t.Context(), method, target, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) Firefox/120.0")
	req.RemoteAddr = "203.0.113.42:12345"
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestRegister_HTTPWiring_Integration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	redisStore := testutil.NewRedis(t)
	mongoStore := testutil.NewMongo(t)
	s3Store := testutil.NewS3(t)
	q := &recordingQueue{}

	const (
		frontendURL        = "http://localhost:3001"
		accessTokenSecret  = "test-access-token-secret-must-be-long-enough" // #nosec G101 -- test fixture
		mfaEncryptionKey   = "test-mfa-encryption-key-must-be-long-enough"  // #nosec G101 -- test fixture
		emailSignOutSecret = "test-email-signout-secret-must-be-long"       // #nosec G101 -- test fixture
		userEmail          = "wired@example.com"
		username           = "wireduser"
		userPass           = "StrongPass1!" // #nosec G101 -- test fixture
	)

	router := gin.New()
	router.Use(middleware.RequestIP(), middleware.RequestUserAgent())
	authGuard := middleware.AuthGuard(middleware.AuthGuardConfig{
		AccessTokenSecret: accessTokenSecret,
		Client:            redisStore.Client(),
	})

	Register(router, authGuard, frontendURL, accessTokenSecret, mfaEncryptionKey, emailSignOutSecret, false, redisStore, mongoStore, s3Store, q)

	// 1. Initiate signup -> queues verification email containing cid and attaches Redis rate-limit header.
	initRec := performAuthJSON(t, router, http.MethodPost, "/api/v1/auth/signup/init", map[string]string{
		"email": userEmail,
	}, "")
	if initRec.Code != http.StatusOK {
		t.Fatalf("signup/init: expected 200, got %d (%s)", initRec.Code, initRec.Body.String())
	}
	if initRec.Header().Get("X-RateLimit-Limit") == "" {
		t.Error("expected X-RateLimit-Limit header from real Redis rate limiter")
	}

	msgs := q.items()
	if len(msgs) != 1 {
		t.Fatalf("expected 1 queued verification email, got %d", len(msgs))
	}
	cid := testutil.ExtractQueryParam(t, msgs[0].HTMLBody, "cid")

	// 2. Verify signup CID.
	verifyRec := performAuthJSON(t, router, http.MethodPost, "/api/v1/auth/signup/verify", map[string]string{
		"cid": cid,
	}, "")
	if verifyRec.Code != http.StatusOK {
		t.Fatalf("signup/verify: expected 200, got %d (%s)", verifyRec.Code, verifyRec.Body.String())
	}

	// 3. Username availability before creation -> true.
	availRec := performAuthJSON(t, router, http.MethodGet, "/api/v1/auth/signup/username-availability?username="+username, nil, "")
	if availRec.Code != http.StatusOK {
		t.Fatalf("username-availability before create: expected 200, got %d (%s)", availRec.Code, availRec.Body.String())
	}
	var availEnv struct {
		Metadata UsernameAvailabilityResponse `json:"metadata"`
	}
	if err := json.Unmarshal(availRec.Body.Bytes(), &availEnv); err != nil {
		t.Fatalf("decode availability response: %v", err)
	}
	if !availEnv.Metadata.Available {
		t.Fatalf("expected username %q to be available before create", username)
	}

	// 4. Create account.
	createRec := performAuthJSON(t, router, http.MethodPost, "/api/v1/auth/signup/create", map[string]string{
		"first_name": "Wired",
		"last_name":  "User",
		"username":   username,
		"cid":        cid,
		"password":   userPass,
	}, "")
	if createRec.Code != http.StatusCreated {
		t.Fatalf("signup/create: expected 201, got %d (%s)", createRec.Code, createRec.Body.String())
	}

	// 5. Username availability after creation -> false.
	availAfterRec := performAuthJSON(t, router, http.MethodGet, "/api/v1/auth/signup/username-availability?username="+username, nil, "")
	if availAfterRec.Code != http.StatusOK {
		t.Fatalf("username-availability after create: expected 200, got %d (%s)", availAfterRec.Code, availAfterRec.Body.String())
	}
	if err := json.Unmarshal(availAfterRec.Body.Bytes(), &availEnv); err != nil {
		t.Fatalf("decode availability after response: %v", err)
	}
	if availEnv.Metadata.Available {
		t.Fatalf("expected username %q to be taken after create", username)
	}

	// 6. Sign in -> returns access token and refresh cookie.
	signInRec := performAuthJSON(t, router, http.MethodPost, "/api/v1/auth/signin/common", map[string]string{
		"email":    userEmail,
		"password": userPass,
	}, "")
	if signInRec.Code != http.StatusOK {
		t.Fatalf("signin/common: expected 200, got %d (%s)", signInRec.Code, signInRec.Body.String())
	}
	var signInEnv struct {
		Metadata SignInResponse `json:"metadata"`
	}
	if err := json.Unmarshal(signInRec.Body.Bytes(), &signInEnv); err != nil {
		t.Fatalf("decode sign-in response: %v", err)
	}
	if signInEnv.Metadata.Flow != signInFlowAccessGranted || signInEnv.Metadata.AccessToken == "" {
		t.Fatalf("unexpected sign-in metadata: %+v", signInEnv.Metadata)
	}
	signInRes := signInRec.Result()
	signInCookies := signInRes.Cookies()
	_ = signInRes.Body.Close()
	if len(signInCookies) == 0 {
		t.Fatal("expected refresh token cookie on sign-in")
	}
	accessToken := signInEnv.Metadata.AccessToken

	// 7. Authenticated GET /sessions returns 1 active session.
	sessionsRec := performAuthJSON(t, router, http.MethodGet, "/api/v1/auth/sessions", nil, accessToken)
	if sessionsRec.Code != http.StatusOK {
		t.Fatalf("GET /sessions: expected 200, got %d (%s)", sessionsRec.Code, sessionsRec.Body.String())
	}
	var sessionsEnv struct {
		Metadata GetSessionsResponse `json:"metadata"`
	}
	if err := json.Unmarshal(sessionsRec.Body.Bytes(), &sessionsEnv); err != nil {
		t.Fatalf("decode sessions response: %v", err)
	}
	if len(sessionsEnv.Metadata.ActiveSessions) != 1 {
		t.Fatalf("expected 1 active session, got %d", len(sessionsEnv.Metadata.ActiveSessions))
	}

	// 8. Sign out blocks session in Redis immediately.
	signOutRec := performAuthJSON(t, router, http.MethodPost, "/api/v1/auth/signout/me", nil, accessToken)
	if signOutRec.Code != http.StatusOK {
		t.Fatalf("signout/me: expected 200, got %d (%s)", signOutRec.Code, signOutRec.Body.String())
	}

	// 9. Same access token is immediately rejected by AuthGuard via Redis block key.
	blockedRec := performAuthJSON(t, router, http.MethodGet, "/api/v1/auth/sessions", nil, accessToken)
	if blockedRec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /sessions after signout: expected 401, got %d (%s)", blockedRec.Code, blockedRec.Body.String())
	}
}
