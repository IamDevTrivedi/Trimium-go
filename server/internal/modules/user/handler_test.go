package user

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/middleware"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/request"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/response"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/validation"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

type mockService struct {
	t                           *testing.T
	getProfile                  func(context.Context, GetProfileInput) (*ProfileResponse, error)
	updateProfile               func(context.Context, UpdateProfileInput) (*ProfileResponse, error)
	createProfilePhotoUploadURL func(context.Context, CreateProfilePhotoUploadURLInput) (*ProfilePhotoUploadURLResponse, error)
	confirmProfilePhoto         func(context.Context, ConfirmProfilePhotoInput) (*ProfileResponse, error)
}

func (m *mockService) GetProfile(ctx context.Context, input GetProfileInput) (*ProfileResponse, error) {
	if m.getProfile == nil {
		m.t.Fatalf("unexpected call to GetProfile")
	}
	return m.getProfile(ctx, input)
}

func (m *mockService) UpdateProfile(ctx context.Context, input UpdateProfileInput) (*ProfileResponse, error) {
	if m.updateProfile == nil {
		m.t.Fatalf("unexpected call to UpdateProfile")
	}
	return m.updateProfile(ctx, input)
}

func (m *mockService) CreateProfilePhotoUploadURL(ctx context.Context, input CreateProfilePhotoUploadURLInput) (*ProfilePhotoUploadURLResponse, error) {
	if m.createProfilePhotoUploadURL == nil {
		m.t.Fatalf("unexpected call to CreateProfilePhotoUploadURL")
	}
	return m.createProfilePhotoUploadURL(ctx, input)
}

func (m *mockService) ConfirmProfilePhoto(ctx context.Context, input ConfirmProfilePhotoInput) (*ProfileResponse, error) {
	if m.confirmProfilePhoto == nil {
		m.t.Fatalf("unexpected call to ConfirmProfilePhoto")
	}
	return m.confirmProfilePhoto(ctx, input)
}

func sampleProfile() (*ProfileResponse, map[string]any) {
	profile := &ProfileResponse{
		ID:              "65f1c2a3b4d5e6f7a8b9c0d1",
		FirstName:       "John",
		LastName:        "Doe",
		Email:           "john.doe@example.com",
		Username:        "john_doe",
		ProfilePhotoID:  "fallback-profile-photo",
		ProfilePhotoURL: "http://localhost:5008/local-app-bucket/public/profile_photo/fallback-profile-photo",
		CreatedAt:       1732550400000,
		UpdatedAt:       1732550500000,
	}

	metadata := map[string]any{
		"id":                profile.ID,
		"first_name":        profile.FirstName,
		"last_name":         profile.LastName,
		"email":             profile.Email,
		"username":          profile.Username,
		"profile_photo_id":  profile.ProfilePhotoID,
		"profile_photo_url": profile.ProfilePhotoURL,
		"created_at":        float64(profile.CreatedAt),
		"updated_at":        float64(profile.UpdatedAt),
	}

	return profile, metadata
}

func newProfileRouter(userID string) *gin.Engine {
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(middleware.ReqUserIDKey, userID)
		c.Next()
	})
	return router
}

func serveProfileRequest(t *testing.T, router *gin.Engine, method, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), method, "/test", http.NoBody)
	if body != "" {
		var err error
		req, err = http.NewRequestWithContext(t.Context(), method, "/test", strings.NewReader(body))
		if err != nil {
			t.Fatalf("build request: %v", err)
		}
		req.Header.Set("Content-Type", "application/json")
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	return w
}

func requireProfileEnvelope(t *testing.T, w *httptest.ResponseRecorder, wantStatus int, wantSuccess bool, wantMsg string, wantMetadata map[string]any) {
	t.Helper()

	if w.Code != wantStatus {
		t.Fatalf("expected status %d, got %d: %s", wantStatus, w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("expected Content-Type %q, got %q", "application/json; charset=utf-8", ct)
	}

	var got response.Response
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to parse response JSON: %v", err)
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
		t.Fatalf("expected object metadata, got %v", got.Metadata)
	}
	for key, value := range wantMetadata {
		if metadata[key] != value {
			t.Errorf("expected metadata[%q]=%v, got %v", key, value, metadata[key])
		}
	}
	if len(metadata) != len(wantMetadata) {
		t.Errorf("expected only the keys %v, got %v", slices.Sorted(maps.Keys(wantMetadata)), slices.Sorted(maps.Keys(metadata)))
	}
	if _, ok := metadata["password_hash"]; ok {
		t.Errorf("expected no password_hash in the metadata, got %v", metadata["password_hash"])
	}
}

