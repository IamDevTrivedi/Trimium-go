package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/crypto"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/pagination"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/tasks"
)

const (
	testFrontendURL    = "https://app.example.com/"
	testAccessSecret   = "access-token-secret-at-least-32-chars"
	testMFAEncKey      = "mfa-encryption-key-at-least-32-chars"
	testSignOutSecret  = "email-signout-secret-at-least-32-ch" // #nosec G101 -- test fixture
	testRefreshTokenID = "65f1c2a3b4d5e6f7a8b9c0d3"            // #nosec G101 -- test fixture
	testDeviceName     = "Pixel 9"
)

var (
	hashOnce    sync.Once
	cachedPass  string
	cachedPanic error
)

func cachedPasswordHash(t *testing.T) string {
	t.Helper()

	hashOnce.Do(func() {
		var err error
		cachedPass, err = crypto.HashPassword(testPass)
		if err != nil {
			cachedPanic = err
		}
	})
	if cachedPanic != nil {
		t.Fatalf("hash test password: %v", cachedPanic)
	}
	return cachedPass
}

type mockQueue struct {
	emails  []tasks.EmailPayload
	sendErr error
}

func (m *mockQueue) SendEmail(_ context.Context, payload tasks.EmailPayload) error {
	m.emails = append(m.emails, payload)
	return m.sendErr
}

type mockRepository struct {
	t                             *testing.T
	getUserByEmail                func(context.Context, string) (*user, error)
	getUserByID                   func(context.Context, string) (*user, error)
	storeSignUpCID                func(context.Context, string, signUpCID, time.Duration) error
	getSignUpCID                  func(context.Context, string) (*signUpCID, error)
	markSignUpCIDVerified         func(context.Context, string, signUpCID, time.Duration) error
	getVerifiedSignUpCID          func(context.Context, string) (*signUpCID, error)
	deleteVerifiedSignUpCID       func(context.Context, string) error
	usernameExists                func(context.Context, string) (bool, error)
	createUser                    func(context.Context, user) error
	getMFAByUserID                func(context.Context, string) (*mfa, error)
	storeMFADevice                func(context.Context, string, mfa) error
	markMFAVerified               func(context.Context, string, int64, []string) (bool, error)
	deleteMFA                     func(context.Context, string) (bool, error)
	deleteMFAByRecoveryCode       func(context.Context, string, string) (bool, error)
	getRefreshTokenByHash         func(context.Context, string) (*refreshToken, error)
	getSessionByID                func(context.Context, string) (*session, error)
	newSessionID                  func() string
	newRefreshTokenID             func() string
	createRefreshToken            func(context.Context, refreshToken) error
	createSession                 func(context.Context, session) error
	markRefreshTokenUsed          func(context.Context, string, int64) (bool, error)
	markRefreshTokenReplaced      func(context.Context, string, string) error
	revokeSession                 func(context.Context, string, int64, string) error
	revokeUserSession             func(context.Context, string, string, int64, string) (bool, error)
	revokeOtherUserSessions       func(context.Context, string, string, int64, string) (int64, error)
	revokeUserSessions            func(context.Context, string, int64, string) (int64, error)
	revokeExcessUserSessions      func(context.Context, string, int, int64, string) (int64, error)
	updateSessionLastActiveAt     func(context.Context, string, int64) error
	listActiveSessions            func(context.Context, string, int64, int, int) ([]session, int64, error)
	listPreviousSessions          func(context.Context, string, int64, int) ([]session, error)
	updateUserPassword            func(context.Context, string, string, int64) error
	storeResetRID                 func(context.Context, string, resetRID, time.Duration) error
	getResetRID                   func(context.Context, string) (*resetRID, error)
	markResetRIDVerified          func(context.Context, string, resetRID, time.Duration) error
	getVerifiedResetRID           func(context.Context, string) (*resetRID, error)
	deleteVerifiedResetRID        func(context.Context, string) error
	setPasswordResetEmailCooldown func(context.Context, string, time.Duration) (bool, error)
}

func (m *mockRepository) GetUserByEmail(ctx context.Context, email string) (*user, error) {
	if m.getUserByEmail == nil {
		m.t.Fatalf("unexpected call to GetUserByEmail")
	}
	return m.getUserByEmail(ctx, email)
}

func (m *mockRepository) GetUserByID(ctx context.Context, id string) (*user, error) {
	if m.getUserByID == nil {
		m.t.Fatalf("unexpected call to GetUserByID")
	}
	return m.getUserByID(ctx, id)
}

func (m *mockRepository) StoreSignUpCID(ctx context.Context, cid string, record signUpCID, ttl time.Duration) error {
	if m.storeSignUpCID == nil {
		m.t.Fatalf("unexpected call to StoreSignUpCID")
	}
	return m.storeSignUpCID(ctx, cid, record, ttl)
}

func (m *mockRepository) GetSignUpCID(ctx context.Context, cid string) (*signUpCID, error) {
	if m.getSignUpCID == nil {
		m.t.Fatalf("unexpected call to GetSignUpCID")
	}
	return m.getSignUpCID(ctx, cid)
}

func (m *mockRepository) MarkSignUpCIDVerified(ctx context.Context, cid string, record signUpCID, ttl time.Duration) error {
	if m.markSignUpCIDVerified == nil {
		m.t.Fatalf("unexpected call to MarkSignUpCIDVerified")
	}
	return m.markSignUpCIDVerified(ctx, cid, record, ttl)
}

func (m *mockRepository) GetVerifiedSignUpCID(ctx context.Context, cid string) (*signUpCID, error) {
	if m.getVerifiedSignUpCID == nil {
		m.t.Fatalf("unexpected call to GetVerifiedSignUpCID")
	}
	return m.getVerifiedSignUpCID(ctx, cid)
}

func (m *mockRepository) DeleteVerifiedSignUpCID(ctx context.Context, cid string) error {
	if m.deleteVerifiedSignUpCID == nil {
		m.t.Fatalf("unexpected call to DeleteVerifiedSignUpCID")
	}
	return m.deleteVerifiedSignUpCID(ctx, cid)
}

func (m *mockRepository) UsernameExists(ctx context.Context, username string) (bool, error) {
	if m.usernameExists == nil {
		m.t.Fatalf("unexpected call to UsernameExists")
	}
	return m.usernameExists(ctx, username)
}

func (m *mockRepository) CreateUser(ctx context.Context, u user) error {
	if m.createUser == nil {
		m.t.Fatalf("unexpected call to CreateUser")
	}
	return m.createUser(ctx, u)
}

func (m *mockRepository) GetMFAByUserID(ctx context.Context, userID string) (*mfa, error) {
	if m.getMFAByUserID == nil {
		m.t.Fatalf("unexpected call to GetMFAByUserID")
	}
	return m.getMFAByUserID(ctx, userID)
}

func (m *mockRepository) StoreMFADevice(ctx context.Context, userID string, device mfa) error {
	if m.storeMFADevice == nil {
		m.t.Fatalf("unexpected call to StoreMFADevice")
	}
	return m.storeMFADevice(ctx, userID, device)
}

func (m *mockRepository) MarkMFAVerified(ctx context.Context, userID string, verifiedAt int64, recoveryCodeHashes []string) (bool, error) {
	if m.markMFAVerified == nil {
		m.t.Fatalf("unexpected call to MarkMFAVerified")
	}
	return m.markMFAVerified(ctx, userID, verifiedAt, recoveryCodeHashes)
}

func (m *mockRepository) DeleteMFA(ctx context.Context, userID string) (bool, error) {
	if m.deleteMFA == nil {
		m.t.Fatalf("unexpected call to DeleteMFA")
	}
	return m.deleteMFA(ctx, userID)
}

func (m *mockRepository) DeleteMFAByRecoveryCode(ctx context.Context, userID, recoveryCodeHash string) (bool, error) {
	if m.deleteMFAByRecoveryCode == nil {
		m.t.Fatalf("unexpected call to DeleteMFAByRecoveryCode")
	}
	return m.deleteMFAByRecoveryCode(ctx, userID, recoveryCodeHash)
}

func (m *mockRepository) GetRefreshTokenByHash(ctx context.Context, tokenHash string) (*refreshToken, error) {
	if m.getRefreshTokenByHash == nil {
		m.t.Fatalf("unexpected call to GetRefreshTokenByHash")
	}
	return m.getRefreshTokenByHash(ctx, tokenHash)
}

func (m *mockRepository) GetSessionByID(ctx context.Context, sessionID string) (*session, error) {
	if m.getSessionByID == nil {
		m.t.Fatalf("unexpected call to GetSessionByID")
	}
	return m.getSessionByID(ctx, sessionID)
}

func (m *mockRepository) NewSessionID() string {
	if m.newSessionID == nil {
		m.t.Fatalf("unexpected call to NewSessionID")
	}
	return m.newSessionID()
}

func (m *mockRepository) NewRefreshTokenID() string {
	if m.newRefreshTokenID == nil {
		m.t.Fatalf("unexpected call to NewRefreshTokenID")
	}
	return m.newRefreshTokenID()
}

func (m *mockRepository) CreateRefreshToken(ctx context.Context, token refreshToken) error {
	if m.createRefreshToken == nil {
		m.t.Fatalf("unexpected call to CreateRefreshToken")
	}
	return m.createRefreshToken(ctx, token)
}

func (m *mockRepository) CreateSession(ctx context.Context, s session) error {
	if m.createSession == nil {
		m.t.Fatalf("unexpected call to CreateSession")
	}
	return m.createSession(ctx, s)
}

func (m *mockRepository) MarkRefreshTokenUsed(ctx context.Context, tokenHash string, usedAt int64) (bool, error) {
	if m.markRefreshTokenUsed == nil {
		m.t.Fatalf("unexpected call to MarkRefreshTokenUsed")
	}
	return m.markRefreshTokenUsed(ctx, tokenHash, usedAt)
}

func (m *mockRepository) MarkRefreshTokenReplaced(ctx context.Context, tokenHash, replacedBy string) error {
	if m.markRefreshTokenReplaced == nil {
		m.t.Fatalf("unexpected call to MarkRefreshTokenReplaced")
	}
	return m.markRefreshTokenReplaced(ctx, tokenHash, replacedBy)
}

func (m *mockRepository) RevokeSession(ctx context.Context, sessionID string, revokedAt int64, reason string) error {
	if m.revokeSession == nil {
		m.t.Fatalf("unexpected call to RevokeSession")
	}
	return m.revokeSession(ctx, sessionID, revokedAt, reason)
}

func (m *mockRepository) RevokeUserSession(ctx context.Context, userID, sessionID string, revokedAt int64, reason string) (bool, error) {
	if m.revokeUserSession == nil {
		m.t.Fatalf("unexpected call to RevokeUserSession")
	}
	return m.revokeUserSession(ctx, userID, sessionID, revokedAt, reason)
}

func (m *mockRepository) RevokeOtherUserSessions(ctx context.Context, userID, keepSessionID string, revokedAt int64, reason string) (int64, error) {
	if m.revokeOtherUserSessions == nil {
		m.t.Fatalf("unexpected call to RevokeOtherUserSessions")
	}
	return m.revokeOtherUserSessions(ctx, userID, keepSessionID, revokedAt, reason)
}

func (m *mockRepository) RevokeUserSessions(ctx context.Context, userID string, revokedAt int64, reason string) (int64, error) {
	if m.revokeUserSessions == nil {
		m.t.Fatalf("unexpected call to RevokeUserSessions")
	}
	return m.revokeUserSessions(ctx, userID, revokedAt, reason)
}

func (m *mockRepository) RevokeExcessUserSessions(ctx context.Context, userID string, keep int, revokedAt int64, reason string) (int64, error) {
	if m.revokeExcessUserSessions == nil {
		m.t.Fatalf("unexpected call to RevokeExcessUserSessions")
	}
	return m.revokeExcessUserSessions(ctx, userID, keep, revokedAt, reason)
}

func (m *mockRepository) UpdateSessionLastActiveAt(ctx context.Context, sessionID string, lastActiveAt int64) error {
	if m.updateSessionLastActiveAt == nil {
		m.t.Fatalf("unexpected call to UpdateSessionLastActiveAt")
	}
	return m.updateSessionLastActiveAt(ctx, sessionID, lastActiveAt)
}

func (m *mockRepository) ListActiveSessions(ctx context.Context, userID string, now int64, skip, limit int) ([]session, int64, error) {
	if m.listActiveSessions == nil {
		m.t.Fatalf("unexpected call to ListActiveSessions")
	}
	return m.listActiveSessions(ctx, userID, now, skip, limit)
}

