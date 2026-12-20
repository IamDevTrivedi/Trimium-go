//go:build e2e

package e2e

import (
	"bytes"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/pagination"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/request"
)

type signInData struct {
	DeviceName  string `json:"device_name"`
	Flow        string `json:"flow"`
	AccessToken string `json:"access_token"`
}

type refreshData struct {
	AccessToken string `json:"access_token"`
}

type usernameAvailabilityData struct {
	Username  string `json:"username"`
	Available bool   `json:"available"`
}

type profileData struct {
	ID        string `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Username  string `json:"username"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

type sessionItem struct {
	ID            string  `json:"id"`
	UserAgent     string  `json:"useragent"`
	IP            string  `json:"ip"`
	Geolocation   string  `json:"geolocation"`
	CreatedAt     int64   `json:"created_at"`
	LastActiveAt  int64   `json:"last_active_at"`
	AbsExpiry     int64   `json:"abs_expiry"`
	RevokedAt     *int64  `json:"revoked_at"`
	RevokedReason *string `json:"revoked_reason"`
}

type sessionsData struct {
	ActiveSessions   []sessionItem       `json:"active_sessions"`
	PreviousSessions []sessionItem       `json:"previous_sessions"`
	Pagination       pagination.Metadata `json:"pagination"`
}

type signOutOthersData struct {
	SignedOut int64 `json:"signed_out"`
}

type mfaInitData struct {
	Secret string `json:"secret"`
	URL    string `json:"url"`
}

type mfaVerifyData struct {
	RecoveryCodes []string `json:"recovery_codes"`
}

type mfaOffData struct {
	TurnedOff bool `json:"turned_off"`
}

type testUser struct {
	email     string
	username  string
	firstName string
	lastName  string
	password  string
}

func registerUser(t *testing.T, env *testEnv, c *apiClient, u testUser) {
	t.Helper()

	env.mailpit.clear(t)
	res := c.do(t, http.MethodPost, "/api/v1/auth/signup/init", map[string]string{
		"email": u.email,
	}, nil)
	requireStatus(t, res, http.StatusOK)

	msg := env.mailpit.waitForMessage(t, u.email, "Verify your email")
	cid := extractQueryParam(t, msg.HTML, "cid")

	res = c.do(t, http.MethodPost, "/api/v1/auth/signup/verify", map[string]string{
		"cid": cid,
	}, nil)
	requireStatus(t, res, http.StatusOK)

	res = c.do(t, http.MethodPost, "/api/v1/auth/signup/create", map[string]string{
		"cid":        cid,
		"first_name": u.firstName,
		"last_name":  u.lastName,
		"username":   u.username,
		"password":   u.password,
	}, nil)
	requireStatus(t, res, http.StatusCreated)
}

func signInCommon(t *testing.T, c *apiClient, email, password string) (signInData, httpResult) {
	t.Helper()
	res := c.do(t, http.MethodPost, "/api/v1/auth/signin/common", map[string]string{
		"email":    email,
		"password": password,
	}, nil)
	env := decodeEnvelope[signInData](t, res)
	return env.Metadata, res
}

func generateTOTP(t *testing.T, secret string) string {
	t.Helper()
	code, err := totp.GenerateCode(secret, time.Now())
	if err != nil {
		t.Fatalf("e2e: generate totp code: %v", err)
	}
	return code
}

func newTestUser(t *testing.T, tag string) testUser {
	t.Helper()
	sfx := randomHex(t, 4)
	return testUser{
		email:     tag + "_" + sfx + "@trimium.test",
		username:  tag + "_" + sfx,
		firstName: "Jane",
		lastName:  "Doe",
		password:  "Str0ng!Pass#1",
	}
}

func TestJourney_HealthAndRoot(t *testing.T) {
	env := newTestEnv(t)
	c := newAPIClient(t, env.baseURL)

	for _, path := range []string{
		"/api/v1",
		"/api/v1/healthz",
		"/api/v1/healthz/redis",
		"/api/v1/healthz/mongo",
		"/api/v1/healthz/s3",
	} {
		res := c.do(t, http.MethodGet, path, nil, nil)
		requireStatus(t, res, http.StatusOK)
		body := decodeEnvelope[map[string]any](t, res)
		if !body.Success {
			t.Fatalf("GET %s returned success=false: %s", path, string(res.body))
		}
	}

	// Allowed CORS preflight -> 204
	allowed := c.do(t, http.MethodOptions, "/api/v1/auth/signin/common", nil, map[string]string{
		"Origin":                        defaultFrontendAppURL,
		"Access-Control-Request-Method": http.MethodPost,
	})
	requireStatus(t, allowed, http.StatusNoContent)
	if got := allowed.headers.Get("Access-Control-Allow-Origin"); got != defaultFrontendAppURL {
		t.Fatalf("CORS Allow-Origin: got %q, want %q", got, defaultFrontendAppURL)
	}
	if got := allowed.headers.Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Fatalf("CORS Allow-Credentials: got %q, want true", got)
	}

	// Disallowed CORS preflight -> 403
	disallowed := c.do(t, http.MethodOptions, "/api/v1/auth/signin/common", nil, map[string]string{
		"Origin":                        "https://evil.example",
		"Access-Control-Request-Method": http.MethodPost,
	})
	requireStatus(t, disallowed, http.StatusForbidden)

	// JSON body exceeding 1 MiB -> 413
	oversized := bytes.Repeat([]byte("a"), int(request.MaxJSONBodyBytes)+128)
	payload := append(append([]byte(`{"email":"`), oversized...), []byte(`"}`)...)
	res := c.do(t, http.MethodPost, "/api/v1/auth/signin/common", payload, nil)
	requireStatus(t, res, http.StatusRequestEntityTooLarge)
}

