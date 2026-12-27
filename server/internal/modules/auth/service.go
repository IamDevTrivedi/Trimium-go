package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/crypto"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/emailtemplates"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/logger"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/pagination"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/queue"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/tasks"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/validation"
)

type SignUpInitInput struct {
	Email     string
	IP        string
	Location  string
	UserAgent string
}

type SignUpVerifyInput struct {
	CID       string
	IP        string
	UserAgent string
}

type CreateUserInput struct {
	CID       string
	FirstName string
	LastName  string
	Username  string
	Password  string
}

type CheckUsernameAvailabilityInput struct {
	Username string
}

type UsernameAvailabilityResponse struct {
	Username  string `json:"username"`
	Available bool   `json:"available"`
}

type SignInInput struct {
	Email     string
	Password  string
	IP        string
	Location  string
	UserAgent string
}

type SignInResponse struct {
	DeviceName   string `json:"device_name,omitempty"`
	Flow         string `json:"flow"`
	AccessToken  string `json:"access_token,omitempty"`
	RefreshToken string `json:"-"`
	SessionID    string `json:"-"`
}

type SignInWithMFAInput struct {
	Email     string
	Password  string
	Code      string
	IP        string
	Location  string
	UserAgent string
}

type RefreshInput struct {
	RefreshToken string
}

type RefreshResponse struct {
	AccessToken     string        `json:"access_token"`
	RefreshToken    string        `json:"-"`
	RefreshTokenTTL time.Duration `json:"-"`
}

type SignOutInput struct {
	SessionID string
}

type SignOutSessionInput struct {
	UserID    string
	SessionID string
}

type SignOutEmailInput struct {
	Signature string
}

type SignOutOthersInput struct {
	UserID    string
	SessionID string
}

type SignOutOthersResponse struct {
	SignedOut int64 `json:"signed_out"`
}

type GetSessionsInput struct {
	UserID    string
	SessionID string
	Page      int
	Limit     int
}

type SessionResponse struct {
	ID            string  `json:"id"`
	UserAgent     string  `json:"useragent"`
	IP            string  `json:"ip"`
	Geolocation   string  `json:"geolocation"`
	CreatedAt     int64   `json:"created_at"`
	LastActiveAt  int64   `json:"last_active_at"`
	AbsExpiry     int64   `json:"abs_expiry"`
	RevokedAt     *int64  `json:"revoked_at"`
	RevokedReason *string `json:"revoked_reason"`
	Current       bool    `json:"current"`
}

type GetSessionsResponse struct {
	ActiveSessions   []SessionResponse   `json:"active_sessions"`
	PreviousSessions []SessionResponse   `json:"previous_sessions"`
	Pagination       pagination.Metadata `json:"pagination"`
}

type MFAInitInput struct {
	UserID     string
	DeviceName string
	Password   string
}

type MFAInitResponse struct {
	Secret string `json:"secret"`
	URL    string `json:"url"`
}

type MFAVerifyInput struct {
	UserID    string
	Code      string
	IP        string
	Location  string
	UserAgent string
}

type MFAVerifyResponse struct {
	RecoveryCodes []string `json:"recovery_codes"`
}

type MFAOffInput struct {
	UserID    string
	Code      string
	Password  string
	IP        string
	Location  string
	UserAgent string
}

type MFAOffResponse struct {
	TurnedOff bool `json:"turned_off"`
}

type MFAForgotInput struct {
	Email        string
	Password     string
	RecoveryCode string
	IP           string
	Location     string
	UserAgent    string
}

type MFAStateInput struct {
	UserID string
}

type MFAStateResponse struct {
	MFAEnabled bool   `json:"mfa_enabled"`
	DeviceName string `json:"device_name,omitempty"`
}

type ChangePasswordInput struct {
	UserID          string
	SessionID       string
	CurrentPassword string
	NewPassword     string
	IP              string
	Location        string
	UserAgent       string
}

type ResetPasswordInitInput struct {
	Email     string
	IP        string
	Location  string
	UserAgent string
}

type ResetPasswordVerifyInput struct {
	RID       string
	IP        string
	UserAgent string
}

type ResetPasswordCompleteInput struct {
	RID       string
	Password  string
	IP        string
	Location  string
	UserAgent string
}

var (
	ErrSignUpCIDNotFound      = errors.New("auth: signup cid not found")
	ErrSignUpCIDMismatch      = errors.New("auth: signup cid does not match the request")
	ErrEmailAlreadyRegistered = errors.New("auth: email already registered")
	ErrUsernameAlreadyTaken   = errors.New("auth: username already taken")

	ErrInvalidCredentials = errors.New("auth: invalid email or password")
	ErrInvalidPassword    = errors.New("auth: invalid password")

	ErrRefreshTokenInvalid = errors.New("auth: refresh token is invalid or expired")
	ErrRefreshTokenReused  = errors.New("auth: refresh token was already used")

	ErrSessionNotActive = errors.New("auth: session not found or no longer active")

	ErrSignOutTokenInvalid = errors.New("auth: sign-out token is invalid or expired")

	ErrMFAAlreadyEnabled    = errors.New("auth: mfa is already enabled")
	ErrMFANotStarted        = errors.New("auth: mfa setup has not started")
	ErrMFAEnrollmentExpired = errors.New("auth: mfa setup has expired")
	ErrMFAInvalidCode       = errors.New("auth: mfa code is invalid")

	ErrMFANotEnabled          = errors.New("auth: mfa is not enabled")
	ErrMFAInvalidRecoveryCode = errors.New("auth: mfa recovery code is invalid")

	ErrResetRIDNotFound  = errors.New("auth: reset rid not found")
	ErrResetRIDMismatch  = errors.New("auth: reset rid does not match the request")
	ErrPasswordUnchanged = errors.New("auth: new password is the same as the current password")
	ErrUserNotFound      = errors.New("auth: user not found")
)

