package auth

import (
	"time"

	"github.com/gin-gonic/gin"

	"server/internal/database"
	"server/internal/middleware"
)

const (
	signUpInitRateLimitPerMinute                 = 50
	signUpVerifyRateLimitPerMinute               = 50
	signUpCreateRateLimitPerMinute               = 50
	signUpUsernameAvailabilityRateLimitPerMinute = 50

	signInRateLimitPerMinute        = 50
	signInWithMFARateLimitPerMinute = 50

	refreshRateLimitPerMinute = 50

	signOutMeRateLimitPerMinute      = 50
	signOutSessionRateLimitPerMinute = 50
	signOutOthersRateLimitPerMinute  = 50
	changePasswordRateLimitPerMinute = 5
	signOutEmailRateLimitPerMinute   = 50

	sessionsRateLimitPerMinute = 50

	mfaInitRateLimitPerMinute   = 50
	mfaVerifyRateLimitPerMinute = 50
	mfaOffRateLimitPerMinute    = 50
	mfaForgotRateLimitPerMinute = 50

	resetPasswordInitRateLimitPerMinute     = 50
	resetPasswordVerifyRateLimitPerMinute   = 50
	resetPasswordCompleteRateLimitPerMinute = 50
)

func NewRateLimiters(store *database.Redis) (signUpInitRL, signUpVerifyRL, signUpCreateRL, signUpUsernameAvailabilityRL, signInRL, signInWithMFARL, refreshRL, signOutMeRL, signOutSessionRL, signOutEmailRL, signOutOthersRL, sessionsRL, changePasswordRL, mfaInitRL, mfaVerifyRL, mfaOffRL, mfaForgotRL, resetPasswordInitRL, resetPasswordVerifyRL, resetPasswordCompleteRL gin.HandlerFunc) {
	signUpInitRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  signUpInitRateLimitPerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "auth:signup:init:" + middleware.GetRequestIP(c)
		},
	})

	signUpVerifyRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  signUpVerifyRateLimitPerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "auth:signup:verify:" + middleware.GetRequestIP(c)
		},
	})

	signUpCreateRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  signUpCreateRateLimitPerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "auth:signup:create:" + middleware.GetRequestIP(c)
		},
	})

	signUpUsernameAvailabilityRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  signUpUsernameAvailabilityRateLimitPerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "auth:signup:username-availability:" + middleware.GetRequestIP(c)
		},
	})

	signInRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  signInRateLimitPerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "auth:signin:" + middleware.GetRequestIP(c)
		},
	})

	signInWithMFARL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  signInWithMFARateLimitPerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "auth:signin:with-mfa:" + middleware.GetRequestIP(c)
		},
	})

	refreshRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  refreshRateLimitPerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "auth:refresh:" + middleware.GetRequestIP(c)
		},
	})

	signOutMeRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  signOutMeRateLimitPerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "auth:signout:me:" + middleware.GetRequestIP(c)
		},
	})

	signOutSessionRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  signOutSessionRateLimitPerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "auth:signout:session:" + middleware.GetRequestIP(c)
		},
	})

	signOutEmailRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  signOutEmailRateLimitPerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "auth:signout:email:" + middleware.GetRequestIP(c)
		},
	})

	signOutOthersRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  signOutOthersRateLimitPerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "auth:signout:others:" + middleware.GetRequestIP(c)
		},
	})

	sessionsRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  sessionsRateLimitPerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "auth:sessions:" + middleware.GetRequestIP(c)
		},
	})

	changePasswordRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  changePasswordRateLimitPerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "auth:change-password:" + middleware.GetRequestIP(c)
		},
	})

	mfaInitRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  mfaInitRateLimitPerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "auth:mfa:init:" + middleware.GetRequestIP(c)
		},
	})

	mfaVerifyRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  mfaVerifyRateLimitPerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "auth:mfa:verify:" + middleware.GetRequestIP(c)
		},
	})

	mfaOffRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  mfaOffRateLimitPerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "auth:mfa:off:" + middleware.GetRequestIP(c)
		},
	})

	mfaForgotRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  mfaForgotRateLimitPerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "auth:mfa:forgot:" + middleware.GetRequestIP(c)
		},
	})

	resetPasswordInitRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  resetPasswordInitRateLimitPerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "auth:reset-password:init:" + middleware.GetRequestIP(c)
		},
	})

	resetPasswordVerifyRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  resetPasswordVerifyRateLimitPerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "auth:reset-password:verify:" + middleware.GetRequestIP(c)
		},
	})

	resetPasswordCompleteRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  resetPasswordCompleteRateLimitPerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "auth:reset-password:complete:" + middleware.GetRequestIP(c)
		},
	})

	return signUpInitRL, signUpVerifyRL, signUpCreateRL, signUpUsernameAvailabilityRL, signInRL, signInWithMFARL, refreshRL, signOutMeRL, signOutSessionRL, signOutEmailRL, signOutOthersRL, sessionsRL, changePasswordRL, mfaInitRL, mfaVerifyRL, mfaOffRL, mfaForgotRL, resetPasswordInitRL, resetPasswordVerifyRL, resetPasswordCompleteRL
}
