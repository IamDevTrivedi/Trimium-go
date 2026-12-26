package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/middleware"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/pagination"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/request"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/response"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/validation"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

const (
	testUserID    = "65f1c2a3b4d5e6f7a8b9c0d1"
	testSessionID = "65f1c2a3b4d5e6f7a8b9c0d2"
	testIP        = "203.0.113.7"
	testLocation  = "London, England, United Kingdom"
	testUA        = "Firefox on Linux"
	testEmail     = "john.doe@example.com"
	testPass      = "StrongP@ss1"
	testNewPass   = "NewStrongP@ss2"
	testCode      = "123456"
	testRecovery  = "ABCDEFGHJK"
	testOversized = int(request.MaxJSONBodyBytes)
)

type mockService struct {
	t                         *testing.T
	signUpInit                func(context.Context, SignUpInitInput) error
	signUpVerify              func(context.Context, SignUpVerifyInput) error
	createUser                func(context.Context, CreateUserInput) error
	checkUsernameAvailability func(context.Context, CheckUsernameAvailabilityInput) (*UsernameAvailabilityResponse, error)
	signIn                    func(context.Context, SignInInput) (*SignInResponse, error)
	signInWithMFA             func(context.Context, SignInWithMFAInput) (*SignInResponse, error)
	refresh                   func(context.Context, RefreshInput) (*RefreshResponse, error)
	signOut                   func(context.Context, SignOutInput) error
	signOutSession            func(context.Context, SignOutSessionInput) error
	signOutEmail              func(context.Context, SignOutEmailInput) error
	signOutOthers             func(context.Context, SignOutOthersInput) (*SignOutOthersResponse, error)
	getSessions               func(context.Context, GetSessionsInput) (*GetSessionsResponse, error)
	mfaInit                   func(context.Context, MFAInitInput) (*MFAInitResponse, error)
	mfaVerify                 func(context.Context, MFAVerifyInput) (*MFAVerifyResponse, error)
	mfaOff                    func(context.Context, MFAOffInput) (*MFAOffResponse, error)
	mfaForgot                 func(context.Context, MFAForgotInput) error
	mfaState                  func(context.Context, MFAStateInput) (*MFAStateResponse, error)
	resetPasswordInit         func(context.Context, ResetPasswordInitInput) error
	resetPasswordVerify       func(context.Context, ResetPasswordVerifyInput) error
	resetPasswordComplete     func(context.Context, ResetPasswordCompleteInput) error
	changePassword            func(context.Context, ChangePasswordInput) error
}

func (m *mockService) SignUpInit(ctx context.Context, input SignUpInitInput) error {
	if m.signUpInit == nil {
		m.t.Fatalf("unexpected call to SignUpInit")
	}
	return m.signUpInit(ctx, input)
}

func (m *mockService) SignUpVerify(ctx context.Context, input SignUpVerifyInput) error {
	if m.signUpVerify == nil {
		m.t.Fatalf("unexpected call to SignUpVerify")
	}
	return m.signUpVerify(ctx, input)
}

func (m *mockService) CreateUser(ctx context.Context, input CreateUserInput) error {
	if m.createUser == nil {
		m.t.Fatalf("unexpected call to CreateUser")
	}
	return m.createUser(ctx, input)
}

func (m *mockService) CheckUsernameAvailability(ctx context.Context, input CheckUsernameAvailabilityInput) (*UsernameAvailabilityResponse, error) {
	if m.checkUsernameAvailability == nil {
		m.t.Fatalf("unexpected call to CheckUsernameAvailability")
	}
	return m.checkUsernameAvailability(ctx, input)
}

func (m *mockService) SignIn(ctx context.Context, input SignInInput) (*SignInResponse, error) {
	if m.signIn == nil {
		m.t.Fatalf("unexpected call to SignIn")
	}
	return m.signIn(ctx, input)
}

func (m *mockService) SignInWithMFA(ctx context.Context, input SignInWithMFAInput) (*SignInResponse, error) {
	if m.signInWithMFA == nil {
		m.t.Fatalf("unexpected call to SignInWithMFA")
	}
	return m.signInWithMFA(ctx, input)
}

func (m *mockService) Refresh(ctx context.Context, input RefreshInput) (*RefreshResponse, error) {
	if m.refresh == nil {
		m.t.Fatalf("unexpected call to Refresh")
	}
	return m.refresh(ctx, input)
}

func (m *mockService) SignOut(ctx context.Context, input SignOutInput) error {
	if m.signOut == nil {
		m.t.Fatalf("unexpected call to SignOut")
	}
	return m.signOut(ctx, input)
}

func (m *mockService) SignOutSession(ctx context.Context, input SignOutSessionInput) error {
	if m.signOutSession == nil {
		m.t.Fatalf("unexpected call to SignOutSession")
	}
	return m.signOutSession(ctx, input)
}

func (m *mockService) SignOutEmail(ctx context.Context, input SignOutEmailInput) error {
	if m.signOutEmail == nil {
		m.t.Fatalf("unexpected call to SignOutEmail")
	}
	return m.signOutEmail(ctx, input)
}

func (m *mockService) SignOutOthers(ctx context.Context, input SignOutOthersInput) (*SignOutOthersResponse, error) {
	if m.signOutOthers == nil {
		m.t.Fatalf("unexpected call to SignOutOthers")
	}
	return m.signOutOthers(ctx, input)
}

func (m *mockService) GetSessions(ctx context.Context, input GetSessionsInput) (*GetSessionsResponse, error) {
	if m.getSessions == nil {
		m.t.Fatalf("unexpected call to GetSessions")
	}
	return m.getSessions(ctx, input)
}

func (m *mockService) MFAInit(ctx context.Context, input MFAInitInput) (*MFAInitResponse, error) {
	if m.mfaInit == nil {
		m.t.Fatalf("unexpected call to MFAInit")
	}
	return m.mfaInit(ctx, input)
}

func (m *mockService) MFAVerify(ctx context.Context, input MFAVerifyInput) (*MFAVerifyResponse, error) {
	if m.mfaVerify == nil {
		m.t.Fatalf("unexpected call to MFAVerify")
	}
	return m.mfaVerify(ctx, input)
}

func (m *mockService) MFAOff(ctx context.Context, input MFAOffInput) (*MFAOffResponse, error) {
	if m.mfaOff == nil {
		m.t.Fatalf("unexpected call to MFAOff")
	}
	return m.mfaOff(ctx, input)
}

func (m *mockService) MFAForgot(ctx context.Context, input MFAForgotInput) error {
	if m.mfaForgot == nil {
		m.t.Fatalf("unexpected call to MFAForgot")
	}
	return m.mfaForgot(ctx, input)
}

func (m *mockService) MFAState(ctx context.Context, input MFAStateInput) (*MFAStateResponse, error) {
	if m.mfaState == nil {
		m.t.Fatalf("unexpected call to MFAState")
	}
	return m.mfaState(ctx, input)
}

func (m *mockService) ResetPasswordInit(ctx context.Context, input ResetPasswordInitInput) error {
	if m.resetPasswordInit == nil {
		m.t.Fatalf("unexpected call to ResetPasswordInit")
	}
	return m.resetPasswordInit(ctx, input)
}

func (m *mockService) ResetPasswordVerify(ctx context.Context, input ResetPasswordVerifyInput) error {
	if m.resetPasswordVerify == nil {
		m.t.Fatalf("unexpected call to ResetPasswordVerify")
	}
	return m.resetPasswordVerify(ctx, input)
}

func (m *mockService) ResetPasswordComplete(ctx context.Context, input ResetPasswordCompleteInput) error {
	if m.resetPasswordComplete == nil {
		m.t.Fatalf("unexpected call to ResetPasswordComplete")
	}
	return m.resetPasswordComplete(ctx, input)
}

func (m *mockService) ChangePassword(ctx context.Context, input ChangePasswordInput) error {
	if m.changePassword == nil {
		m.t.Fatalf("unexpected call to ChangePassword")
	}
	return m.changePassword(ctx, input)
}

