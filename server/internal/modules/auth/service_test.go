package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"server/internal/crypto"
	"server/internal/emailtemplates"
	"server/internal/tasks"
)

type mockRepository struct {
	emailExists       bool
	emailExistsErr    error
	usernameExists    bool
	usernameExistsErr error

	createUserArg *user
	createUserErr error

	signUpOTP          *signUpOTP
	getSignUpOTPErr    error
	storeSignUpOTPErr  error
	updateSignUpOTPErr error
	deleteSignUpOTPErr error

	storeSignUpCalls  int
	storedSignUpOTP   *signUpOTP
	storedSignUpTTL   time.Duration
	updateSignUpCalls int
	updateSignUpArg   *signUpOTP
	deleteSignUpCalls int

	resetPasswordOTP          *resetPasswordOTP
	getResetPasswordOTPErr    error
	storeResetPasswordOTPErr  error
	updateResetPasswordOTPErr error
	deleteResetPasswordOTPErr error
	storeResetPasswordCalls   int
	storedResetPasswordOTP    *resetPasswordOTP
	storedResetPasswordTTL    time.Duration
	updateResetPasswordCalls  int
	updateResetPasswordArg    *resetPasswordOTP
	deleteResetPasswordCalls  int
	updatePasswordErr         error
	updatedPasswordHash       string
	updatePasswordCalls       int
}

func (m *mockRepository) EmailExists(context.Context, string) (bool, error) {
	return m.emailExists, m.emailExistsErr
}

func (m *mockRepository) UsernameExists(context.Context, string) (bool, error) {
	return m.usernameExists, m.usernameExistsErr
}

func (m *mockRepository) CreateUser(_ context.Context, u user) error {
	m.createUserArg = &u
	return m.createUserErr
}

func (m *mockRepository) GetSignUpOTP(context.Context, string) (*signUpOTP, error) {
	if m.getSignUpOTPErr != nil {
		return nil, m.getSignUpOTPErr
	}
	if m.signUpOTP == nil {
		return nil, nil
	}
	// Return a copy: the service mutates the record it receives (e.g. to bump
	// the attempt counter) and must not alias the fixture.
	otp := *m.signUpOTP
	return &otp, nil
}

func (m *mockRepository) StoreSignUpOTP(_ context.Context, _ string, otp signUpOTP, ttl time.Duration) error {
	m.storeSignUpCalls++
	m.storedSignUpOTP = &otp
	m.storedSignUpTTL = ttl
	return m.storeSignUpOTPErr
}

func (m *mockRepository) UpdateSignUpOTP(_ context.Context, _ string, otp signUpOTP) error {
	m.updateSignUpCalls++
	m.updateSignUpArg = &otp
	return m.updateSignUpOTPErr
}

func (m *mockRepository) DeleteSignUpOTP(context.Context, string) error {
	m.deleteSignUpCalls++
	return m.deleteSignUpOTPErr
}

func (m *mockRepository) StoreResetPasswordOTP(
	_ context.Context,
	_ string,
	otp resetPasswordOTP,
	ttl time.Duration,
) error {
	m.storeResetPasswordCalls++
	m.storedResetPasswordOTP = &otp
	m.storedResetPasswordTTL = ttl
	return m.storeResetPasswordOTPErr
}

func (m *mockRepository) GetResetPasswordOTP(context.Context, string) (*resetPasswordOTP, error) {
	if m.getResetPasswordOTPErr != nil {
		return nil, m.getResetPasswordOTPErr
	}
	if m.resetPasswordOTP == nil {
		return nil, nil
	}
	// Return a copy: the service mutates the record it receives (e.g. to bump
	// the attempt counter) and must not alias the fixture.
	otp := *m.resetPasswordOTP
	return &otp, nil
}

func (m *mockRepository) UpdateResetPasswordOTP(_ context.Context, _ string, otp resetPasswordOTP) error {
	m.updateResetPasswordCalls++
	m.updateResetPasswordArg = &otp
	return m.updateResetPasswordOTPErr
}