func TestNewHandler(t *testing.T) {
	if h := NewHandler(&mockService{}); h == nil {
		t.Fatal("expected NewHandler to return a non-nil handler")
	}
}

func TestHandler_HandleGetProfile(t *testing.T) {
	profile, metadata := sampleProfile()

	tests := []struct {
		name         string
		serviceErr   error
		wantStatus   int
		wantSuccess  bool
		wantMsg      string
		wantMetadata map[string]any
	}{
		{
			name:         "returns the profile of the signed-in user",
			wantStatus:   http.StatusOK,
			wantSuccess:  true,
			wantMsg:      "User profile fetched successfully",
			wantMetadata: metadata,
		},
		{
			name:        "answers 401 when the account behind the token is gone",
			serviceErr:  ErrUserNotFound,
			wantStatus:  http.StatusUnauthorized,
			wantSuccess: false,
			wantMsg:     "User not found",
		},
		{
			name:        "answers 401 for a wrapped not-found error",
			serviceErr:  fmt.Errorf("user: get user by id: %w", ErrUserNotFound),
			wantStatus:  http.StatusUnauthorized,
			wantSuccess: false,
			wantMsg:     "User not found",
		},
		{
			name:        "answers 500 when the service fails",
			serviceErr:  errors.New("boom"),
			wantStatus:  http.StatusInternalServerError,
			wantSuccess: false,
			wantMsg:     "Failed to fetch profile",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockService{t: t}
			svc.getProfile = func(_ context.Context, input GetProfileInput) (*ProfileResponse, error) {
				wantInput := GetProfileInput{UserID: profile.ID}
				if input != wantInput {
					t.Errorf("expected input %+v, got %+v", wantInput, input)
				}
				return profile, tt.serviceErr
			}

			router := newProfileRouter(profile.ID)
			router.GET("/test", NewHandler(svc).HandleGetProfile)

			w := serveProfileRequest(t, router, http.MethodGet, "")

			requireProfileEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg, tt.wantMetadata)
		})
	}
}

