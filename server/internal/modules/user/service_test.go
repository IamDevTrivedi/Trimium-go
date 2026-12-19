package user

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

type mockRepository struct {
	t               *testing.T
	getUserByID     func(context.Context, string) (*user, error)
	usernameTakenBy func(context.Context, string, string) (bool, error)
	updateProfile   func(context.Context, string, string, string, string, int64) error
}

func (m *mockRepository) GetUserByID(ctx context.Context, id string) (*user, error) {
	if m.getUserByID == nil {
		m.t.Fatalf("unexpected call to GetUserByID")
	}
	return m.getUserByID(ctx, id)
}

func (m *mockRepository) UsernameTakenBy(ctx context.Context, username, exceptUserID string) (bool, error) {
	if m.usernameTakenBy == nil {
		m.t.Fatalf("unexpected call to UsernameTakenBy")
	}
	return m.usernameTakenBy(ctx, username, exceptUserID)
}

func (m *mockRepository) UpdateProfile(ctx context.Context, id, firstName, lastName, username string, updatedAt int64) error {
	if m.updateProfile == nil {
		m.t.Fatalf("unexpected call to UpdateProfile")
	}
	return m.updateProfile(ctx, id, firstName, lastName, username, updatedAt)
}

func sampleUser() *user {
	return &user{
		ID:        "65f1c2a3b4d5e6f7a8b9c0d1",
		FirstName: "John",
		LastName:  "Doe",
		Email:     "john.doe@example.com",
		Username:  "john_doe",
		CreatedAt: 1732550400000,
		UpdatedAt: 1732550400000,
	}
}

func (m *mockRepository) requireContext(ctx context.Context) {
	m.t.Helper()

	if ctx == nil {
		m.t.Error("expected the context to reach the repository")
	}
}

func requireWrappedError(t *testing.T, err, wantErr error, wantSub string) {
	t.Helper()

	if !errors.Is(err, wantErr) {
		t.Fatalf("expected error %v, got %v", wantErr, err)
	}
	if wantSub != "" && !strings.Contains(err.Error(), wantSub) {
		t.Errorf("expected error %q to contain %q", err.Error(), wantSub)
	}
}

func TestNewService(t *testing.T) {
	if svc := NewService(&mockRepository{}); svc == nil {
		t.Fatal("expected NewService to return a non-nil service")
	}
}

