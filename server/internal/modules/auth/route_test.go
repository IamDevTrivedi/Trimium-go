package auth

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/middleware"
)

type callRecorder struct {
	calls []string
}

func (r *callRecorder) step(name string) gin.HandlerFunc {
	return func(c *gin.Context) {
		r.calls = append(r.calls, name)
		c.Next()
	}
}

func (r *callRecorder) record(name string) func(*gin.Context) {
	return func(c *gin.Context) {
		r.calls = append(r.calls, name)
		c.Status(http.StatusNoContent)
	}
}

func (r *callRecorder) HandleSignUpInit(c *gin.Context)   { r.record("signup init")(c) }
func (r *callRecorder) HandleSignUpVerify(c *gin.Context) { r.record("signup verify")(c) }
func (r *callRecorder) HandleCreateUser(c *gin.Context)   { r.record("signup create")(c) }
func (r *callRecorder) HandleCheckUsernameAvailability(c *gin.Context) {
	r.record("signup username availability")(c)
}
func (r *callRecorder) HandleSignIn(c *gin.Context)         { r.record("signin")(c) }
func (r *callRecorder) HandleSignInWithMFA(c *gin.Context)  { r.record("signin with mfa")(c) }
func (r *callRecorder) HandleRefresh(c *gin.Context)        { r.record("refresh")(c) }
func (r *callRecorder) HandleSignOut(c *gin.Context)        { r.record("signout me")(c) }
func (r *callRecorder) HandleSignOutSession(c *gin.Context) { r.record("signout session")(c) }
func (r *callRecorder) HandleSignOutEmail(c *gin.Context)   { r.record("signout email")(c) }
func (r *callRecorder) HandleSignOutOthers(c *gin.Context)  { r.record("signout others")(c) }
func (r *callRecorder) HandleGetSessions(c *gin.Context)    { r.record("sessions")(c) }
func (r *callRecorder) HandleMFAInit(c *gin.Context)        { r.record("mfa init")(c) }
func (r *callRecorder) HandleMFAVerify(c *gin.Context)      { r.record("mfa verify")(c) }
func (r *callRecorder) HandleMFAOff(c *gin.Context)         { r.record("mfa off")(c) }
func (r *callRecorder) HandleMFAForgot(c *gin.Context)      { r.record("mfa forgot")(c) }
func (r *callRecorder) HandleMFAState(c *gin.Context)       { r.record("mfa state")(c) }
func (r *callRecorder) HandleResetPasswordInit(c *gin.Context) {
	r.record("reset password init")(c)
}
func (r *callRecorder) HandleResetPasswordVerify(c *gin.Context) {
	r.record("reset password verify")(c)
}
func (r *callRecorder) HandleResetPasswordComplete(c *gin.Context) {
	r.record("reset password complete")(c)
}
func (r *callRecorder) HandleChangePassword(c *gin.Context) { r.record("change password")(c) }

func noopMiddleware(*gin.Context) {}

func registerTestRoutes(router gin.IRouter, rec *callRecorder) {
	RegisterRoutes(
		router,
		RateLimiters{
			SignUpInit:                 rec.step("signup init limiter"),
			SignUpVerify:               rec.step("signup verify limiter"),
			SignUpCreate:               rec.step("signup create limiter"),
			SignUpUsernameAvailability: rec.step("signup username availability limiter"),
			SignIn:                     rec.step("signin limiter"),
			SignInWithMFA:              rec.step("signin with mfa limiter"),
			Refresh:                    rec.step("refresh limiter"),
			SignOutMe:                  rec.step("signout me limiter"),
			SignOutSession:             rec.step("signout session limiter"),
			SignOutEmail:               rec.step("signout email limiter"),
			SignOutOthers:              rec.step("signout others limiter"),
			Sessions:                   rec.step("sessions limiter"),
			ChangePassword:             rec.step("change password limiter"),
			MFAInit:                    rec.step("mfa init limiter"),
			MFAVerify:                  rec.step("mfa verify limiter"),
			MFAOff:                     rec.step("mfa off limiter"),
			MFAForgot:                  rec.step("mfa forgot limiter"),
			MFAState:                   rec.step("mfa state limiter"),
			ResetPasswordInit:          rec.step("reset password init limiter"),
			ResetPasswordVerify:        rec.step("reset password verify limiter"),
			ResetPasswordComplete:      rec.step("reset password complete limiter"),
		},
		rec.step("auth guard"),
		rec,
	)
}

