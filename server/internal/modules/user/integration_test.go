//go:build integration

package user

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/crypto"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/database"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/middleware"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/response"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/testutil"
)

const intgUserAccessSecret = "integration-user-access-secret-32-chars-min" // #nosec G101 -- test fixture

func intgInsertUser(t *testing.T, mongoStore *database.Mongo, firstName, lastName, email, username string, createdAt, updatedAt int64) userDocument {
	t.Helper()

	doc := userDocument{
		ID:        bson.NewObjectID(),
		FirstName: firstName,
		LastName:  lastName,
		Email:     email,
		Username:  username,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}
	if _, err := mongoStore.Collection(database.UsersCollection).InsertOne(t.Context(), doc); err != nil {
		t.Fatalf("insert user %q: %v", username, err)
	}
	return doc
}

func TestRepository_GetUserByID_Integration(t *testing.T) {
	mongoStore := testutil.NewMongo(t)
	repo := NewRepository(nil, mongoStore, nil)

	seeded := intgInsertUser(t, mongoStore, "Alice", "Smith", "alice@example.com", "alice_smith", 1732550400000, 1732550500000)

	t.Run("found", func(t *testing.T) {
		got, err := repo.GetUserByID(t.Context(), seeded.ID.Hex())
		if err != nil {
			t.Fatalf("GetUserByID failed: %v", err)
		}
		if got == nil {
			t.Fatal("expected user, got nil")
		}
		if got.ID != seeded.ID.Hex() ||
			got.FirstName != seeded.FirstName ||
			got.LastName != seeded.LastName ||
			got.Email != seeded.Email ||
			got.Username != seeded.Username ||
			got.CreatedAt != seeded.CreatedAt ||
			got.UpdatedAt != seeded.UpdatedAt {
			t.Errorf("expected %+v, got %+v", seeded, *got)
		}
	})

	t.Run("not found returns nil user", func(t *testing.T) {
		got, err := repo.GetUserByID(t.Context(), bson.NewObjectID().Hex())
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if got != nil {
			t.Errorf("expected nil user, got %+v", got)
		}
	})

	t.Run("invalid object id returns error", func(t *testing.T) {
		got, err := repo.GetUserByID(t.Context(), "not-an-object-id")
		if err == nil {
			t.Fatal("expected error for invalid object id, got nil")
		}
		if got != nil {
			t.Errorf("expected nil user, got %+v", got)
		}
	})
}

func TestRepository_UsernameTakenBy_Integration(t *testing.T) {
	mongoStore := testutil.NewMongo(t)
	repo := NewRepository(nil, mongoStore, nil)

	alice := intgInsertUser(t, mongoStore, "Alice", "Smith", "alice@example.com", "alice_one", 1000, 1000)
	intgInsertUser(t, mongoStore, "Bob", "Jones", "bob@example.com", "bob_two", 1000, 1000)

	t.Run("own username is ignored", func(t *testing.T) {
		taken, err := repo.UsernameTakenBy(t.Context(), "alice_one", alice.ID.Hex())
		if err != nil {
			t.Fatalf("UsernameTakenBy failed: %v", err)
		}
		if taken {
			t.Error("expected own username not to be reported as taken")
		}
	})

	t.Run("other user username is reported taken", func(t *testing.T) {
		taken, err := repo.UsernameTakenBy(t.Context(), "bob_two", alice.ID.Hex())
		if err != nil {
			t.Fatalf("UsernameTakenBy failed: %v", err)
		}
		if !taken {
			t.Error("expected other user's username to be reported as taken")
		}
	})

	t.Run("free username returns false", func(t *testing.T) {
		taken, err := repo.UsernameTakenBy(t.Context(), "free_name", alice.ID.Hex())
		if err != nil {
			t.Fatalf("UsernameTakenBy failed: %v", err)
		}
		if taken {
			t.Error("expected free username not to be reported as taken")
		}
	})

	t.Run("invalid object id returns error", func(t *testing.T) {
		if _, err := repo.UsernameTakenBy(t.Context(), "bob_two", "bad-id"); err == nil {
			t.Fatal("expected error for invalid object id, got nil")
		}
	})
}