func (m *mockRepository) DeleteResetPasswordOTP(context.Context, string) error {
	m.deleteResetPasswordCalls++
	return m.deleteResetPasswordOTPErr
}

func (m *mockRepository) UpdatePassword(_ context.Context, _, passwordHash string) error {
	m.updatePasswordCalls++
	m.updatedPasswordHash = passwordHash
	return m.updatePasswordErr
}

type mockQueue struct {
	err      error
	payloads []tasks.EmailPayload
}

func (m *mockQueue) SendEmail(_ context.Context, payload tasks.EmailPayload) error {
	m.payloads = append(m.payloads, payload)
	return m.err
}

func TestNewService(t *testing.T) {
	if svc := NewService(&mockRepository{}, &mockQueue{}); svc == nil {
		t.Fatal("expected NewService to return a non-nil service")
	}
}

func TestService_SignUpInit(t *testing.T) {
	const email = "user@example.com"

	tests := []struct {
		name       string
		repo       *mockRepository
		queue      *mockQueue
		wantErr    error
		wantErrSub string
	}{
		{
			name:  "stores otp and enqueues email",
			repo:  &mockRepository{},
			queue: &mockQueue{},
		},
		{
			name:    "email already registered",
			repo:    &mockRepository{emailExists: true},
			queue:   &mockQueue{},
			wantErr: ErrEmailAlreadyRegistered,
		},
		{
			name:       "email check fails",
			repo:       &mockRepository{emailExistsErr: errors.New("mongo down")},
			queue:      &mockQueue{},
			wantErrSub: "auth: check email",
		},
		{
			name:       "storing otp fails",
			repo:       &mockRepository{storeSignUpOTPErr: errors.New("redis down")},
			queue:      &mockQueue{},
			wantErrSub: "auth: store signup otp",
		},
		{
			name:       "enqueuing email fails",
			repo:       &mockRepository{},
			queue:      &mockQueue{err: errors.New("broker down")},
			wantErrSub: "auth: enqueue signup otp email",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewService(tt.repo, tt.queue)

			err := svc.SignUpInit(t.Context(), email, "1.2.3.4", "London", "Mozilla/5.0")

			if tt.wantErr != nil || tt.wantErrSub != "" {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				if tt.wantErrSub != "" && !strings.Contains(err.Error(), tt.wantErrSub) {
					t.Fatalf("expected error containing %q, got %q", tt.wantErrSub, err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}

			if tt.repo.storeSignUpCalls != 1 {
				t.Fatalf("expected otp to be stored once, got %d calls", tt.repo.storeSignUpCalls)
			}
			stored := tt.repo.storedSignUpOTP
			if stored == nil {
				t.Fatal("expected stored otp record")
			}
			if len(stored.OTP) != signUpOTPLength {
				t.Errorf("expected otp length %d, got %d", signUpOTPLength, len(stored.OTP))
			}
			if stored.Status != notVerified {
				t.Errorf("expected status %q, got %q", notVerified, stored.Status)
			}
			if stored.Attempts != 0 {
				t.Errorf("expected zero attempts, got %d", stored.Attempts)
			}
			if tt.repo.storedSignUpTTL != otpVerificationTTL {
				t.Errorf("expected ttl %v, got %v", otpVerificationTTL, tt.repo.storedSignUpTTL)
			}

			if len(tt.queue.payloads) != 1 {
				t.Fatalf("expected exactly one email enqueued, got %d", len(tt.queue.payloads))
			}
			payload := tt.queue.payloads[0]
			if len(payload.ToEmail) != 1 || payload.ToEmail[0] != email {
				t.Errorf("expected recipient %q, got %v", email, payload.ToEmail)
			}
			wantSubject, _, _ := emailtemplates.SignUpOTPEmail(emailtemplates.SignUpOTPData{})
			if payload.Subject != wantSubject {
				t.Errorf("expected signup subject %q, got %q", wantSubject, payload.Subject)
			}
			if !strings.Contains(payload.HTMLBody, stored.OTP) {
				t.Errorf("expected email body to contain the stored otp %q", stored.OTP)
			}
			if !strings.Contains(payload.HTMLBody, email) {
				t.Errorf("expected email body to contain %q", email)
			}
		})
	}
}

func TestService_SignUpInit_EmailBodyCarriesRequestContext(t *testing.T) {
	repo := &mockRepository{}
	queue := &mockQueue{}
	svc := NewService(repo, queue)

	if err := svc.SignUpInit(t.Context(), "user@example.com", "81.2.69.142", "London", "Mozilla/5.0"); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	body := queue.payloads[0].HTMLBody
	for _, want := range []string{"81.2.69.142", "London", "Mozilla/5.0"} {
		if !strings.Contains(body, want) {
			t.Errorf("expected email body to contain %q", want)
		}
	}
}

func TestService_SignUpVerify(t *testing.T) {
	tests := []struct {
		name       string
		repo       *mockRepository
		otp        string
		wantErr    error
		wantErrSub string
	}{
		{
			name:    "correct otp marks record verified",
			repo:    &mockRepository{signUpOTP: &signUpOTP{OTP: "ABC123", Attempts: 0, Status: notVerified}},
			otp:     "ABC123",
			wantErr: nil,
		},
		{
			name:    "wrong otp below attempt limit",
			repo:    &mockRepository{signUpOTP: &signUpOTP{OTP: "ABC123", Attempts: 0, Status: notVerified}},
			otp:     "000000",
			wantErr: ErrInvalidOTP,
		},
		{
			name:    "wrong otp exhausting attempts",
			repo:    &mockRepository{signUpOTP: &signUpOTP{OTP: "ABC123", Attempts: maxVerificationAttempts - 1, Status: notVerified}},
			otp:     "000000",
			wantErr: ErrMaxVerificationAttempts,
		},
		{
			name:       "get record fails",
			repo:       &mockRepository{getSignUpOTPErr: errors.New("redis down")},
			otp:        "ABC123",
			wantErrSub: "auth: get signup otp",
		},
		{
			name:       "marking verified fails",
			repo:       &mockRepository{signUpOTP: &signUpOTP{OTP: "ABC123"}, storeSignUpOTPErr: errors.New("redis down")},
			otp:        "ABC123",
			wantErrSub: "auth: mark signup verified",
		},
		{
			name:       "deleting exhausted record fails",
			repo:       &mockRepository{signUpOTP: &signUpOTP{OTP: "ABC123", Attempts: maxVerificationAttempts - 1}, deleteSignUpOTPErr: errors.New("redis down")},
			otp:        "000000",
			wantErrSub: "auth: delete exhausted signup otp",
		},
		{
			name:       "updating attempts fails",
			repo:       &mockRepository{signUpOTP: &signUpOTP{OTP: "ABC123"}, updateSignUpOTPErr: errors.New("redis down")},
			otp:        "000000",
			wantErrSub: "auth: update signup otp attempts",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewService(tt.repo, &mockQueue{})

			err := svc.SignUpVerify(t.Context(), "user@example.com", tt.otp)

			if tt.wantErrSub != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErrSub) {
					t.Fatalf("expected error containing %q, got %v", tt.wantErrSub, err)
				}
				return
			}

			switch {
			case tt.wantErr == nil:
				if err != nil {
					t.Fatalf("expected nil error, got %v", err)
				}
				if tt.repo.updateSignUpCalls != 0 && tt.repo.storedSignUpOTP == nil {
					t.Fatal("expected the record to be re-stored as verified")
				}
				if tt.repo.storedSignUpOTP != nil {
					if tt.repo.storedSignUpOTP.Status != verified {
						t.Errorf("expected status %q, got %q", verified, tt.repo.storedSignUpOTP.Status)
					}
					if tt.repo.storedSignUpTTL != accountCreationTTL {
						t.Errorf("expected ttl %v, got %v", accountCreationTTL, tt.repo.storedSignUpTTL)
					}
				}

			case errors.Is(tt.wantErr, ErrInvalidOTP):
				if err == nil || !errors.Is(err, ErrInvalidOTP) {
					t.Fatalf("expected ErrInvalidOTP, got %v", err)
				}
				if tt.repo.updateSignUpCalls != 1 {
					t.Fatalf("expected attempts to be updated once, got %d", tt.repo.updateSignUpCalls)
				}
				if got := tt.repo.updateSignUpArg.Attempts; got != tt.repo.signUpOTP.Attempts+1 {
					t.Errorf("expected attempts incremented to %d, got %d", tt.repo.signUpOTP.Attempts+1, got)
				}

			case errors.Is(tt.wantErr, ErrMaxVerificationAttempts):
				if err == nil || !errors.Is(err, ErrMaxVerificationAttempts) {
					t.Fatalf("expected ErrMaxVerificationAttempts, got %v", err)
				}
				if tt.repo.deleteSignUpCalls != 1 {
					t.Errorf("expected record to be deleted once, got %d", tt.repo.deleteSignUpCalls)
				}
				if tt.repo.updateSignUpCalls != 0 {
					t.Errorf("expected no attempt update after exhaustion, got %d", tt.repo.updateSignUpCalls)
				}
			}
		})
	}
}