func TestJourney_SignUpAndProfile(t *testing.T) {
	env := newTestEnv(t)
	c := newAPIClient(t, env.baseURL)
	u := newTestUser(t, "signup")

	// Initiate signup and fetch CID from Mailpit.
	res := c.do(t, http.MethodPost, "/api/v1/auth/signup/init", map[string]string{
		"email": u.email,
	}, nil)
	requireStatus(t, res, http.StatusOK)

	verifyMsg := env.mailpit.waitForMessage(t, u.email, "Verify your email")
	cid := extractQueryParam(t, verifyMsg.HTML, "cid")

	// User-Agent mismatch must be rejected.
	uaMismatch := c.do(t, http.MethodPost, "/api/v1/auth/signup/verify", map[string]string{
		"cid": cid,
	}, map[string]string{"User-Agent": "DifferentBrowser/2.0"})
	requireStatus(t, uaMismatch, http.StatusBadRequest)

	// IP mismatch must be rejected.
	ipMismatch := c.do(t, http.MethodPost, "/api/v1/auth/signup/verify", map[string]string{
		"cid": cid,
	}, map[string]string{"X-Forwarded-For": "203.0.113.10"})
	requireStatus(t, ipMismatch, http.StatusBadRequest)

	// Matching IP and UA verifies successfully.
	res = c.do(t, http.MethodPost, "/api/v1/auth/signup/verify", map[string]string{
		"cid": cid,
	}, nil)
	requireStatus(t, res, http.StatusOK)

	// Username should be available before creation.
	res = c.do(t, http.MethodGet, "/api/v1/auth/signup/username-availability?username="+u.username, nil, nil)
	requireStatus(t, res, http.StatusOK)
	avail := decodeEnvelope[usernameAvailabilityData](t, res)
	if !avail.Metadata.Available {
		t.Fatalf("expected username %q to be available", u.username)
	}

	// Create account.
	res = c.do(t, http.MethodPost, "/api/v1/auth/signup/create", map[string]string{
		"cid":        cid,
		"first_name": u.firstName,
		"last_name":  u.lastName,
		"username":   u.username,
		"password":   u.password,
	}, nil)
	requireStatus(t, res, http.StatusCreated)

	// Duplicate signup sends unrecognized attempt email instead of failing.
	env.mailpit.clear(t)
	res = c.do(t, http.MethodPost, "/api/v1/auth/signup/init", map[string]string{
		"email": u.email,
	}, nil)
	requireStatus(t, res, http.StatusOK)
	_ = env.mailpit.waitForMessage(t, u.email, "Unrecognized signup attempt")

	// Username is now taken.
	res = c.do(t, http.MethodGet, "/api/v1/auth/signup/username-availability?username="+u.username, nil, nil)
	requireStatus(t, res, http.StatusOK)
	avail = decodeEnvelope[usernameAvailabilityData](t, res)
	if avail.Metadata.Available {
		t.Fatalf("expected username %q to be taken", u.username)
	}

	// Sign in and verify profile read/patch/read.
	data, res := signInCommon(t, c, u.email, u.password)
	requireStatus(t, res, http.StatusOK)
	if data.Flow != "ACCESS_GRANTED" || data.AccessToken == "" {
		t.Fatalf("unexpected sign-in response: %+v", data)
	}
	if ck := c.authCookie(t); ck == nil || ck.Value == "" {
		t.Fatal("expected refresh_token cookie to be stored after sign-in")
	}

	authHdr := bearerHeader(data.AccessToken)
	res = c.do(t, http.MethodGet, "/api/v1/user/me", nil, authHdr)
	requireStatus(t, res, http.StatusOK)
	prof := decodeEnvelope[profileData](t, res).Metadata
	if prof.Email != u.email || prof.Username != u.username || prof.FirstName != u.firstName || prof.LastName != u.lastName {
		t.Fatalf("unexpected initial profile: %+v", prof)
	}

	updatedUsername := u.username + "_upd"
	res = c.do(t, http.MethodPatch, "/api/v1/user/me", map[string]string{
		"first_name": "Janet",
		"last_name":  "Smith",
		"username":   updatedUsername,
	}, authHdr)
	requireStatus(t, res, http.StatusOK)

	res = c.do(t, http.MethodGet, "/api/v1/user/me", nil, authHdr)
	requireStatus(t, res, http.StatusOK)
	prof = decodeEnvelope[profileData](t, res).Metadata
	if prof.FirstName != "Janet" || prof.LastName != "Smith" || prof.Username != updatedUsername {
		t.Fatalf("profile did not reflect PATCH update: %+v", prof)
	}
}