type Service interface {
	SignUpInit(ctx context.Context, input SignUpInitInput) error
	SignUpVerify(ctx context.Context, input SignUpVerifyInput) error
	CreateUser(ctx context.Context, input CreateUserInput) error
	CheckUsernameAvailability(ctx context.Context, input CheckUsernameAvailabilityInput) (*UsernameAvailabilityResponse, error)
	SignIn(ctx context.Context, input SignInInput) (*SignInResponse, error)
	SignInWithMFA(ctx context.Context, input SignInWithMFAInput) (*SignInResponse, error)
	Refresh(ctx context.Context, input RefreshInput) (*RefreshResponse, error)
	SignOut(ctx context.Context, input SignOutInput) error
	SignOutSession(ctx context.Context, input SignOutSessionInput) error
	SignOutEmail(ctx context.Context, input SignOutEmailInput) error
	SignOutOthers(ctx context.Context, input SignOutOthersInput) (*SignOutOthersResponse, error)
	GetSessions(ctx context.Context, input GetSessionsInput) (*GetSessionsResponse, error)
	MFAInit(ctx context.Context, input MFAInitInput) (*MFAInitResponse, error)
	MFAVerify(ctx context.Context, input MFAVerifyInput) (*MFAVerifyResponse, error)
	MFAOff(ctx context.Context, input MFAOffInput) (*MFAOffResponse, error)
	MFAForgot(ctx context.Context, input MFAForgotInput) error
	MFAState(ctx context.Context, input MFAStateInput) (*MFAStateResponse, error)
	ResetPasswordInit(ctx context.Context, input ResetPasswordInitInput) error
	ResetPasswordVerify(ctx context.Context, input ResetPasswordVerifyInput) error
	ResetPasswordComplete(ctx context.Context, input ResetPasswordCompleteInput) error
	ChangePassword(ctx context.Context, input ChangePasswordInput) error
}

type service struct {
	repo               Repository
	queue              queue.Queue
	frontendAppURL     string
	accessTokenSecret  string
	mfaEncryptionKey   string
	emailSignOutSecret string
}

func NewService(repo Repository, q queue.Queue, frontendAppURL, accessTokenSecret, mfaEncryptionKey, emailSignOutSecret string) Service {
	return &service{
		repo:               repo,
		queue:              q,
		frontendAppURL:     frontendAppURL,
		accessTokenSecret:  accessTokenSecret,
		mfaEncryptionKey:   mfaEncryptionKey,
		emailSignOutSecret: emailSignOutSecret,
	}
}

func (s *service) SignUpInit(ctx context.Context, input SignUpInitInput) error {
	user, err := s.repo.GetUserByEmail(ctx, input.Email)
	if err != nil {
		return fmt.Errorf("auth: get user by email: %w", err)
	}

	if user != nil {
		subject, htmlBody, err := emailtemplates.SignUpAttemptEmail(emailtemplates.SignUpAttemptData{
			FirstName: user.FirstName,
			LastName:  user.LastName,
			Email:     input.Email,
			IP:        input.IP,
			Location:  input.Location,
			UserAgent: input.UserAgent,
		})
		if err != nil {
			return fmt.Errorf("auth: render signup attempt email: %w", err)
		}

		if err := s.queue.SendEmail(ctx, tasks.EmailPayload{
			ToEmail:  []string{input.Email},
			Subject:  subject,
			HTMLBody: htmlBody,
		}); err != nil {
			return fmt.Errorf("auth: enqueue signup attempt email: %w", err)
		}

		return nil
	}

	cid, err := crypto.NewUUID()
	if err != nil {
		return fmt.Errorf("auth: generate signup cid: %w", err)
	}

	record := signUpCID{
		Email: input.Email,
		IP:    input.IP,
		UA:    input.UserAgent,
	}
	if err := s.repo.StoreSignUpCID(ctx, cid, record, accountVerificationTTL); err != nil {
		return fmt.Errorf("auth: store signup cid: %w", err)
	}

	subject, htmlBody, err := emailtemplates.SignUpVerifyEmail(emailtemplates.SignUpVerifyData{
		Email:     input.Email,
		IP:        input.IP,
		Location:  input.Location,
		UserAgent: input.UserAgent,
		VerifyURL: strings.TrimSuffix(s.frontendAppURL, "/") + "/signup/verify?cid=" + cid,
	})
	if err != nil {
		return fmt.Errorf("auth: render signup verify email: %w", err)
	}

	if err := s.queue.SendEmail(ctx, tasks.EmailPayload{
		ToEmail:  []string{input.Email},
		Subject:  subject,
		HTMLBody: htmlBody,
	}); err != nil {
		return fmt.Errorf("auth: enqueue signup verify email: %w", err)
	}

	return nil
}

func (s *service) SignUpVerify(ctx context.Context, input SignUpVerifyInput) error {
	record, err := s.repo.GetSignUpCID(ctx, input.CID)
	if err != nil {
		return fmt.Errorf("auth: get signup cid: %w", err)
	}
	if record == nil {
		return ErrSignUpCIDNotFound
	}

	if record.IP != input.IP || record.UA != input.UserAgent {
		return ErrSignUpCIDMismatch
	}

	if err := s.repo.MarkSignUpCIDVerified(ctx, input.CID, *record, accountCreationTTL); err != nil {
		return fmt.Errorf("auth: mark signup cid verified: %w", err)
	}

	return nil
}

