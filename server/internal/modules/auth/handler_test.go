package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"server/internal/response"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

// mockService implements the Service interface and records the arguments of
// the most recent call so handlers can be asserted end-to-end.
type mockService struct {
	err error

	calls         int
	lastEmail     string
	lastIP        string
	lastLocation  string
	lastUA        string
	lastOTP       string
	lastFirstName string
	lastLastName  string
	lastUsername  string
	lastPassword  string
}

func (m *mockService) SignUpInit(_ context.Context, email, ip, location, ua string) error {
	m.calls++
	m.lastEmail, m.lastIP, m.lastLocation, m.lastUA = email, ip, location, ua
	return m.err
}

func (m *mockService) SignUpVerify(_ context.Context, email, otp string) error {
	m.calls++
	m.lastEmail, m.lastOTP = email, otp
	return m.err
}

func (m *mockService) SignUpCreate(
	_ context.Context,
	firstName, lastName, email, username, password string,
) error {
	m.calls++
	m.lastFirstName, m.lastLastName = firstName, lastName
	m.lastEmail, m.lastUsername, m.lastPassword = email, username, password
	return m.err
}

func (m *mockService) ResetPasswordInit(_ context.Context, email, ip, location, ua string) error {
	m.calls++
	m.lastEmail, m.lastIP, m.lastLocation, m.lastUA = email, ip, location, ua
	return m.err
}

func (m *mockService) ResetPasswordVerify(_ context.Context, email, otp string) error {
	m.calls++
	m.lastEmail, m.lastOTP = email, otp
	return m.err
}

func (m *mockService) ResetPassword(_ context.Context, email, password string) error {
	m.calls++
	m.lastEmail, m.lastPassword = email, password
	return m.err
}

func postJSON(t *testing.T, body any, register func(*gin.Engine, *mockService)) *httptest.ResponseRecorder {
	t.Helper()

	svc := &mockService{}
	router := gin.New()
	register(router, svc)

	var reader *strings.Reader
	if raw, ok := body.(string); ok {
		reader = strings.NewReader(raw) // deliberately malformed bodies pass through
	} else {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("failed to marshal request body: %v", err)
		}
		reader = strings.NewReader(string(data))
	}

	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/test", reader)
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	return w
}

func decodeEnvelope(t *testing.T, w *httptest.ResponseRecorder) response.Response {
	t.Helper()

	var got response.Response
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to parse response JSON %q: %v", w.Body.String(), err)
	}
	return got
}

func assertEnvelope(t *testing.T, w *httptest.ResponseRecorder, wantStatus int, wantSuccess bool, wantMsg string) {
	t.Helper()

	if w.Code != wantStatus {
		t.Fatalf("expected status %d, got %d: %s", wantStatus, w.Code, w.Body.String())
	}
	got := decodeEnvelope(t, w)
	if got.Success != wantSuccess {
		t.Errorf("expected success %v, got %v", wantSuccess, got.Success)
	}
	if got.Msg != wantMsg {
		t.Errorf("expected msg %q, got %q", wantMsg, got.Msg)
	}
	if got.Timestamp <= 0 {
		t.Errorf("expected positive timestamp, got %d", got.Timestamp)
	}
}