func (m *mockRepository) ListPreviousSessions(ctx context.Context, userID string, now int64, limit int) ([]session, error) {
	if m.listPreviousSessions == nil {
		m.t.Fatalf("unexpected call to ListPreviousSessions")
	}
	return m.listPreviousSessions(ctx, userID, now, limit)
}

func (m *mockRepository) UpdateUserPassword(ctx context.Context, email, passwordHash string, updatedAt int64) error {
	if m.updateUserPassword == nil {
		m.t.Fatalf("unexpected call to UpdateUserPassword")
	}
	return m.updateUserPassword(ctx, email, passwordHash, updatedAt)
}

func (m *mockRepository) StoreResetRID(ctx context.Context, rid string, record resetRID, ttl time.Duration) error {
	if m.storeResetRID == nil {
		m.t.Fatalf("unexpected call to StoreResetRID")
	}
	return m.storeResetRID(ctx, rid, record, ttl)
}

func (m *mockRepository) GetResetRID(ctx context.Context, rid string) (*resetRID, error) {
	if m.getResetRID == nil {
		m.t.Fatalf("unexpected call to GetResetRID")
	}
	return m.getResetRID(ctx, rid)
}

func (m *mockRepository) MarkResetRIDVerified(ctx context.Context, rid string, record resetRID, ttl time.Duration) error {
	if m.markResetRIDVerified == nil {
		m.t.Fatalf("unexpected call to MarkResetRIDVerified")
	}
	return m.markResetRIDVerified(ctx, rid, record, ttl)
}

func (m *mockRepository) GetVerifiedResetRID(ctx context.Context, rid string) (*resetRID, error) {
	if m.getVerifiedResetRID == nil {
		m.t.Fatalf("unexpected call to GetVerifiedResetRID")
	}
	return m.getVerifiedResetRID(ctx, rid)
}

func (m *mockRepository) DeleteVerifiedResetRID(ctx context.Context, rid string) error {
	if m.deleteVerifiedResetRID == nil {
		m.t.Fatalf("unexpected call to DeleteVerifiedResetRID")
	}
	return m.deleteVerifiedResetRID(ctx, rid)
}

func (m *mockRepository) SetPasswordResetEmailCooldown(ctx context.Context, email string, ttl time.Duration) (bool, error) {
	if m.setPasswordResetEmailCooldown == nil {
		m.t.Fatalf("unexpected call to SetPasswordResetEmailCooldown")
	}
	return m.setPasswordResetEmailCooldown(ctx, email, ttl)
}

func newTestService(repo *mockRepository, q *mockQueue) *service {
	return &service{
		repo:               repo,
		queue:              q,
		frontendAppURL:     testFrontendURL,
		accessTokenSecret:  testAccessSecret,
		mfaEncryptionKey:   testMFAEncKey,
		emailSignOutSecret: testSignOutSecret,
	}
}

func sampleAccount(t *testing.T) *user {
	t.Helper()

	passHash := cachedPasswordHash(t)
	return &user{
		ID:           testUserID,
		FirstName:    "John",
		LastName:     "Doe",
		Email:        testEmail,
		Username:     "john_doe",
		PasswordHash: passHash,
		CreatedAt:    1732550400000,
		UpdatedAt:    1732550400000,
	}
}

func sampleVerifiedMFA(t *testing.T) (*mfa, string) {
	t.Helper()

	secret, _, err := crypto.NewTOTPKey(mfaIssuer, testEmail)
	if err != nil {
		t.Fatalf("generate totp key: %v", err)
	}
	encrypted, err := crypto.EncryptSecret(secret, testMFAEncKey)
	if err != nil {
		t.Fatalf("encrypt totp secret: %v", err)
	}
	return &mfa{
		DeviceName:      testDeviceName,
		EncryptedSecret: encrypted,
		CreatedAt:       time.Now().Add(-time.Minute).UnixMilli(),
		VerifiedAt:      time.Now().Add(-30 * time.Second).UnixMilli(),
	}, secret
}

func currentTOTPCode(t *testing.T, secret string) string {
	t.Helper()

	code, err := totp.GenerateCode(secret, time.Now())
	if err != nil {
		t.Fatalf("generate totp code: %v", err)
	}
	return code
}

func requireEmailContains(t *testing.T, email tasks.EmailPayload, wantSubject string, wantParts ...string) {
	t.Helper()

	if !slices.Equal(email.ToEmail, []string{testEmail}) {
		t.Errorf("expected recipient %v, got %v", []string{testEmail}, email.ToEmail)
	}
	if email.Subject != wantSubject {
		t.Errorf("expected subject %q, got %q", wantSubject, email.Subject)
	}
	for _, part := range wantParts {
		if !strings.Contains(email.HTMLBody, part) {
			t.Errorf("expected email body to contain %q", part)
		}
	}
}

func requireWrapped(t *testing.T, err, wantErr error, wantSub string) {
	t.Helper()

	if !errors.Is(err, wantErr) {
		t.Fatalf("expected error %v, got %v", wantErr, err)
	}
	if wantSub != "" && !strings.Contains(err.Error(), wantSub) {
		t.Errorf("expected error %q to contain %q", err.Error(), wantSub)
	}
}

var signOutSignatureRE = regexp.MustCompile(`https://app\.example\.com/signout/email\?signature=([^"&]+)`)

func TestNewService(t *testing.T) {
	if svc := NewService(&mockRepository{}, &mockQueue{}, testFrontendURL, testAccessSecret, testMFAEncKey, testSignOutSecret); svc == nil {
		t.Fatal("expected NewService to return a non-nil service")
	}
}

func TestService_SignUpInit(t *testing.T) {
	account := sampleAccount(t)
	input := SignUpInitInput{Email: testEmail, IP: testIP, Location: testLocation, UserAgent: testUA}
	sentinel := errors.New("boom")

	t.Run("existing account sends attempt email only", func(t *testing.T) {
		repo := &mockRepository{t: t}
		q := &mockQueue{}
		repo.getUserByEmail = func(_ context.Context, email string) (*user, error) {
			if email != testEmail {
				t.Errorf("expected email %q, got %q", testEmail, email)
			}
			return account, nil
		}

		if err := newTestService(repo, q).SignUpInit(t.Context(), input); err != nil {
			t.Fatalf("SignUpInit: %v", err)
		}
		if len(q.emails) != 1 {
			t.Fatalf("expected 1 email, got %d", len(q.emails))
		}
		requireEmailContains(t, q.emails[0],
			"Unrecognized signup attempt on your Trimium account",
			account.FirstName, account.LastName, testEmail, testIP, testLocation, testUA)
	})

	t.Run("new account stores cid for 5m and sends verify email with trimmed URL", func(t *testing.T) {
		repo := &mockRepository{t: t}
		q := &mockQueue{}
		var storedCID string
		repo.getUserByEmail = func(context.Context, string) (*user, error) { return nil, nil }
		repo.storeSignUpCID = func(_ context.Context, cid string, record signUpCID, ttl time.Duration) error {
			storedCID = cid
			want := signUpCID{Email: testEmail, IP: testIP, UA: testUA}
			if record != want {
				t.Errorf("expected record %+v, got %+v", want, record)
			}
			if ttl != accountVerificationTTL {
				t.Errorf("expected TTL %v, got %v", accountVerificationTTL, ttl)
			}
			return nil
		}

		if err := newTestService(repo, q).SignUpInit(t.Context(), input); err != nil {
			t.Fatalf("SignUpInit: %v", err)
		}
		if storedCID == "" {
			t.Fatal("expected non-empty cid")
		}
		if len(q.emails) != 1 {
			t.Fatalf("expected 1 email, got %d", len(q.emails))
		}
		wantURL := "https://app.example.com/signup/verify?cid=" + storedCID
		requireEmailContains(t, q.emails[0],
			"Verify your email to finish signing up for Trimium",
			testEmail, testIP, testLocation, testUA, wantURL)
	})

	t.Run("wraps lookup, store, and queue errors", func(t *testing.T) {
		repo := &mockRepository{t: t, getUserByEmail: func(context.Context, string) (*user, error) { return nil, sentinel }}
		requireWrapped(t, newTestService(repo, &mockQueue{}).SignUpInit(t.Context(), input), sentinel, "auth: get user by email:")

		repo = &mockRepository{
			t:              t,
			getUserByEmail: func(context.Context, string) (*user, error) { return account, nil },
		}
		requireWrapped(t, newTestService(repo, &mockQueue{sendErr: sentinel}).SignUpInit(t.Context(), input), sentinel, "auth: enqueue signup attempt email:")

		repo = &mockRepository{
			t:              t,
			getUserByEmail: func(context.Context, string) (*user, error) { return nil, nil },
			storeSignUpCID: func(context.Context, string, signUpCID, time.Duration) error { return sentinel },
		}
		requireWrapped(t, newTestService(repo, &mockQueue{}).SignUpInit(t.Context(), input), sentinel, "auth: store signup cid:")

		repo = &mockRepository{
			t:              t,
			getUserByEmail: func(context.Context, string) (*user, error) { return nil, nil },
			storeSignUpCID: func(context.Context, string, signUpCID, time.Duration) error { return nil },
		}
		requireWrapped(t, newTestService(repo, &mockQueue{sendErr: sentinel}).SignUpInit(t.Context(), input), sentinel, "auth: enqueue signup verify email:")
	})
}

func TestService_SignUpVerify(t *testing.T) {
	record := &signUpCID{Email: testEmail, IP: testIP, UA: testUA}
	input := SignUpVerifyInput{CID: "cid-1", IP: testIP, UserAgent: testUA}
	sentinel := errors.New("boom")

	tests := []struct {
		name       string
		record     *signUpCID
		getErr     error
		markErr    error
		input      SignUpVerifyInput
		wantErr    error
		wantErrSub string
		wantMarked bool
	}{
		{name: "unknown cid", input: input, wantErr: ErrSignUpCIDNotFound},
		{name: "ip mismatch", record: record, input: SignUpVerifyInput{CID: "cid-1", IP: "198.51.100.1", UserAgent: testUA}, wantErr: ErrSignUpCIDMismatch},
		{name: "user agent mismatch", record: record, input: SignUpVerifyInput{CID: "cid-1", IP: testIP, UserAgent: "Chrome on Windows"}, wantErr: ErrSignUpCIDMismatch},
		{name: "lookup error", getErr: sentinel, input: input, wantErr: sentinel, wantErrSub: "auth: get signup cid:"},
		{name: "mark error", record: record, markErr: sentinel, input: input, wantErr: sentinel, wantErrSub: "auth: mark signup cid verified:", wantMarked: true},
		{name: "success moves record for 10m", record: record, input: input, wantMarked: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockRepository{t: t}
			repo.getSignUpCID = func(_ context.Context, cid string) (*signUpCID, error) {
				if cid != tt.input.CID {
					t.Errorf("expected cid %q, got %q", tt.input.CID, cid)
				}
				return tt.record, tt.getErr
			}
			if tt.wantMarked {
				repo.markSignUpCIDVerified = func(_ context.Context, cid string, got signUpCID, ttl time.Duration) error {
					if cid != tt.input.CID || got != *record {
						t.Errorf("unexpected mark call: cid=%q record=%+v", cid, got)
					}
					if ttl != accountCreationTTL {
						t.Errorf("expected TTL %v, got %v", accountCreationTTL, ttl)
					}
					return tt.markErr
				}
			}

			err := newTestService(repo, &mockQueue{}).SignUpVerify(t.Context(), tt.input)
			if tt.wantErr != nil {
				requireWrapped(t, err, tt.wantErr, tt.wantErrSub)
				return
			}
			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
		})
	}
}