func (s *service) CreateUser(ctx context.Context, input CreateUserInput) error {
	record, err := s.repo.GetVerifiedSignUpCID(ctx, input.CID)
	if err != nil {
		return fmt.Errorf("auth: get verified signup cid: %w", err)
	}
	if record == nil {
		return ErrSignUpCIDNotFound
	}

	existing, err := s.repo.GetUserByEmail(ctx, record.Email)
	if err != nil {
		return fmt.Errorf("auth: get user by email: %w", err)
	}
	if existing != nil {
		return ErrEmailAlreadyRegistered
	}

	taken, err := s.repo.UsernameExists(ctx, input.Username)
	if err != nil {
		return fmt.Errorf("auth: check username: %w", err)
	}
	if taken {
		return ErrUsernameAlreadyTaken
	}

	passwordHash, err := crypto.HashPassword(input.Password)
	if err != nil {
		return fmt.Errorf("auth: hash password: %w", err)
	}

	now := time.Now().UnixMilli()

	err = s.repo.CreateUser(ctx, user{
		FirstName:    input.FirstName,
		LastName:     input.LastName,
		Email:        record.Email,
		Username:     input.Username,
		PasswordHash: passwordHash,
		CreatedAt:    now,
		UpdatedAt:    now,
	})
	if errors.Is(err, errDuplicateUser) {
		dup, lookupErr := s.repo.GetUserByEmail(ctx, record.Email)
		if lookupErr != nil {
			return fmt.Errorf("auth: get user by email: %w", lookupErr)
		}
		if dup != nil {
			return ErrEmailAlreadyRegistered
		}

		return ErrUsernameAlreadyTaken
	}
	if err != nil {
		return err
	}

	// The account exists now, so a leftover record only lives until its TTL
	// and cannot create a second account.
	if err := s.repo.DeleteVerifiedSignUpCID(ctx, input.CID); err != nil {
		logger.Get().Error("auth: delete verified signup cid", "cid", input.CID, "error", err)
	}

	return nil
}

func (s *service) CheckUsernameAvailability(ctx context.Context, input CheckUsernameAvailabilityInput) (*UsernameAvailabilityResponse, error) {
	taken, err := s.repo.UsernameExists(ctx, input.Username)
	if err != nil {
		return nil, fmt.Errorf("auth: check username availability: %w", err)
	}

	return &UsernameAvailabilityResponse{
		Username:  input.Username,
		Available: !taken,
	}, nil
}

func (s *service) SignIn(ctx context.Context, input SignInInput) (*SignInResponse, error) {
	existing, err := s.repo.GetUserByEmail(ctx, input.Email)
	if err != nil {
		return nil, fmt.Errorf("auth: get user by email: %w", err)
	}

	// An unknown email costs the same Argon2id work as a wrong password,
	// so the response time does not reveal which emails have accounts.
	if existing == nil {
		if _, err := crypto.HashPassword(dummyPassword); err != nil {
			return nil, fmt.Errorf("auth: hash dummy password: %w", err)
		}

		return nil, ErrInvalidCredentials
	}

	match, err := crypto.VerifyPassword(input.Password, existing.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("auth: verify password: %w", err)
	}
	if !match {
		return nil, ErrInvalidCredentials
	}

	mfaRecord, err := s.repo.GetMFAByUserID(ctx, existing.ID)
	if err != nil {
		return nil, fmt.Errorf("auth: get mfa by user id: %w", err)
	}

	// An account has at most one MFA device by design.
	if mfaRecord != nil && mfaRecord.VerifiedAt > 0 {
		return &SignInResponse{
			DeviceName: mfaRecord.DeviceName,
			Flow:       signInFlowShowMFA,
		}, nil
	}

	data, err := s.createSession(ctx, existing, input.IP, input.Location, input.UserAgent)
	if err != nil {
		return nil, err
	}

	// The session already exists, so a failed notice must not fail the request.
	signOutURL, err := s.emailSignOutURL(existing.ID, data.SessionID)
	if err != nil {
		logger.Get().Error("auth: create email sign-out token", "error", err)
	}

	subject, htmlBody, err := emailtemplates.SignInAcknowledgementEmail(emailtemplates.SignInAcknowledgementData{
		FirstName:  existing.FirstName,
		LastName:   existing.LastName,
		Email:      existing.Email,
		IP:         input.IP,
		Location:   input.Location,
		UserAgent:  input.UserAgent,
		SignOutURL: signOutURL,
	})
	if err != nil {
		logger.Get().Error("auth: render sign-in acknowledgement email", "error", err)
		return data, nil
	}

	if err := s.queue.SendEmail(ctx, tasks.EmailPayload{
		ToEmail:  []string{existing.Email},
		Subject:  subject,
		HTMLBody: htmlBody,
	}); err != nil {
		logger.Get().Error("auth: enqueue sign-in acknowledgement email", "error", err)
	}

	return data, nil
}

// createSession stores a refresh token and its session for the account, and returns the tokens.
func (s *service) createSession(ctx context.Context, account *user, ip, location, userAgent string) (*SignInResponse, error) {
	sessionID := s.repo.NewSessionID()

	accessToken, err := crypto.NewAccessToken(account.ID, sessionID, s.accessTokenSecret, accessTokenExpiry)
	if err != nil {
		return nil, fmt.Errorf("auth: create access token: %w", err)
	}

	token, err := crypto.NewToken(refreshTokenByteLength)
	if err != nil {
		return nil, fmt.Errorf("auth: create refresh token: %w", err)
	}

	now := time.Now().UnixMilli()
	absExpiry := now + sessionAbsoluteExpiry.Milliseconds()

	// The token is stored first: without its session it can never be used,
	// while a session without a token would look alive.
	err = s.repo.CreateRefreshToken(ctx, refreshToken{
		ID:        s.repo.NewRefreshTokenID(),
		SessionID: sessionID,
		TokenHash: crypto.SHA256Hex(token),
		CreatedAt: now,
		ExpiresAt: min(now+refreshTokenExpiry.Milliseconds(), absExpiry),
	})
	if err != nil {
		return nil, err
	}

	err = s.repo.CreateSession(ctx, session{
		ID:           sessionID,
		UserID:       account.ID,
		UserAgent:    userAgent,
		IP:           ip,
		Geolocation:  location,
		AbsExpiry:    absExpiry,
		CreatedAt:    now,
		LastActiveAt: now,
	})
	if err != nil {
		return nil, err
	}

	evicted, err := s.repo.RevokeExcessUserSessions(ctx, account.ID, maxConcurrentSessions, now, sessionRevokedReasonEvicted)
	if err != nil {
		logger.Get().Error("auth: evict excess sessions", "user_id", account.ID, "error", err)
	}
	if evicted > 0 {
		logger.Get().Warn("auth: excess sessions evicted", "user_id", account.ID, "count", evicted)
	}

	return &SignInResponse{
		Flow:         signInFlowAccessGranted,
		AccessToken:  accessToken,
		RefreshToken: token,
		SessionID:    sessionID,
	}, nil
}