func authRouteCases() []struct {
	method    string
	path      string
	wantCalls []string
	wantKey   string
	protected bool
} {
	return []struct {
		method    string
		path      string
		wantCalls []string
		wantKey   string
		protected bool
	}{
		{
			method:    http.MethodPost,
			path:      "/api/v1/auth/signup/init",
			wantCalls: []string{"signup init limiter", "signup init"},
			wantKey:   "rl:auth:signup:init:203.0.113.7",
		},
		{
			method:    http.MethodPost,
			path:      "/api/v1/auth/signup/verify",
			wantCalls: []string{"signup verify limiter", "signup verify"},
			wantKey:   "rl:auth:signup:verify:203.0.113.7",
		},
		{
			method:    http.MethodPost,
			path:      "/api/v1/auth/signup/create",
			wantCalls: []string{"signup create limiter", "signup create"},
			wantKey:   "rl:auth:signup:create:203.0.113.7",
		},
		{
			method:    http.MethodGet,
			path:      "/api/v1/auth/signup/username-availability",
			wantCalls: []string{"signup username availability limiter", "signup username availability"},
			wantKey:   "rl:auth:signup:username-availability:203.0.113.7",
		},
		{
			method:    http.MethodPost,
			path:      "/api/v1/auth/signin/common",
			wantCalls: []string{"signin limiter", "signin"},
			wantKey:   "rl:auth:signin:203.0.113.7",
		},
		{
			method:    http.MethodPost,
			path:      "/api/v1/auth/signin/with-mfa",
			wantCalls: []string{"signin with mfa limiter", "signin with mfa"},
			wantKey:   "rl:auth:signin:with-mfa:203.0.113.7",
		},
		{
			method:    http.MethodPost,
			path:      "/api/v1/auth/refresh",
			wantCalls: []string{"refresh limiter", "refresh"},
			wantKey:   "rl:auth:refresh:203.0.113.7",
		},
		{
			method:    http.MethodPost,
			path:      "/api/v1/auth/signout/me",
			wantCalls: []string{"signout me limiter", "auth guard", "signout me"},
			wantKey:   "rl:auth:signout:me:203.0.113.7",
			protected: true,
		},
		{
			method:    http.MethodPost,
			path:      "/api/v1/auth/signout/session",
			wantCalls: []string{"signout session limiter", "auth guard", "signout session"},
			wantKey:   "rl:auth:signout:session:203.0.113.7",
			protected: true,
		},
		// Finding 1 in the plan noted swapped sign-out limiters; current module.go and route.go
		// align signOutOthersRL with /signout/others and signOutEmailRL with /signout/email.
		{
			method:    http.MethodPost,
			path:      "/api/v1/auth/signout/others",
			wantCalls: []string{"signout others limiter", "auth guard", "signout others"},
			wantKey:   "rl:auth:signout:others:203.0.113.7",
			protected: true,
		},
		{
			method:    http.MethodPost,
			path:      "/api/v1/auth/signout/email",
			wantCalls: []string{"signout email limiter", "signout email"},
			wantKey:   "rl:auth:signout:email:203.0.113.7",
		},
		{
			method:    http.MethodGet,
			path:      "/api/v1/auth/sessions",
			wantCalls: []string{"sessions limiter", "auth guard", "sessions"},
			wantKey:   "rl:auth:sessions:203.0.113.7",
			protected: true,
		},
		{
			method:    http.MethodPost,
			path:      "/api/v1/auth/mfa/init",
			wantCalls: []string{"mfa init limiter", "auth guard", "mfa init"},
			wantKey:   "rl:auth:mfa:init:203.0.113.7",
			protected: true,
		},
		{
			method:    http.MethodPost,
			path:      "/api/v1/auth/mfa/verify",
			wantCalls: []string{"mfa verify limiter", "auth guard", "mfa verify"},
			wantKey:   "rl:auth:mfa:verify:203.0.113.7",
			protected: true,
		},
		{
			method:    http.MethodPost,
			path:      "/api/v1/auth/mfa/off",
			wantCalls: []string{"mfa off limiter", "auth guard", "mfa off"},
			wantKey:   "rl:auth:mfa:off:203.0.113.7",
			protected: true,
		},
		{
			method:    http.MethodPost,
			path:      "/api/v1/auth/mfa/forgot",
			wantCalls: []string{"mfa forgot limiter", "mfa forgot"},
			wantKey:   "rl:auth:mfa:forgot:203.0.113.7",
		},
		{
			method:    http.MethodGet,
			path:      "/api/v1/auth/mfa/state",
			wantCalls: []string{"mfa state limiter", "auth guard", "mfa state"},
			wantKey:   "rl:auth:mfa:state:203.0.113.7",
			protected: true,
		},
		{
			method:    http.MethodPost,
			path:      "/api/v1/auth/reset-password/init",
			wantCalls: []string{"reset password init limiter", "reset password init"},
			wantKey:   "rl:auth:reset-password:init:203.0.113.7",
		},
		{
			method:    http.MethodPost,
			path:      "/api/v1/auth/reset-password/verify",
			wantCalls: []string{"reset password verify limiter", "reset password verify"},
			wantKey:   "rl:auth:reset-password:verify:203.0.113.7",
		},
		{
			method:    http.MethodPost,
			path:      "/api/v1/auth/reset-password/complete",
			wantCalls: []string{"reset password complete limiter", "reset password complete"},
			wantKey:   "rl:auth:reset-password:complete:203.0.113.7",
		},
		{
			method:    http.MethodPost,
			path:      "/api/v1/auth/change-password",
			wantCalls: []string{"change password limiter", "auth guard", "change password"},
			wantKey:   "rl:auth:change-password:203.0.113.7",
			protected: true,
		},
	}
}