func newAuthTestRouter() *gin.Engine {
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(middleware.ReqUserIDKey, testUserID)
		c.Set(middleware.ReqSessionIDKey, testSessionID)
		c.Set(middleware.ReqIPKey, testIP)
		c.Set(middleware.ReqGeoKey, &middleware.GeoInfo{
			City:        "London",
			Region:      "England",
			CountryName: "United Kingdom",
		})
		c.Set(middleware.ReqUAKey, &middleware.UserAgentInfo{
			Browser: "Firefox",
			OS:      "Linux",
		})
		c.Next()
	})
	return router
}

func jsonBody(t *testing.T, body any) string {
	t.Helper()

	switch v := body.(type) {
	case nil:
		return ""
	case string:
		return v
	default:
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
		return string(data)
	}
}

func serveAuthRequest(t *testing.T, router *gin.Engine, method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), method, path, http.NoBody)
	if body != "" {
		var err error
		req, err = http.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
		if err != nil {
			t.Fatalf("build request: %v", err)
		}
		req.Header.Set("Content-Type", "application/json")
	}
	for _, ck := range cookies {
		req.AddCookie(ck)
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func oversizedJSON(field string) string {
	return fmt.Sprintf(`{"%s":"%s"}`, field, strings.Repeat("a", testOversized))
}

func requireEnvelope(t *testing.T, w *httptest.ResponseRecorder, wantStatus int, wantSuccess bool, wantMsg string, wantMetadata map[string]any) {
	t.Helper()

	if w.Code != wantStatus {
		t.Fatalf("expected status %d, got %d: %s", wantStatus, w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("expected Content-Type %q, got %q", "application/json; charset=utf-8", ct)
	}

	var got response.Response
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("parse response JSON: %v", err)
	}
	if got.Success != wantSuccess {
		t.Errorf("expected success %v, got %v", wantSuccess, got.Success)
	}
	if got.Msg != wantMsg {
		t.Errorf("expected msg %q, got %q", wantMsg, got.Msg)
	}
	if got.Timestamp <= 0 {
		t.Errorf("expected positive timestamp, got %d", got.Timestamp)
	}

	if wantMetadata == nil {
		if got.Metadata != nil {
			t.Errorf("expected nil metadata, got %v", got.Metadata)
		}
		return
	}

	metadata, ok := got.Metadata.(map[string]any)
	if !ok {
		t.Fatalf("expected object metadata, got %T (%v)", got.Metadata, got.Metadata)
	}
	if _, hasRT := metadata["refresh_token"]; hasRT {
		t.Errorf("expected refresh_token to be absent from JSON metadata, got %v", metadata["refresh_token"])
	}
	if !reflect.DeepEqual(metadata, wantMetadata) {
		t.Errorf("expected metadata %v, got %v", wantMetadata, metadata)
	}
}

func findRefreshCookie(t *testing.T, w *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()

	resp := w.Result()
	defer func() { _ = resp.Body.Close() }()

	for _, ck := range resp.Cookies() {
		if ck.Name == refreshCookieName {
			return ck
		}
	}
	return nil
}

func requireRefreshCookie(t *testing.T, w *httptest.ResponseRecorder, wantValue string, wantMaxAge int, wantSecure bool) {
	t.Helper()

	ck := findRefreshCookie(t, w)
	if ck == nil {
		t.Fatalf("expected %q cookie to be set", refreshCookieName)
	}
	if ck.Value != wantValue {
		t.Errorf("expected cookie value %q, got %q", wantValue, ck.Value)
	}
	if ck.Path != refreshCookiePath {
		t.Errorf("expected cookie path %q, got %q", refreshCookiePath, ck.Path)
	}
	if ck.MaxAge != wantMaxAge {
		t.Errorf("expected cookie MaxAge %d, got %d", wantMaxAge, ck.MaxAge)
	}
	if !ck.HttpOnly {
		t.Error("expected cookie HttpOnly to be true")
	}
	if ck.Secure != wantSecure {
		t.Errorf("expected cookie Secure %v, got %v", wantSecure, ck.Secure)
	}
	if ck.SameSite != http.SameSiteLaxMode {
		t.Errorf("expected cookie SameSite Lax, got %v", ck.SameSite)
	}
}

func requireNoRefreshCookie(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()

	if ck := findRefreshCookie(t, w); ck != nil {
		t.Errorf("expected no %q cookie, got %+v", refreshCookieName, ck)
	}
}

func TestNewHandler(t *testing.T) {
	if h := NewHandler(&mockService{}, true); h == nil {
		t.Fatal("expected NewHandler to return a non-nil handler")
	}
}

func TestHandler_HandleSignUpInit(t *testing.T) {
	tests := []struct {
		name        string
		body        any
		wantCall    bool
		serviceErr  error
		wantStatus  int
		wantSuccess bool
		wantMsg     string
	}{
		{name: "empty body", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "malformed JSON", body: "{", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "oversized body", body: oversizedJSON("email"), wantStatus: http.StatusRequestEntityTooLarge, wantMsg: "Request body too large"},
		{name: "invalid email", body: signUpInitRequest{Email: "User+tag@example.com"}, wantStatus: http.StatusBadRequest, wantMsg: validation.EmailValidationMessage("User+tag@example.com")},
		{name: "service error", body: signUpInitRequest{Email: testEmail}, wantCall: true, serviceErr: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantMsg: "Failed to initiate signup"},
		{name: "success", body: signUpInitRequest{Email: testEmail}, wantCall: true, wantStatus: http.StatusOK, wantSuccess: true, wantMsg: "Verification email sent successfully"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockService{t: t}
			if tt.wantCall {
				svc.signUpInit = func(_ context.Context, input SignUpInitInput) error {
					want := SignUpInitInput{Email: testEmail, IP: testIP, Location: testLocation, UserAgent: testUA}
					if input != want {
						t.Errorf("expected input %+v, got %+v", want, input)
					}
					return tt.serviceErr
				}
			}

			router := newAuthTestRouter()
			router.POST("/test", NewHandler(svc, true).HandleSignUpInit)
			w := serveAuthRequest(t, router, http.MethodPost, "/test", jsonBody(t, tt.body))
			requireEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg, nil)
		})
	}
}

func TestHandler_HandleSignUpVerify(t *testing.T) {
	tests := []struct {
		name        string
		body        any
		wantCall    bool
		serviceErr  error
		wantStatus  int
		wantSuccess bool
		wantMsg     string
	}{
		{name: "empty body", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "malformed JSON", body: "{", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "oversized body", body: oversizedJSON("cid"), wantStatus: http.StatusRequestEntityTooLarge, wantMsg: "Request body too large"},
		{name: "cid not found", body: signUpVerifyRequest{CID: "cid-1"}, wantCall: true, serviceErr: ErrSignUpCIDNotFound, wantStatus: http.StatusBadRequest, wantMsg: "Verification link is invalid or expired"},
		{name: "cid mismatch", body: signUpVerifyRequest{CID: "cid-1"}, wantCall: true, serviceErr: ErrSignUpCIDMismatch, wantStatus: http.StatusBadRequest, wantMsg: "Verification must be done on the same internet connection and browser used to sign up"},
		{name: "service error", body: signUpVerifyRequest{CID: "cid-1"}, wantCall: true, serviceErr: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantMsg: "Failed to verify signup"},
		{name: "success", body: signUpVerifyRequest{CID: "cid-1"}, wantCall: true, wantStatus: http.StatusOK, wantSuccess: true, wantMsg: "Email verified successfully"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockService{t: t}
			if tt.wantCall {
				svc.signUpVerify = func(_ context.Context, input SignUpVerifyInput) error {
					want := SignUpVerifyInput{CID: "cid-1", IP: testIP, UserAgent: testUA}
					if input != want {
						t.Errorf("expected input %+v, got %+v", want, input)
					}
					return tt.serviceErr
				}
			}

			router := newAuthTestRouter()
			router.POST("/test", NewHandler(svc, true).HandleSignUpVerify)
			w := serveAuthRequest(t, router, http.MethodPost, "/test", jsonBody(t, tt.body))
			requireEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg, nil)
		})
	}
}