func (s *service) SignInWithMFA(ctx context.Context, input SignInWithMFAInput) (*SignInResponse, error) {
	existing, err := s.repo.GetUserByEmail(ctx, input.Email)
	if err != nil {
		return nil, fmt.Errorf("auth: get user by email: %w", err)
	}

	// An unknown email costs the same Argon2id work as a wrong password,
	// so the response time does not reveal which emails have accounts.
	if existing == nil {
		if _, err := crypto.HashPassword(dummyPassword); err != nil {
			return nil, fmt.Errorf("auth: hash dummy password: %w", err)
		}

		return nil, ErrInvalidCredentials
	}

	match, err := crypto.VerifyPassword(input.Password, existing.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("auth: verify password: %w", err)
	}
	if !match {
		return nil, ErrInvalidCredentials
	}

	mfaRecord, err := s.repo.GetMFAByUserID(ctx, existing.ID)
	if err != nil {
		return nil, fmt.Errorf("auth: get mfa by user id: %w", err)
	}
	if mfaRecord == nil || mfaRecord.VerifiedAt == 0 {
		return nil, ErrMFANotEnabled
	}

	secret, err := crypto.DecryptSecret(mfaRecord.EncryptedSecret, s.mfaEncryptionKey)
	if err != nil {
		return nil, fmt.Errorf("auth: decrypt totp secret: %w", err)
	}
	if !crypto.VerifyTOTP(input.Code, secret, time.Now()) {
		return nil, ErrMFAInvalidCode
	}

	data, err := s.createSession(ctx, existing, input.IP, input.Location, input.UserAgent)
	if err != nil {
		return nil, err
	}

	// The session already exists, so a failed notice must not fail the request.
	signOutURL, err := s.emailSignOutURL(existing.ID, data.SessionID)
	if err != nil {
		logger.Get().Error("auth: create email sign-out token", "error", err)
	}

	subject, htmlBody, err := emailtemplates.SignInAcknowledgementEmail(emailtemplates.SignInAcknowledgementData{
		FirstName:  existing.FirstName,
		LastName:   existing.LastName,
		Email:      existing.Email,
		IP:         input.IP,
		Location:   input.Location,
		UserAgent:  input.UserAgent,
		SignOutURL: signOutURL,
	})
	if err != nil {
		logger.Get().Error("auth: render sign-in acknowledgement email", "error", err)
		return data, nil
	}

	if err := s.queue.SendEmail(ctx, tasks.EmailPayload{
		ToEmail:  []string{existing.Email},
		Subject:  subject,
		HTMLBody: htmlBody,
	}); err != nil {
		logger.Get().Error("auth: enqueue sign-in acknowledgement email", "error", err)
	}

	return data, nil
}

func (s *service) Refresh(ctx context.Context, input RefreshInput) (*RefreshResponse, error) {
	tokenHash := crypto.SHA256Hex(input.RefreshToken)

	existing, err := s.repo.GetRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		return nil, fmt.Errorf("auth: get refresh token by hash: %w", err)
	}
	if existing == nil {
		return nil, ErrRefreshTokenInvalid
	}

	now := time.Now().UnixMilli()

	// A real client sends each token once, because every refresh replaces it.
	// A second use means the token was copied, so the whole session is closed.
	if existing.UsedAt != nil {
		err = s.repo.RevokeSession(ctx, existing.SessionID, now, sessionRevokedReasonReuseDetected)
		if err != nil {
			return nil, fmt.Errorf("auth: revoke session: %w", err)
		}
		logger.Get().Warn("auth: refresh token reuse detected", "session_id", existing.SessionID)

		return nil, ErrRefreshTokenReused
	}

	current, err := s.repo.GetSessionByID(ctx, existing.SessionID)
	if err != nil {
		return nil, fmt.Errorf("auth: get session by id: %w", err)
	}
	if current == nil || current.RevokedAt != nil || now >= existing.ExpiresAt || now >= current.AbsExpiry {
		return nil, ErrRefreshTokenInvalid
	}

	accessToken, err := crypto.NewAccessToken(current.UserID, current.ID, s.accessTokenSecret, accessTokenExpiry)
	if err != nil {
		return nil, fmt.Errorf("auth: create access token: %w", err)
	}

	token, err := crypto.NewToken(refreshTokenByteLength)
	if err != nil {
		return nil, fmt.Errorf("auth: create refresh token: %w", err)
	}

	expiresAt := min(now+refreshTokenExpiry.Milliseconds(), current.AbsExpiry)

	// Only the request that moves used_at off null gets past this point.
	used, err := s.repo.MarkRefreshTokenUsed(ctx, tokenHash, now)
	if err != nil {
		return nil, fmt.Errorf("auth: mark refresh token used: %w", err)
	}
	if !used {
		err = s.repo.RevokeSession(ctx, existing.SessionID, now, sessionRevokedReasonReuseDetected)
		if err != nil {
			return nil, fmt.Errorf("auth: revoke session: %w", err)
		}
		logger.Get().Warn("auth: refresh token reuse detected", "session_id", existing.SessionID)

		return nil, ErrRefreshTokenReused
	}

	tokenID := s.repo.NewRefreshTokenID()

	err = s.repo.CreateRefreshToken(ctx, refreshToken{
		ID:        tokenID,
		SessionID: existing.SessionID,
		TokenHash: crypto.SHA256Hex(token),
		CreatedAt: now,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return nil, err
	}

	// The old token is consumed, so a failed write from here on must not fail the request:
	// the client would retry with the consumed token and trip the reuse check.
	if err := s.repo.MarkRefreshTokenReplaced(ctx, tokenHash, tokenID); err != nil {
		logger.Get().Error("auth: mark refresh token replaced", "error", err)
	}
	if err := s.repo.UpdateSessionLastActiveAt(ctx, existing.SessionID, now); err != nil {
		logger.Get().Error("auth: update session last active at", "error", err)
	}

	return &RefreshResponse{
		AccessToken:     accessToken,
		RefreshToken:    token,
		RefreshTokenTTL: time.Duration(expiresAt-now) * time.Millisecond,
	}, nil
}