func TestRepository_UpdateProfile_Integration(t *testing.T) {
	mongoStore := testutil.NewMongo(t)
	repo := NewRepository(nil, mongoStore, nil)

	alice := intgInsertUser(t, mongoStore, "Alice", "Smith", "alice@example.com", "alice_old", 1000, 1000)
	intgInsertUser(t, mongoStore, "Bob", "Jones", "bob@example.com", "bob_taken", 1000, 1000)

	t.Run("updates profile fields", func(t *testing.T) {
		const newUpdatedAt int64 = 1732559999000
		if err := repo.UpdateProfile(t.Context(), alice.ID.Hex(), "Alicia", "Brown", "alice_new", newUpdatedAt); err != nil {
			t.Fatalf("UpdateProfile failed: %v", err)
		}

		got, err := repo.GetUserByID(t.Context(), alice.ID.Hex())
		if err != nil {
			t.Fatalf("GetUserByID failed: %v", err)
		}
		if got == nil {
			t.Fatal("expected updated user, got nil")
		}
		if got.FirstName != "Alicia" || got.LastName != "Brown" || got.Username != "alice_new" || got.UpdatedAt != newUpdatedAt {
			t.Errorf("unexpected updated user: %+v", *got)
		}
		if got.Email != alice.Email || got.CreatedAt != alice.CreatedAt {
			t.Errorf("expected email and created_at unchanged, got %+v", *got)
		}
	})

	t.Run("duplicate username returns ErrUsernameTaken", func(t *testing.T) {
		err := repo.UpdateProfile(t.Context(), alice.ID.Hex(), "Alicia", "Brown", "bob_taken", 1732560000000)
		if !errors.Is(err, ErrUsernameTaken) {
			t.Fatalf("expected ErrUsernameTaken, got %v", err)
		}
	})

	t.Run("invalid object id returns error", func(t *testing.T) {
		if err := repo.UpdateProfile(t.Context(), "bad-id", "A", "B", "abc", 2000); err == nil {
			t.Fatal("expected error for invalid object id, got nil")
		}
	})
}