func TestJourney_SessionRotationAndReuseDetection(t *testing.T) {
	env := newTestEnv(t)
	u := newTestUser(t, "rotate")

	c1 := newAPIClient(t, env.baseURL)
	registerUser(t, env, c1, u)

	d1, res := signInCommon(t, c1, u.email, u.password)
	requireStatus(t, res, http.StatusOK)
	oldRefresh := c1.authCookie(t)
	if oldRefresh == nil || oldRefresh.Value == "" {
		t.Fatal("missing initial refresh_token cookie on client 1")
	}
	oldRefreshVal := oldRefresh.Value

	c2 := newAPIClient(t, env.baseURL)
	d2, res := signInCommon(t, c2, u.email, u.password)
	requireStatus(t, res, http.StatusOK)

	// Rotate client 1's refresh token.
	res = c1.do(t, http.MethodPost, "/api/v1/auth/refresh", nil, nil)
	requireStatus(t, res, http.StatusOK)
	refreshed := decodeEnvelope[refreshData](t, res).Metadata
	if refreshed.AccessToken == "" {
		t.Fatal("refresh returned empty access token")
	}
	newRefresh := c1.authCookie(t)
	if newRefresh == nil || newRefresh.Value == "" || newRefresh.Value == oldRefreshVal {
		t.Fatalf("expected rotated refresh_token cookie, old=%q new=%v", oldRefreshVal, newRefresh)
	}

	// Replay the old refresh cookie using a fresh client so the jar does not overwrite it.
	replayClient := newAPIClient(t, env.baseURL)
	res = replayClient.do(t, http.MethodPost, "/api/v1/auth/refresh", nil, map[string]string{
		"Cookie": "refresh_token=" + oldRefreshVal,
	})
	requireStatus(t, res, http.StatusUnauthorized)
	cleared := findCookie(res.cookies, "refresh_token")
	if cleared == nil || cleared.Value != "" || cleared.MaxAge > 0 {
		t.Fatalf("expected replay response to clear refresh_token cookie, got %+v", cleared)
	}

	// Both the original and rotated access tokens for session 1 must be blocked immediately via Redis.
	requireStatus(t, c1.do(t, http.MethodGet, "/api/v1/user/me", nil, bearerHeader(d1.AccessToken)), http.StatusUnauthorized)
	requireStatus(t, c1.do(t, http.MethodGet, "/api/v1/user/me", nil, bearerHeader(refreshed.AccessToken)), http.StatusUnauthorized)

	// Sign in on a third device so pagination has 2 active sessions.
	c3 := newAPIClient(t, env.baseURL)
	_, res = signInCommon(t, c3, u.email, u.password)
	requireStatus(t, res, http.StatusOK)

	res = c2.do(t, http.MethodGet, "/api/v1/auth/sessions?page=1&limit=1", nil, bearerHeader(d2.AccessToken))
	requireStatus(t, res, http.StatusOK)
	page1 := decodeEnvelope[sessionsData](t, res).Metadata
	if len(page1.ActiveSessions) != 1 || page1.Pagination.TotalItems != 2 || !page1.Pagination.HasNextPage || page1.Pagination.HasPrevPage {
		t.Fatalf("unexpected page 1 sessions/pagination: %+v", page1)
	}

	res = c2.do(t, http.MethodGet, "/api/v1/auth/sessions?page=2&limit=1", nil, bearerHeader(d2.AccessToken))
	requireStatus(t, res, http.StatusOK)
	page2 := decodeEnvelope[sessionsData](t, res).Metadata
	if len(page2.ActiveSessions) != 1 || page2.Pagination.HasNextPage || !page2.Pagination.HasPrevPage {
		t.Fatalf("unexpected page 2 sessions/pagination: %+v", page2)
	}
	if page1.ActiveSessions[0].ID == page2.ActiveSessions[0].ID {
		t.Fatal("expected page 1 and page 2 to return distinct active sessions")
	}

	sid1 := jwtSessionID(t, d1.AccessToken)
	foundRevoked := false
	for _, prev := range page1.PreviousSessions {
		if prev.ID == sid1 {
			foundRevoked = true
			if prev.RevokedAt == nil || prev.RevokedReason == nil || *prev.RevokedReason != "reuse_detected" {
				t.Fatalf("expected session 1 revoked with reuse_detected, got %+v", prev)
			}
		}
	}
	if !foundRevoked {
		t.Fatalf("expected revoked session %s in previous_sessions: %+v", sid1, page1.PreviousSessions)
	}
}