func TestService_SignUpVerify_CorrectOTPKeepsAttempts(t *testing.T) {
	repo := &mockRepository{signUpOTP: &signUpOTP{OTP: "ABC123", Attempts: 2, Status: notVerified}}
	svc := NewService(repo, &mockQueue{})

	if err := svc.SignUpVerify(t.Context(), "user@example.com", "ABC123"); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if repo.storedSignUpOTP.Attempts != 2 {
		t.Errorf("expected attempts to stay at 2, got %d", repo.storedSignUpOTP.Attempts)
	}
}

func TestService_SignUpCreate(t *testing.T) {
	const (
		firstName = "Jane"
		lastName  = "Doe"
		email     = "user@example.com"
		username  = "jane-doe"
		password  = "Str0ng!Pass"
	)

	verifiedRecord := &signUpOTP{OTP: "ABC123", Attempts: 0, Status: verified}

	tests := []struct {
		name       string
		repo       *mockRepository
		wantErr    error
		wantErrSub string
	}{
		{
			name: "creates the user with a hashed password",
			repo: &mockRepository{signUpOTP: verifiedRecord},
		},
		{
			name:    "signup otp missing",
			repo:    &mockRepository{getSignUpOTPErr: ErrSignUpOTPNotFound},
			wantErr: ErrSignUpNotVerified,
		},
		{
			name:       "signup otp lookup fails",
			repo:       &mockRepository{getSignUpOTPErr: errors.New("redis down")},
			wantErrSub: "auth: get signup otp",
		},
		{
			name:    "signup not verified",
			repo:    &mockRepository{signUpOTP: &signUpOTP{OTP: "ABC123", Status: notVerified}},
			wantErr: ErrSignUpNotVerified,
		},
		{
			name:    "email already registered",
			repo:    &mockRepository{signUpOTP: verifiedRecord, emailExists: true},
			wantErr: ErrEmailAlreadyRegistered,
		},
		{
			name:       "email check fails",
			repo:       &mockRepository{signUpOTP: verifiedRecord, emailExistsErr: errors.New("mongo down")},
			wantErrSub: "auth: check email",
		},
		{
			name:    "username already taken",
			repo:    &mockRepository{signUpOTP: verifiedRecord, usernameExists: true},
			wantErr: ErrUsernameAlreadyTaken,
		},
		{
			name:       "username check fails",
			repo:       &mockRepository{signUpOTP: verifiedRecord, usernameExistsErr: errors.New("mongo down")},
			wantErrSub: "auth: check username",
		},
		{
			name:       "create user fails",
			repo:       &mockRepository{signUpOTP: verifiedRecord, createUserErr: errors.New("mongo down")},
			wantErrSub: "auth: create user",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewService(tt.repo, &mockQueue{})

			err := svc.SignUpCreate(t.Context(), firstName, lastName, email, username, password)

			if tt.wantErr != nil || tt.wantErrSub != "" {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				if tt.wantErrSub != "" && !strings.Contains(err.Error(), tt.wantErrSub) {
					t.Fatalf("expected error containing %q, got %q", tt.wantErrSub, err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
			created := tt.repo.createUserArg
			if created == nil {
				t.Fatal("expected user to be created")
			}
			if created.FirstName != firstName || created.LastName != lastName ||
				created.Email != email || created.Username != username {
				t.Errorf("unexpected user record: %+v", created)
			}
			if created.PasswordHash == "" || created.PasswordHash == password {
				t.Error("expected the password to be stored as a real hash")
			}
			ok, err := crypto.VerifyPassword(password, created.PasswordHash)
			if err != nil || !ok {
				t.Errorf("expected stored hash to verify against the password (ok=%v err=%v)", ok, err)
			}
			if created.CreatedAt <= 0 || created.UpdatedAt != created.CreatedAt {
				t.Errorf("expected matching positive timestamps, got created=%d updated=%d", created.CreatedAt, created.UpdatedAt)
			}
		})
	}
}

func TestService_ResetPasswordInit(t *testing.T) {
	const email = "user@example.com"

	tests := []struct {
		name       string
		repo       *mockRepository
		queue      *mockQueue
		wantErr    error
		wantErrSub string
	}{
		{
			name:  "stores otp and enqueues email",
			repo:  &mockRepository{emailExists: true},
			queue: &mockQueue{},
		},
		{
			name:    "email not found",
			repo:    &mockRepository{},
			queue:   &mockQueue{},
			wantErr: ErrEmailNotFound,
		},
		{
			name:       "email check fails",
			repo:       &mockRepository{emailExistsErr: errors.New("mongo down")},
			queue:      &mockQueue{},
			wantErrSub: "auth: check email",
		},
		{
			name:       "storing otp fails",
			repo:       &mockRepository{emailExists: true, storeResetPasswordOTPErr: errors.New("redis down")},
			queue:      &mockQueue{},
			wantErrSub: "auth: store reset password otp",
		},
		{
			name:       "enqueuing email fails",
			repo:       &mockRepository{emailExists: true},
			queue:      &mockQueue{err: errors.New("broker down")},
			wantErrSub: "auth: enqueue reset password otp email",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewService(tt.repo, tt.queue)

			err := svc.ResetPasswordInit(t.Context(), email, "1.2.3.4", "London", "Mozilla/5.0")

			if tt.wantErr != nil || tt.wantErrSub != "" {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				if tt.wantErrSub != "" && !strings.Contains(err.Error(), tt.wantErrSub) {
					t.Fatalf("expected error containing %q, got %q", tt.wantErrSub, err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}

			if tt.repo.storeResetPasswordCalls != 1 {
				t.Fatalf("expected otp to be stored once, got %d calls", tt.repo.storeResetPasswordCalls)
			}
			stored := tt.repo.storedResetPasswordOTP
			if stored == nil {
				t.Fatal("expected stored otp record")
			}
			if len(stored.OTP) != resetPasswordOTPLength {
				t.Errorf("expected otp length %d, got %d", resetPasswordOTPLength, len(stored.OTP))
			}
			if stored.Status != notVerified || stored.Attempts != 0 {
				t.Errorf("unexpected stored record: %+v", stored)
			}
			if tt.repo.storedResetPasswordTTL != otpVerificationTTL {
				t.Errorf("expected ttl %v, got %v", otpVerificationTTL, tt.repo.storedResetPasswordTTL)
			}

			if len(tt.queue.payloads) != 1 {
				t.Fatalf("expected exactly one email enqueued, got %d", len(tt.queue.payloads))
			}
			payload := tt.queue.payloads[0]
			if payload.Subject != "Your Trimium password reset code" {
				t.Errorf("expected reset subject, got %q", payload.Subject)
			}
			if !strings.Contains(payload.HTMLBody, stored.OTP) {
				t.Errorf("expected email body to contain the stored otp %q", stored.OTP)
			}
		})
	}
}

func TestService_ResetPasswordVerify(t *testing.T) {
	tests := []struct {
		name       string
		repo       *mockRepository
		otp        string
		wantErr    error
		wantErrSub string
	}{
		{
			name:    "correct otp marks record verified",
			repo:    &mockRepository{resetPasswordOTP: &resetPasswordOTP{OTP: "ABC123", Status: notVerified}},
			otp:     "ABC123",
			wantErr: nil,
		},
		{
			name:    "wrong otp below attempt limit",
			repo:    &mockRepository{resetPasswordOTP: &resetPasswordOTP{OTP: "ABC123", Attempts: 0}},
			otp:     "000000",
			wantErr: ErrInvalidOTP,
		},
		{
			name:    "wrong otp exhausting attempts",
			repo:    &mockRepository{resetPasswordOTP: &resetPasswordOTP{OTP: "ABC123", Attempts: maxVerificationAttempts - 1}},
			otp:     "000000",
			wantErr: ErrMaxVerificationAttempts,
		},
		{
			name:       "get record fails",
			repo:       &mockRepository{getResetPasswordOTPErr: errors.New("redis down")},
			otp:        "ABC123",
			wantErrSub: "auth: get reset password otp",
		},
		{
			name:       "marking verified fails",
			repo:       &mockRepository{resetPasswordOTP: &resetPasswordOTP{OTP: "ABC123"}, storeResetPasswordOTPErr: errors.New("redis down")},
			otp:        "ABC123",
			wantErrSub: "auth: mark reset password verified",
		},
		{
			name:       "deleting exhausted record fails",
			repo:       &mockRepository{resetPasswordOTP: &resetPasswordOTP{OTP: "ABC123", Attempts: maxVerificationAttempts - 1}, deleteResetPasswordOTPErr: errors.New("redis down")},
			otp:        "000000",
			wantErrSub: "auth: delete exhausted reset password otp",
		},
		{
			name:       "updating attempts fails",
			repo:       &mockRepository{resetPasswordOTP: &resetPasswordOTP{OTP: "ABC123"}, updateResetPasswordOTPErr: errors.New("redis down")},
			otp:        "000000",
			wantErrSub: "auth: update reset password otp attempts",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewService(tt.repo, &mockQueue{})

			err := svc.ResetPasswordVerify(t.Context(), "user@example.com", tt.otp)

			if tt.wantErrSub != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErrSub) {
					t.Fatalf("expected error containing %q, got %v", tt.wantErrSub, err)
				}
				return
			}

			switch {
			case tt.wantErr == nil:
				if err != nil {
					t.Fatalf("expected nil error, got %v", err)
				}
				if tt.repo.storedResetPasswordOTP == nil {
					t.Fatal("expected the record to be re-stored as verified")
				}
				if tt.repo.storedResetPasswordOTP.Status != verified {
					t.Errorf("expected status %q, got %q", verified, tt.repo.storedResetPasswordOTP.Status)
				}
				if tt.repo.storedResetPasswordTTL != resetPasswordTTL {
					t.Errorf("expected ttl %v, got %v", resetPasswordTTL, tt.repo.storedResetPasswordTTL)
				}

			case errors.Is(tt.wantErr, ErrInvalidOTP):
				if err == nil || !errors.Is(err, ErrInvalidOTP) {
					t.Fatalf("expected ErrInvalidOTP, got %v", err)
				}
				if tt.repo.updateResetPasswordCalls != 1 {
					t.Fatalf("expected attempts to be updated once, got %d", tt.repo.updateResetPasswordCalls)
				}
				if got := tt.repo.updateResetPasswordArg.Attempts; got != tt.repo.resetPasswordOTP.Attempts+1 {
					t.Errorf("expected attempts incremented to %d, got %d", tt.repo.resetPasswordOTP.Attempts+1, got)
				}

			case errors.Is(tt.wantErr, ErrMaxVerificationAttempts):
				if err == nil || !errors.Is(err, ErrMaxVerificationAttempts) {
					t.Fatalf("expected ErrMaxVerificationAttempts, got %v", err)
				}
				if tt.repo.deleteResetPasswordCalls != 1 {
					t.Errorf("expected record to be deleted once, got %d", tt.repo.deleteResetPasswordCalls)
				}
			}
		})
	}
}