func TestService_CreateUser(t *testing.T) {
	record := &signUpCID{Email: testEmail, IP: testIP, UA: testUA}
	input := CreateUserInput{CID: "cid-1", FirstName: "John", LastName: "Doe", Username: "john_doe", Password: testPass}
	sentinel := errors.New("boom")

	t.Run("success hashes password and ignores failed cid delete", func(t *testing.T) {
		var stored user
		deleted := false
		repo := &mockRepository{
			t:                    t,
			getVerifiedSignUpCID: func(context.Context, string) (*signUpCID, error) { return record, nil },
			getUserByEmail:       func(context.Context, string) (*user, error) { return nil, nil },
			usernameExists:       func(context.Context, string) (bool, error) { return false, nil },
			createUser: func(_ context.Context, u user) error {
				stored = u
				return nil
			},
			deleteVerifiedSignUpCID: func(_ context.Context, cid string) error {
				deleted = cid == input.CID
				return sentinel
			},
		}

		if err := newTestService(repo, &mockQueue{}).CreateUser(t.Context(), input); err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if !deleted {
			t.Error("expected DeleteVerifiedSignUpCID to be called with input cid")
		}
		if stored.Email != testEmail || stored.FirstName != "John" || stored.LastName != "Doe" || stored.Username != "john_doe" {
			t.Errorf("unexpected stored user: %+v", stored)
		}
		match, err := crypto.VerifyPassword(testPass, stored.PasswordHash)
		if err != nil || !match {
			t.Fatalf("expected stored password hash to verify, match=%v err=%v", match, err)
		}
	})

	t.Run("validation and conflict branches", func(t *testing.T) {
		repo := &mockRepository{t: t, getVerifiedSignUpCID: func(context.Context, string) (*signUpCID, error) { return nil, nil }}
		requireWrapped(t, newTestService(repo, &mockQueue{}).CreateUser(t.Context(), input), ErrSignUpCIDNotFound, "")

		repo = &mockRepository{
			t:                    t,
			getVerifiedSignUpCID: func(context.Context, string) (*signUpCID, error) { return record, nil },
			getUserByEmail:       func(context.Context, string) (*user, error) { return &user{ID: testUserID}, nil },
		}
		requireWrapped(t, newTestService(repo, &mockQueue{}).CreateUser(t.Context(), input), ErrEmailAlreadyRegistered, "")

		repo = &mockRepository{
			t:                    t,
			getVerifiedSignUpCID: func(context.Context, string) (*signUpCID, error) { return record, nil },
			getUserByEmail:       func(context.Context, string) (*user, error) { return nil, nil },
			usernameExists:       func(context.Context, string) (bool, error) { return true, nil },
		}
		requireWrapped(t, newTestService(repo, &mockQueue{}).CreateUser(t.Context(), input), ErrUsernameAlreadyTaken, "")
	})

	t.Run("duplicate on insert resolved by email lookup", func(t *testing.T) {
		calls := 0
		repo := &mockRepository{
			t:                    t,
			getVerifiedSignUpCID: func(context.Context, string) (*signUpCID, error) { return record, nil },
			getUserByEmail: func(context.Context, string) (*user, error) {
				calls++
				if calls == 2 {
					return &user{ID: testUserID}, nil
				}
				return nil, nil
			},
			usernameExists: func(context.Context, string) (bool, error) { return false, nil },
			createUser:     func(context.Context, user) error { return errDuplicateUser },
		}
		requireWrapped(t, newTestService(repo, &mockQueue{}).CreateUser(t.Context(), input), ErrEmailAlreadyRegistered, "")

		repo.getUserByEmail = func(context.Context, string) (*user, error) { return nil, nil }
		requireWrapped(t, newTestService(repo, &mockQueue{}).CreateUser(t.Context(), input), ErrUsernameAlreadyTaken, "")

		calls = 0
		repo.getUserByEmail = func(context.Context, string) (*user, error) {
			calls++
			if calls == 2 {
				return nil, sentinel
			}
			return nil, nil
		}
		requireWrapped(t, newTestService(repo, &mockQueue{}).CreateUser(t.Context(), input), sentinel, "auth: get user by email:")
	})

	t.Run("wraps repo errors", func(t *testing.T) {
		repo := &mockRepository{t: t, getVerifiedSignUpCID: func(context.Context, string) (*signUpCID, error) { return nil, sentinel }}
		requireWrapped(t, newTestService(repo, &mockQueue{}).CreateUser(t.Context(), input), sentinel, "auth: get verified signup cid:")

		repo = &mockRepository{
			t:                    t,
			getVerifiedSignUpCID: func(context.Context, string) (*signUpCID, error) { return record, nil },
			getUserByEmail:       func(context.Context, string) (*user, error) { return nil, sentinel },
		}
		requireWrapped(t, newTestService(repo, &mockQueue{}).CreateUser(t.Context(), input), sentinel, "auth: get user by email:")

		repo = &mockRepository{
			t:                    t,
			getVerifiedSignUpCID: func(context.Context, string) (*signUpCID, error) { return record, nil },
			getUserByEmail:       func(context.Context, string) (*user, error) { return nil, nil },
			usernameExists:       func(context.Context, string) (bool, error) { return false, sentinel },
		}
		requireWrapped(t, newTestService(repo, &mockQueue{}).CreateUser(t.Context(), input), sentinel, "auth: check username:")

		repo = &mockRepository{
			t:                    t,
			getVerifiedSignUpCID: func(context.Context, string) (*signUpCID, error) { return record, nil },
			getUserByEmail:       func(context.Context, string) (*user, error) { return nil, nil },
			usernameExists:       func(context.Context, string) (bool, error) { return false, nil },
			createUser:           func(context.Context, user) error { return sentinel },
		}
		requireWrapped(t, newTestService(repo, &mockQueue{}).CreateUser(t.Context(), input), sentinel, "")
	})
}