func TestJourney_SignOutFlows(t *testing.T) {
	env := newTestEnv(t)
	u := newTestUser(t, "signout")

	c1 := newAPIClient(t, env.baseURL)
	registerUser(t, env, c1, u)

	// 1. One-click email sign-out via Mailpit link.
	env.mailpit.clear(t)
	d1, res := signInCommon(t, c1, u.email, u.password)
	requireStatus(t, res, http.StatusOK)

	alert := env.mailpit.waitForMessage(t, u.email, "New sign-in to your Trimium account")
	sig := extractQueryParam(t, alert.HTML, "signature")

	res = c1.do(t, http.MethodPost, "/api/v1/auth/signout/email", map[string]string{
		"signature": sig,
	}, nil)
	requireStatus(t, res, http.StatusOK)
	requireStatus(t, c1.do(t, http.MethodGet, "/api/v1/user/me", nil, bearerHeader(d1.AccessToken)), http.StatusUnauthorized)

	// 2. Sign out a specific session.
	c2 := newAPIClient(t, env.baseURL)
	d2, res := signInCommon(t, c2, u.email, u.password)
	requireStatus(t, res, http.StatusOK)

	c3 := newAPIClient(t, env.baseURL)
	d3, res := signInCommon(t, c3, u.email, u.password)
	requireStatus(t, res, http.StatusOK)

	c4 := newAPIClient(t, env.baseURL)
	d4, res := signInCommon(t, c4, u.email, u.password)
	requireStatus(t, res, http.StatusOK)

	c5 := newAPIClient(t, env.baseURL)
	d5, res := signInCommon(t, c5, u.email, u.password)
	requireStatus(t, res, http.StatusOK)

	sid3 := jwtSessionID(t, d3.AccessToken)
	res = c2.do(t, http.MethodPost, "/api/v1/auth/signout/session", map[string]string{
		"session_id": sid3,
	}, bearerHeader(d2.AccessToken))
	requireStatus(t, res, http.StatusOK)
	requireStatus(t, c3.do(t, http.MethodGet, "/api/v1/user/me", nil, bearerHeader(d3.AccessToken)), http.StatusUnauthorized)

	// 3. Sign out all other sessions (clients 4 and 5).
	res = c2.do(t, http.MethodPost, "/api/v1/auth/signout/others", nil, bearerHeader(d2.AccessToken))
	requireStatus(t, res, http.StatusOK)
	others := decodeEnvelope[signOutOthersData](t, res).Metadata
	if others.SignedOut != 2 {
		t.Fatalf("expected signed_out=2, got %d", others.SignedOut)
	}
	requireStatus(t, c4.do(t, http.MethodGet, "/api/v1/user/me", nil, bearerHeader(d4.AccessToken)), http.StatusUnauthorized)
	requireStatus(t, c5.do(t, http.MethodGet, "/api/v1/user/me", nil, bearerHeader(d5.AccessToken)), http.StatusUnauthorized)
	requireStatus(t, c2.do(t, http.MethodGet, "/api/v1/user/me", nil, bearerHeader(d2.AccessToken)), http.StatusOK)

	// 4. Sign out current session clears cookie and blocks access token immediately.
	res = c2.do(t, http.MethodPost, "/api/v1/auth/signout/me", nil, bearerHeader(d2.AccessToken))
	requireStatus(t, res, http.StatusOK)
	cleared := findCookie(res.cookies, "refresh_token")
	if cleared == nil || cleared.Value != "" || cleared.MaxAge > 0 {
		t.Fatalf("expected signout/me to clear refresh_token cookie, got %+v", cleared)
	}
	requireStatus(t, c2.do(t, http.MethodGet, "/api/v1/user/me", nil, bearerHeader(d2.AccessToken)), http.StatusUnauthorized)
}