func TestHandler_HandleCreateUser(t *testing.T) {
	validReq := createUserRequest{FirstName: "John", LastName: "Doe", Username: "john_doe", CID: "cid-1", Password: testPass}

	tests := []struct {
		name        string
		body        any
		wantCall    bool
		serviceErr  error
		wantStatus  int
		wantSuccess bool
		wantMsg     string
	}{
		{name: "empty body", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "malformed JSON", body: "{", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "oversized body", body: oversizedJSON("first_name"), wantStatus: http.StatusRequestEntityTooLarge, wantMsg: "Request body too large"},
		{name: "invalid first name", body: createUserRequest{FirstName: "John2", LastName: "Doe", Username: "john_doe", Password: testPass}, wantStatus: http.StatusBadRequest, wantMsg: validation.FirstNameValidationMessage()},
		{name: "invalid last name", body: createUserRequest{FirstName: "John", LastName: "Doe!", Username: "john_doe", Password: testPass}, wantStatus: http.StatusBadRequest, wantMsg: validation.LastNameValidationMessage()},
		{name: "invalid username", body: createUserRequest{FirstName: "John", LastName: "Doe", Username: "john-doe", Password: testPass}, wantStatus: http.StatusBadRequest, wantMsg: validation.UsernameValidationMessage()},
		{name: "invalid password", body: createUserRequest{FirstName: "John", LastName: "Doe", Username: "john_doe", Password: "short"}, wantStatus: http.StatusBadRequest, wantMsg: validation.PasswordValidationMessage()},
		{name: "cid not found", body: validReq, wantCall: true, serviceErr: ErrSignUpCIDNotFound, wantStatus: http.StatusBadRequest, wantMsg: "Verification is invalid or expired"},
		{name: "email already registered", body: validReq, wantCall: true, serviceErr: ErrEmailAlreadyRegistered, wantStatus: http.StatusConflict, wantMsg: "Email is already registered"},
		{name: "username already taken", body: validReq, wantCall: true, serviceErr: ErrUsernameAlreadyTaken, wantStatus: http.StatusConflict, wantMsg: "Username is already taken"},
		{name: "service error", body: validReq, wantCall: true, serviceErr: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantMsg: "Failed to create account"},
		{name: "success", body: validReq, wantCall: true, wantStatus: http.StatusCreated, wantSuccess: true, wantMsg: "User account created successfully"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockService{t: t}
			if tt.wantCall {
				svc.createUser = func(_ context.Context, input CreateUserInput) error {
					want := CreateUserInput{CID: "cid-1", FirstName: "John", LastName: "Doe", Username: "john_doe", Password: testPass}
					if input != want {
						t.Errorf("expected input %+v, got %+v", want, input)
					}
					return tt.serviceErr
				}
			}

			router := newAuthTestRouter()
			router.POST("/test", NewHandler(svc, true).HandleCreateUser)
			w := serveAuthRequest(t, router, http.MethodPost, "/test", jsonBody(t, tt.body))
			requireEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg, nil)
		})
	}
}

func TestHandler_HandleCheckUsernameAvailability(t *testing.T) {
	tests := []struct {
		name         string
		query        string
		wantCall     bool
		resp         *UsernameAvailabilityResponse
		serviceErr   error
		wantStatus   int
		wantSuccess  bool
		wantMsg      string
		wantMetadata map[string]any
	}{
		{name: "missing username", query: "", wantStatus: http.StatusBadRequest, wantMsg: validation.UsernameValidationMessage()},
		{name: "invalid username", query: "?username=ab", wantStatus: http.StatusBadRequest, wantMsg: validation.UsernameValidationMessage()},
		{name: "service error", query: "?username=john_doe", wantCall: true, serviceErr: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantMsg: "Failed to check username availability"},
		{
			name:         "available",
			query:        "?username=john_doe",
			wantCall:     true,
			resp:         &UsernameAvailabilityResponse{Username: "john_doe", Available: true},
			wantStatus:   http.StatusOK,
			wantSuccess:  true,
			wantMsg:      "Username is available",
			wantMetadata: map[string]any{"username": "john_doe", "available": true},
		},
		{
			name:         "taken",
			query:        "?username=john_doe",
			wantCall:     true,
			resp:         &UsernameAvailabilityResponse{Username: "john_doe", Available: false},
			wantStatus:   http.StatusOK,
			wantSuccess:  true,
			wantMsg:      "Username is already taken",
			wantMetadata: map[string]any{"username": "john_doe", "available": false},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockService{t: t}
			if tt.wantCall {
				svc.checkUsernameAvailability = func(_ context.Context, input CheckUsernameAvailabilityInput) (*UsernameAvailabilityResponse, error) {
					if input.Username != "john_doe" {
						t.Errorf("expected username %q, got %q", "john_doe", input.Username)
					}
					return tt.resp, tt.serviceErr
				}
			}

			router := newAuthTestRouter()
			router.GET("/test", NewHandler(svc, true).HandleCheckUsernameAvailability)
			w := serveAuthRequest(t, router, http.MethodGet, "/test"+tt.query, "")
			requireEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg, tt.wantMetadata)
		})
	}
}

func TestHandler_HandleSignIn(t *testing.T) {
	validReq := signInRequest{Email: testEmail, Password: testPass}

	tests := []struct {
		name          string
		secureCookies bool
		body          any
		wantCall      bool
		resp          *SignInResponse
		serviceErr    error
		wantStatus    int
		wantSuccess   bool
		wantMsg       string
		wantMetadata  map[string]any
		wantCookieVal string
	}{
		{name: "empty body", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "malformed JSON", body: "{", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "oversized body", body: oversizedJSON("email"), wantStatus: http.StatusRequestEntityTooLarge, wantMsg: "Request body too large"},
		{name: "invalid email", body: signInRequest{Email: "bad", Password: testPass}, wantStatus: http.StatusBadRequest, wantMsg: validation.EmailValidationMessage("bad")},
		{name: "empty password", body: signInRequest{Email: testEmail, Password: ""}, wantStatus: http.StatusBadRequest, wantMsg: "Invalid email or password"},
		{name: "invalid credentials", body: validReq, wantCall: true, serviceErr: ErrInvalidCredentials, wantStatus: http.StatusUnauthorized, wantMsg: "Invalid email or password"},
		{name: "service error", body: validReq, wantCall: true, serviceErr: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantMsg: "Failed to sign in"},
		{
			name:         "mfa required does not set cookie",
			body:         validReq,
			wantCall:     true,
			resp:         &SignInResponse{DeviceName: "Pixel 9", Flow: signInFlowShowMFA},
			wantStatus:   http.StatusOK,
			wantSuccess:  true,
			wantMsg:      "MFA verification required",
			wantMetadata: map[string]any{"device_name": "Pixel 9", "flow": signInFlowShowMFA},
		},
		{
			name:          "access granted sets secure cookie",
			secureCookies: true,
			body:          validReq,
			wantCall:      true,
			resp:          &SignInResponse{Flow: signInFlowAccessGranted, AccessToken: "at-1", RefreshToken: "rt-1", SessionID: testSessionID},
			wantStatus:    http.StatusOK,
			wantSuccess:   true,
			wantMsg:       "Signed in successfully",
			wantMetadata:  map[string]any{"flow": signInFlowAccessGranted, "access_token": "at-1"},
			wantCookieVal: "rt-1",
		},
		{
			name:          "access granted sets insecure cookie when disabled",
			secureCookies: false,
			body:          validReq,
			wantCall:      true,
			resp:          &SignInResponse{Flow: signInFlowAccessGranted, AccessToken: "at-1", RefreshToken: "rt-1", SessionID: testSessionID},
			wantStatus:    http.StatusOK,
			wantSuccess:   true,
			wantMsg:       "Signed in successfully",
			wantMetadata:  map[string]any{"flow": signInFlowAccessGranted, "access_token": "at-1"},
			wantCookieVal: "rt-1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockService{t: t}
			if tt.wantCall {
				svc.signIn = func(_ context.Context, input SignInInput) (*SignInResponse, error) {
					want := SignInInput{Email: testEmail, Password: testPass, IP: testIP, Location: testLocation, UserAgent: testUA}
					if input != want {
						t.Errorf("expected input %+v, got %+v", want, input)
					}
					return tt.resp, tt.serviceErr
				}
			}

			router := newAuthTestRouter()
			router.POST("/test", NewHandler(svc, tt.secureCookies).HandleSignIn)
			w := serveAuthRequest(t, router, http.MethodPost, "/test", jsonBody(t, tt.body))
			requireEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg, tt.wantMetadata)
			if tt.wantCookieVal != "" {
				requireRefreshCookie(t, w, tt.wantCookieVal, int(refreshTokenExpiry.Seconds()), tt.secureCookies)
			} else {
				requireNoRefreshCookie(t, w)
			}
		})
	}
}