func TestRegister_HTTPStack_Integration(t *testing.T) {
	redisStore := testutil.NewRedis(t)
	mongoStore := testutil.NewMongo(t)
	s3Store := testutil.NewS3(t)

	alice := intgInsertUser(t, mongoStore, "Alice", "Smith", "alice@example.com", "alice_http", 1732550400000, 1732550400000)
	intgInsertUser(t, mongoStore, "Bob", "Jones", "bob@example.com", "bob_http", 1732550400000, 1732550400000)

	sessionID := "sid-" + testutil.RandomHex(t, 6)
	token, err := crypto.NewAccessToken(alice.ID.Hex(), sessionID, intgUserAccessSecret, 15*time.Minute)
	if err != nil {
		t.Fatalf("NewAccessToken failed: %v", err)
	}

	router := gin.New()
	router.Use(middleware.RequestID(), middleware.RequestIP())
	authGuard := middleware.AuthGuard(middleware.AuthGuardConfig{
		AccessTokenSecret: intgUserAccessSecret,
		Client:            redisStore.Client(),
	})
	Register(router, authGuard, redisStore, mongoStore, s3Store)

	doReq := func(method, bearer, body string) *httptest.ResponseRecorder {
		var req *http.Request
		var reqErr error
		if body != "" {
			req, reqErr = http.NewRequestWithContext(t.Context(), method, "/api/v1/user/me", strings.NewReader(body))
			if reqErr != nil {
				t.Fatalf("build request: %v", reqErr)
			}
			req.Header.Set("Content-Type", "application/json")
		} else {
			req = httptest.NewRequestWithContext(t.Context(), method, "/api/v1/user/me", http.NoBody)
		}
		req.RemoteAddr = "203.0.113.30:4444"
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}

	// Missing Authorization header rejected by AuthGuard.
	if w := doReq(http.MethodGet, "", ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d: %s", w.Code, w.Body.String())
	}

	// GET /api/v1/user/me returns profile and applies Redis rate limiter.
	getResp := doReq(http.MethodGet, token, "")
	if getResp.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/user/me expected 200, got %d: %s", getResp.Code, getResp.Body.String())
	}
	if got := getResp.Header().Get("X-RateLimit-Limit"); got != "60" {
		t.Errorf("expected X-RateLimit-Limit=60 on GET, got %q", got)
	}
	var getEnv response.Response
	if err := json.Unmarshal(getResp.Body.Bytes(), &getEnv); err != nil {
		t.Fatalf("decode GET response: %v", err)
	}
	getMeta, ok := getEnv.Metadata.(map[string]any)
	if !ok {
		t.Fatalf("expected object metadata, got %T", getEnv.Metadata)
	}
	if getMeta["id"] != alice.ID.Hex() || getMeta["username"] != "alice_http" || getMeta["email"] != "alice@example.com" {
		t.Errorf("unexpected GET metadata: %v", getMeta)
	}
	if _, hasHash := getMeta["password_hash"]; hasHash {
		t.Errorf("unexpected password_hash field in GET metadata")
	}
	if exists, err := redisStore.Client().Exists(t.Context(), "rl:user:me:203.0.113.30").Result(); err != nil || exists != 1 {
		t.Errorf("expected Redis key rl:user:me:203.0.113.30 to exist, exists=%d err=%v", exists, err)
	}

	// PATCH /api/v1/user/me updates profile and persists in MongoDB.
	patchResp := doReq(http.MethodPatch, token, `{"first_name":"Alicia","last_name":"Miller","username":"alicia_new"}`)
	if patchResp.Code != http.StatusOK {
		t.Fatalf("PATCH /api/v1/user/me expected 200, got %d: %s", patchResp.Code, patchResp.Body.String())
	}
	if got := patchResp.Header().Get("X-RateLimit-Limit"); got != "10" {
		t.Errorf("expected X-RateLimit-Limit=10 on PATCH, got %q", got)
	}
	if exists, err := redisStore.Client().Exists(t.Context(), "rl:user:me:update:203.0.113.30").Result(); err != nil || exists != 1 {
		t.Errorf("expected Redis key rl:user:me:update:203.0.113.30 to exist, exists=%d err=%v", exists, err)
	}

	afterPatch := doReq(http.MethodGet, token, "")
	if afterPatch.Code != http.StatusOK {
		t.Fatalf("GET after PATCH expected 200, got %d", afterPatch.Code)
	}
	var afterEnv response.Response
	if err := json.Unmarshal(afterPatch.Body.Bytes(), &afterEnv); err != nil {
		t.Fatalf("decode GET after PATCH: %v", err)
	}
	afterMeta, ok := afterEnv.Metadata.(map[string]any)
	if !ok {
		t.Fatalf("expected object metadata, got %T", afterEnv.Metadata)
	}
	if afterMeta["first_name"] != "Alicia" || afterMeta["last_name"] != "Miller" || afterMeta["username"] != "alicia_new" {
		t.Errorf("expected persisted updates, got %v", afterMeta)
	}

	// PATCH keeping own username succeeds.
	sameResp := doReq(http.MethodPatch, token, `{"first_name":"Alice","last_name":"Miller","username":"alicia_new"}`)
	if sameResp.Code != http.StatusOK {
		t.Fatalf("PATCH with unchanged username expected 200, got %d: %s", sameResp.Code, sameResp.Body.String())
	}

	// PATCH colliding with another user's username returns 409.
	conflictResp := doReq(http.MethodPatch, token, `{"first_name":"Alice","last_name":"Miller","username":"bob_http"}`)
	if conflictResp.Code != http.StatusConflict {
		t.Fatalf("PATCH with taken username expected 409, got %d: %s", conflictResp.Code, conflictResp.Body.String())
	}
	var conflictEnv response.Response
	if err := json.Unmarshal(conflictResp.Body.Bytes(), &conflictEnv); err != nil {
		t.Fatalf("decode 409 response: %v", err)
	}
	if conflictEnv.Success || conflictEnv.Msg != "Username is already taken" {
		t.Errorf("unexpected 409 envelope: %+v", conflictEnv)
	}

	// Revoked session in Redis is rejected by AuthGuard with 401.
	if err := redisStore.Client().Set(t.Context(), middleware.RevokedSessionKey(sessionID), "1", time.Minute).Err(); err != nil {
		t.Fatalf("revoke session: %v", err)
	}
	if w := doReq(http.MethodGet, token, ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for revoked session, got %d: %s", w.Code, w.Body.String())
	}

	// Valid token whose user does not exist in MongoDB returns 401 User not found.
	ghostToken, err := crypto.NewAccessToken(bson.NewObjectID().Hex(), "sid-ghost", intgUserAccessSecret, 15*time.Minute)
	if err != nil {
		t.Fatalf("NewAccessToken ghost failed: %v", err)
	}
	ghostResp := doReq(http.MethodGet, ghostToken, "")
	if ghostResp.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for missing user, got %d: %s", ghostResp.Code, ghostResp.Body.String())
	}
	var ghostEnv response.Response
	if err := json.Unmarshal(ghostResp.Body.Bytes(), &ghostEnv); err != nil {
		t.Fatalf("decode ghost response: %v", err)
	}
	if ghostEnv.Success || ghostEnv.Msg != "User not found" {
		t.Errorf("unexpected missing-user envelope: %+v", ghostEnv)
	}
}