func TestService_GetProfile(t *testing.T) {
	const userID = "65f1c2a3b4d5e6f7a8b9c0d1"
	account := sampleUser()
	repoErr := errors.New("boom")

	tests := []struct {
		name       string
		account    *user
		repoErr    error
		wantErr    error
		wantErrSub string
	}{
		{
			name:    "returns the stored account",
			account: account,
		},
		{
			name:    "answers ErrUserNotFound when no account has the id",
			wantErr: ErrUserNotFound,
		},
		{
			name:       "wraps a repository error",
			repoErr:    repoErr,
			wantErr:    repoErr,
			wantErrSub: "user: get user by id:",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockRepository{t: t}
			repo.getUserByID = func(ctx context.Context, id string) (*user, error) {
				repo.requireContext(ctx)
				if id != userID {
					t.Errorf("expected user id %q, got %q", userID, id)
				}
				return tt.account, tt.repoErr
			}

			got, err := NewService(repo).GetProfile(t.Context(), GetProfileInput{UserID: userID})

			if tt.wantErr != nil {
				requireWrappedError(t, err, tt.wantErr, tt.wantErrSub)
				if got != nil {
					t.Errorf("expected nil profile, got %+v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}

			want := &ProfileResponse{
				ID:        account.ID,
				FirstName: account.FirstName,
				LastName:  account.LastName,
				Email:     account.Email,
				Username:  account.Username,
				CreatedAt: account.CreatedAt,
				UpdatedAt: account.UpdatedAt,
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("expected profile %+v, got %+v", want, got)
			}
		})
	}
}

func TestService_UpdateProfile(t *testing.T) {
	const userID = "65f1c2a3b4d5e6f7a8b9c0d1"
	account := sampleUser()
	lookupErr := errors.New("lookup failed")
	checkErr := errors.New("check failed")

	tests := []struct {
		name       string
		account    *user
		username   string
		taken      bool
		lookupErr  error
		checkErr   error
		wantErr    error
		wantErrSub string
		wantUpdate bool
	}{
		{
			name:       "writes the new names and skips the lookup when the username is unchanged",
			account:    account,
			username:   account.Username,
			wantUpdate: true,
		},
		{
			name:       "writes a changed username when it is free",
			account:    account,
			username:   "jane_doe",
			wantUpdate: true,
		},
		{
			name:     "answers ErrUsernameTaken and writes nothing when the username is taken",
			account:  account,
			username: "jane_doe",
			taken:    true,
			wantErr:  ErrUsernameTaken,
		},
		{
			name:    "answers ErrUserNotFound when no account has the id",
			wantErr: ErrUserNotFound,
		},
		{
			name:       "wraps a lookup error",
			lookupErr:  lookupErr,
			wantErr:    lookupErr,
			wantErrSub: "user: get user by id:",
		},
		{
			name:       "wraps a username check error and writes nothing",
			account:    account,
			username:   "jane_doe",
			checkErr:   checkErr,
			wantErr:    checkErr,
			wantErrSub: "user: check username:",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := UpdateProfileInput{UserID: userID, FirstName: "Jane", LastName: "Roe", Username: tt.username}

			repo := &mockRepository{t: t}
			repo.getUserByID = func(ctx context.Context, id string) (*user, error) {
				repo.requireContext(ctx)
				if id != userID {
					t.Errorf("expected user id %q, got %q", userID, id)
				}
				return tt.account, tt.lookupErr
			}
			if tt.account != nil && tt.username != tt.account.Username {
				repo.usernameTakenBy = func(ctx context.Context, username, exceptUserID string) (bool, error) {
					repo.requireContext(ctx)
					if username != tt.username {
						t.Errorf("expected username %q, got %q", tt.username, username)
					}
					if exceptUserID != tt.account.ID {
						t.Errorf("expected excepted user id %q, got %q", tt.account.ID, exceptUserID)
					}
					return tt.taken, tt.checkErr
				}
			}
			var writtenAt int64
			if tt.wantUpdate {
				repo.updateProfile = func(ctx context.Context, id, firstName, lastName, username string, updatedAt int64) error {
					repo.requireContext(ctx)
					if id != tt.account.ID {
						t.Errorf("expected user id %q, got %q", tt.account.ID, id)
					}
					if firstName != input.FirstName || lastName != input.LastName || username != input.Username {
						t.Errorf("expected names %q %q %q, got %q %q %q",
							input.FirstName, input.LastName, input.Username, firstName, lastName, username)
					}
					writtenAt = updatedAt
					return nil
				}
			}

			before := time.Now().UnixMilli()
			got, err := NewService(repo).UpdateProfile(t.Context(), input)
			after := time.Now().UnixMilli()

			if tt.wantErr != nil {
				requireWrappedError(t, err, tt.wantErr, tt.wantErrSub)
				if got != nil {
					t.Errorf("expected nil profile, got %+v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}

			want := &ProfileResponse{
				ID:        account.ID,
				FirstName: input.FirstName,
				LastName:  input.LastName,
				Email:     account.Email,
				Username:  input.Username,
				CreatedAt: account.CreatedAt,
				UpdatedAt: writtenAt,
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("expected profile %+v, got %+v", want, got)
			}
			if writtenAt < before || writtenAt > after {
				t.Errorf("expected updated_at between %d and %d, got %d", before, after, writtenAt)
			}
		})
	}
}

// Pin: the repository write error is returned as is, while the lookup and username-check errors are wrapped.
func TestService_UpdateProfile_ReturnsWriteErrorUnchanged(t *testing.T) {
	account := sampleUser()
	writeErr := errors.New("write failed")

	repo := &mockRepository{t: t}
	repo.getUserByID = func(context.Context, string) (*user, error) {
		return account, nil
	}
	repo.updateProfile = func(context.Context, string, string, string, string, int64) error {
		return writeErr
	}

	got, err := NewService(repo).UpdateProfile(t.Context(), UpdateProfileInput{
		UserID:    account.ID,
		FirstName: "Jane",
		LastName:  "Roe",
		Username:  account.Username,
	})

	requireWrappedError(t, err, writeErr, "")
	if err.Error() != writeErr.Error() {
		t.Errorf("expected the write error %q to be returned as is, got %q", writeErr.Error(), err.Error())
	}
	if got != nil {
		t.Errorf("expected nil profile, got %+v", got)
	}
}

func TestProfileResponse_JSON(t *testing.T) {
	profile, _ := sampleProfile()

	data, err := json.Marshal(profile)
	if err != nil {
		t.Fatalf("expected nil error marshalling the profile, got %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("expected nil error parsing the profile JSON, got %v", err)
	}

	want := map[string]any{
		"id":         "65f1c2a3b4d5e6f7a8b9c0d1",
		"first_name": "John",
		"last_name":  "Doe",
		"email":      "john.doe@example.com",
		"username":   "john_doe",
		"created_at": float64(1732550400000),
		"updated_at": float64(1732550500000),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("expected JSON %v, got %v", want, got)
	}
}