func TestHandler_HandleSignInWithMFA(t *testing.T) {
	validReq := signInWithMFARequest{Email: testEmail, Password: testPass, Code: testCode}

	tests := []struct {
		name          string
		secureCookies bool
		body          any
		wantCall      bool
		serviceErr    error
		wantStatus    int
		wantSuccess   bool
		wantMsg       string
		wantMetadata  map[string]any
		wantCookie    bool
	}{
		{name: "empty body", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "malformed JSON", body: "{", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "oversized body", body: oversizedJSON("email"), wantStatus: http.StatusRequestEntityTooLarge, wantMsg: "Request body too large"},
		{name: "invalid email", body: signInWithMFARequest{Email: "bad", Password: testPass, Code: testCode}, wantStatus: http.StatusBadRequest, wantMsg: validation.EmailValidationMessage("bad")},
		{name: "empty password", body: signInWithMFARequest{Email: testEmail, Password: "", Code: testCode}, wantStatus: http.StatusBadRequest, wantMsg: "Invalid email or password"},
		{name: "invalid code", body: signInWithMFARequest{Email: testEmail, Password: testPass, Code: "123"}, wantStatus: http.StatusBadRequest, wantMsg: validation.MFACodeValidationMessage()},
		{name: "invalid credentials", body: validReq, wantCall: true, serviceErr: ErrInvalidCredentials, wantStatus: http.StatusUnauthorized, wantMsg: "Invalid email or password"},
		{name: "mfa not enabled", body: validReq, wantCall: true, serviceErr: ErrMFANotEnabled, wantStatus: http.StatusConflict, wantMsg: "MFA is not enabled"},
		{name: "invalid mfa code", body: validReq, wantCall: true, serviceErr: ErrMFAInvalidCode, wantStatus: http.StatusBadRequest, wantMsg: "Invalid authentication code"},
		{name: "service error", body: validReq, wantCall: true, serviceErr: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantMsg: "Failed to sign in"},
		{
			name:          "success secure cookie",
			secureCookies: true,
			body:          validReq,
			wantCall:      true,
			wantStatus:    http.StatusOK,
			wantSuccess:   true,
			wantMsg:       "Signed in successfully",
			wantMetadata:  map[string]any{"flow": signInFlowAccessGranted, "access_token": "at-mfa"},
			wantCookie:    true,
		},
		{
			name:          "success insecure cookie",
			secureCookies: false,
			body:          validReq,
			wantCall:      true,
			wantStatus:    http.StatusOK,
			wantSuccess:   true,
			wantMsg:       "Signed in successfully",
			wantMetadata:  map[string]any{"flow": signInFlowAccessGranted, "access_token": "at-mfa"},
			wantCookie:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockService{t: t}
			if tt.wantCall {
				svc.signInWithMFA = func(_ context.Context, input SignInWithMFAInput) (*SignInResponse, error) {
					want := SignInWithMFAInput{Email: testEmail, Password: testPass, Code: testCode, IP: testIP, Location: testLocation, UserAgent: testUA}
					if input != want {
						t.Errorf("expected input %+v, got %+v", want, input)
					}
					return &SignInResponse{Flow: signInFlowAccessGranted, AccessToken: "at-mfa", RefreshToken: "rt-mfa"}, tt.serviceErr
				}
			}

			router := newAuthTestRouter()
			router.POST("/test", NewHandler(svc, tt.secureCookies).HandleSignInWithMFA)
			w := serveAuthRequest(t, router, http.MethodPost, "/test", jsonBody(t, tt.body))
			requireEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg, tt.wantMetadata)
			if tt.wantCookie {
				requireRefreshCookie(t, w, "rt-mfa", int(refreshTokenExpiry.Seconds()), tt.secureCookies)
			} else {
				requireNoRefreshCookie(t, w)
			}
		})
	}
}

func TestHandler_HandleRefresh(t *testing.T) {
	tests := []struct {
		name          string
		secureCookies bool
		hasCookie     bool
		cookieValue   string
		wantCall      bool
		resp          *RefreshResponse
		serviceErr    error
		wantStatus    int
		wantSuccess   bool
		wantMsg       string
		wantMetadata  map[string]any
		checkCookie   func(*testing.T, *httptest.ResponseRecorder, bool)
	}{
		{
			name:        "missing cookie",
			wantStatus:  http.StatusUnauthorized,
			wantMsg:     "Refresh token is missing",
			checkCookie: func(t *testing.T, w *httptest.ResponseRecorder, _ bool) { requireNoRefreshCookie(t, w) },
		},
		{
			name:        "empty cookie",
			hasCookie:   true,
			cookieValue: "",
			wantStatus:  http.StatusUnauthorized,
			wantMsg:     "Refresh token is missing",
			checkCookie: func(t *testing.T, w *httptest.ResponseRecorder, _ bool) { requireNoRefreshCookie(t, w) },
		},
		{
			name:          "invalid token clears cookie",
			secureCookies: true,
			hasCookie:     true,
			cookieValue:   "old-rt",
			wantCall:      true,
			serviceErr:    ErrRefreshTokenInvalid,
			wantStatus:    http.StatusUnauthorized,
			wantMsg:       "Refresh token is invalid or expired",
			checkCookie:   func(t *testing.T, w *httptest.ResponseRecorder, s bool) { requireRefreshCookie(t, w, "", -1, s) },
		},
		{
			name:          "reused token clears cookie",
			secureCookies: false,
			hasCookie:     true,
			cookieValue:   "old-rt",
			wantCall:      true,
			serviceErr:    ErrRefreshTokenReused,
			wantStatus:    http.StatusUnauthorized,
			wantMsg:       "Refresh token is invalid or expired",
			checkCookie:   func(t *testing.T, w *httptest.ResponseRecorder, s bool) { requireRefreshCookie(t, w, "", -1, s) },
		},
		{
			name:        "service error leaves cookie untouched",
			hasCookie:   true,
			cookieValue: "old-rt",
			wantCall:    true,
			serviceErr:  errors.New("boom"),
			wantStatus:  http.StatusInternalServerError,
			wantMsg:     "Failed to refresh access token",
			checkCookie: func(t *testing.T, w *httptest.ResponseRecorder, _ bool) { requireNoRefreshCookie(t, w) },
		},
		{
			name:          "success rotates cookie with returned TTL",
			secureCookies: true,
			hasCookie:     true,
			cookieValue:   "old-rt",
			wantCall:      true,
			resp:          &RefreshResponse{AccessToken: "new-at", RefreshToken: "new-rt", RefreshTokenTTL: 3 * time.Hour},
			wantStatus:    http.StatusOK,
			wantSuccess:   true,
			wantMsg:       "Access token refreshed successfully",
			wantMetadata:  map[string]any{"access_token": "new-at"},
			checkCookie: func(t *testing.T, w *httptest.ResponseRecorder, s bool) {
				requireRefreshCookie(t, w, "new-rt", int((3 * time.Hour).Seconds()), s)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockService{t: t}
			if tt.wantCall {
				svc.refresh = func(_ context.Context, input RefreshInput) (*RefreshResponse, error) {
					if input.RefreshToken != "old-rt" {
						t.Errorf("expected refresh token %q, got %q", "old-rt", input.RefreshToken)
					}
					return tt.resp, tt.serviceErr
				}
			}

			router := newAuthTestRouter()
			router.POST("/test", NewHandler(svc, tt.secureCookies).HandleRefresh)
			var cookies []*http.Cookie
			if tt.hasCookie {
				cookies = append(cookies, &http.Cookie{
					Name:     refreshCookieName,
					Value:    tt.cookieValue,
					HttpOnly: true,
					Secure:   true,
					SameSite: http.SameSiteLaxMode,
				})
			}
			w := serveAuthRequest(t, router, http.MethodPost, "/test", "", cookies...)
			requireEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg, tt.wantMetadata)
			tt.checkCookie(t, w, tt.secureCookies)
		})
	}
}