func TestService_ResetPassword(t *testing.T) {
	const (
		email    = "user@example.com"
		password = "Str0ng!Pass"
	)

	verifiedRecord := &resetPasswordOTP{OTP: "ABC123", Attempts: 0, Status: verified}

	tests := []struct {
		name       string
		repo       *mockRepository
		wantErr    error
		wantErrSub string
	}{
		{
			name: "updates password and cleans up the otp record",
			repo: &mockRepository{resetPasswordOTP: verifiedRecord, emailExists: true},
		},
		{
			name:    "verification record missing",
			repo:    &mockRepository{getResetPasswordOTPErr: ErrResetPasswordOTPNotFound},
			wantErr: ErrResetPasswordNotVerified,
		},
		{
			name:       "verification lookup fails",
			repo:       &mockRepository{getResetPasswordOTPErr: errors.New("redis down")},
			wantErrSub: "auth: get reset password otp",
		},
		{
			name:    "reset not verified",
			repo:    &mockRepository{resetPasswordOTP: &resetPasswordOTP{OTP: "ABC123", Status: notVerified}},
			wantErr: ErrResetPasswordNotVerified,
		},
		{
			name:    "email no longer exists",
			repo:    &mockRepository{resetPasswordOTP: verifiedRecord},
			wantErr: ErrEmailNotFound,
		},
		{
			name:       "email check fails",
			repo:       &mockRepository{resetPasswordOTP: verifiedRecord, emailExistsErr: errors.New("mongo down")},
			wantErrSub: "auth: check email",
		},
		{
			name:       "password update fails",
			repo:       &mockRepository{resetPasswordOTP: verifiedRecord, emailExists: true, updatePasswordErr: errors.New("mongo down")},
			wantErrSub: "auth: update password",
		},
		{
			name:       "cleanup fails",
			repo:       &mockRepository{resetPasswordOTP: verifiedRecord, emailExists: true, deleteResetPasswordOTPErr: errors.New("redis down")},
			wantErrSub: "auth: cleanup reset password otp",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewService(tt.repo, &mockQueue{})

			err := svc.ResetPassword(t.Context(), email, password)

			if tt.wantErr != nil || tt.wantErrSub != "" {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				if tt.wantErrSub != "" && !strings.Contains(err.Error(), tt.wantErrSub) {
					t.Fatalf("expected error containing %q, got %q", tt.wantErrSub, err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
			if tt.repo.updatePasswordCalls != 1 {
				t.Errorf("expected password update once, got %d calls", tt.repo.updatePasswordCalls)
			}
			ok, err := crypto.VerifyPassword(password, tt.repo.updatedPasswordHash)
			if err != nil || !ok {
				t.Errorf("expected updated hash to verify against the password (ok=%v err=%v)", ok, err)
			}
			if tt.repo.deleteResetPasswordCalls != 1 {
				t.Errorf("expected otp record cleanup once, got %d calls", tt.repo.deleteResetPasswordCalls)
			}
		})
	}
}

func TestService_ResetPassword_UpdateFailureSkipsCleanup(t *testing.T) {
	repo := &mockRepository{
		resetPasswordOTP:  &resetPasswordOTP{OTP: "ABC123", Status: verified},
		emailExists:       true,
		updatePasswordErr: errors.New("mongo down"),
	}
	svc := NewService(repo, &mockQueue{})

	if err := svc.ResetPassword(t.Context(), "user@example.com", "Str0ng!Pass"); err == nil {
		t.Fatal("expected error, got nil")
	}

	if repo.deleteResetPasswordCalls != 0 {
		t.Errorf("expected no cleanup after failed password update, got %d calls", repo.deleteResetPasswordCalls)
	}
}