func TestJourney_MFALifecycle(t *testing.T) {
	env := newTestEnv(t)
	u := newTestUser(t, "mfa")

	c := newAPIClient(t, env.baseURL)
	registerUser(t, env, c, u)

	d1, res := signInCommon(t, c, u.email, u.password)
	requireStatus(t, res, http.StatusOK)
	authHdr := bearerHeader(d1.AccessToken)

	// Enroll MFA.
	res = c.do(t, http.MethodPost, "/api/v1/auth/mfa/init", map[string]string{
		"device_name": "E2E Authenticator",
		"password":    u.password,
	}, authHdr)
	requireStatus(t, res, http.StatusOK)
	initData := decodeEnvelope[mfaInitData](t, res).Metadata
	if initData.Secret == "" || initData.URL == "" {
		t.Fatalf("unexpected mfa/init response: %+v", initData)
	}

	env.mailpit.clear(t)
	res = c.do(t, http.MethodPost, "/api/v1/auth/mfa/verify", map[string]string{
		"code": generateTOTP(t, initData.Secret),
	}, authHdr)
	requireStatus(t, res, http.StatusOK)
	verifyData := decodeEnvelope[mfaVerifyData](t, res).Metadata
	if len(verifyData.RecoveryCodes) != 8 {
		t.Fatalf("expected 8 recovery codes, got %d", len(verifyData.RecoveryCodes))
	}
	_ = env.mailpit.waitForMessage(t, u.email, "MFA is now enabled")

	// Sign-in now returns SHOW_MFA_PAGE without token or cookie.
	c2 := newAPIClient(t, env.baseURL)
	mfaPrompt, res := signInCommon(t, c2, u.email, u.password)
	requireStatus(t, res, http.StatusOK)
	if mfaPrompt.Flow != "SHOW_MFA_PAGE" || mfaPrompt.AccessToken != "" || mfaPrompt.DeviceName != "E2E Authenticator" {
		t.Fatalf("unexpected MFA sign-in prompt: %+v", mfaPrompt)
	}
	if findCookie(res.cookies, "refresh_token") != nil {
		t.Fatal("SHOW_MFA_PAGE must not set refresh_token cookie")
	}

	// Sign in with valid TOTP succeeds.
	res = c2.do(t, http.MethodPost, "/api/v1/auth/signin/with-mfa", map[string]string{
		"email":    u.email,
		"password": u.password,
		"code":     generateTOTP(t, initData.Secret),
	}, nil)
	requireStatus(t, res, http.StatusOK)
	d2 := decodeEnvelope[signInData](t, res).Metadata
	if d2.Flow != "ACCESS_GRANTED" || d2.AccessToken == "" {
		t.Fatalf("unexpected signin/with-mfa response: %+v", d2)
	}
	if c2.authCookie(t) == nil {
		t.Fatal("expected refresh_token cookie after signin/with-mfa")
	}

	// Disable MFA via TOTP.
	env.mailpit.clear(t)
	res = c2.do(t, http.MethodPost, "/api/v1/auth/mfa/off", map[string]string{
		"code":     generateTOTP(t, initData.Secret),
		"password": u.password,
	}, bearerHeader(d2.AccessToken))
	requireStatus(t, res, http.StatusOK)
	offData := decodeEnvelope[mfaOffData](t, res).Metadata
	if !offData.TurnedOff {
		t.Fatal("expected turned_off=true")
	}
	_ = env.mailpit.waitForMessage(t, u.email, "MFA is turned off")

	// Re-enable MFA and recover via a single-use recovery code.
	res = c2.do(t, http.MethodPost, "/api/v1/auth/mfa/init", map[string]string{
		"device_name": "E2E Backup",
		"password":    u.password,
	}, bearerHeader(d2.AccessToken))
	requireStatus(t, res, http.StatusOK)
	initData2 := decodeEnvelope[mfaInitData](t, res).Metadata

	res = c2.do(t, http.MethodPost, "/api/v1/auth/mfa/verify", map[string]string{
		"code": generateTOTP(t, initData2.Secret),
	}, bearerHeader(d2.AccessToken))
	requireStatus(t, res, http.StatusOK)
	verifyData2 := decodeEnvelope[mfaVerifyData](t, res).Metadata
	if len(verifyData2.RecoveryCodes) != 8 {
		t.Fatalf("expected 8 recovery codes on re-enable, got %d", len(verifyData2.RecoveryCodes))
	}

	env.mailpit.clear(t)
	res = newAPIClient(t, env.baseURL).do(t, http.MethodPost, "/api/v1/auth/mfa/forgot", map[string]string{
		"email":         u.email,
		"password":      u.password,
		"recovery_code": verifyData2.RecoveryCodes[0],
	}, nil)
	requireStatus(t, res, http.StatusOK)
	_ = env.mailpit.waitForMessage(t, u.email, "MFA is turned off")

	// Sign-in now goes directly to ACCESS_GRANTED.
	c3 := newAPIClient(t, env.baseURL)
	d3, res := signInCommon(t, c3, u.email, u.password)
	requireStatus(t, res, http.StatusOK)
	if d3.Flow != "ACCESS_GRANTED" || d3.AccessToken == "" {
		t.Fatalf("expected ACCESS_GRANTED after mfa/forgot, got %+v", d3)
	}
}