func TestHandler_HandleSignOut(t *testing.T) {
	tests := []struct {
		name          string
		secureCookies bool
		serviceErr    error
		wantStatus    int
		wantSuccess   bool
		wantMsg       string
		wantCleared   bool
	}{
		{name: "service error leaves cookie untouched", serviceErr: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantMsg: "Failed to sign out"},
		{name: "success clears secure cookie", secureCookies: true, wantStatus: http.StatusOK, wantSuccess: true, wantMsg: "Signed out successfully", wantCleared: true},
		{name: "success clears insecure cookie", secureCookies: false, wantStatus: http.StatusOK, wantSuccess: true, wantMsg: "Signed out successfully", wantCleared: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockService{t: t}
			svc.signOut = func(_ context.Context, input SignOutInput) error {
				if input.SessionID != testSessionID {
					t.Errorf("expected session id %q, got %q", testSessionID, input.SessionID)
				}
				return tt.serviceErr
			}

			router := newAuthTestRouter()
			router.POST("/test", NewHandler(svc, tt.secureCookies).HandleSignOut)
			w := serveAuthRequest(t, router, http.MethodPost, "/test", "")
			requireEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg, nil)
			if tt.wantCleared {
				requireRefreshCookie(t, w, "", -1, tt.secureCookies)
			} else {
				requireNoRefreshCookie(t, w)
			}
		})
	}
}

func TestHandler_HandleSignOutSession(t *testing.T) {
	tests := []struct {
		name        string
		body        any
		wantCall    bool
		serviceErr  error
		wantStatus  int
		wantSuccess bool
		wantMsg     string
	}{
		{name: "empty body", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "malformed JSON", body: "{", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "oversized body", body: oversizedJSON("session_id"), wantStatus: http.StatusRequestEntityTooLarge, wantMsg: "Request body too large"},
		{name: "invalid session id", body: signOutSessionRequest{SessionID: "bad"}, wantStatus: http.StatusBadRequest, wantMsg: validation.SessionIDValidationMessage()},
		{name: "session not active", body: signOutSessionRequest{SessionID: testSessionID}, wantCall: true, serviceErr: ErrSessionNotActive, wantStatus: http.StatusBadRequest, wantMsg: "Session not found or no longer active"},
		{name: "service error", body: signOutSessionRequest{SessionID: testSessionID}, wantCall: true, serviceErr: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantMsg: "Failed to sign out the session"},
		{name: "success", body: signOutSessionRequest{SessionID: testSessionID}, wantCall: true, wantStatus: http.StatusOK, wantSuccess: true, wantMsg: "Session signed out successfully"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockService{t: t}
			if tt.wantCall {
				svc.signOutSession = func(_ context.Context, input SignOutSessionInput) error {
					want := SignOutSessionInput{UserID: testUserID, SessionID: testSessionID}
					if input != want {
						t.Errorf("expected input %+v, got %+v", want, input)
					}
					return tt.serviceErr
				}
			}

			router := newAuthTestRouter()
			router.POST("/test", NewHandler(svc, true).HandleSignOutSession)
			w := serveAuthRequest(t, router, http.MethodPost, "/test", jsonBody(t, tt.body))
			requireEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg, nil)
		})
	}
}

func TestHandler_HandleSignOutEmail(t *testing.T) {
	tests := []struct {
		name        string
		body        any
		wantCall    bool
		serviceErr  error
		wantStatus  int
		wantSuccess bool
		wantMsg     string
	}{
		{name: "empty body", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "malformed JSON", body: "{", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "oversized body", body: oversizedJSON("signature"), wantStatus: http.StatusRequestEntityTooLarge, wantMsg: "Request body too large"},
		{name: "empty signature", body: signOutEmailRequest{Signature: ""}, wantStatus: http.StatusBadRequest, wantMsg: "Sign-out link is invalid or expired"},
		{name: "invalid token", body: signOutEmailRequest{Signature: "sig-1"}, wantCall: true, serviceErr: ErrSignOutTokenInvalid, wantStatus: http.StatusBadRequest, wantMsg: "Sign-out link is invalid or expired"},
		{name: "service error", body: signOutEmailRequest{Signature: "sig-1"}, wantCall: true, serviceErr: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantMsg: "Failed to sign out the session"},
		{name: "success", body: signOutEmailRequest{Signature: "sig-1"}, wantCall: true, wantStatus: http.StatusOK, wantSuccess: true, wantMsg: "Session signed out successfully"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockService{t: t}
			if tt.wantCall {
				svc.signOutEmail = func(_ context.Context, input SignOutEmailInput) error {
					if input.Signature != "sig-1" {
						t.Errorf("expected signature %q, got %q", "sig-1", input.Signature)
					}
					return tt.serviceErr
				}
			}

			router := newAuthTestRouter()
			router.POST("/test", NewHandler(svc, true).HandleSignOutEmail)
			w := serveAuthRequest(t, router, http.MethodPost, "/test", jsonBody(t, tt.body))
			requireEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg, nil)
		})
	}
}

func TestHandler_HandleSignOutOthers(t *testing.T) {
	tests := []struct {
		name         string
		serviceErr   error
		wantStatus   int
		wantSuccess  bool
		wantMsg      string
		wantMetadata map[string]any
	}{
		{name: "service error", serviceErr: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantMsg: "Failed to sign out other sessions"},
		{name: "success", wantStatus: http.StatusOK, wantSuccess: true, wantMsg: "All other sessions signed out", wantMetadata: map[string]any{"signed_out": float64(3)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockService{t: t}
			svc.signOutOthers = func(_ context.Context, input SignOutOthersInput) (*SignOutOthersResponse, error) {
				want := SignOutOthersInput{UserID: testUserID, SessionID: testSessionID}
				if input != want {
					t.Errorf("expected input %+v, got %+v", want, input)
				}
				return &SignOutOthersResponse{SignedOut: 3}, tt.serviceErr
			}

			router := newAuthTestRouter()
			router.POST("/test", NewHandler(svc, true).HandleSignOutOthers)
			w := serveAuthRequest(t, router, http.MethodPost, "/test", "")
			requireEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg, tt.wantMetadata)
		})
	}
}

func TestHandler_HandleGetSessions(t *testing.T) {
	sampleResp := &GetSessionsResponse{
		ActiveSessions:   []SessionResponse{{ID: testSessionID, UserAgent: testUA, IP: testIP, Geolocation: testLocation, CreatedAt: 1, LastActiveAt: 2, AbsExpiry: 3, Current: true}},
		PreviousSessions: []SessionResponse{},
		Pagination:       pagination.NewMetadata(2, 5, 6),
	}

	wantMeta := map[string]any{
		"active_sessions": []any{
			map[string]any{
				"id":             testSessionID,
				"useragent":      testUA,
				"ip":             testIP,
				"geolocation":    testLocation,
				"created_at":     float64(1),
				"last_active_at": float64(2),
				"abs_expiry":     float64(3),
				"revoked_at":     nil,
				"revoked_reason": nil,
				"current":        true,
			},
		},
		"previous_sessions": []any{},
		"pagination": map[string]any{
			"page":          float64(2),
			"limit":         float64(5),
			"total_items":   float64(6),
			"total_pages":   float64(2),
			"has_next_page": false,
			"has_prev_page": true,
		},
	}

	tests := []struct {
		name         string
		query        string
		wantCall     bool
		wantPage     int
		wantLimit    int
		serviceErr   error
		wantStatus   int
		wantSuccess  bool
		wantMsg      string
		wantMetadata map[string]any
	}{
		{name: "bad page", query: "?page=0", wantStatus: http.StatusBadRequest, wantMsg: validation.PageValidationMessage()},
		{name: "bad limit", query: "?limit=101", wantStatus: http.StatusBadRequest, wantMsg: validation.LimitValidationMessage()},
		{name: "service error", query: "?page=2&limit=5", wantCall: true, wantPage: 2, wantLimit: 5, serviceErr: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantMsg: "Failed to fetch sessions"},
		{name: "default pagination", query: "", wantCall: true, wantPage: validation.DefaultPage, wantLimit: validation.DefaultLimit, wantStatus: http.StatusOK, wantSuccess: true, wantMsg: "Sessions fetched successfully", wantMetadata: wantMeta},
		{name: "explicit pagination", query: "?page=2&limit=5", wantCall: true, wantPage: 2, wantLimit: 5, wantStatus: http.StatusOK, wantSuccess: true, wantMsg: "Sessions fetched successfully", wantMetadata: wantMeta},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockService{t: t}
			if tt.wantCall {
				svc.getSessions = func(_ context.Context, input GetSessionsInput) (*GetSessionsResponse, error) {
					want := GetSessionsInput{UserID: testUserID, SessionID: testSessionID, Page: tt.wantPage, Limit: tt.wantLimit}
					if input != want {
						t.Errorf("expected input %+v, got %+v", want, input)
					}
					return sampleResp, tt.serviceErr
				}
			}

			router := newAuthTestRouter()
			router.GET("/test", NewHandler(svc, true).HandleGetSessions)
			w := serveAuthRequest(t, router, http.MethodGet, "/test"+tt.query, "")
			requireEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg, tt.wantMetadata)
		})
	}
}