func (s *service) SignOut(ctx context.Context, input SignOutInput) error {
	if err := s.repo.RevokeSession(ctx, input.SessionID, time.Now().UnixMilli(), sessionRevokedReasonLogout); err != nil {
		return fmt.Errorf("auth: sign out: %w", err)
	}

	return nil
}

func (s *service) SignOutSession(ctx context.Context, input SignOutSessionInput) error {
	revoked, err := s.repo.RevokeUserSession(ctx, input.UserID, input.SessionID, time.Now().UnixMilli(), sessionRevokedReasonUserRevoked)
	if err != nil {
		return fmt.Errorf("auth: sign out session: %w", err)
	}
	if !revoked {
		return ErrSessionNotActive
	}

	return nil
}

func (s *service) SignOutEmail(ctx context.Context, input SignOutEmailInput) error {
	// The token has the claims of an access token (sub, sid) but is signed with its own secret, so neither token can stand in for the other.
	claims, err := crypto.VerifyAccessToken(input.Signature, s.emailSignOutSecret)
	if err != nil {
		return ErrSignOutTokenInvalid
	}

	// A session that ended on its own is already dead, so the link still answers success.
	_, err = s.repo.RevokeUserSession(ctx, claims.Subject, claims.SessionID, time.Now().UnixMilli(), sessionRevokedReasonUserRevoked)
	if err != nil {
		return fmt.Errorf("auth: sign out session from email: %w", err)
	}

	return nil
}

func (s *service) SignOutOthers(ctx context.Context, input SignOutOthersInput) (*SignOutOthersResponse, error) {
	signedOut, err := s.repo.RevokeOtherUserSessions(ctx, input.UserID, input.SessionID, time.Now().UnixMilli(), sessionRevokedReasonUserRevoked)
	if err != nil {
		return nil, fmt.Errorf("auth: sign out other sessions: %w", err)
	}

	return &SignOutOthersResponse{
		SignedOut: signedOut,
	}, nil
}

// GetSessions lists one page of the user's active sessions and the most recently used sessions that ended, and marks the session of the request.
func (s *service) GetSessions(ctx context.Context, input GetSessionsInput) (*GetSessionsResponse, error) {
	now := time.Now().UnixMilli()

	active, total, err := s.repo.ListActiveSessions(ctx, input.UserID, now, pagination.Offset(input.Page, input.Limit), input.Limit)
	if err != nil {
		return nil, fmt.Errorf("auth: list active sessions: %w", err)
	}

	previous, err := s.repo.ListPreviousSessions(ctx, input.UserID, now, previousSessionsLimit)
	if err != nil {
		return nil, fmt.Errorf("auth: list previous sessions: %w", err)
	}

	return &GetSessionsResponse{
		ActiveSessions:   newSessionResponses(active, input.SessionID),
		PreviousSessions: newSessionResponses(previous, input.SessionID),
		Pagination:       pagination.NewMetadata(input.Page, input.Limit, total),
	}, nil
}

// newSessionResponses copies sessions for the response and marks the session of the request. The list is never nil, so it is written as [] and not as null.
func newSessionResponses(sessions []session, currentSessionID string) []SessionResponse {
	responses := make([]SessionResponse, 0, len(sessions))
	for _, sess := range sessions {
		responses = append(responses, SessionResponse{
			ID:            sess.ID,
			UserAgent:     sess.UserAgent,
			IP:            sess.IP,
			Geolocation:   sess.Geolocation,
			CreatedAt:     sess.CreatedAt,
			LastActiveAt:  sess.LastActiveAt,
			AbsExpiry:     sess.AbsExpiry,
			RevokedAt:     sess.RevokedAt,
			RevokedReason: sess.RevokedReason,
			Current:       sess.ID == currentSessionID,
		})
	}

	return responses
}

// emailSignOutURL builds the link in the sign-in email that signs that session out.
func (s *service) emailSignOutURL(userID, sessionID string) (string, error) {
	token, err := crypto.NewAccessToken(userID, sessionID, s.emailSignOutSecret, emailSignOutTokenExpiry)
	if err != nil {
		return "", fmt.Errorf("auth: create email sign-out token: %w", err)
	}

	return strings.TrimSuffix(s.frontendAppURL, "/") + "/signout/email?signature=" + token, nil
}