func TestJourney_PasswordChangeAndReset(t *testing.T) {
	env := newTestEnv(t)
	u := newTestUser(t, "pwflow")
	pass2 := "N3w!Str0ng#Pass2"
	pass3 := "Fin@l!Str0ng#Pass3"

	c1 := newAPIClient(t, env.baseURL)
	registerUser(t, env, c1, u)

	d1, res := signInCommon(t, c1, u.email, u.password)
	requireStatus(t, res, http.StatusOK)

	c2 := newAPIClient(t, env.baseURL)
	d2, res := signInCommon(t, c2, u.email, u.password)
	requireStatus(t, res, http.StatusOK)

	// Change password: keeps current session, revokes other session, sends email.
	env.mailpit.clear(t)
	res = c1.do(t, http.MethodPost, "/api/v1/auth/change-password", map[string]string{
		"current_password": u.password,
		"new_password":     pass2,
	}, bearerHeader(d1.AccessToken))
	requireStatus(t, res, http.StatusOK)
	_ = env.mailpit.waitForMessage(t, u.email, "password was changed")

	requireStatus(t, c2.do(t, http.MethodGet, "/api/v1/user/me", nil, bearerHeader(d2.AccessToken)), http.StatusUnauthorized)
	requireStatus(t, c1.do(t, http.MethodGet, "/api/v1/user/me", nil, bearerHeader(d1.AccessToken)), http.StatusOK)

	// Old password fails, new password works.
	_, res = signInCommon(t, newAPIClient(t, env.baseURL), u.email, u.password)
	requireStatus(t, res, http.StatusUnauthorized)

	c3 := newAPIClient(t, env.baseURL)
	d3, res := signInCommon(t, c3, u.email, pass2)
	requireStatus(t, res, http.StatusOK)

	// Reset password flow with 1m email cooldown.
	env.mailpit.clear(t)
	res = c1.do(t, http.MethodPost, "/api/v1/auth/reset-password/init", map[string]string{
		"email": u.email,
	}, nil)
	requireStatus(t, res, http.StatusOK)
	resetMsg := env.mailpit.waitForMessage(t, u.email, "Reset your Trimium password")
	rid := extractQueryParam(t, resetMsg.HTML, "rid")

	// Second request within cooldown returns 200 but sends no second email.
	res = c1.do(t, http.MethodPost, "/api/v1/auth/reset-password/init", map[string]string{
		"email": u.email,
	}, nil)
	requireStatus(t, res, http.StatusOK)
	time.Sleep(500 * time.Millisecond)
	if got := env.mailpit.countMessages(t, u.email, "Reset your Trimium password"); got != 1 {
		t.Fatalf("expected cooldown to keep reset email count at 1, got %d", got)
	}

	res = c1.do(t, http.MethodPost, "/api/v1/auth/reset-password/verify", map[string]string{
		"rid": rid,
	}, nil)
	requireStatus(t, res, http.StatusOK)

	env.mailpit.clear(t)
	res = c1.do(t, http.MethodPost, "/api/v1/auth/reset-password/complete", map[string]string{
		"rid":      rid,
		"password": pass3,
	}, nil)
	requireStatus(t, res, http.StatusOK)
	_ = env.mailpit.waitForMessage(t, u.email, "password was reset")

	// Reset revokes all active sessions.
	requireStatus(t, c1.do(t, http.MethodGet, "/api/v1/user/me", nil, bearerHeader(d1.AccessToken)), http.StatusUnauthorized)
	requireStatus(t, c3.do(t, http.MethodGet, "/api/v1/user/me", nil, bearerHeader(d3.AccessToken)), http.StatusUnauthorized)

	// Only pass3 works now.
	_, res = signInCommon(t, newAPIClient(t, env.baseURL), u.email, pass2)
	requireStatus(t, res, http.StatusUnauthorized)

	d4, res := signInCommon(t, newAPIClient(t, env.baseURL), u.email, pass3)
	requireStatus(t, res, http.StatusOK)
	if d4.AccessToken == "" {
		t.Fatal("expected access token after signing in with reset password")
	}
}