func TestHandler_HandleMFAInit(t *testing.T) {
	validReq := mfaInitRequest{DeviceName: "My Phone", Password: testPass}

	tests := []struct {
		name         string
		body         any
		wantCall     bool
		serviceErr   error
		wantStatus   int
		wantSuccess  bool
		wantMsg      string
		wantMetadata map[string]any
	}{
		{name: "empty body", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "malformed JSON", body: "{", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "oversized body", body: oversizedJSON("device_name"), wantStatus: http.StatusRequestEntityTooLarge, wantMsg: "Request body too large"},
		{name: "invalid device name", body: mfaInitRequest{DeviceName: "   ", Password: testPass}, wantStatus: http.StatusBadRequest, wantMsg: validation.MFADeviceNameValidationMessage()},
		{name: "invalid password", body: mfaInitRequest{DeviceName: "My Phone", Password: ""}, wantStatus: http.StatusBadRequest, wantMsg: "Invalid password"},
		{name: "already enabled", body: validReq, wantCall: true, serviceErr: ErrMFAAlreadyEnabled, wantStatus: http.StatusConflict, wantMsg: "MFA is already enabled"},
		{name: "wrong password", body: validReq, wantCall: true, serviceErr: ErrInvalidPassword, wantStatus: http.StatusBadRequest, wantMsg: "Invalid password"},
		{name: "user not found", body: validReq, wantCall: true, serviceErr: ErrUserNotFound, wantStatus: http.StatusUnauthorized, wantMsg: "User not found"},
		{name: "service error", body: validReq, wantCall: true, serviceErr: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantMsg: "Failed to start MFA setup"},
		{
			name:         "success",
			body:         validReq,
			wantCall:     true,
			wantStatus:   http.StatusOK,
			wantSuccess:  true,
			wantMsg:      "MFA setup started successfully",
			wantMetadata: map[string]any{"secret": "JBSWY3DPEHPK3PXP", "url": "otpauth://totp/Trimium:a@b.com"}, // #nosec G101 -- test fixture
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockService{t: t}
			if tt.wantCall {
				svc.mfaInit = func(_ context.Context, input MFAInitInput) (*MFAInitResponse, error) {
					want := MFAInitInput{UserID: testUserID, DeviceName: "My Phone", Password: testPass}
					if input != want {
						t.Errorf("expected input %+v, got %+v", want, input)
					}
					return &MFAInitResponse{Secret: "JBSWY3DPEHPK3PXP", URL: "otpauth://totp/Trimium:a@b.com"}, tt.serviceErr // #nosec G101 -- test fixture
				}
			}

			router := newAuthTestRouter()
			router.POST("/test", NewHandler(svc, true).HandleMFAInit)
			w := serveAuthRequest(t, router, http.MethodPost, "/test", jsonBody(t, tt.body))
			requireEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg, tt.wantMetadata)
		})
	}
}

func TestHandler_HandleMFAVerify(t *testing.T) {
	validReq := mfaVerifyRequest{Code: testCode}

	tests := []struct {
		name         string
		body         any
		wantCall     bool
		serviceErr   error
		wantStatus   int
		wantSuccess  bool
		wantMsg      string
		wantMetadata map[string]any
	}{
		{name: "empty body", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "malformed JSON", body: "{", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "oversized body", body: oversizedJSON("code"), wantStatus: http.StatusRequestEntityTooLarge, wantMsg: "Request body too large"},
		{name: "invalid code", body: mfaVerifyRequest{Code: "12a456"}, wantStatus: http.StatusBadRequest, wantMsg: validation.MFACodeValidationMessage()},
		{name: "already enabled", body: validReq, wantCall: true, serviceErr: ErrMFAAlreadyEnabled, wantStatus: http.StatusConflict, wantMsg: "MFA is already enabled"},
		{name: "not started", body: validReq, wantCall: true, serviceErr: ErrMFANotStarted, wantStatus: http.StatusBadRequest, wantMsg: "MFA setup has not started"},
		{name: "expired", body: validReq, wantCall: true, serviceErr: ErrMFAEnrollmentExpired, wantStatus: http.StatusBadRequest, wantMsg: "MFA setup has expired, start again"},
		{name: "wrong code", body: validReq, wantCall: true, serviceErr: ErrMFAInvalidCode, wantStatus: http.StatusBadRequest, wantMsg: "Invalid authentication code"},
		{name: "user not found", body: validReq, wantCall: true, serviceErr: ErrUserNotFound, wantStatus: http.StatusUnauthorized, wantMsg: "User not found"},
		{name: "service error", body: validReq, wantCall: true, serviceErr: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantMsg: "Failed to verify MFA code"},
		{
			name:         "success",
			body:         validReq,
			wantCall:     true,
			wantStatus:   http.StatusOK,
			wantSuccess:  true,
			wantMsg:      "MFA enabled successfully",
			wantMetadata: map[string]any{"recovery_codes": []any{"CODE1", "CODE2"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockService{t: t}
			if tt.wantCall {
				svc.mfaVerify = func(_ context.Context, input MFAVerifyInput) (*MFAVerifyResponse, error) {
					want := MFAVerifyInput{UserID: testUserID, Code: testCode, IP: testIP, Location: testLocation, UserAgent: testUA}
					if input != want {
						t.Errorf("expected input %+v, got %+v", want, input)
					}
					return &MFAVerifyResponse{RecoveryCodes: []string{"CODE1", "CODE2"}}, tt.serviceErr
				}
			}

			router := newAuthTestRouter()
			router.POST("/test", NewHandler(svc, true).HandleMFAVerify)
			w := serveAuthRequest(t, router, http.MethodPost, "/test", jsonBody(t, tt.body))
			requireEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg, tt.wantMetadata)
		})
	}
}