func (s *service) MFAInit(ctx context.Context, input MFAInitInput) (*MFAInitResponse, error) {
	existing, err := s.repo.GetMFAByUserID(ctx, input.UserID)
	if err != nil {
		return nil, fmt.Errorf("auth: get mfa by user id: %w", err)
	}
	if existing != nil && existing.VerifiedAt > 0 {
		return nil, ErrMFAAlreadyEnabled
	}

	account, err := s.repo.GetUserByID(ctx, input.UserID)
	if err != nil {
		return nil, fmt.Errorf("auth: get user by id: %w", err)
	}
	if account == nil {
		return nil, ErrUserNotFound
	}

	match, err := crypto.VerifyPassword(input.Password, account.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("auth: verify password: %w", err)
	}
	if !match {
		return nil, ErrInvalidPassword
	}

	secret, url, err := crypto.NewTOTPKey(mfaIssuer, account.Email)
	if err != nil {
		return nil, fmt.Errorf("auth: generate totp key: %w", err)
	}

	encryptedSecret, err := crypto.EncryptSecret(secret, s.mfaEncryptionKey)
	if err != nil {
		return nil, fmt.Errorf("auth: encrypt totp secret: %w", err)
	}

	// A setup that was never completed is replaced, so the earlier QR code stops working.
	err = s.repo.StoreMFADevice(ctx, input.UserID, mfa{
		DeviceName:      input.DeviceName,
		EncryptedSecret: encryptedSecret,
		CreatedAt:       time.Now().UnixMilli(),
	})
	if err != nil {
		return nil, err
	}

	return &MFAInitResponse{
		Secret: secret,
		URL:    url,
	}, nil
}

func (s *service) MFAVerify(ctx context.Context, input MFAVerifyInput) (*MFAVerifyResponse, error) {
	existing, err := s.repo.GetMFAByUserID(ctx, input.UserID)
	if err != nil {
		return nil, fmt.Errorf("auth: get mfa by user id: %w", err)
	}
	if existing == nil {
		return nil, ErrMFANotStarted
	}
	if existing.VerifiedAt > 0 {
		return nil, ErrMFAAlreadyEnabled
	}

	now := time.Now()
	if now.UnixMilli() >= existing.CreatedAt+mfaEnrollmentTTL.Milliseconds() {
		return nil, ErrMFAEnrollmentExpired
	}

	account, err := s.repo.GetUserByID(ctx, input.UserID)
	if err != nil {
		return nil, fmt.Errorf("auth: get user by id: %w", err)
	}
	if account == nil {
		return nil, ErrUserNotFound
	}

	secret, err := crypto.DecryptSecret(existing.EncryptedSecret, s.mfaEncryptionKey)
	if err != nil {
		return nil, fmt.Errorf("auth: decrypt totp secret: %w", err)
	}
	if !crypto.VerifyTOTP(input.Code, secret, now) {
		return nil, ErrMFAInvalidCode
	}

	codes := make([]string, 0, recoveryCodeCount)
	hashes := make([]string, 0, recoveryCodeCount)
	for range recoveryCodeCount {
		code, err := crypto.NewRecoveryCode(validation.RecoveryCodeLength)
		if err != nil {
			return nil, fmt.Errorf("auth: generate recovery code: %w", err)
		}
		codes = append(codes, code)
		hashes = append(hashes, crypto.SHA256Hex(code))
	}

	verified, err := s.repo.MarkMFAVerified(ctx, input.UserID, now.UnixMilli(), hashes)
	if err != nil {
		return nil, fmt.Errorf("auth: mark mfa verified: %w", err)
	}
	if !verified {
		return nil, ErrMFAAlreadyEnabled
	}

	data := &MFAVerifyResponse{
		RecoveryCodes: codes,
	}

	// MFA is already on, so a failed notice must not fail the request.
	subject, htmlBody, err := emailtemplates.MFAEnabledAcknowledgementEmail(emailtemplates.MFAEnabledAcknowledgementData{
		FirstName:  account.FirstName,
		LastName:   account.LastName,
		Email:      account.Email,
		DeviceName: existing.DeviceName,
		IP:         input.IP,
		Location:   input.Location,
		UserAgent:  input.UserAgent,
	})
	if err != nil {
		logger.Get().Error("auth: render mfa enabled acknowledgement email", "error", err)
		return data, nil
	}

	if err := s.queue.SendEmail(ctx, tasks.EmailPayload{
		ToEmail:  []string{account.Email},
		Subject:  subject,
		HTMLBody: htmlBody,
	}); err != nil {
		logger.Get().Error("auth: enqueue mfa enabled acknowledgement email", "error", err)
	}

	return data, nil
}

func (s *service) MFAOff(ctx context.Context, input MFAOffInput) (*MFAOffResponse, error) {
	existing, err := s.repo.GetMFAByUserID(ctx, input.UserID)
	if err != nil {
		return nil, fmt.Errorf("auth: get mfa by user id: %w", err)
	}
	if existing == nil || existing.VerifiedAt == 0 {
		return &MFAOffResponse{TurnedOff: false}, nil
	}

	account, err := s.repo.GetUserByID(ctx, input.UserID)
	if err != nil {
		return nil, fmt.Errorf("auth: get user by id: %w", err)
	}
	if account == nil {
		return nil, ErrUserNotFound
	}

	match, err := crypto.VerifyPassword(input.Password, account.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("auth: verify password: %w", err)
	}
	if !match {
		return nil, ErrInvalidPassword
	}

	secret, err := crypto.DecryptSecret(existing.EncryptedSecret, s.mfaEncryptionKey)
	if err != nil {
		return nil, fmt.Errorf("auth: decrypt totp secret: %w", err)
	}
	if !crypto.VerifyTOTP(input.Code, secret, time.Now()) {
		return nil, ErrMFAInvalidCode
	}

	// The delete removes the encrypted secret and every recovery code with it.
	deleted, err := s.repo.DeleteMFA(ctx, input.UserID)
	if err != nil {
		return nil, fmt.Errorf("auth: delete mfa: %w", err)
	}
	if !deleted {
		return nil, ErrMFANotEnabled
	}

	// MFA is already off, so a failed notice must not fail the request.
	subject, htmlBody, err := emailtemplates.MFADisabledAcknowledgementEmail(emailtemplates.MFADisabledAcknowledgementData{
		FirstName:  account.FirstName,
		LastName:   account.LastName,
		Email:      account.Email,
		DeviceName: existing.DeviceName,
		IP:         input.IP,
		Location:   input.Location,
		UserAgent:  input.UserAgent,
	})
	if err != nil {
		logger.Get().Error("auth: render mfa disabled acknowledgement email", "error", err)
		return &MFAOffResponse{TurnedOff: true}, nil
	}

	if err := s.queue.SendEmail(ctx, tasks.EmailPayload{
		ToEmail:  []string{account.Email},
		Subject:  subject,
		HTMLBody: htmlBody,
	}); err != nil {
		logger.Get().Error("auth: enqueue mfa disabled acknowledgement email", "error", err)
	}

	return &MFAOffResponse{TurnedOff: true}, nil
}