func TestHandler_HandleUpdateProfile(t *testing.T) {
	profile, metadata := sampleProfile()
	const userID = "65f1c2a3b4d5e6f7a8b9c0d1"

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
		{
			name:        "rejects an empty body",
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Invalid request body",
		},
		{
			name:        "rejects a malformed body",
			body:        "{",
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Invalid request body",
		},
		{
			name:        "rejects a body that is not an object",
			body:        `["John"]`,
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     "Invalid request body",
		},
		{
			name:        "rejects a body over the size limit",
			body:        fmt.Sprintf(`{"first_name":"%s"}`, strings.Repeat("a", int(request.MaxJSONBodyBytes))),
			wantStatus:  http.StatusRequestEntityTooLarge,
			wantSuccess: false,
			wantMsg:     "Request body too large",
		},
		{
			name:        "rejects an invalid first name",
			body:        updateProfileRequest{FirstName: "John2", LastName: "Doe", Username: "john_doe"},
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     validation.FirstNameValidationMessage(),
		},
		{
			name:        "rejects an invalid last name",
			body:        updateProfileRequest{FirstName: "John", LastName: "Doe!", Username: "john_doe"},
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     validation.LastNameValidationMessage(),
		},
		{
			name:        "rejects an invalid username",
			body:        updateProfileRequest{FirstName: "John", LastName: "Doe", Username: "john-doe"},
			wantStatus:  http.StatusBadRequest,
			wantSuccess: false,
			wantMsg:     validation.UsernameValidationMessage(),
		},
		{
			name:         "updates the profile",
			body:         updateProfileRequest{FirstName: "Jane", LastName: "Roe", Username: "jane_doe"},
			wantCall:     true,
			wantStatus:   http.StatusOK,
			wantSuccess:  true,
			wantMsg:      "Profile updated successfully",
			wantMetadata: metadata,
		},
		{
			name:        "answers 409 when the username is taken",
			body:        updateProfileRequest{FirstName: "Jane", LastName: "Roe", Username: "jane_doe"},
			wantCall:    true,
			serviceErr:  ErrUsernameTaken,
			wantStatus:  http.StatusConflict,
			wantSuccess: false,
			wantMsg:     "Username is already taken",
		},
		{
			name:        "answers 401 when the account behind the token is gone",
			body:        updateProfileRequest{FirstName: "Jane", LastName: "Roe", Username: "jane_doe"},
			wantCall:    true,
			serviceErr:  ErrUserNotFound,
			wantStatus:  http.StatusUnauthorized,
			wantSuccess: false,
			wantMsg:     "User not found",
		},
		{
			name:        "answers 500 when the service fails",
			body:        updateProfileRequest{FirstName: "Jane", LastName: "Roe", Username: "jane_doe"},
			wantCall:    true,
			serviceErr:  errors.New("boom"),
			wantStatus:  http.StatusInternalServerError,
			wantSuccess: false,
			wantMsg:     "Failed to update profile",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			update, _ := tt.body.(updateProfileRequest)

			svc := &mockService{t: t}
			if tt.wantCall {
				svc.updateProfile = func(_ context.Context, input UpdateProfileInput) (*ProfileResponse, error) {
					wantInput := UpdateProfileInput{
						UserID:    userID,
						FirstName: update.FirstName,
						LastName:  update.LastName,
						Username:  update.Username,
					}
					if input != wantInput {
						t.Errorf("expected input %+v, got %+v", wantInput, input)
					}
					return profile, tt.serviceErr
				}
			}

			router := newProfileRouter(userID)
			router.PATCH("/test", NewHandler(svc).HandleUpdateProfile)

			w := serveProfileRequest(t, router, http.MethodPatch, profileRequestBody(t, tt.body))

			requireProfileEnvelope(t, w, tt.wantStatus, tt.wantSuccess, tt.wantMsg, tt.wantMetadata)
		})
	}
}

func profileRequestBody(t *testing.T, body any) string {
	t.Helper()

	switch body := body.(type) {
	case nil:
		return ""
	case string:
		return body
	default:
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("build request body: %v", err)
		}
		return string(data)
	}
}

func TestValidateUpdateProfile(t *testing.T) {
	tests := []struct {
		name    string
		req     updateProfileRequest
		wantMsg string
	}{
		{
			name: "accepts a valid profile",
			req:  updateProfileRequest{FirstName: "John", LastName: "Doe", Username: "john_doe"},
		},
		{
			name:    "rejects an invalid first name",
			req:     updateProfileRequest{FirstName: "John2", LastName: "Doe", Username: "john_doe"},
			wantMsg: validation.FirstNameValidationMessage(),
		},
		{
			name:    "rejects an invalid last name",
			req:     updateProfileRequest{FirstName: "John", LastName: "", Username: "john_doe"},
			wantMsg: validation.LastNameValidationMessage(),
		},
		{
			name:    "rejects an invalid username",
			req:     updateProfileRequest{FirstName: "John", LastName: "Doe", Username: "john-doe"},
			wantMsg: validation.UsernameValidationMessage(),
		},
		{
			name:    "answers the first name before the last name and the username",
			req:     updateProfileRequest{FirstName: "", LastName: "", Username: "john-doe"},
			wantMsg: validation.FirstNameValidationMessage(),
		},
		{
			name:    "answers the last name before the username",
			req:     updateProfileRequest{FirstName: "John", LastName: "", Username: "john-doe"},
			wantMsg: validation.LastNameValidationMessage(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validateUpdateProfile(tt.req); got != tt.wantMsg {
				t.Errorf("expected message %q, got %q", tt.wantMsg, got)
			}
		})
	}
}