func TestHandler_HandleMFAOff(t *testing.T) {
	validReq := mfaOffRequest{Code: testCode, Password: testPass}

	tests := []struct {
		name         string
		body         any
		wantCall     bool
		turnedOff    bool
		serviceErr   error
		wantStatus   int
		wantSuccess  bool
		wantMsg      string
		wantMetadata map[string]any
	}{
		{name: "empty body", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "malformed JSON", body: "{", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "oversized body", body: oversizedJSON("code"), wantStatus: http.StatusRequestEntityTooLarge, wantMsg: "Request body too large"},
		{name: "invalid code", body: mfaOffRequest{Code: "123", Password: testPass}, wantStatus: http.StatusBadRequest, wantMsg: validation.MFACodeValidationMessage()},
		{name: "invalid password", body: mfaOffRequest{Code: testCode, Password: ""}, wantStatus: http.StatusBadRequest, wantMsg: "Invalid password"},
		{name: "wrong password", body: validReq, wantCall: true, serviceErr: ErrInvalidPassword, wantStatus: http.StatusBadRequest, wantMsg: "Invalid password"},
		{name: "wrong code", body: validReq, wantCall: true, serviceErr: ErrMFAInvalidCode, wantStatus: http.StatusBadRequest, wantMsg: "Invalid authentication code"},
		{name: "not enabled", body: validReq, wantCall: true, serviceErr: ErrMFANotEnabled, wantStatus: http.StatusConflict, wantMsg: "MFA is not enabled"},
		{name: "user not found", body: validReq, wantCall: true, serviceErr: ErrUserNotFound, wantStatus: http.StatusUnauthorized, wantMsg: "User not found"},
		{name: "service error", body: validReq, wantCall: true, serviceErr: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantMsg: "Failed to turn off MFA"},
		{name: "already off", body: validReq, wantCall: true, turnedOff: false, wantStatus: http.StatusOK, wantSuccess: true, wantMsg: "MFA is already off", wantMetadata: map[string]any{"turned_off": false}},
		{name: "turned off", body: validReq, wantCall: true, turnedOff: true, wantStatus: http.StatusOK, wantSuccess: true, wantMsg: "MFA disabled successfully", wantMetadata: map[string]any{"turned_off": true}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockService{t: t}
			if tt.wantCall {
				svc.mfaOff = func(_ context.Context, input MFAOffInput) (*MFAOffResponse, error) {
					want := MFAOffInput{UserID: testUserID, Code: testCode, Password: testPass, IP: testIP, Location: testLocation, UserAgent: testUA}
					if input != want {
						t.Errorf("expected input %+v, got %+v", want, input)
					}
					return &MFAOffResponse{TurnedOff: tt.turnedOff}, tt.serviceErr
				}
			}

			router := newAuthTestRouter()
			router.POST("/test", NewHandler(svc, true).HandleMFAOff)
			w := serveAuthRequest(t, router, http.MethodPost, "/test", jsonBody(t, tt.body))
			requireEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg, tt.wantMetadata)
		})
	}
}

func TestHandler_HandleMFAForgot(t *testing.T) {
	validReq := mfaForgotRequest{Email: testEmail, Password: testPass, RecoveryCode: testRecovery}

	tests := []struct {
		name        string
		body        any
		wantCall    bool
		serviceErr  error
		wantStatus  int
		wantSuccess bool
		wantMsg     string
	}{
		{name: "empty body", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "malformed JSON", body: "{", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "oversized body", body: oversizedJSON("email"), wantStatus: http.StatusRequestEntityTooLarge, wantMsg: "Request body too large"},
		{name: "invalid email", body: mfaForgotRequest{Email: "bad", Password: testPass, RecoveryCode: testRecovery}, wantStatus: http.StatusBadRequest, wantMsg: validation.EmailValidationMessage("bad")},
		{name: "invalid password", body: mfaForgotRequest{Email: testEmail, Password: "", RecoveryCode: testRecovery}, wantStatus: http.StatusBadRequest, wantMsg: "Invalid password"},
		{name: "invalid recovery code", body: mfaForgotRequest{Email: testEmail, Password: testPass, RecoveryCode: "short"}, wantStatus: http.StatusBadRequest, wantMsg: validation.MFARecoveryCodeValidationMessage()},
		{name: "invalid credentials", body: validReq, wantCall: true, serviceErr: ErrInvalidCredentials, wantStatus: http.StatusUnauthorized, wantMsg: "Invalid email, password or recovery code"},
		{name: "mfa not enabled", body: validReq, wantCall: true, serviceErr: ErrMFANotEnabled, wantStatus: http.StatusConflict, wantMsg: "MFA is not enabled"},
		{name: "invalid recovery code error", body: validReq, wantCall: true, serviceErr: ErrMFAInvalidRecoveryCode, wantStatus: http.StatusBadRequest, wantMsg: "Invalid recovery code"},
		{name: "service error", body: validReq, wantCall: true, serviceErr: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantMsg: "Failed to recover the MFA account"},
		{name: "success", body: validReq, wantCall: true, wantStatus: http.StatusOK, wantSuccess: true, wantMsg: "MFA disabled successfully"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockService{t: t}
			if tt.wantCall {
				svc.mfaForgot = func(_ context.Context, input MFAForgotInput) error {
					want := MFAForgotInput{Email: testEmail, Password: testPass, RecoveryCode: testRecovery, IP: testIP, Location: testLocation, UserAgent: testUA}
					if input != want {
						t.Errorf("expected input %+v, got %+v", want, input)
					}
					return tt.serviceErr
				}
			}

			router := newAuthTestRouter()
			router.POST("/test", NewHandler(svc, true).HandleMFAForgot)
			w := serveAuthRequest(t, router, http.MethodPost, "/test", jsonBody(t, tt.body))
			requireEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg, nil)
		})
	}
}

func TestHandler_HandleMFAState(t *testing.T) {
	tests := []struct {
		name         string
		mfaEnabled   bool
		serviceErr   error
		wantStatus   int
		wantSuccess  bool
		wantMsg      string
		wantMetadata map[string]any
	}{
		{name: "service error", serviceErr: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantMsg: "Failed to get MFA state"},
		{name: "mfa off", wantStatus: http.StatusOK, wantSuccess: true, wantMsg: "MFA state fetched successfully", wantMetadata: map[string]any{"mfa_enabled": false}},
		{name: "mfa on", mfaEnabled: true, wantStatus: http.StatusOK, wantSuccess: true, wantMsg: "MFA state fetched successfully", wantMetadata: map[string]any{"mfa_enabled": true}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockService{t: t, mfaState: func(_ context.Context, input MFAStateInput) (*MFAStateResponse, error) {
				if input != (MFAStateInput{UserID: testUserID}) {
					t.Errorf("expected input %+v, got %+v", MFAStateInput{UserID: testUserID}, input)
				}
				return &MFAStateResponse{MFAEnabled: tt.mfaEnabled}, tt.serviceErr
			}}

			router := newAuthTestRouter()
			router.GET("/test", NewHandler(svc, true).HandleMFAState)
			w := serveAuthRequest(t, router, http.MethodGet, "/test", "")
			requireEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg, tt.wantMetadata)
		})
	}
}

func TestHandler_HandleResetPasswordInit(t *testing.T) {
	tests := []struct {
		name        string
		body        any
		wantCall    bool
		serviceErr  error
		wantStatus  int
		wantSuccess bool
		wantMsg     string
	}{
		{name: "empty body", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "malformed JSON", body: "{", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "oversized body", body: oversizedJSON("email"), wantStatus: http.StatusRequestEntityTooLarge, wantMsg: "Request body too large"},
		{name: "invalid email", body: resetPasswordInitRequest{Email: "bad"}, wantStatus: http.StatusBadRequest, wantMsg: validation.EmailValidationMessage("bad")},
		{name: "service error", body: resetPasswordInitRequest{Email: testEmail}, wantCall: true, serviceErr: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantMsg: "Failed to initiate password reset"},
		{name: "success", body: resetPasswordInitRequest{Email: testEmail}, wantCall: true, wantStatus: http.StatusOK, wantSuccess: true, wantMsg: "If an account exists for this email, further instructions will be sent to it"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockService{t: t}
			if tt.wantCall {
				svc.resetPasswordInit = func(_ context.Context, input ResetPasswordInitInput) error {
					want := ResetPasswordInitInput{Email: testEmail, IP: testIP, Location: testLocation, UserAgent: testUA}
					if input != want {
						t.Errorf("expected input %+v, got %+v", want, input)
					}
					return tt.serviceErr
				}
			}

			router := newAuthTestRouter()
			router.POST("/test", NewHandler(svc, true).HandleResetPasswordInit)
			w := serveAuthRequest(t, router, http.MethodPost, "/test", jsonBody(t, tt.body))
			requireEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg, nil)
		})
	}
}