func TestService_CheckUsernameAvailability(t *testing.T) {
	sentinel := errors.New("boom")

	t.Run("available", func(t *testing.T) {
		repo := &mockRepository{t: t, usernameExists: func(context.Context, string) (bool, error) { return false, nil }}
		got, err := newTestService(repo, &mockQueue{}).CheckUsernameAvailability(t.Context(), CheckUsernameAvailabilityInput{Username: "john_doe"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := &UsernameAvailabilityResponse{Username: "john_doe", Available: true}
		if *got != *want {
			t.Errorf("expected %+v, got %+v", want, got)
		}
	})

	t.Run("taken", func(t *testing.T) {
		repo := &mockRepository{t: t, usernameExists: func(context.Context, string) (bool, error) { return true, nil }}
		got, err := newTestService(repo, &mockQueue{}).CheckUsernameAvailability(t.Context(), CheckUsernameAvailabilityInput{Username: "john_doe"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Available {
			t.Error("expected Available to be false")
		}
	})

	t.Run("wraps repo error", func(t *testing.T) {
		repo := &mockRepository{t: t, usernameExists: func(context.Context, string) (bool, error) { return false, sentinel }}
		_, err := newTestService(repo, &mockQueue{}).CheckUsernameAvailability(t.Context(), CheckUsernameAvailabilityInput{Username: "john_doe"})
		requireWrapped(t, err, sentinel, "auth: check username availability:")
	})
}

func TestService_SignIn(t *testing.T) {
	account := sampleAccount(t)
	input := SignInInput{Email: testEmail, Password: testPass, IP: testIP, Location: testLocation, UserAgent: testUA}
	sentinel := errors.New("boom")

	t.Run("unknown email and wrong password", func(t *testing.T) {
		repo := &mockRepository{t: t, getUserByEmail: func(context.Context, string) (*user, error) { return nil, nil }}
		_, err := newTestService(repo, &mockQueue{}).SignIn(t.Context(), input)
		requireWrapped(t, err, ErrInvalidCredentials, "")

		repo.getUserByEmail = func(context.Context, string) (*user, error) { return account, nil }
		_, err = newTestService(repo, &mockQueue{}).SignIn(t.Context(), SignInInput{Email: testEmail, Password: "WrongPassword1!"})
		requireWrapped(t, err, ErrInvalidCredentials, "")

		corrupt := *account
		corrupt.PasswordHash = "not-a-hash"
		repo.getUserByEmail = func(context.Context, string) (*user, error) { return &corrupt, nil }
		_, err = newTestService(repo, &mockQueue{}).SignIn(t.Context(), input)
		if err == nil || !strings.Contains(err.Error(), "auth: verify password:") {
			t.Fatalf("expected verify password error, got %v", err)
		}
	})

	t.Run("mfa enabled returns SHOW_MFA_PAGE without tokens", func(t *testing.T) {
		verifiedMFA, _ := sampleVerifiedMFA(t)
		repo := &mockRepository{
			t:              t,
			getUserByEmail: func(context.Context, string) (*user, error) { return account, nil },
			getMFAByUserID: func(context.Context, string) (*mfa, error) { return verifiedMFA, nil },
		}
		q := &mockQueue{}
		got, err := newTestService(repo, q).SignIn(t.Context(), input)
		if err != nil {
			t.Fatalf("SignIn: %v", err)
		}
		want := &SignInResponse{DeviceName: testDeviceName, Flow: signInFlowShowMFA}
		if *got != *want {
			t.Errorf("expected %+v, got %+v", want, got)
		}
		if len(q.emails) != 0 {
			t.Errorf("expected no email when MFA is required, got %d", len(q.emails))
		}
	})

	t.Run("mfa pending still signs in, writes token before session, sends verifiable sign-out link", func(t *testing.T) {
		var order []string
		var storedRT refreshToken
		var storedSess session
		repo := &mockRepository{
			t:              t,
			getUserByEmail: func(context.Context, string) (*user, error) { return account, nil },
			getMFAByUserID: func(context.Context, string) (*mfa, error) {
				return &mfa{DeviceName: testDeviceName, VerifiedAt: 0}, nil
			},
			newSessionID:      func() string { return testSessionID },
			newRefreshTokenID: func() string { return testRefreshTokenID },
			createRefreshToken: func(_ context.Context, rt refreshToken) error {
				order = append(order, "token")
				storedRT = rt
				return nil
			},
			createSession: func(_ context.Context, s session) error {
				order = append(order, "session")
				storedSess = s
				return nil
			},
			revokeExcessUserSessions: func(_ context.Context, userID string, keep int, revokedAt int64, reason string) (int64, error) {
				order = append(order, "evict")
				if userID != account.ID || keep != maxConcurrentSessions || revokedAt != storedSess.CreatedAt || reason != sessionRevokedReasonEvicted {
					t.Errorf("unexpected eviction call: user %s keep %d at %d reason %s", userID, keep, revokedAt, reason)
				}
				return 1, nil
			},
		}
		q := &mockQueue{sendErr: sentinel}

		got, err := newTestService(repo, q).SignIn(t.Context(), input)
		if err != nil {
			t.Fatalf("expected failed email not to fail sign-in, got %v", err)
		}
		if !slices.Equal(order, []string{"token", "session", "evict"}) {
			t.Errorf("expected write order [token session evict], got %v", order)
		}
		if got.Flow != signInFlowAccessGranted || got.SessionID != testSessionID {
			t.Errorf("unexpected response: %+v", got)
		}

		claims, err := crypto.VerifyAccessToken(got.AccessToken, testAccessSecret)
		if err != nil {
			t.Fatalf("verify access token: %v", err)
		}
		if claims.Subject != account.ID || claims.SessionID != testSessionID {
			t.Errorf("unexpected claims: %+v", claims)
		}
		if storedRT.TokenHash != crypto.SHA256Hex(got.RefreshToken) || storedRT.SessionID != testSessionID || storedRT.ID != testRefreshTokenID {
			t.Errorf("unexpected refresh token record: %+v", storedRT)
		}
		if storedRT.ExpiresAt != min(storedRT.CreatedAt+refreshTokenExpiry.Milliseconds(), storedSess.AbsExpiry) {
			t.Errorf("unexpected refresh token expiry: %+v abs=%d", storedRT, storedSess.AbsExpiry)
		}
		if storedSess.IP != testIP || storedSess.Geolocation != testLocation || storedSess.UserAgent != testUA || storedSess.UserID != account.ID {
			t.Errorf("unexpected session record: %+v", storedSess)
		}

		if len(q.emails) != 1 {
			t.Fatalf("expected 1 email, got %d", len(q.emails))
		}
		requireEmailContains(t, q.emails[0],
			"New sign-in to your Trimium account",
			account.FirstName, account.LastName, testEmail, testIP, testLocation, testUA)
		match := signOutSignatureRE.FindStringSubmatch(q.emails[0].HTMLBody)
		if len(match) != 2 {
			t.Fatalf("expected sign-out URL in email body")
		}
		signOutClaims, err := crypto.VerifyAccessToken(match[1], testSignOutSecret)
		if err != nil {
			t.Fatalf("verify email sign-out token: %v", err)
		}
		if signOutClaims.Subject != account.ID || signOutClaims.SessionID != testSessionID {
			t.Errorf("unexpected sign-out claims: %+v", signOutClaims)
		}
		if _, err := crypto.VerifyAccessToken(match[1], testAccessSecret); err == nil {
			t.Error("expected email sign-out token not to verify with access token secret")
		}
	})

	t.Run("wraps repo errors and stops when token write fails", func(t *testing.T) {
		repo := &mockRepository{t: t, getUserByEmail: func(context.Context, string) (*user, error) { return nil, sentinel }}
		_, err := newTestService(repo, &mockQueue{}).SignIn(t.Context(), input)
		requireWrapped(t, err, sentinel, "auth: get user by email:")

		repo = &mockRepository{
			t:              t,
			getUserByEmail: func(context.Context, string) (*user, error) { return account, nil },
			getMFAByUserID: func(context.Context, string) (*mfa, error) { return nil, sentinel },
		}
		_, err = newTestService(repo, &mockQueue{}).SignIn(t.Context(), input)
		requireWrapped(t, err, sentinel, "auth: get mfa by user id:")

		repo = &mockRepository{
			t:                  t,
			getUserByEmail:     func(context.Context, string) (*user, error) { return account, nil },
			getMFAByUserID:     func(context.Context, string) (*mfa, error) { return nil, nil },
			newSessionID:       func() string { return testSessionID },
			newRefreshTokenID:  func() string { return testRefreshTokenID },
			createRefreshToken: func(context.Context, refreshToken) error { return sentinel },
		}
		_, err = newTestService(repo, &mockQueue{}).SignIn(t.Context(), input)
		requireWrapped(t, err, sentinel, "")
	})

	t.Run("failed eviction does not fail sign-in", func(t *testing.T) {
		repo := &mockRepository{
			t:                        t,
			getUserByEmail:           func(context.Context, string) (*user, error) { return account, nil },
			getMFAByUserID:           func(context.Context, string) (*mfa, error) { return nil, nil },
			newSessionID:             func() string { return testSessionID },
			newRefreshTokenID:        func() string { return testRefreshTokenID },
			createRefreshToken:       func(context.Context, refreshToken) error { return nil },
			createSession:            func(context.Context, session) error { return nil },
			revokeExcessUserSessions: func(context.Context, string, int, int64, string) (int64, error) { return 0, sentinel },
		}
		got, err := newTestService(repo, &mockQueue{}).SignIn(t.Context(), input)
		if err != nil || got.Flow != signInFlowAccessGranted {
			t.Fatalf("expected failed eviction not to fail sign-in, got %+v %v", got, err)
		}
	})
}

func TestService_EmailSignOutURL(t *testing.T) {
	svc := newTestService(&mockRepository{t: t}, &mockQueue{})
	rawURL, err := svc.emailSignOutURL(testUserID, testSessionID)
	if err != nil {
		t.Fatalf("emailSignOutURL: %v", err)
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	if parsed.Scheme != "https" || parsed.Host != "app.example.com" || parsed.Path != "/signout/email" {
		t.Fatalf("unexpected url: %s", rawURL)
	}
	claims, err := crypto.VerifyAccessToken(parsed.Query().Get("signature"), testSignOutSecret)
	if err != nil {
		t.Fatalf("verify signature: %v", err)
	}
	if claims.Subject != testUserID || claims.SessionID != testSessionID {
		t.Errorf("unexpected claims: %+v", claims)
	}
}

func TestService_SignInWithMFA(t *testing.T) {
	account := sampleAccount(t)
	verifiedMFA, secret := sampleVerifiedMFA(t)
	code := currentTOTPCode(t, secret)
	input := SignInWithMFAInput{Email: testEmail, Password: testPass, Code: code, IP: testIP, Location: testLocation, UserAgent: testUA}
	sentinel := errors.New("boom")

	t.Run("error branches", func(t *testing.T) {
		repo := &mockRepository{t: t, getUserByEmail: func(context.Context, string) (*user, error) { return nil, nil }}
		_, err := newTestService(repo, &mockQueue{}).SignInWithMFA(t.Context(), input)
		requireWrapped(t, err, ErrInvalidCredentials, "")

		repo.getUserByEmail = func(context.Context, string) (*user, error) { return account, nil }
		_, err = newTestService(repo, &mockQueue{}).SignInWithMFA(t.Context(), SignInWithMFAInput{Email: testEmail, Password: "WrongPassword1!", Code: code})
		requireWrapped(t, err, ErrInvalidCredentials, "")

		corrupt := *account
		corrupt.PasswordHash = "bad"
		repo.getUserByEmail = func(context.Context, string) (*user, error) { return &corrupt, nil }
		_, err = newTestService(repo, &mockQueue{}).SignInWithMFA(t.Context(), input)
		if err == nil || !strings.Contains(err.Error(), "auth: verify password:") {
			t.Fatalf("expected verify password error, got %v", err)
		}

		repo.getUserByEmail = func(context.Context, string) (*user, error) { return account, nil }
		repo.getMFAByUserID = func(context.Context, string) (*mfa, error) { return nil, nil }
		_, err = newTestService(repo, &mockQueue{}).SignInWithMFA(t.Context(), input)
		requireWrapped(t, err, ErrMFANotEnabled, "")

		repo.getMFAByUserID = func(context.Context, string) (*mfa, error) { return &mfa{VerifiedAt: 0}, nil }
		_, err = newTestService(repo, &mockQueue{}).SignInWithMFA(t.Context(), input)
		requireWrapped(t, err, ErrMFANotEnabled, "")

		repo.getMFAByUserID = func(context.Context, string) (*mfa, error) {
			return &mfa{VerifiedAt: 1, EncryptedSecret: "not-base64!"}, nil
		}
		_, err = newTestService(repo, &mockQueue{}).SignInWithMFA(t.Context(), input)
		if err == nil || !strings.Contains(err.Error(), "auth: decrypt totp secret:") {
			t.Fatalf("expected decrypt error, got %v", err)
		}

		repo.getMFAByUserID = func(context.Context, string) (*mfa, error) { return verifiedMFA, nil }
		badCode := "000000"
		if code == badCode {
			badCode = "111111"
		}
		_, err = newTestService(repo, &mockQueue{}).SignInWithMFA(t.Context(), SignInWithMFAInput{Email: testEmail, Password: testPass, Code: badCode})
		requireWrapped(t, err, ErrMFAInvalidCode, "")

		repo.getUserByEmail = func(context.Context, string) (*user, error) { return nil, sentinel }
		_, err = newTestService(repo, &mockQueue{}).SignInWithMFA(t.Context(), input)
		requireWrapped(t, err, sentinel, "auth: get user by email:")

		repo.getUserByEmail = func(context.Context, string) (*user, error) { return account, nil }
		repo.getMFAByUserID = func(context.Context, string) (*mfa, error) { return nil, sentinel }
		_, err = newTestService(repo, &mockQueue{}).SignInWithMFA(t.Context(), input)
		requireWrapped(t, err, sentinel, "auth: get mfa by user id:")
	})

	t.Run("success creates session and sends acknowledgement email", func(t *testing.T) {
		var order []string
		repo := &mockRepository{
			t:                  t,
			getUserByEmail:     func(context.Context, string) (*user, error) { return account, nil },
			getMFAByUserID:     func(context.Context, string) (*mfa, error) { return verifiedMFA, nil },
			newSessionID:       func() string { return testSessionID },
			newRefreshTokenID:  func() string { return testRefreshTokenID },
			createRefreshToken: func(context.Context, refreshToken) error { order = append(order, "token"); return nil },
			createSession:      func(context.Context, session) error { order = append(order, "session"); return nil },
			revokeExcessUserSessions: func(_ context.Context, userID string, keep int, revokedAt int64, reason string) (int64, error) {
				order = append(order, "evict")
				if userID != account.ID || keep != maxConcurrentSessions || revokedAt <= 0 || reason != sessionRevokedReasonEvicted {
					t.Errorf("unexpected eviction call: user %s keep %d at %d reason %s", userID, keep, revokedAt, reason)
				}
				return 0, nil
			},
		}
		q := &mockQueue{sendErr: sentinel}
		got, err := newTestService(repo, q).SignInWithMFA(t.Context(), input)
		if err != nil {
			t.Fatalf("SignInWithMFA: %v", err)
		}
		if got.Flow != signInFlowAccessGranted || got.SessionID != testSessionID {
			t.Errorf("unexpected response: %+v", got)
		}
		if !slices.Equal(order, []string{"token", "session", "evict"}) {
			t.Errorf("expected write order [token session], got %v", order)
		}
		if len(q.emails) != 1 {
			t.Fatalf("expected 1 email, got %d", len(q.emails))
		}
		requireEmailContains(t, q.emails[0],
			"New sign-in to your Trimium account",
			account.FirstName, account.LastName, testEmail, testIP, testLocation, testUA)
	})
}

func TestService_Refresh(t *testing.T) {
	const rawRT = "raw-refresh-token"
	rtHash := crypto.SHA256Hex(rawRT)
	now := time.Now().UnixMilli()
	usedAt := now - 1000
	revokedAt := now - 500
	sentinel := errors.New("boom")

	liveRT := func() *refreshToken {
		return &refreshToken{ID: "rt-old", SessionID: testSessionID, TokenHash: rtHash, CreatedAt: now - 1000, ExpiresAt: now + 60000}
	}
	liveSession := func() *session {
		return &session{ID: testSessionID, UserID: testUserID, AbsExpiry: now + int64(2*time.Hour/time.Millisecond)}
	}

	t.Run("unknown token", func(t *testing.T) {
		repo := &mockRepository{t: t, getRefreshTokenByHash: func(_ context.Context, h string) (*refreshToken, error) {
			if h != rtHash {
				t.Errorf("expected hash %q, got %q", rtHash, h)
			}
			return nil, nil
		}}
		_, err := newTestService(repo, &mockQueue{}).Refresh(t.Context(), RefreshInput{RefreshToken: rawRT})
		requireWrapped(t, err, ErrRefreshTokenInvalid, "")
	})

	t.Run("reused token revokes session with reuse_detected", func(t *testing.T) {
		var gotReason string
		repo := &mockRepository{
			t: t,
			getRefreshTokenByHash: func(context.Context, string) (*refreshToken, error) {
				rt := liveRT()
				rt.UsedAt = &usedAt
				return rt, nil
			},
			revokeSession: func(_ context.Context, sid string, _ int64, reason string) error {
				if sid != testSessionID {
					t.Errorf("expected session %q, got %q", testSessionID, sid)
				}
				gotReason = reason
				return nil
			},
		}
		_, err := newTestService(repo, &mockQueue{}).Refresh(t.Context(), RefreshInput{RefreshToken: rawRT})
		requireWrapped(t, err, ErrRefreshTokenReused, "")
		if gotReason != sessionRevokedReasonReuseDetected {
			t.Errorf("expected reason %q, got %q", sessionRevokedReasonReuseDetected, gotReason)
		}

		repo.revokeSession = func(context.Context, string, int64, string) error { return sentinel }
		_, err = newTestService(repo, &mockQueue{}).Refresh(t.Context(), RefreshInput{RefreshToken: rawRT})
		requireWrapped(t, err, sentinel, "auth: revoke session:")
	})

	t.Run("missing, revoked, expired, or past absolute expiry session", func(t *testing.T) {
		cases := []struct {
			name string
			rt   *refreshToken
			sess *session
		}{
			{name: "missing session", rt: liveRT(), sess: nil},
			{name: "revoked session", rt: liveRT(), sess: &session{ID: testSessionID, UserID: testUserID, AbsExpiry: now + 60000, RevokedAt: &revokedAt}},
			{name: "expired refresh token", rt: &refreshToken{ID: "rt-old", SessionID: testSessionID, TokenHash: rtHash, ExpiresAt: now - 1}, sess: liveSession()},
			{name: "past absolute expiry", rt: liveRT(), sess: &session{ID: testSessionID, UserID: testUserID, AbsExpiry: now - 1}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				repo := &mockRepository{
					t:                     t,
					getRefreshTokenByHash: func(context.Context, string) (*refreshToken, error) { return tc.rt, nil },
					getSessionByID:        func(context.Context, string) (*session, error) { return tc.sess, nil },
				}
				_, err := newTestService(repo, &mockQueue{}).Refresh(t.Context(), RefreshInput{RefreshToken: rawRT})
				requireWrapped(t, err, ErrRefreshTokenInvalid, "")
			})
		}
	})

	t.Run("MarkRefreshTokenUsed losing race revokes session", func(t *testing.T) {
		var gotReason string
		repo := &mockRepository{
			t:                     t,
			getRefreshTokenByHash: func(context.Context, string) (*refreshToken, error) { return liveRT(), nil },
			getSessionByID:        func(context.Context, string) (*session, error) { return liveSession(), nil },
			markRefreshTokenUsed:  func(context.Context, string, int64) (bool, error) { return false, nil },
			revokeSession: func(_ context.Context, _ string, _ int64, reason string) error {
				gotReason = reason
				return nil
			},
		}
		_, err := newTestService(repo, &mockQueue{}).Refresh(t.Context(), RefreshInput{RefreshToken: rawRT})
		requireWrapped(t, err, ErrRefreshTokenReused, "")
		if gotReason != sessionRevokedReasonReuseDetected {
			t.Errorf("expected reason %q, got %q", sessionRevokedReasonReuseDetected, gotReason)
		}

		repo.revokeSession = func(context.Context, string, int64, string) error { return sentinel }
		_, err = newTestService(repo, &mockQueue{}).Refresh(t.Context(), RefreshInput{RefreshToken: rawRT})
		requireWrapped(t, err, sentinel, "auth: revoke session:")
	})

	t.Run("success rotates tokens, caps TTL at abs expiry, ignores late write errors", func(t *testing.T) {
		sess := liveSession()
		var created refreshToken
		replacedBy := ""
		var lastActive int64
		repo := &mockRepository{
			t:                     t,
			getRefreshTokenByHash: func(context.Context, string) (*refreshToken, error) { return liveRT(), nil },
			getSessionByID:        func(context.Context, string) (*session, error) { return sess, nil },
			markRefreshTokenUsed:  func(context.Context, string, int64) (bool, error) { return true, nil },
			newRefreshTokenID:     func() string { return testRefreshTokenID },
			createRefreshToken: func(_ context.Context, rt refreshToken) error {
				created = rt
				return nil
			},
			markRefreshTokenReplaced: func(_ context.Context, hash, by string) error {
				if hash != rtHash {
					t.Errorf("expected replaced hash %q, got %q", rtHash, hash)
				}
				replacedBy = by
				return sentinel
			},
			updateSessionLastActiveAt: func(_ context.Context, sid string, at int64) error {
				if sid != testSessionID {
					t.Errorf("expected session %q, got %q", testSessionID, sid)
				}
				lastActive = at
				return sentinel
			},
		}

		got, err := newTestService(repo, &mockQueue{}).Refresh(t.Context(), RefreshInput{RefreshToken: rawRT})
		if err != nil {
			t.Fatalf("expected late write failures not to fail refresh, got %v", err)
		}
		claims, err := crypto.VerifyAccessToken(got.AccessToken, testAccessSecret)
		if err != nil {
			t.Fatalf("verify access token: %v", err)
		}
		if claims.Subject != testUserID || claims.SessionID != testSessionID {
			t.Errorf("unexpected claims: %+v", claims)
		}
		if created.ID != testRefreshTokenID || created.TokenHash != crypto.SHA256Hex(got.RefreshToken) || created.ExpiresAt != sess.AbsExpiry {
			t.Errorf("unexpected created token: %+v (abs=%d)", created, sess.AbsExpiry)
		}
		if replacedBy != testRefreshTokenID {
			t.Errorf("expected replacedBy %q, got %q", testRefreshTokenID, replacedBy)
		}
		if lastActive != created.CreatedAt {
			t.Errorf("expected lastActive %d, got %d", created.CreatedAt, lastActive)
		}
		wantTTL := time.Duration(sess.AbsExpiry-created.CreatedAt) * time.Millisecond
		if got.RefreshTokenTTL != wantTTL {
			t.Errorf("expected TTL %v, got %v", wantTTL, got.RefreshTokenTTL)
		}
	})

	t.Run("wraps earlier repo errors", func(t *testing.T) {
		repo := &mockRepository{t: t, getRefreshTokenByHash: func(context.Context, string) (*refreshToken, error) { return nil, sentinel }}
		_, err := newTestService(repo, &mockQueue{}).Refresh(t.Context(), RefreshInput{RefreshToken: rawRT})
		requireWrapped(t, err, sentinel, "auth: get refresh token by hash:")

		repo = &mockRepository{
			t:                     t,
			getRefreshTokenByHash: func(context.Context, string) (*refreshToken, error) { return liveRT(), nil },
			getSessionByID:        func(context.Context, string) (*session, error) { return nil, sentinel },
		}
		_, err = newTestService(repo, &mockQueue{}).Refresh(t.Context(), RefreshInput{RefreshToken: rawRT})
		requireWrapped(t, err, sentinel, "auth: get session by id:")

		repo = &mockRepository{
			t:                     t,
			getRefreshTokenByHash: func(context.Context, string) (*refreshToken, error) { return liveRT(), nil },
			getSessionByID:        func(context.Context, string) (*session, error) { return liveSession(), nil },
			markRefreshTokenUsed:  func(context.Context, string, int64) (bool, error) { return false, sentinel },
		}
		_, err = newTestService(repo, &mockQueue{}).Refresh(t.Context(), RefreshInput{RefreshToken: rawRT})
		requireWrapped(t, err, sentinel, "auth: mark refresh token used:")

		repo = &mockRepository{
			t:                     t,
			getRefreshTokenByHash: func(context.Context, string) (*refreshToken, error) { return liveRT(), nil },
			getSessionByID:        func(context.Context, string) (*session, error) { return liveSession(), nil },
			markRefreshTokenUsed:  func(context.Context, string, int64) (bool, error) { return true, nil },
			newRefreshTokenID:     func() string { return testRefreshTokenID },
			createRefreshToken:    func(context.Context, refreshToken) error { return sentinel },
		}
		_, err = newTestService(repo, &mockQueue{}).Refresh(t.Context(), RefreshInput{RefreshToken: rawRT})
		requireWrapped(t, err, sentinel, "")
	})
}

func TestService_SignOutFlows(t *testing.T) {
	sentinel := errors.New("boom")

	t.Run("SignOut uses logout reason and wraps errors", func(t *testing.T) {
		var gotReason string
		repo := &mockRepository{t: t, revokeSession: func(_ context.Context, sid string, _ int64, reason string) error {
			if sid != testSessionID {
				t.Errorf("expected session %q, got %q", testSessionID, sid)
			}
			gotReason = reason
			return nil
		}}
		if err := newTestService(repo, &mockQueue{}).SignOut(t.Context(), SignOutInput{SessionID: testSessionID}); err != nil {
			t.Fatalf("SignOut: %v", err)
		}
		if gotReason != sessionRevokedReasonLogout {
			t.Errorf("expected reason %q, got %q", sessionRevokedReasonLogout, gotReason)
		}

		repo.revokeSession = func(context.Context, string, int64, string) error { return sentinel }
		requireWrapped(t, newTestService(repo, &mockQueue{}).SignOut(t.Context(), SignOutInput{SessionID: testSessionID}), sentinel, "auth: sign out:")
	})

	t.Run("SignOutSession uses user_revoked, handles not active and error", func(t *testing.T) {
		repo := &mockRepository{t: t, revokeUserSession: func(_ context.Context, uid, sid string, _ int64, reason string) (bool, error) {
			if uid != testUserID || sid != testSessionID || reason != sessionRevokedReasonUserRevoked {
				t.Errorf("unexpected args: %q %q %q", uid, sid, reason)
			}
			return true, nil
		}}
		if err := newTestService(repo, &mockQueue{}).SignOutSession(t.Context(), SignOutSessionInput{UserID: testUserID, SessionID: testSessionID}); err != nil {
			t.Fatalf("SignOutSession: %v", err)
		}

		repo.revokeUserSession = func(context.Context, string, string, int64, string) (bool, error) { return false, nil }
		requireWrapped(t, newTestService(repo, &mockQueue{}).SignOutSession(t.Context(), SignOutSessionInput{UserID: testUserID, SessionID: testSessionID}), ErrSessionNotActive, "")

		repo.revokeUserSession = func(context.Context, string, string, int64, string) (bool, error) { return false, sentinel }
		requireWrapped(t, newTestService(repo, &mockQueue{}).SignOutSession(t.Context(), SignOutSessionInput{UserID: testUserID, SessionID: testSessionID}), sentinel, "auth: sign out session:")
	})

	t.Run("SignOutEmail validates secret and expiry, treats already-dead session as success", func(t *testing.T) {
		accessTok, err := crypto.NewAccessToken(testUserID, testSessionID, testAccessSecret, time.Minute)
		if err != nil {
			t.Fatalf("new access token: %v", err)
		}
		expiredTok, err := crypto.NewAccessToken(testUserID, testSessionID, testSignOutSecret, -time.Second)
		if err != nil {
			t.Fatalf("new expired token: %v", err)
		}
		validTok, err := crypto.NewAccessToken(testUserID, testSessionID, testSignOutSecret, time.Minute)
		if err != nil {
			t.Fatalf("new valid sign-out token: %v", err)
		}

		svc := newTestService(&mockRepository{t: t}, &mockQueue{})
		requireWrapped(t, svc.SignOutEmail(t.Context(), SignOutEmailInput{Signature: accessTok}), ErrSignOutTokenInvalid, "")
		requireWrapped(t, svc.SignOutEmail(t.Context(), SignOutEmailInput{Signature: expiredTok}), ErrSignOutTokenInvalid, "")
		requireWrapped(t, svc.SignOutEmail(t.Context(), SignOutEmailInput{Signature: "garbage"}), ErrSignOutTokenInvalid, "")

		repo := &mockRepository{t: t, revokeUserSession: func(_ context.Context, uid, sid string, _ int64, reason string) (bool, error) {
			if uid != testUserID || sid != testSessionID || reason != sessionRevokedReasonUserRevoked {
				t.Errorf("unexpected args: %q %q %q", uid, sid, reason)
			}
			return false, nil
		}}
		if err := newTestService(repo, &mockQueue{}).SignOutEmail(t.Context(), SignOutEmailInput{Signature: validTok}); err != nil {
			t.Fatalf("expected already-dead session to succeed, got %v", err)
		}

		repo.revokeUserSession = func(context.Context, string, string, int64, string) (bool, error) { return false, sentinel }
		requireWrapped(t, newTestService(repo, &mockQueue{}).SignOutEmail(t.Context(), SignOutEmailInput{Signature: validTok}), sentinel, "auth: sign out session from email:")
	})

	t.Run("SignOutOthers uses user_revoked and returns count", func(t *testing.T) {
		repo := &mockRepository{t: t, revokeOtherUserSessions: func(_ context.Context, uid, keep string, _ int64, reason string) (int64, error) {
			if uid != testUserID || keep != testSessionID || reason != sessionRevokedReasonUserRevoked {
				t.Errorf("unexpected args: %q %q %q", uid, keep, reason)
			}
			return 4, nil
		}}
		got, err := newTestService(repo, &mockQueue{}).SignOutOthers(t.Context(), SignOutOthersInput{UserID: testUserID, SessionID: testSessionID})
		if err != nil {
			t.Fatalf("SignOutOthers: %v", err)
		}
		if got.SignedOut != 4 {
			t.Errorf("expected signed_out 4, got %d", got.SignedOut)
		}

		repo.revokeOtherUserSessions = func(context.Context, string, string, int64, string) (int64, error) { return 0, sentinel }
		_, err = newTestService(repo, &mockQueue{}).SignOutOthers(t.Context(), SignOutOthersInput{UserID: testUserID, SessionID: testSessionID})
		requireWrapped(t, err, sentinel, "auth: sign out other sessions:")
	})
}

func TestService_GetSessions(t *testing.T) {
	revokedAt := int64(100)
	reason := sessionRevokedReasonLogout
	sentinel := errors.New("boom")

	t.Run("maps fields, computes offset, requests 3 previous sessions", func(t *testing.T) {
		repo := &mockRepository{
			t: t,
			listActiveSessions: func(_ context.Context, uid string, _ int64, skip, limit int) ([]session, int64, error) {
				if uid != testUserID || skip != 10 || limit != 5 {
					t.Errorf("unexpected active query: uid=%q skip=%d limit=%d", uid, skip, limit)
				}
				return []session{{ID: testSessionID, UserID: testUserID, UserAgent: testUA, IP: testIP, Geolocation: testLocation, CreatedAt: 1, LastActiveAt: 2, AbsExpiry: 3}}, 11, nil
			},
			listPreviousSessions: func(_ context.Context, uid string, _ int64, limit int) ([]session, error) {
				if uid != testUserID || limit != previousSessionsLimit {
					t.Errorf("unexpected previous query: uid=%q limit=%d", uid, limit)
				}
				return []session{{ID: "prev-1", UserID: testUserID, RevokedAt: &revokedAt, RevokedReason: &reason}}, nil
			},
		}

		got, err := newTestService(repo, &mockQueue{}).GetSessions(t.Context(), GetSessionsInput{UserID: testUserID, SessionID: testSessionID, Page: 3, Limit: 5})
		if err != nil {
			t.Fatalf("GetSessions: %v", err)
		}
		wantActive := []SessionResponse{{ID: testSessionID, UserAgent: testUA, IP: testIP, Geolocation: testLocation, CreatedAt: 1, LastActiveAt: 2, AbsExpiry: 3, Current: true}}
		wantPrev := []SessionResponse{{ID: "prev-1", RevokedAt: &revokedAt, RevokedReason: &reason}}
		if !reflect.DeepEqual(got.ActiveSessions, wantActive) {
			t.Errorf("expected active %+v, got %+v", wantActive, got.ActiveSessions)
		}
		if !reflect.DeepEqual(got.PreviousSessions, wantPrev) {
			t.Errorf("expected previous %+v, got %+v", wantPrev, got.PreviousSessions)
		}
		if got.Pagination != pagination.NewMetadata(3, 5, 11) {
			t.Errorf("unexpected pagination: %+v", got.Pagination)
		}
	})

	t.Run("empty lists marshal as [] not null", func(t *testing.T) {
		repo := &mockRepository{
			t:                    t,
			listActiveSessions:   func(context.Context, string, int64, int, int) ([]session, int64, error) { return nil, 0, nil },
			listPreviousSessions: func(context.Context, string, int64, int) ([]session, error) { return nil, nil },
		}
		got, err := newTestService(repo, &mockQueue{}).GetSessions(t.Context(), GetSessionsInput{UserID: testUserID, Page: 1, Limit: 10})
		if err != nil {
			t.Fatalf("GetSessions: %v", err)
		}
		data, err := json.Marshal(got)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		var doc map[string]any
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if active, ok := doc["active_sessions"].([]any); !ok || len(active) != 0 {
			t.Errorf("expected empty array active_sessions, got %#v", doc["active_sessions"])
		}
		if prev, ok := doc["previous_sessions"].([]any); !ok || len(prev) != 0 {
			t.Errorf("expected empty array previous_sessions, got %#v", doc["previous_sessions"])
		}
	})

	t.Run("wraps repo errors", func(t *testing.T) {
		repo := &mockRepository{t: t, listActiveSessions: func(context.Context, string, int64, int, int) ([]session, int64, error) { return nil, 0, sentinel }}
		_, err := newTestService(repo, &mockQueue{}).GetSessions(t.Context(), GetSessionsInput{UserID: testUserID, Page: 1, Limit: 10})
		requireWrapped(t, err, sentinel, "auth: list active sessions:")

		repo = &mockRepository{
			t:                    t,
			listActiveSessions:   func(context.Context, string, int64, int, int) ([]session, int64, error) { return nil, 0, nil },
			listPreviousSessions: func(context.Context, string, int64, int) ([]session, error) { return nil, sentinel },
		}
		_, err = newTestService(repo, &mockQueue{}).GetSessions(t.Context(), GetSessionsInput{UserID: testUserID, Page: 1, Limit: 10})
		requireWrapped(t, err, sentinel, "auth: list previous sessions:")
	})
}

func TestService_MFAInit(t *testing.T) {
	account := sampleAccount(t)
	verifiedMFA, _ := sampleVerifiedMFA(t)
	input := MFAInitInput{UserID: testUserID, DeviceName: testDeviceName, Password: testPass}
	sentinel := errors.New("boom")

	t.Run("error branches", func(t *testing.T) {
		repo := &mockRepository{t: t, getMFAByUserID: func(context.Context, string) (*mfa, error) { return verifiedMFA, nil }}
		_, err := newTestService(repo, &mockQueue{}).MFAInit(t.Context(), input)
		requireWrapped(t, err, ErrMFAAlreadyEnabled, "")

		repo.getMFAByUserID = func(context.Context, string) (*mfa, error) { return nil, nil }
		repo.getUserByID = func(context.Context, string) (*user, error) { return nil, nil }
		_, err = newTestService(repo, &mockQueue{}).MFAInit(t.Context(), input)
		requireWrapped(t, err, ErrUserNotFound, "")

		repo.getUserByID = func(context.Context, string) (*user, error) { return account, nil }
		_, err = newTestService(repo, &mockQueue{}).MFAInit(t.Context(), MFAInitInput{UserID: testUserID, DeviceName: testDeviceName, Password: "WrongPassword1!"})
		requireWrapped(t, err, ErrInvalidPassword, "")

		repo.getMFAByUserID = func(context.Context, string) (*mfa, error) { return nil, sentinel }
		_, err = newTestService(repo, &mockQueue{}).MFAInit(t.Context(), input)
		requireWrapped(t, err, sentinel, "auth: get mfa by user id:")

		repo.getMFAByUserID = func(context.Context, string) (*mfa, error) { return nil, nil }
		repo.getUserByID = func(context.Context, string) (*user, error) { return nil, sentinel }
		_, err = newTestService(repo, &mockQueue{}).MFAInit(t.Context(), input)
		requireWrapped(t, err, sentinel, "auth: get user by id:")

		repo.getUserByID = func(context.Context, string) (*user, error) { return account, nil }
		repo.storeMFADevice = func(context.Context, string, mfa) error { return sentinel }
		_, err = newTestService(repo, &mockQueue{}).MFAInit(t.Context(), input)
		requireWrapped(t, err, sentinel, "")
	})

	t.Run("replaces unverified device and stored secret decrypts to returned secret", func(t *testing.T) {
		var stored mfa
		repo := &mockRepository{
			t:              t,
			getMFAByUserID: func(context.Context, string) (*mfa, error) { return &mfa{DeviceName: "Old", VerifiedAt: 0}, nil },
			getUserByID:    func(context.Context, string) (*user, error) { return account, nil },
			storeMFADevice: func(_ context.Context, uid string, device mfa) error {
				if uid != testUserID {
					t.Errorf("expected user id %q, got %q", testUserID, uid)
				}
				stored = device
				return nil
			},
		}

		got, err := newTestService(repo, &mockQueue{}).MFAInit(t.Context(), input)
		if err != nil {
			t.Fatalf("MFAInit: %v", err)
		}
		if stored.DeviceName != testDeviceName || stored.VerifiedAt != 0 || stored.CreatedAt <= 0 {
			t.Errorf("unexpected stored device: %+v", stored)
		}
		decrypted, err := crypto.DecryptSecret(stored.EncryptedSecret, testMFAEncKey)
		if err != nil {
			t.Fatalf("decrypt stored secret: %v", err)
		}
		if decrypted != got.Secret {
			t.Errorf("expected decrypted secret %q, got %q", got.Secret, decrypted)
		}
		if !strings.HasPrefix(got.URL, "otpauth://totp/") {
			t.Errorf("expected otpauth URL, got %q", got.URL)
		}
	})
}

func TestService_MFAVerify(t *testing.T) {
	account := sampleAccount(t)
	verifiedMFA, secret := sampleVerifiedMFA(t)
	pendingMFA := &mfa{
		DeviceName:      testDeviceName,
		EncryptedSecret: verifiedMFA.EncryptedSecret,
		CreatedAt:       time.Now().Add(-time.Minute).UnixMilli(),
		VerifiedAt:      0,
	}
	code := currentTOTPCode(t, secret)
	input := MFAVerifyInput{UserID: testUserID, Code: code, IP: testIP, Location: testLocation, UserAgent: testUA}
	sentinel := errors.New("boom")

	t.Run("error branches", func(t *testing.T) {
		repo := &mockRepository{t: t, getMFAByUserID: func(context.Context, string) (*mfa, error) { return nil, nil }}
		_, err := newTestService(repo, &mockQueue{}).MFAVerify(t.Context(), input)
		requireWrapped(t, err, ErrMFANotStarted, "")

		repo.getMFAByUserID = func(context.Context, string) (*mfa, error) { return verifiedMFA, nil }
		_, err = newTestService(repo, &mockQueue{}).MFAVerify(t.Context(), input)
		requireWrapped(t, err, ErrMFAAlreadyEnabled, "")

		expired := *pendingMFA
		expired.CreatedAt = time.Now().Add(-mfaEnrollmentTTL - time.Second).UnixMilli()
		repo.getMFAByUserID = func(context.Context, string) (*mfa, error) { return &expired, nil }
		_, err = newTestService(repo, &mockQueue{}).MFAVerify(t.Context(), input)
		requireWrapped(t, err, ErrMFAEnrollmentExpired, "")

		repo.getMFAByUserID = func(context.Context, string) (*mfa, error) { return pendingMFA, nil }
		repo.getUserByID = func(context.Context, string) (*user, error) { return nil, nil }
		_, err = newTestService(repo, &mockQueue{}).MFAVerify(t.Context(), input)
		requireWrapped(t, err, ErrUserNotFound, "")

		badSecret := *pendingMFA
		badSecret.EncryptedSecret = "corrupt!"
		repo.getMFAByUserID = func(context.Context, string) (*mfa, error) { return &badSecret, nil }
		repo.getUserByID = func(context.Context, string) (*user, error) { return account, nil }
		_, err = newTestService(repo, &mockQueue{}).MFAVerify(t.Context(), input)
		if err == nil || !strings.Contains(err.Error(), "auth: decrypt totp secret:") {
			t.Fatalf("expected decrypt error, got %v", err)
		}

		badCode := "000000"
		if code == badCode {
			badCode = "111111"
		}
		repo.getMFAByUserID = func(context.Context, string) (*mfa, error) { return pendingMFA, nil }
		_, err = newTestService(repo, &mockQueue{}).MFAVerify(t.Context(), MFAVerifyInput{UserID: testUserID, Code: badCode})
		requireWrapped(t, err, ErrMFAInvalidCode, "")

		repo.markMFAVerified = func(context.Context, string, int64, []string) (bool, error) { return false, nil }
		_, err = newTestService(repo, &mockQueue{}).MFAVerify(t.Context(), input)
		requireWrapped(t, err, ErrMFAAlreadyEnabled, "")

		repo.getMFAByUserID = func(context.Context, string) (*mfa, error) { return nil, sentinel }
		_, err = newTestService(repo, &mockQueue{}).MFAVerify(t.Context(), input)
		requireWrapped(t, err, sentinel, "auth: get mfa by user id:")

		repo.getMFAByUserID = func(context.Context, string) (*mfa, error) { return pendingMFA, nil }
		repo.getUserByID = func(context.Context, string) (*user, error) { return nil, sentinel }
		_, err = newTestService(repo, &mockQueue{}).MFAVerify(t.Context(), input)
		requireWrapped(t, err, sentinel, "auth: get user by id:")

		repo.getUserByID = func(context.Context, string) (*user, error) { return account, nil }
		repo.markMFAVerified = func(context.Context, string, int64, []string) (bool, error) { return false, sentinel }
		_, err = newTestService(repo, &mockQueue{}).MFAVerify(t.Context(), input)
		requireWrapped(t, err, sentinel, "auth: mark mfa verified:")
	})

	t.Run("success stores 8 unique recovery code hashes and sends email", func(t *testing.T) {
		var storedHashes []string
		repo := &mockRepository{
			t:              t,
			getMFAByUserID: func(context.Context, string) (*mfa, error) { return pendingMFA, nil },
			getUserByID:    func(context.Context, string) (*user, error) { return account, nil },
			markMFAVerified: func(_ context.Context, uid string, _ int64, hashes []string) (bool, error) {
				if uid != testUserID {
					t.Errorf("expected user id %q, got %q", testUserID, uid)
				}
				storedHashes = hashes
				return true, nil
			},
		}
		q := &mockQueue{sendErr: sentinel}

		got, err := newTestService(repo, q).MFAVerify(t.Context(), input)
		if err != nil {
			t.Fatalf("expected failed email not to fail MFAVerify, got %v", err)
		}
		if len(got.RecoveryCodes) != recoveryCodeCount || len(storedHashes) != recoveryCodeCount {
			t.Fatalf("expected %d recovery codes and hashes, got %d and %d", recoveryCodeCount, len(got.RecoveryCodes), len(storedHashes))
		}
		seen := make(map[string]struct{}, len(got.RecoveryCodes))
		for i, rc := range got.RecoveryCodes {
			if _, dup := seen[rc]; dup {
				t.Errorf("duplicate recovery code %q", rc)
			}
			seen[rc] = struct{}{}
			if storedHashes[i] != crypto.SHA256Hex(rc) {
				t.Errorf("hash[%d] mismatch for recovery code %q", i, rc)
			}
		}
		if len(q.emails) != 1 {
			t.Fatalf("expected 1 email, got %d", len(q.emails))
		}
		requireEmailContains(t, q.emails[0],
			"MFA is now enabled on your Trimium account",
			account.FirstName, account.LastName, testEmail, testDeviceName, testIP, testLocation, testUA)
	})
}

func TestService_MFAOff(t *testing.T) {
	account := sampleAccount(t)
	verifiedMFA, secret := sampleVerifiedMFA(t)
	code := currentTOTPCode(t, secret)
	input := MFAOffInput{UserID: testUserID, Code: code, Password: testPass, IP: testIP, Location: testLocation, UserAgent: testUA}
	sentinel := errors.New("boom")

	t.Run("already off skips password check", func(t *testing.T) {
		for _, rec := range []*mfa{nil, {DeviceName: testDeviceName, VerifiedAt: 0}} {
			repo := &mockRepository{t: t, getMFAByUserID: func(context.Context, string) (*mfa, error) { return rec, nil }}
			got, err := newTestService(repo, &mockQueue{}).MFAOff(t.Context(), MFAOffInput{UserID: testUserID, Password: "wrong"})
			if err != nil {
				t.Fatalf("MFAOff: %v", err)
			}
			if got.TurnedOff {
				t.Error("expected TurnedOff to be false")
			}
		}
	})

	t.Run("error branches", func(t *testing.T) {
		repo := &mockRepository{
			t:              t,
			getMFAByUserID: func(context.Context, string) (*mfa, error) { return verifiedMFA, nil },
			getUserByID:    func(context.Context, string) (*user, error) { return nil, nil },
		}
		_, err := newTestService(repo, &mockQueue{}).MFAOff(t.Context(), input)
		requireWrapped(t, err, ErrUserNotFound, "")

		repo.getUserByID = func(context.Context, string) (*user, error) { return account, nil }
		_, err = newTestService(repo, &mockQueue{}).MFAOff(t.Context(), MFAOffInput{UserID: testUserID, Code: code, Password: "WrongPassword1!"})
		requireWrapped(t, err, ErrInvalidPassword, "")

		badCode := "000000"
		if code == badCode {
			badCode = "111111"
		}
		_, err = newTestService(repo, &mockQueue{}).MFAOff(t.Context(), MFAOffInput{UserID: testUserID, Code: badCode, Password: testPass})
		requireWrapped(t, err, ErrMFAInvalidCode, "")

		repo.deleteMFA = func(context.Context, string) (bool, error) { return false, nil }
		_, err = newTestService(repo, &mockQueue{}).MFAOff(t.Context(), input)
		requireWrapped(t, err, ErrMFANotEnabled, "")

		repo.deleteMFA = func(context.Context, string) (bool, error) { return false, sentinel }
		_, err = newTestService(repo, &mockQueue{}).MFAOff(t.Context(), input)
		requireWrapped(t, err, sentinel, "auth: delete mfa:")

		repo.getMFAByUserID = func(context.Context, string) (*mfa, error) { return nil, sentinel }
		_, err = newTestService(repo, &mockQueue{}).MFAOff(t.Context(), input)
		requireWrapped(t, err, sentinel, "auth: get mfa by user id:")

		repo.getMFAByUserID = func(context.Context, string) (*mfa, error) { return verifiedMFA, nil }
		repo.getUserByID = func(context.Context, string) (*user, error) { return nil, sentinel }
		_, err = newTestService(repo, &mockQueue{}).MFAOff(t.Context(), input)
		requireWrapped(t, err, sentinel, "auth: get user by id:")
	})

	t.Run("success deletes mfa and sends acknowledgement email", func(t *testing.T) {
		repo := &mockRepository{
			t:              t,
			getMFAByUserID: func(context.Context, string) (*mfa, error) { return verifiedMFA, nil },
			getUserByID:    func(context.Context, string) (*user, error) { return account, nil },
			deleteMFA:      func(context.Context, string) (bool, error) { return true, nil },
		}
		q := &mockQueue{sendErr: sentinel}
		got, err := newTestService(repo, q).MFAOff(t.Context(), input)
		if err != nil {
			t.Fatalf("expected failed email not to fail MFAOff, got %v", err)
		}
		if !got.TurnedOff {
			t.Error("expected TurnedOff to be true")
		}
		if len(q.emails) != 1 {
			t.Fatalf("expected 1 email, got %d", len(q.emails))
		}
		requireEmailContains(t, q.emails[0],
			"MFA is turned off on your Trimium account",
			account.FirstName, account.LastName, testEmail, testDeviceName, testIP, testLocation, testUA)
	})
}

func TestService_MFAForgot(t *testing.T) {
	account := sampleAccount(t)
	verifiedMFA, _ := sampleVerifiedMFA(t)
	input := MFAForgotInput{Email: testEmail, Password: testPass, RecoveryCode: testRecovery, IP: testIP, Location: testLocation, UserAgent: testUA}
	sentinel := errors.New("boom")

	t.Run("error branches", func(t *testing.T) {
		repo := &mockRepository{t: t, getUserByEmail: func(context.Context, string) (*user, error) { return nil, nil }}
		requireWrapped(t, newTestService(repo, &mockQueue{}).MFAForgot(t.Context(), input), ErrInvalidCredentials, "")

		repo.getUserByEmail = func(context.Context, string) (*user, error) { return account, nil }
		requireWrapped(t, newTestService(repo, &mockQueue{}).MFAForgot(t.Context(), MFAForgotInput{Email: testEmail, Password: "WrongPassword1!", RecoveryCode: testRecovery}), ErrInvalidCredentials, "")

		repo.getMFAByUserID = func(context.Context, string) (*mfa, error) { return nil, nil }
		requireWrapped(t, newTestService(repo, &mockQueue{}).MFAForgot(t.Context(), input), ErrMFANotEnabled, "")

		repo.getMFAByUserID = func(context.Context, string) (*mfa, error) { return &mfa{VerifiedAt: 0}, nil }
		requireWrapped(t, newTestService(repo, &mockQueue{}).MFAForgot(t.Context(), input), ErrMFANotEnabled, "")

		repo.getMFAByUserID = func(context.Context, string) (*mfa, error) { return verifiedMFA, nil }
		repo.deleteMFAByRecoveryCode = func(context.Context, string, string) (bool, error) { return false, nil }
		requireWrapped(t, newTestService(repo, &mockQueue{}).MFAForgot(t.Context(), input), ErrMFAInvalidRecoveryCode, "")

		repo.deleteMFAByRecoveryCode = func(context.Context, string, string) (bool, error) { return false, sentinel }
		requireWrapped(t, newTestService(repo, &mockQueue{}).MFAForgot(t.Context(), input), sentinel, "auth: delete mfa by recovery code:")

		repo.getUserByEmail = func(context.Context, string) (*user, error) { return nil, sentinel }
		requireWrapped(t, newTestService(repo, &mockQueue{}).MFAForgot(t.Context(), input), sentinel, "auth: get user by email:")

		repo.getUserByEmail = func(context.Context, string) (*user, error) { return account, nil }
		repo.getMFAByUserID = func(context.Context, string) (*mfa, error) { return nil, sentinel }
		requireWrapped(t, newTestService(repo, &mockQueue{}).MFAForgot(t.Context(), input), sentinel, "auth: get mfa by user id:")
	})

	t.Run("success passes sha256 recovery hash and sends email", func(t *testing.T) {
		var gotHash string
		repo := &mockRepository{
			t:              t,
			getUserByEmail: func(context.Context, string) (*user, error) { return account, nil },
			getMFAByUserID: func(context.Context, string) (*mfa, error) { return verifiedMFA, nil },
			deleteMFAByRecoveryCode: func(_ context.Context, uid, hash string) (bool, error) {
				if uid != testUserID {
					t.Errorf("expected user id %q, got %q", testUserID, uid)
				}
				gotHash = hash
				return true, nil
			},
		}
		q := &mockQueue{sendErr: sentinel}
		if err := newTestService(repo, q).MFAForgot(t.Context(), input); err != nil {
			t.Fatalf("expected failed email not to fail MFAForgot, got %v", err)
		}
		if gotHash != crypto.SHA256Hex(testRecovery) {
			t.Errorf("expected hash %q, got %q", crypto.SHA256Hex(testRecovery), gotHash)
		}
		if len(q.emails) != 1 {
			t.Fatalf("expected 1 email, got %d", len(q.emails))
		}
		requireEmailContains(t, q.emails[0],
			"MFA is turned off on your Trimium account",
			account.FirstName, account.LastName, testEmail, testDeviceName, testIP, testLocation, testUA)
	})
}

func TestService_MFAState(t *testing.T) {
	account := sampleAccount(t)
	verifiedMFA, _ := sampleVerifiedMFA(t)
	sentinel := errors.New("boom")

	tests := []struct {
		name        string
		device      *mfa
		repoErr     error
		wantEnabled bool
	}{
		{name: "enabled", device: verifiedMFA, wantEnabled: true},
		{name: "pending setup reports off", device: &mfa{DeviceName: testDeviceName}},
		{name: "no device reports off"},
		{name: "repo error", repoErr: sentinel},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockRepository{t: t, getMFAByUserID: func(_ context.Context, userID string) (*mfa, error) {
				if userID != account.ID {
					t.Errorf("expected user id %s, got %s", account.ID, userID)
				}
				return tt.device, tt.repoErr
			}}

			got, err := newTestService(repo, &mockQueue{}).MFAState(t.Context(), MFAStateInput{UserID: account.ID})
			if tt.repoErr != nil {
				requireWrapped(t, err, tt.repoErr, "auth: get mfa by user id:")
				return
			}
			if err != nil {
				t.Fatalf("MFAState: %v", err)
			}
			if got == nil || got.MFAEnabled != tt.wantEnabled {
				t.Errorf("expected mfa_enabled %v, got %+v", tt.wantEnabled, got)
			}
		})
	}
}

func TestService_ResetPasswordInit(t *testing.T) {
	account := sampleAccount(t)
	input := ResetPasswordInitInput{Email: testEmail, IP: testIP, Location: testLocation, UserAgent: testUA}
	sentinel := errors.New("boom")

	t.Run("unknown email sends nothing and skips cooldown", func(t *testing.T) {
		repo := &mockRepository{t: t, getUserByEmail: func(context.Context, string) (*user, error) { return nil, nil }}
		q := &mockQueue{}
		if err := newTestService(repo, q).ResetPasswordInit(t.Context(), input); err != nil {
			t.Fatalf("ResetPasswordInit: %v", err)
		}
		if len(q.emails) != 0 {
			t.Errorf("expected no email, got %d", len(q.emails))
		}
	})

	t.Run("cooldown active sends nothing", func(t *testing.T) {
		repo := &mockRepository{
			t:                             t,
			getUserByEmail:                func(context.Context, string) (*user, error) { return account, nil },
			setPasswordResetEmailCooldown: func(context.Context, string, time.Duration) (bool, error) { return false, nil },
		}
		q := &mockQueue{}
		if err := newTestService(repo, q).ResetPasswordInit(t.Context(), input); err != nil {
			t.Fatalf("ResetPasswordInit: %v", err)
		}
		if len(q.emails) != 0 {
			t.Errorf("expected no email during cooldown, got %d", len(q.emails))
		}
	})

	t.Run("success stores rid for 5m and sends reset email with trimmed URL", func(t *testing.T) {
		var storedRID string
		repo := &mockRepository{
			t:              t,
			getUserByEmail: func(context.Context, string) (*user, error) { return account, nil },
			setPasswordResetEmailCooldown: func(_ context.Context, email string, ttl time.Duration) (bool, error) {
				if email != testEmail || ttl != passwordResetEmailCooldown {
					t.Errorf("unexpected cooldown args: %q %v", email, ttl)
				}
				return true, nil
			},
			storeResetRID: func(_ context.Context, rid string, record resetRID, ttl time.Duration) error {
				storedRID = rid
				want := resetRID{Email: testEmail, IP: testIP, UA: testUA}
				if record != want || ttl != passwordResetVerificationTTL {
					t.Errorf("unexpected store args: record=%+v ttl=%v", record, ttl)
				}
				return nil
			},
		}
		q := &mockQueue{}
		if err := newTestService(repo, q).ResetPasswordInit(t.Context(), input); err != nil {
			t.Fatalf("ResetPasswordInit: %v", err)
		}
		if storedRID == "" {
			t.Fatal("expected non-empty rid")
		}
		if len(q.emails) != 1 {
			t.Fatalf("expected 1 email, got %d", len(q.emails))
		}
		wantURL := "https://app.example.com/reset-password/verify?rid=" + storedRID
		requireEmailContains(t, q.emails[0],
			"Reset your Trimium password",
			account.FirstName, account.LastName, testEmail, testIP, testLocation, testUA, wantURL)
	})

	t.Run("wraps repo and queue errors", func(t *testing.T) {
		repo := &mockRepository{t: t, getUserByEmail: func(context.Context, string) (*user, error) { return nil, sentinel }}
		requireWrapped(t, newTestService(repo, &mockQueue{}).ResetPasswordInit(t.Context(), input), sentinel, "auth: get user by email:")

		repo = &mockRepository{
			t:                             t,
			getUserByEmail:                func(context.Context, string) (*user, error) { return account, nil },
			setPasswordResetEmailCooldown: func(context.Context, string, time.Duration) (bool, error) { return false, sentinel },
		}
		requireWrapped(t, newTestService(repo, &mockQueue{}).ResetPasswordInit(t.Context(), input), sentinel, "auth: set password reset email cooldown:")

		repo = &mockRepository{
			t:                             t,
			getUserByEmail:                func(context.Context, string) (*user, error) { return account, nil },
			setPasswordResetEmailCooldown: func(context.Context, string, time.Duration) (bool, error) { return true, nil },
			storeResetRID:                 func(context.Context, string, resetRID, time.Duration) error { return sentinel },
		}
		requireWrapped(t, newTestService(repo, &mockQueue{}).ResetPasswordInit(t.Context(), input), sentinel, "auth: store reset rid:")

		repo.storeResetRID = func(context.Context, string, resetRID, time.Duration) error { return nil }
		requireWrapped(t, newTestService(repo, &mockQueue{sendErr: sentinel}).ResetPasswordInit(t.Context(), input), sentinel, "auth: enqueue password reset email:")
	})
}

func TestService_ResetPasswordVerify(t *testing.T) {
	record := &resetRID{Email: testEmail, IP: testIP, UA: testUA}
	input := ResetPasswordVerifyInput{RID: "rid-1", IP: testIP, UserAgent: testUA}
	sentinel := errors.New("boom")

	tests := []struct {
		name       string
		record     *resetRID
		getErr     error
		markErr    error
		input      ResetPasswordVerifyInput
		wantErr    error
		wantErrSub string
		wantMarked bool
	}{
		{name: "unknown rid", input: input, wantErr: ErrResetRIDNotFound},
		{name: "ip mismatch", record: record, input: ResetPasswordVerifyInput{RID: "rid-1", IP: "198.51.100.1", UserAgent: testUA}, wantErr: ErrResetRIDMismatch},
		{name: "user agent mismatch", record: record, input: ResetPasswordVerifyInput{RID: "rid-1", IP: testIP, UserAgent: "Chrome on Windows"}, wantErr: ErrResetRIDMismatch},
		{name: "lookup error", getErr: sentinel, input: input, wantErr: sentinel, wantErrSub: "auth: get reset rid:"},
		{name: "mark error", record: record, markErr: sentinel, input: input, wantErr: sentinel, wantErrSub: "auth: mark reset rid verified:", wantMarked: true},
		{name: "success moves record for 10m", record: record, input: input, wantMarked: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockRepository{t: t, getResetRID: func(context.Context, string) (*resetRID, error) { return tt.record, tt.getErr }}
			if tt.wantMarked {
				repo.markResetRIDVerified = func(_ context.Context, rid string, got resetRID, ttl time.Duration) error {
					if rid != tt.input.RID || got != *record || ttl != passwordResetCompletionTTL {
						t.Errorf("unexpected mark args: rid=%q record=%+v ttl=%v", rid, got, ttl)
					}
					return tt.markErr
				}
			}

			err := newTestService(repo, &mockQueue{}).ResetPasswordVerify(t.Context(), tt.input)
			if tt.wantErr != nil {
				requireWrapped(t, err, tt.wantErr, tt.wantErrSub)
				return
			}
			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
		})
	}
}

func TestService_ResetPasswordComplete(t *testing.T) {
	account := sampleAccount(t)
	record := &resetRID{Email: testEmail, IP: testIP, UA: testUA}
	input := ResetPasswordCompleteInput{RID: "rid-1", Password: testNewPass, IP: testIP, Location: testLocation, UserAgent: testUA}
	sentinel := errors.New("boom")

	t.Run("error branches", func(t *testing.T) {
		repo := &mockRepository{t: t, getVerifiedResetRID: func(context.Context, string) (*resetRID, error) { return nil, nil }}
		requireWrapped(t, newTestService(repo, &mockQueue{}).ResetPasswordComplete(t.Context(), input), ErrResetRIDNotFound, "")

		repo = &mockRepository{
			t:                   t,
			getVerifiedResetRID: func(context.Context, string) (*resetRID, error) { return record, nil },
			getUserByEmail:      func(context.Context, string) (*user, error) { return nil, nil },
		}
		requireWrapped(t, newTestService(repo, &mockQueue{}).ResetPasswordComplete(t.Context(), input), ErrResetRIDNotFound, "")

		repo.getUserByEmail = func(context.Context, string) (*user, error) { return account, nil }
		requireWrapped(t, newTestService(repo, &mockQueue{}).ResetPasswordComplete(t.Context(), ResetPasswordCompleteInput{RID: "rid-1", Password: testPass}), ErrPasswordUnchanged, "")

		repo.revokeUserSessions = func(context.Context, string, int64, string) (int64, error) { return 0, sentinel }
		requireWrapped(t, newTestService(repo, &mockQueue{}).ResetPasswordComplete(t.Context(), input), sentinel, "auth: revoke user sessions:")

		repo.revokeUserSessions = func(context.Context, string, int64, string) (int64, error) { return 1, nil }
		repo.updateUserPassword = func(context.Context, string, string, int64) error { return ErrUserNotFound }
		requireWrapped(t, newTestService(repo, &mockQueue{}).ResetPasswordComplete(t.Context(), input), ErrResetRIDNotFound, "")

		repo.updateUserPassword = func(context.Context, string, string, int64) error { return sentinel }
		requireWrapped(t, newTestService(repo, &mockQueue{}).ResetPasswordComplete(t.Context(), input), sentinel, "auth: update user password:")
	})

	t.Run("success revokes sessions before updating password, ignores delete and email errors", func(t *testing.T) {
		var order []string
		var newHash string
		deleted := false
		repo := &mockRepository{
			t:                   t,
			getVerifiedResetRID: func(context.Context, string) (*resetRID, error) { return record, nil },
			getUserByEmail:      func(context.Context, string) (*user, error) { return account, nil },
			revokeUserSessions: func(_ context.Context, uid string, _ int64, reason string) (int64, error) {
				order = append(order, "revoke")
				if uid != testUserID || reason != sessionRevokedReasonPasswordChange {
					t.Errorf("unexpected revoke args: uid=%q reason=%q", uid, reason)
				}
				return 2, nil
			},
			updateUserPassword: func(_ context.Context, email, hash string, _ int64) error {
				order = append(order, "update")
				if email != testEmail {
					t.Errorf("expected email %q, got %q", testEmail, email)
				}
				newHash = hash
				return nil
			},
			deleteVerifiedResetRID: func(_ context.Context, rid string) error {
				deleted = rid == input.RID
				return sentinel
			},
		}
		q := &mockQueue{sendErr: sentinel}

		if err := newTestService(repo, q).ResetPasswordComplete(t.Context(), input); err != nil {
			t.Fatalf("ResetPasswordComplete: %v", err)
		}
		if !slices.Equal(order, []string{"revoke", "update"}) {
			t.Errorf("expected order [revoke update], got %v", order)
		}
		if !deleted {
			t.Error("expected DeleteVerifiedResetRID to be called")
		}
		match, err := crypto.VerifyPassword(testNewPass, newHash)
		if err != nil || !match {
			t.Fatalf("expected updated password hash to verify, match=%v err=%v", match, err)
		}
		if len(q.emails) != 1 {
			t.Fatalf("expected 1 email, got %d", len(q.emails))
		}
		requireEmailContains(t, q.emails[0],
			"Your Trimium password was reset",
			account.FirstName, account.LastName, testEmail, testIP, testLocation, testUA)
	})
}

func TestService_ChangePassword(t *testing.T) {
	account := sampleAccount(t)
	input := ChangePasswordInput{
		UserID:          testUserID,
		SessionID:       testSessionID,
		CurrentPassword: testPass,
		NewPassword:     testNewPass,
		IP:              testIP,
		Location:        testLocation,
		UserAgent:       testUA,
	}
	sentinel := errors.New("boom")

	t.Run("error branches", func(t *testing.T) {
		repo := &mockRepository{t: t, getUserByID: func(context.Context, string) (*user, error) { return nil, nil }}
		requireWrapped(t, newTestService(repo, &mockQueue{}).ChangePassword(t.Context(), input), ErrUserNotFound, "")

		repo.getUserByID = func(context.Context, string) (*user, error) { return nil, sentinel }
		requireWrapped(t, newTestService(repo, &mockQueue{}).ChangePassword(t.Context(), input), sentinel, "auth: get user by id:")

		repo.getUserByID = func(context.Context, string) (*user, error) { return account, nil }
		wrongCurrent := input
		wrongCurrent.CurrentPassword = "WrongPassword1!"
		requireWrapped(t, newTestService(repo, &mockQueue{}).ChangePassword(t.Context(), wrongCurrent), ErrInvalidPassword, "")

		samePass := input
		samePass.NewPassword = testPass
		requireWrapped(t, newTestService(repo, &mockQueue{}).ChangePassword(t.Context(), samePass), ErrPasswordUnchanged, "")

		repo.revokeOtherUserSessions = func(context.Context, string, string, int64, string) (int64, error) { return 0, sentinel }
		requireWrapped(t, newTestService(repo, &mockQueue{}).ChangePassword(t.Context(), input), sentinel, "auth: revoke other sessions:")

		repo.revokeOtherUserSessions = func(context.Context, string, string, int64, string) (int64, error) { return 1, nil }
		repo.updateUserPassword = func(context.Context, string, string, int64) error { return ErrUserNotFound }
		requireWrapped(t, newTestService(repo, &mockQueue{}).ChangePassword(t.Context(), input), ErrUserNotFound, "")

		repo.updateUserPassword = func(context.Context, string, string, int64) error { return sentinel }
		requireWrapped(t, newTestService(repo, &mockQueue{}).ChangePassword(t.Context(), input), sentinel, "auth: update user password:")
	})

	t.Run("success revokes other sessions before updating password and sends email", func(t *testing.T) {
		var order []string
		var newHash string
		repo := &mockRepository{
			t:           t,
			getUserByID: func(context.Context, string) (*user, error) { return account, nil },
			revokeOtherUserSessions: func(_ context.Context, uid, keep string, _ int64, reason string) (int64, error) {
				order = append(order, "revoke")
				if uid != testUserID || keep != testSessionID || reason != sessionRevokedReasonPasswordChange {
					t.Errorf("unexpected revoke args: uid=%q keep=%q reason=%q", uid, keep, reason)
				}
				return 3, nil
			},
			updateUserPassword: func(_ context.Context, email, hash string, _ int64) error {
				order = append(order, "update")
				if email != testEmail {
					t.Errorf("expected email %q, got %q", testEmail, email)
				}
				newHash = hash
				return nil
			},
		}
		q := &mockQueue{sendErr: sentinel}

		if err := newTestService(repo, q).ChangePassword(t.Context(), input); err != nil {
			t.Fatalf("ChangePassword: %v", err)
		}
		if !slices.Equal(order, []string{"revoke", "update"}) {
			t.Errorf("expected order [revoke update], got %v", order)
		}
		match, err := crypto.VerifyPassword(testNewPass, newHash)
		if err != nil || !match {
			t.Fatalf("expected updated password hash to verify, match=%v err=%v", match, err)
		}
		if len(q.emails) != 1 {
			t.Fatalf("expected 1 email, got %d", len(q.emails))
		}
		requireEmailContains(t, q.emails[0],
			"Your Trimium password was changed",
			account.FirstName, account.LastName, testEmail, testIP, testLocation, testUA)
	})
}