func TestHandler_HandleSignUpInit(t *testing.T) {
	tests := []struct {
		name        string
		body        any
		serviceErr  error
		wantStatus  int
		wantSuccess bool
		wantMsg     string
	}{
		{
			name:        "success",
			body:        map[string]string{"email": "user@example.com"},
			wantStatus:  http.StatusOK,
			wantSuccess: true,
			wantMsg:     "Verification code sent successfully",
		},
		{
			name:        "email is trimmed",
			body:        map[string]string{"email": "  user@example.com  "},
			wantStatus:  http.StatusOK,
			wantSuccess: true,
			wantMsg:     "Verification code sent successfully",
		},
		{
			name:        "malformed body",
			body:        "not-json",
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Invalid request body",
		},
		{
			name:        "uppercase email",
			body:        map[string]string{"email": "User@Example.com"},
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Email must be lowercase",
		},
		{
			name:        "plus alias email",
			body:        map[string]string{"email": "user+tag@example.com"},
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Email aliases are not allowed",
		},
		{
			name:        "invalid email",
			body:        map[string]string{"email": "not-an-email"},
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Invalid email address",
		},
		{
			name:        "email already registered",
			body:        map[string]string{"email": "user@example.com"},
			serviceErr:  ErrEmailAlreadyRegistered,
			wantStatus:  http.StatusConflict,
			wantSuccess: false,
			wantMsg:     "Email is already registered",
		},
		{
			name:        "service failure",
			body:        map[string]string{"email": "user@example.com"},
			serviceErr:  errors.New("redis down"),
			wantStatus:  http.StatusInternalServerError,
			wantSuccess: false,
			wantMsg:     "Failed to initiate signup",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			register := func(r *gin.Engine, svc *mockService) {
				r.POST("/test", NewHandler(svc).HandleSignUpInit)
			}
			w := postJSON(t, tt.body, func(r *gin.Engine, svc *mockService) {
				svc.err = tt.serviceErr
				register(r, svc)
			})

			assertEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg)
		})
	}
}

func TestHandler_HandleSignUpInit_ForwardsRequestContext(t *testing.T) {
	svc := &mockService{}
	router := gin.New()
	router.POST("/test", NewHandler(svc).HandleSignUpInit)

	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/test", strings.NewReader(`{"email":"user@example.com"}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, w.Code, w.Body.String())
	}
	if svc.lastEmail != "user@example.com" {
		t.Errorf("expected validated email %q, got %q", "user@example.com", svc.lastEmail)
	}
	if svc.lastIP != "Unknown" {
		t.Errorf("expected fallback IP %q, got %q", "Unknown", svc.lastIP)
	}
	if svc.lastLocation != "Unknown Location" {
		t.Errorf("expected fallback location %q, got %q", "Unknown Location", svc.lastLocation)
	}
	if svc.lastUA != "Unknown Device" {
		t.Errorf("expected fallback UA %q, got %q", "Unknown Device", svc.lastUA)
	}
}

func TestHandler_HandleSignUpVerify(t *testing.T) {
	tests := []struct {
		name        string
		body        any
		serviceErr  error
		wantStatus  int
		wantSuccess bool
		wantMsg     string
	}{
		{
			name:        "success",
			body:        map[string]string{"email": "user@example.com", "otp": "ABC123"},
			wantStatus:  http.StatusOK,
			wantSuccess: true,
			wantMsg:     "Email verified successfully",
		},
		{
			name:        "malformed body",
			body:        "not-json",
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Invalid request body",
		},
		{
			name:        "email with trailing space is trimmed",
			body:        map[string]string{"email": "user@example.com ", "otp": "ABC123"},
			wantStatus:  http.StatusOK,
			wantSuccess: true,
			wantMsg:     "Email verified successfully",
		},
		{
			name:        "uppercase email",
			body:        map[string]string{"email": "USER@EXAMPLE.COM", "otp": "ABC123"},
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Email must be lowercase",
		},
		{
			name:        "otp too short",
			body:        map[string]string{"email": "user@example.com", "otp": "AB1"},
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Invalid verification code",
		},
		{
			name:        "otp with invalid characters",
			body:        map[string]string{"email": "user@example.com", "otp": "abc123"},
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Invalid verification code",
		},
		{
			name:        "missing otp",
			body:        map[string]string{"email": "user@example.com"},
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Invalid verification code",
		},
		{
			name:        "otp not found",
			body:        map[string]string{"email": "user@example.com", "otp": "ABC123"},
			serviceErr:  ErrSignUpOTPNotFound,
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Verification code not found or expired",
		},
		{
			name:        "otp mismatch",
			body:        map[string]string{"email": "user@example.com", "otp": "ABC123"},
			serviceErr:  ErrInvalidOTP,
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Invalid verification code",
		},
		{
			name:        "max attempts exceeded",
			body:        map[string]string{"email": "user@example.com", "otp": "ABC123"},
			serviceErr:  ErrMaxVerificationAttempts,
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Maximum verification attempts exceeded",
		},
		{
			name:        "service failure",
			body:        map[string]string{"email": "user@example.com", "otp": "ABC123"},
			serviceErr:  errors.New("redis down"),
			wantStatus:  http.StatusInternalServerError,
			wantSuccess: false,
			wantMsg:     "Failed to verify signup",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := postJSON(t, tt.body, func(r *gin.Engine, svc *mockService) {
				svc.err = tt.serviceErr
				r.POST("/test", NewHandler(svc).HandleSignUpVerify)
			})

			assertEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg)
		})
	}
}

