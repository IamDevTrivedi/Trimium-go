package auth

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/database"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/middleware"
)

const (
	signUpInitRateLimitPerMinute                 = 5
	signUpVerifyRateLimitPerMinute               = 10
	signUpCreateRateLimitPerMinute               = 5
	signUpUsernameAvailabilityRateLimitPerMinute = 30

	signInRateLimitPerMinute        = 10
	signInWithMFARateLimitPerMinute = 5

	refreshRateLimitPerMinute = 30

	signOutMeRateLimitPerMinute      = 20
	signOutSessionRateLimitPerMinute = 20
	signOutOthersRateLimitPerMinute  = 10
	changePasswordRateLimitPerMinute = 5
	signOutEmailRateLimitPerMinute   = 10

	sessionsRateLimitPerMinute = 60

	mfaInitRateLimitPerMinute   = 5
	mfaVerifyRateLimitPerMinute = 5
	mfaOffRateLimitPerMinute    = 5
	mfaForgotRateLimitPerMinute = 5
	mfaStateRateLimitPerMinute  = 60

	resetPasswordInitRateLimitPerMinute     = 5
	resetPasswordVerifyRateLimitPerMinute   = 10
	resetPasswordCompleteRateLimitPerMinute = 5
)

// RateLimiters holds one rate limiter per route of the module.
type RateLimiters struct {
	SignUpInit                 gin.HandlerFunc
	SignUpVerify               gin.HandlerFunc
	SignUpCreate               gin.HandlerFunc
	SignUpUsernameAvailability gin.HandlerFunc
	SignIn                     gin.HandlerFunc
	SignInWithMFA              gin.HandlerFunc
	Refresh                    gin.HandlerFunc
	SignOutMe                  gin.HandlerFunc
	SignOutSession             gin.HandlerFunc
	SignOutEmail               gin.HandlerFunc
	SignOutOthers              gin.HandlerFunc
	Sessions                   gin.HandlerFunc
	ChangePassword             gin.HandlerFunc
	MFAInit                    gin.HandlerFunc
	MFAVerify                  gin.HandlerFunc
	MFAOff                     gin.HandlerFunc
	MFAForgot                  gin.HandlerFunc
	MFAState                   gin.HandlerFunc
	ResetPasswordInit          gin.HandlerFunc
	ResetPasswordVerify        gin.HandlerFunc
	ResetPasswordComplete      gin.HandlerFunc
}

func NewRateLimiters(store *database.Redis) RateLimiters {
	perIP := func(key string, limit int) gin.HandlerFunc {
		return middleware.RateLimiter(middleware.RateLimiterConfig{
			Client: store.Client(),
			Limit:  limit,
			Window: 1 * time.Minute,
			KeyGen: func(c *gin.Context) string {
				return key + middleware.GetRequestIP(c)
			},
		})
	}

	return RateLimiters{
		SignUpInit:                 perIP("auth:signup:init:", signUpInitRateLimitPerMinute),
		SignUpVerify:               perIP("auth:signup:verify:", signUpVerifyRateLimitPerMinute),
		SignUpCreate:               perIP("auth:signup:create:", signUpCreateRateLimitPerMinute),
		SignUpUsernameAvailability: perIP("auth:signup:username-availability:", signUpUsernameAvailabilityRateLimitPerMinute),
		SignIn:                     perIP("auth:signin:", signInRateLimitPerMinute),
		SignInWithMFA:              perIP("auth:signin:with-mfa:", signInWithMFARateLimitPerMinute),
		Refresh:                    perIP("auth:refresh:", refreshRateLimitPerMinute),
		SignOutMe:                  perIP("auth:signout:me:", signOutMeRateLimitPerMinute),
		SignOutSession:             perIP("auth:signout:session:", signOutSessionRateLimitPerMinute),
		SignOutEmail:               perIP("auth:signout:email:", signOutEmailRateLimitPerMinute),
		SignOutOthers:              perIP("auth:signout:others:", signOutOthersRateLimitPerMinute),
		Sessions:                   perIP("auth:sessions:", sessionsRateLimitPerMinute),
		ChangePassword:             perIP("auth:change-password:", changePasswordRateLimitPerMinute),
		MFAInit:                    perIP("auth:mfa:init:", mfaInitRateLimitPerMinute),
		MFAVerify:                  perIP("auth:mfa:verify:", mfaVerifyRateLimitPerMinute),
		MFAOff:                     perIP("auth:mfa:off:", mfaOffRateLimitPerMinute),
		MFAForgot:                  perIP("auth:mfa:forgot:", mfaForgotRateLimitPerMinute),
		MFAState:                   perIP("auth:mfa:state:", mfaStateRateLimitPerMinute),
		ResetPasswordInit:          perIP("auth:reset-password:init:", resetPasswordInitRateLimitPerMinute),
		ResetPasswordVerify:        perIP("auth:reset-password:verify:", resetPasswordVerifyRateLimitPerMinute),
		ResetPasswordComplete:      perIP("auth:reset-password:complete:", resetPasswordCompleteRateLimitPerMinute),
	}
}