func TestRegisterRoutes_WiresMiddlewareAndHandlers(t *testing.T) {
	for _, tt := range authRouteCases() {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			rec := &callRecorder{}
			router := gin.New()
			registerTestRoutes(router, rec)

			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, http.NoBody))

			if w.Code != http.StatusNoContent {
				t.Fatalf("expected status %d, got %d: %s", http.StatusNoContent, w.Code, w.Body.String())
			}
			if !slices.Equal(rec.calls, tt.wantCalls) {
				t.Errorf("expected calls %v, got %v", tt.wantCalls, rec.calls)
			}
		})
	}
}

func TestRegisterRoutes_RegistersExpectedRoutes(t *testing.T) {
	router := gin.New()
	RegisterRoutes(
		router,
		RateLimiters{
			SignUpInit:                 noopMiddleware,
			SignUpVerify:               noopMiddleware,
			SignUpCreate:               noopMiddleware,
			SignUpUsernameAvailability: noopMiddleware,
			SignIn:                     noopMiddleware,
			SignInWithMFA:              noopMiddleware,
			Refresh:                    noopMiddleware,
			SignOutMe:                  noopMiddleware,
			SignOutSession:             noopMiddleware,
			SignOutEmail:               noopMiddleware,
			SignOutOthers:              noopMiddleware,
			Sessions:                   noopMiddleware,
			ChangePassword:             noopMiddleware,
			MFAInit:                    noopMiddleware,
			MFAVerify:                  noopMiddleware,
			MFAOff:                     noopMiddleware,
			MFAForgot:                  noopMiddleware,
			MFAState:                   noopMiddleware,
			ResetPasswordInit:          noopMiddleware,
			ResetPasswordVerify:        noopMiddleware,
			ResetPasswordComplete:      noopMiddleware,
		},
		noopMiddleware,
		&callRecorder{},
	)

	routes := router.Routes()
	got := make([]string, 0, len(routes))
	for _, route := range routes {
		got = append(got, route.Method+" "+route.Path)
	}
	slices.Sort(got)

	cases := authRouteCases()
	want := make([]string, 0, len(cases))
	for _, tc := range cases {
		want = append(want, tc.method+" "+tc.path)
	}
	slices.Sort(want)

	if !slices.Equal(got, want) {
		t.Errorf("expected routes %v, got %v", want, got)
	}
}

func TestRegister_RoutesCarryTheirOwnLimiter(t *testing.T) {
	for _, tt := range authRouteCases() {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			store := newTestRedis(t)

			router := gin.New()
			router.Use(middleware.RequestID(), middleware.RequestIP())
			Register(
				router,
				func(c *gin.Context) { c.AbortWithStatus(http.StatusTeapot) },
				"https://app.example.com",
				"access-token-secret-at-least-32-chars",
				"mfa-encryption-key-at-least-32-chars",
				"email-signout-secret-at-least-32-ch",
				true,
				store,
				nil,
				nil,
				nil,
			)

			w := serveLimitedRequest(t, router, tt.method, tt.path)
			if tt.protected && w.Code != http.StatusTeapot {
				t.Fatalf("expected status %d from auth guard, got %d: %s", http.StatusTeapot, w.Code, w.Body.String())
			}
			if !tt.protected && w.Code >= http.StatusInternalServerError {
				t.Fatalf("expected validation error before service call, got %d: %s", w.Code, w.Body.String())
			}

			requireRedisKeys(t, store, tt.wantKey)
		})
	}
}