func TestHandler_HandleSignUpVerify_TrimsOTP(t *testing.T) {
	svc := &mockService{}
	router := gin.New()
	router.POST("/test", NewHandler(svc).HandleSignUpVerify)

	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodPost,
		"/test",
		strings.NewReader(`{"email":"user@example.com","otp":"  ABC123  "}`),
	)
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, w.Code, w.Body.String())
	}
	if svc.lastOTP != "ABC123" {
		t.Errorf("expected trimmed OTP %q, got %q", "ABC123", svc.lastOTP)
	}
}

func TestHandler_HandleCreateUser(t *testing.T) {
	valid := map[string]string{
		"first_name": "Jane",
		"last_name":  "Doe",
		"email":      "user@example.com",
		"username":   "jane-doe.01",
		"password":   "Str0ng!Pass",
	}

	mutate := func(overrides map[string]string) map[string]string {
		body := make(map[string]string, len(valid))
		for k, v := range valid {
			body[k] = v
		}
		for k, v := range overrides {
			body[k] = v
		}
		return body
	}

	tests := []struct {
		name        string
		body        any
		serviceErr  error
		wantStatus  int
		wantSuccess bool
		wantMsg     string
	}{
		{
			name:        "success",
			body:        valid,
			wantStatus:  http.StatusCreated,
			wantSuccess: true,
			wantMsg:     "User account created successfully",
		},
		{
			name:        "malformed body",
			body:        "not-json",
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Invalid request body",
		},
		{
			name:        "empty first name",
			body:        mutate(map[string]string{"first_name": "   "}),
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "First name must be 1-50 characters and contain only letters, spaces, hyphens, or apostrophes",
		},
		{
			name:        "first name with digits",
			body:        mutate(map[string]string{"first_name": "J0hn"}),
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "First name must be 1-50 characters and contain only letters, spaces, hyphens, or apostrophes",
		},
		{
			name:        "last name too long",
			body:        mutate(map[string]string{"last_name": strings.Repeat("a", 51)}),
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Last name must be 1-50 characters and contain only letters, spaces, hyphens, or apostrophes",
		},
		{
			name:        "invalid email",
			body:        mutate(map[string]string{"email": "USER@EXAMPLE.COM"}),
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Email must be lowercase",
		},
		{
			name:        "username too short",
			body:        mutate(map[string]string{"username": "ab"}),
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Username must be 3-30 characters and contain only letters, numbers, hyphens, or periods",
		},
		{
			name:        "username with invalid characters",
			body:        mutate(map[string]string{"username": "user_name!"}),
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Username must be 3-30 characters and contain only letters, numbers, hyphens, or periods",
		},
		{
			name:        "password too short",
			body:        mutate(map[string]string{"password": "Ab1!"}),
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Password must be at least 10 characters",
		},
		{
			name:        "password too long",
			body:        mutate(map[string]string{"password": strings.Repeat("a", 129) + "A1!"}),
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Password must be at most 128 characters",
		},
		{
			name:        "password without digit",
			body:        mutate(map[string]string{"password": "Abcdefgh!ijk"}),
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Password must contain uppercase, lowercase, number, and special character",
		},
		{
			name:        "signup not verified",
			body:        valid,
			serviceErr:  ErrSignUpNotVerified,
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Email is not verified or verification has expired",
		},
		{
			name:        "email already registered",
			body:        valid,
			serviceErr:  ErrEmailAlreadyRegistered,
			wantStatus:  http.StatusConflict,
			wantSuccess: false,
			wantMsg:     "Email is already registered",
		},
		{
			name:        "username already taken",
			body:        valid,
			serviceErr:  ErrUsernameAlreadyTaken,
			wantStatus:  http.StatusConflict,
			wantSuccess: false,
			wantMsg:     "Username is already taken",
		},
		{
			name:        "service failure",
			body:        valid,
			serviceErr:  errors.New("mongo down"),
			wantStatus:  http.StatusInternalServerError,
			wantSuccess: false,
			wantMsg:     "Failed to create user",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := postJSON(t, tt.body, func(r *gin.Engine, svc *mockService) {
				svc.err = tt.serviceErr
				r.POST("/test", NewHandler(svc).HandleCreateUser)
			})

			assertEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg)
		})
	}
}