func TestJourney_RateLimiting(t *testing.T) {
	env := newTestEnv(t)
	c := newAPIClient(t, env.baseURL)

	const limit = 5
	for i := range limit {
		res := c.do(t, http.MethodPost, "/api/v1/auth/signup/init", map[string]string{
			"email": "not-an-email",
		}, nil)
		if res.status == http.StatusTooManyRequests {
			t.Fatalf("request %d hit 429 before limit %d", i+1, limit)
		}
		requireStatus(t, res, http.StatusBadRequest)
	}

	limited := c.do(t, http.MethodPost, "/api/v1/auth/signup/init", map[string]string{
		"email": "not-an-email",
	}, nil)
	requireStatus(t, limited, http.StatusTooManyRequests)

	if got := limited.headers.Get("X-RateLimit-Limit"); got != strconv.Itoa(limit) {
		t.Fatalf("X-RateLimit-Limit: got %q, want %d", got, limit)
	}
	if got := limited.headers.Get("X-RateLimit-Remaining"); got != "0" {
		t.Fatalf("X-RateLimit-Remaining: got %q, want 0", got)
	}
	retryAfter := limited.headers.Get("Retry-After")
	secs, err := strconv.Atoi(retryAfter)
	if err != nil || secs < 1 {
		t.Fatalf("Retry-After: got %q, want positive integer", retryAfter)
	}
}