func (s *service) MFAForgot(ctx context.Context, input MFAForgotInput) error {
	existing, err := s.repo.GetUserByEmail(ctx, input.Email)
	if err != nil {
		return fmt.Errorf("auth: get user by email: %w", err)
	}

	// An unknown email costs the same Argon2id work as a wrong password,
	// so the response time does not reveal which emails have accounts.
	if existing == nil {
		if _, err := crypto.HashPassword(dummyPassword); err != nil {
			return fmt.Errorf("auth: hash dummy password: %w", err)
		}

		return ErrInvalidCredentials
	}

	match, err := crypto.VerifyPassword(input.Password, existing.PasswordHash)
	if err != nil {
		return fmt.Errorf("auth: verify password: %w", err)
	}
	if !match {
		return ErrInvalidCredentials
	}

	mfaRecord, err := s.repo.GetMFAByUserID(ctx, existing.ID)
	if err != nil {
		return fmt.Errorf("auth: get mfa by user id: %w", err)
	}
	if mfaRecord == nil || mfaRecord.VerifiedAt == 0 {
		return ErrMFANotEnabled
	}

	// The delete only matches while the hash is in the list, so the same code cannot be used twice.
	deleted, err := s.repo.DeleteMFAByRecoveryCode(ctx, existing.ID, crypto.SHA256Hex(input.RecoveryCode))
	if err != nil {
		return fmt.Errorf("auth: delete mfa by recovery code: %w", err)
	}
	if !deleted {
		return ErrMFAInvalidRecoveryCode
	}

	// MFA is already off, so a failed notice must not fail the request.
	subject, htmlBody, err := emailtemplates.MFADisabledAcknowledgementEmail(emailtemplates.MFADisabledAcknowledgementData{
		FirstName:  existing.FirstName,
		LastName:   existing.LastName,
		Email:      existing.Email,
		DeviceName: mfaRecord.DeviceName,
		IP:         input.IP,
		Location:   input.Location,
		UserAgent:  input.UserAgent,
	})
	if err != nil {
		logger.Get().Error("auth: render mfa disabled acknowledgement email", "error", err)
		return nil
	}

	if err := s.queue.SendEmail(ctx, tasks.EmailPayload{
		ToEmail:  []string{existing.Email},
		Subject:  subject,
		HTMLBody: htmlBody,
	}); err != nil {
		logger.Get().Error("auth: enqueue mfa disabled acknowledgement email", "error", err)
	}

	return nil
}

// MFAState reports whether MFA is on for the account and the enrolled device name.
func (s *service) MFAState(ctx context.Context, input MFAStateInput) (*MFAStateResponse, error) {
	existing, err := s.repo.GetMFAByUserID(ctx, input.UserID)
	if err != nil {
		return nil, fmt.Errorf("auth: get mfa by user id: %w", err)
	}

	if existing == nil || existing.VerifiedAt == 0 {
		return &MFAStateResponse{MFAEnabled: false}, nil
	}

	return &MFAStateResponse{
		MFAEnabled: true,
		DeviceName: existing.DeviceName,
	}, nil
}

func (s *service) ResetPasswordInit(ctx context.Context, input ResetPasswordInitInput) error {
	existing, err := s.repo.GetUserByEmail(ctx, input.Email)
	if err != nil {
		return fmt.Errorf("auth: get user by email: %w", err)
	}

	// An unknown email gets the same response as a registered one, so nothing is sent.
	if existing == nil {
		return nil
	}

	allowed, err := s.repo.SetPasswordResetEmailCooldown(ctx, input.Email, passwordResetEmailCooldown)
	if err != nil {
		return fmt.Errorf("auth: set password reset email cooldown: %w", err)
	}
	if !allowed {
		return nil
	}

	rid, err := crypto.NewUUID()
	if err != nil {
		return fmt.Errorf("auth: generate reset rid: %w", err)
	}

	record := resetRID{
		Email: input.Email,
		IP:    input.IP,
		UA:    input.UserAgent,
	}
	if err := s.repo.StoreResetRID(ctx, rid, record, passwordResetVerificationTTL); err != nil {
		return fmt.Errorf("auth: store reset rid: %w", err)
	}

	subject, htmlBody, err := emailtemplates.PasswordResetEmail(emailtemplates.PasswordResetData{
		FirstName: existing.FirstName,
		LastName:  existing.LastName,
		Email:     input.Email,
		IP:        input.IP,
		Location:  input.Location,
		UserAgent: input.UserAgent,
		VerifyURL: strings.TrimSuffix(s.frontendAppURL, "/") + "/reset-password/verify?rid=" + rid,
	})
	if err != nil {
		return fmt.Errorf("auth: render password reset email: %w", err)
	}

	if err := s.queue.SendEmail(ctx, tasks.EmailPayload{
		ToEmail:  []string{input.Email},
		Subject:  subject,
		HTMLBody: htmlBody,
	}); err != nil {
		return fmt.Errorf("auth: enqueue password reset email: %w", err)
	}

	return nil
}