func TestHandler_HandleCreateUser_TrimsNamesAndUsername(t *testing.T) {
	svc := &mockService{}
	router := gin.New()
	router.POST("/test", NewHandler(svc).HandleCreateUser)

	body := `{"first_name":"  Jane  ","last_name":"  Doe  ","email":"user@example.com","username":" jane ","password":"Str0ng!Pass"}`
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/test", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, w.Code, w.Body.String())
	}
	if svc.lastFirstName != "Jane" || svc.lastLastName != "Doe" || svc.lastUsername != "jane" {
		t.Errorf(
			"expected trimmed names and username, got firstName=%q lastName=%q username=%q",
			svc.lastFirstName,
			svc.lastLastName,
			svc.lastUsername,
		)
	}
}

func TestHandler_HandleResetPasswordInit(t *testing.T) {
	tests := []struct {
		name        string
		body        any
		serviceErr  error
		wantStatus  int
		wantSuccess bool
		wantMsg     string
	}{
		{
			name:        "success",
			body:        map[string]string{"email": "user@example.com"},
			wantStatus:  http.StatusOK,
			wantSuccess: true,
			wantMsg:     "Verification code sent successfully",
		},
		{
			name:        "malformed body",
			body:        "not-json",
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Invalid request body",
		},
		{
			name:        "plus alias email",
			body:        map[string]string{"email": "user+alias@example.com"},
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Email aliases are not allowed",
		},
		{
			name:        "email not found",
			body:        map[string]string{"email": "user@example.com"},
			serviceErr:  ErrEmailNotFound,
			wantStatus:  http.StatusNotFound,
			wantSuccess: false,
			wantMsg:     "Email is not registered",
		},
		{
			name:        "service failure",
			body:        map[string]string{"email": "user@example.com"},
			serviceErr:  errors.New("redis down"),
			wantStatus:  http.StatusInternalServerError,
			wantSuccess: false,
			wantMsg:     "Failed to initiate password reset",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := postJSON(t, tt.body, func(r *gin.Engine, svc *mockService) {
				svc.err = tt.serviceErr
				r.POST("/test", NewHandler(svc).HandleResetPasswordInit)
			})

			assertEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg)
		})
	}
}