func TestHandler_HandleResetPasswordVerify(t *testing.T) {
	tests := []struct {
		name        string
		body        any
		wantCall    bool
		serviceErr  error
		wantStatus  int
		wantSuccess bool
		wantMsg     string
	}{
		{name: "empty body", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "malformed JSON", body: "{", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "oversized body", body: oversizedJSON("rid"), wantStatus: http.StatusRequestEntityTooLarge, wantMsg: "Request body too large"},
		{name: "rid not found", body: resetPasswordVerifyRequest{RID: "rid-1"}, wantCall: true, serviceErr: ErrResetRIDNotFound, wantStatus: http.StatusBadRequest, wantMsg: "Reset link is invalid or expired"},
		{name: "rid mismatch", body: resetPasswordVerifyRequest{RID: "rid-1"}, wantCall: true, serviceErr: ErrResetRIDMismatch, wantStatus: http.StatusBadRequest, wantMsg: "Password reset must be done on the same internet connection and browser used to request it"},
		{name: "service error", body: resetPasswordVerifyRequest{RID: "rid-1"}, wantCall: true, serviceErr: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantMsg: "Failed to verify password reset"},
		{name: "success", body: resetPasswordVerifyRequest{RID: "rid-1"}, wantCall: true, wantStatus: http.StatusOK, wantSuccess: true, wantMsg: "Reset link verified successfully"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockService{t: t}
			if tt.wantCall {
				svc.resetPasswordVerify = func(_ context.Context, input ResetPasswordVerifyInput) error {
					want := ResetPasswordVerifyInput{RID: "rid-1", IP: testIP, UserAgent: testUA}
					if input != want {
						t.Errorf("expected input %+v, got %+v", want, input)
					}
					return tt.serviceErr
				}
			}

			router := newAuthTestRouter()
			router.POST("/test", NewHandler(svc, true).HandleResetPasswordVerify)
			w := serveAuthRequest(t, router, http.MethodPost, "/test", jsonBody(t, tt.body))
			requireEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg, nil)
		})
	}
}

func TestHandler_HandleResetPasswordComplete(t *testing.T) {
	validReq := resetPasswordCompleteRequest{RID: "rid-1", Password: testNewPass}

	tests := []struct {
		name        string
		body        any
		wantCall    bool
		serviceErr  error
		wantStatus  int
		wantSuccess bool
		wantMsg     string
	}{
		{name: "empty body", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "malformed JSON", body: "{", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "oversized body", body: oversizedJSON("password"), wantStatus: http.StatusRequestEntityTooLarge, wantMsg: "Request body too large"},
		{name: "invalid password", body: resetPasswordCompleteRequest{RID: "rid-1", Password: "weak"}, wantStatus: http.StatusBadRequest, wantMsg: validation.PasswordValidationMessage()},
		{name: "rid not found", body: validReq, wantCall: true, serviceErr: ErrResetRIDNotFound, wantStatus: http.StatusBadRequest, wantMsg: "Reset link is invalid or expired"},
		{name: "password unchanged", body: validReq, wantCall: true, serviceErr: ErrPasswordUnchanged, wantStatus: http.StatusBadRequest, wantMsg: "New password must be different from the current password"},
		{name: "service error", body: validReq, wantCall: true, serviceErr: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantMsg: "Failed to reset password"},
		{name: "success", body: validReq, wantCall: true, wantStatus: http.StatusOK, wantSuccess: true, wantMsg: "Password reset successfully"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockService{t: t}
			if tt.wantCall {
				svc.resetPasswordComplete = func(_ context.Context, input ResetPasswordCompleteInput) error {
					want := ResetPasswordCompleteInput{RID: "rid-1", Password: testNewPass, IP: testIP, Location: testLocation, UserAgent: testUA}
					if input != want {
						t.Errorf("expected input %+v, got %+v", want, input)
					}
					return tt.serviceErr
				}
			}

			router := newAuthTestRouter()
			router.POST("/test", NewHandler(svc, true).HandleResetPasswordComplete)
			w := serveAuthRequest(t, router, http.MethodPost, "/test", jsonBody(t, tt.body))
			requireEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg, nil)
		})
	}
}

func TestHandler_HandleChangePassword(t *testing.T) {
	validReq := changePasswordRequest{CurrentPassword: testPass, NewPassword: testNewPass}

	tests := []struct {
		name        string
		body        any
		wantCall    bool
		serviceErr  error
		wantStatus  int
		wantSuccess bool
		wantMsg     string
	}{
		{name: "empty body", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "malformed JSON", body: "{", wantStatus: http.StatusBadRequest, wantMsg: "Invalid request body"},
		{name: "oversized body", body: oversizedJSON("current_password"), wantStatus: http.StatusRequestEntityTooLarge, wantMsg: "Request body too large"},
		{name: "invalid current password input", body: changePasswordRequest{CurrentPassword: "", NewPassword: testNewPass}, wantStatus: http.StatusBadRequest, wantMsg: "Invalid current password"},
		{name: "invalid new password", body: changePasswordRequest{CurrentPassword: testPass, NewPassword: "weak"}, wantStatus: http.StatusBadRequest, wantMsg: validation.PasswordValidationMessage()},
		{name: "wrong current password", body: validReq, wantCall: true, serviceErr: ErrInvalidPassword, wantStatus: http.StatusBadRequest, wantMsg: "Invalid current password"},
		{name: "password unchanged", body: validReq, wantCall: true, serviceErr: ErrPasswordUnchanged, wantStatus: http.StatusBadRequest, wantMsg: "New password must be different from the current password"},
		{name: "user not found", body: validReq, wantCall: true, serviceErr: ErrUserNotFound, wantStatus: http.StatusUnauthorized, wantMsg: "User not found"},
		{name: "service error", body: validReq, wantCall: true, serviceErr: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantMsg: "Failed to change password"},
		{name: "success", body: validReq, wantCall: true, wantStatus: http.StatusOK, wantSuccess: true, wantMsg: "Password changed successfully"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockService{t: t}
			if tt.wantCall {
				svc.changePassword = func(_ context.Context, input ChangePasswordInput) error {
					want := ChangePasswordInput{
						UserID:          testUserID,
						SessionID:       testSessionID,
						CurrentPassword: testPass,
						NewPassword:     testNewPass,
						IP:              testIP,
						Location:        testLocation,
						UserAgent:       testUA,
					}
					if input != want {
						t.Errorf("expected input %+v, got %+v", want, input)
					}
					return tt.serviceErr
				}
			}

			router := newAuthTestRouter()
			router.POST("/test", NewHandler(svc, true).HandleChangePassword)
			w := serveAuthRequest(t, router, http.MethodPost, "/test", jsonBody(t, tt.body))
			requireEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg, nil)
		})
	}
}

func TestValidateCreateUser(t *testing.T) {
	tests := []struct {
		name    string
		req     createUserRequest
		wantErr error
	}{
		{name: "valid", req: createUserRequest{FirstName: "John", LastName: "Doe", Username: "john_doe", Password: testPass}},
		{name: "first name wins over all", req: createUserRequest{FirstName: "", LastName: "", Username: "x", Password: "x"}, wantErr: errFirstNameInvalid},
		{name: "last name wins over username and password", req: createUserRequest{FirstName: "John", LastName: "", Username: "x", Password: "x"}, wantErr: errLastNameInvalid},
		{name: "username wins over password", req: createUserRequest{FirstName: "John", LastName: "Doe", Username: "x", Password: "x"}, wantErr: errUsernameInvalid},
		{name: "password last", req: createUserRequest{FirstName: "John", LastName: "Doe", Username: "john_doe", Password: "x"}, wantErr: errPasswordInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateCreateUser(tt.req)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("expected error %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestCreateUserValidationMessage(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		wantMsg string
	}{
		{name: "first name", err: errFirstNameInvalid, wantMsg: validation.FirstNameValidationMessage()},
		{name: "last name", err: errLastNameInvalid, wantMsg: validation.LastNameValidationMessage()},
		{name: "username", err: errUsernameInvalid, wantMsg: validation.UsernameValidationMessage()},
		{name: "password", err: errPasswordInvalid, wantMsg: validation.PasswordValidationMessage()},
		{name: "unknown error fallback", err: errors.New("other"), wantMsg: "Invalid request body"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := createUserValidationMessage(tt.err); got != tt.wantMsg {
				t.Errorf("expected message %q, got %q", tt.wantMsg, got)
			}
		})
	}
}