func (s *service) ResetPasswordVerify(ctx context.Context, input ResetPasswordVerifyInput) error {
	record, err := s.repo.GetResetRID(ctx, input.RID)
	if err != nil {
		return fmt.Errorf("auth: get reset rid: %w", err)
	}
	if record == nil {
		return ErrResetRIDNotFound
	}

	if record.IP != input.IP || record.UA != input.UserAgent {
		return ErrResetRIDMismatch
	}

	if err := s.repo.MarkResetRIDVerified(ctx, input.RID, *record, passwordResetCompletionTTL); err != nil {
		return fmt.Errorf("auth: mark reset rid verified: %w", err)
	}

	return nil
}

func (s *service) ChangePassword(ctx context.Context, input ChangePasswordInput) error {
	existing, err := s.repo.GetUserByID(ctx, input.UserID)
	if err != nil {
		return fmt.Errorf("auth: get user by id: %w", err)
	}
	if existing == nil {
		return ErrUserNotFound
	}

	match, err := crypto.VerifyPassword(input.CurrentPassword, existing.PasswordHash)
	if err != nil {
		return fmt.Errorf("auth: verify password: %w", err)
	}
	if !match {
		return ErrInvalidPassword
	}

	unchanged, err := crypto.VerifyPassword(input.NewPassword, existing.PasswordHash)
	if err != nil {
		return fmt.Errorf("auth: verify current password: %w", err)
	}
	if unchanged {
		return ErrPasswordUnchanged
	}

	passwordHash, err := crypto.HashPassword(input.NewPassword)
	if err != nil {
		return fmt.Errorf("auth: hash password: %w", err)
	}

	now := time.Now().UnixMilli()

	// Other sessions are revoked before the password is written: a failure here leaves nothing changed, so the request can be retried.
	_, err = s.repo.RevokeOtherUserSessions(ctx, existing.ID, input.SessionID, now, sessionRevokedReasonPasswordChange)
	if err != nil {
		return fmt.Errorf("auth: revoke other sessions: %w", err)
	}

	if err := s.repo.UpdateUserPassword(ctx, existing.Email, passwordHash, now); err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return ErrUserNotFound
		}
		return fmt.Errorf("auth: update user password: %w", err)
	}

	// The password is already changed, so a failed notice must not fail the request.
	subject, htmlBody, err := emailtemplates.PasswordChangedAcknowledgementEmail(emailtemplates.PasswordChangedAcknowledgementData{
		FirstName: existing.FirstName,
		LastName:  existing.LastName,
		Email:     existing.Email,
		IP:        input.IP,
		Location:  input.Location,
		UserAgent: input.UserAgent,
	})
	if err != nil {
		logger.Get().Error("auth: render password changed acknowledgement email", "error", err)
		return nil
	}

	if err := s.queue.SendEmail(ctx, tasks.EmailPayload{
		ToEmail:  []string{existing.Email},
		Subject:  subject,
		HTMLBody: htmlBody,
	}); err != nil {
		logger.Get().Error("auth: enqueue password changed acknowledgement email", "error", err)
	}

	return nil
}

func (s *service) ResetPasswordComplete(ctx context.Context, input ResetPasswordCompleteInput) error {
	record, err := s.repo.GetVerifiedResetRID(ctx, input.RID)
	if err != nil {
		return fmt.Errorf("auth: get verified reset rid: %w", err)
	}
	if record == nil {
		return ErrResetRIDNotFound
	}

	existing, err := s.repo.GetUserByEmail(ctx, record.Email)
	if err != nil {
		return fmt.Errorf("auth: get user by email: %w", err)
	}
	if existing == nil {
		return ErrResetRIDNotFound
	}

	unchanged, err := crypto.VerifyPassword(input.Password, existing.PasswordHash)
	if err != nil {
		return fmt.Errorf("auth: verify current password: %w", err)
	}
	if unchanged {
		return ErrPasswordUnchanged
	}

	passwordHash, err := crypto.HashPassword(input.Password)
	if err != nil {
		return fmt.Errorf("auth: hash password: %w", err)
	}

	// Sessions are revoked before the password is written: a failure here leaves nothing changed, so the request can be retried.
	_, err = s.repo.RevokeUserSessions(ctx, existing.ID, time.Now().UnixMilli(), sessionRevokedReasonPasswordChange)
	if err != nil {
		return fmt.Errorf("auth: revoke user sessions: %w", err)
	}

	err = s.repo.UpdateUserPassword(ctx, existing.Email, passwordHash, time.Now().UnixMilli())
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return ErrResetRIDNotFound
		}
		return fmt.Errorf("auth: update user password: %w", err)
	}

	// The password is already changed, so a leftover record only lives until its TTL.
	if err := s.repo.DeleteVerifiedResetRID(ctx, input.RID); err != nil {
		logger.Get().Error("auth: delete verified reset rid", "rid", input.RID, "error", err)
	}

	// The password is already changed, so a failed notice must not fail the request.
	subject, htmlBody, err := emailtemplates.PasswordResetAcknowledgementEmail(emailtemplates.PasswordResetAcknowledgementData{
		FirstName: existing.FirstName,
		LastName:  existing.LastName,
		Email:     existing.Email,
		IP:        input.IP,
		Location:  input.Location,
		UserAgent: input.UserAgent,
	})
	if err != nil {
		logger.Get().Error("auth: render password reset acknowledgement email", "error", err)
		return nil
	}

	if err := s.queue.SendEmail(ctx, tasks.EmailPayload{
		ToEmail:  []string{existing.Email},
		Subject:  subject,
		HTMLBody: htmlBody,
	}); err != nil {
		logger.Get().Error("auth: enqueue password reset acknowledgement email", "error", err)
	}

	return nil
}