func TestHandler_HandleResetPasswordVerify(t *testing.T) {
	tests := []struct {
		name        string
		body        any
		serviceErr  error
		wantStatus  int
		wantSuccess bool
		wantMsg     string
	}{
		{
			name:        "success",
			body:        map[string]string{"email": "user@example.com", "otp": "ABC123"},
			wantStatus:  http.StatusOK,
			wantSuccess: true,
			wantMsg:     "Email verified successfully",
		},
		{
			name:        "malformed body",
			body:        "not-json",
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Invalid request body",
		},
		{
			name:        "invalid email",
			body:        map[string]string{"email": "nope", "otp": "ABC123"},
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Invalid email address",
		},
		{
			name:        "invalid otp",
			body:        map[string]string{"email": "user@example.com", "otp": "AB1"},
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Invalid verification code",
		},
		{
			name:        "otp not found",
			body:        map[string]string{"email": "user@example.com", "otp": "ABC123"},
			serviceErr:  ErrResetPasswordOTPNotFound,
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Verification code not found or expired",
		},
		{
			name:        "otp mismatch",
			body:        map[string]string{"email": "user@example.com", "otp": "ABC123"},
			serviceErr:  ErrInvalidOTP,
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Invalid verification code",
		},
		{
			name:        "max attempts exceeded",
			body:        map[string]string{"email": "user@example.com", "otp": "ABC123"},
			serviceErr:  ErrMaxVerificationAttempts,
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Maximum verification attempts exceeded",
		},
		{
			name:        "service failure",
			body:        map[string]string{"email": "user@example.com", "otp": "ABC123"},
			serviceErr:  errors.New("redis down"),
			wantStatus:  http.StatusInternalServerError,
			wantSuccess: false,
			wantMsg:     "Failed to verify password reset",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := postJSON(t, tt.body, func(r *gin.Engine, svc *mockService) {
				svc.err = tt.serviceErr
				r.POST("/test", NewHandler(svc).HandleResetPasswordVerify)
			})

			assertEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg)
		})
	}
}

func TestHandler_HandleResetPassword(t *testing.T) {
	tests := []struct {
		name        string
		body        any
		serviceErr  error
		wantStatus  int
		wantSuccess bool
		wantMsg     string
	}{
		{
			name:        "success",
			body:        map[string]string{"email": "user@example.com", "password": "Str0ng!Pass"},
			wantStatus:  http.StatusOK,
			wantSuccess: true,
			wantMsg:     "Password reset successfully",
		},
		{
			name:        "malformed body",
			body:        "not-json",
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Invalid request body",
		},
		{
			name:        "invalid email",
			body:        map[string]string{"email": "not-an-email", "password": "Str0ng!Pass"},
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Invalid email address",
		},
		{
			name:        "weak password",
			body:        map[string]string{"email": "user@example.com", "password": "passwordonly"},
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Password must contain uppercase, lowercase, number, and special character",
		},
		{
			name:        "reset not verified",
			body:        map[string]string{"email": "user@example.com", "password": "Str0ng!Pass"},
			serviceErr:  ErrResetPasswordNotVerified,
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Password reset is not verified or verification has expired",
		},
		{
			name:        "email not found",
			body:        map[string]string{"email": "user@example.com", "password": "Str0ng!Pass"},
			serviceErr:  ErrEmailNotFound,
			wantStatus:  http.StatusNotFound,
			wantSuccess: false,
			wantMsg:     "Email is not registered",
		},
		{
			name:        "service failure",
			body:        map[string]string{"email": "user@example.com", "password": "Str0ng!Pass"},
			serviceErr:  errors.New("mongo down"),
			wantStatus:  http.StatusInternalServerError,
			wantSuccess: false,
			wantMsg:     "Failed to reset password",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := postJSON(t, tt.body, func(r *gin.Engine, svc *mockService) {
				svc.err = tt.serviceErr
				r.POST("/test", NewHandler(svc).HandleResetPassword)
			})

			assertEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg)
		})
	}
}

func TestNewHandler(t *testing.T) {
	if h := NewHandler(&mockService{}); h == nil {
		t.Fatal("expected NewHandler to return a non-nil handler")
	}
}

func TestValidateSignUpEmail(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr error
	}{
		{name: "valid", raw: "user@example.com", want: "user@example.com"},
		{name: "trims surrounding spaces", raw: "  user@example.com\t", want: "user@example.com"},
		{name: "uppercase rejected", raw: "User@Example.com", wantErr: errEmailMustBeLowercase},
		{name: "plus alias rejected", raw: "user+tag@example.com", wantErr: errEmailAliasNotAllowed},
		{name: "missing at sign", raw: "user.example.com", wantErr: errEmailInvalid},
		{name: "missing domain", raw: "user@", wantErr: errEmailInvalid},
		{name: "empty", raw: "", wantErr: errEmailInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validateSignUpEmail(tt.raw)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				if got != "" {
					t.Errorf("expected empty email on error, got %q", got)
				}
				return
			}

			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
			if got != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestIsValidName(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want bool
	}{
		{name: "letters", raw: "Jane", want: true},
		{name: "with hyphen", raw: "Jean-Luc", want: true},
		{name: "with apostrophe", raw: "O'Connor", want: true},
		{name: "with spaces", raw: "Mary Jane", want: true},
		{name: "accented letters", raw: "José", want: true},
		{name: "single letter", raw: "A", want: true},
		{name: "empty", raw: "", want: false},
		{name: "digits", raw: "J0hn", want: false},
		{name: "emoji", raw: "Jane😀", want: false},
		{name: "too long", raw: strings.Repeat("a", 51), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidName(tt.raw); got != tt.want {
				t.Errorf("isValidName(%q) = %v, want %v", tt.raw, got, tt.want)
			}
		})
	}
}

func TestIsValidUsername(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want bool
	}{
		{name: "letters", raw: "jane", want: true},
		{name: "with hyphen and period", raw: "jane-doe.01", want: true},
		{name: "minimum length", raw: "abc", want: true},
		{name: "maximum length", raw: strings.Repeat("a", 30), want: true},
		{name: "too short", raw: "ab", want: false},
		{name: "too long", raw: strings.Repeat("a", 31), want: false},
		{name: "underscore", raw: "jane_doe", want: false},
		{name: "spaces", raw: "jane doe", want: false},
		{name: "unicode letters", raw: "jöhne", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidUsername(tt.raw); got != tt.want {
				t.Errorf("isValidUsername(%q) = %v, want %v", tt.raw, got, tt.want)
			}
		})
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  error
	}{
		{name: "valid", password: "Str0ng!Pass", wantErr: nil},
		{name: "minimum length", password: "Abcdef1!xy", wantErr: nil},
		{name: "maximum length", password: strings.Repeat("aA1!", 32), wantErr: nil},
		{name: "too short", password: "Ab1!ab1!", wantErr: errPasswordTooShort},
		{name: "too long", password: strings.Repeat("aA1!", 33), wantErr: errPasswordTooLong},
		{name: "no uppercase", password: "str0ng!pass", wantErr: errPasswordTooWeak},
		{name: "no lowercase", password: "STR0NG!PASS", wantErr: errPasswordTooWeak},
		{name: "no digit", password: "Strong!Pass", wantErr: errPasswordTooWeak},
		{name: "no special", password: "Strong1Pass", wantErr: errPasswordTooWeak},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePassword(tt.password)

			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("expected nil error, got %v", err)
				}
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestPasswordValidationMessages(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		wantMsg string
	}{
		{name: "too short", err: errPasswordTooShort, wantMsg: "Password must be at least 10 characters"},
		{name: "too long", err: errPasswordTooLong, wantMsg: "Password must be at most 128 characters"},
		{name: "too weak", err: errPasswordTooWeak, wantMsg: "Password must contain uppercase, lowercase, number, and special character"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := passwordValidationMessage(tt.err); got != tt.wantMsg {
				t.Errorf("expected message %q, got %q", tt.wantMsg, got)
			}
		})
	}
}
