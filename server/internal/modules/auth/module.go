package auth

import (
	"github.com/gin-gonic/gin"

	"server/internal/database"
	"server/internal/queue"
)

func Register(router gin.IRouter, authGuard gin.HandlerFunc, frontendAppURL, accessTokenSecret, mfaEncryptionKey, emailSignOutSecret string, secureCookies bool, redis *database.Redis, mongo *database.Mongo, queue queue.Queue) {
	repo := NewRepository(redis, mongo)
	svc := NewService(repo, queue, frontendAppURL, accessTokenSecret, mfaEncryptionKey, emailSignOutSecret)
	h := NewHandler(svc, secureCookies)
	signUpInitRL, signUpVerifyRL, signUpCreateRL, signUpUsernameAvailabilityRL, signInRL, signInWithMFARL, refreshRL, signOutMeRL, signOutSessionRL, signOutEmailRL, signOutOthersRL, sessionsRL, changePasswordRL, mfaInitRL, mfaVerifyRL, mfaOffRL, mfaForgotRL, resetPasswordInitRL, resetPasswordVerifyRL, resetPasswordCompleteRL := NewRateLimiters(redis)

	RegisterRoutes(router, signUpInitRL, signUpVerifyRL, signUpCreateRL, signUpUsernameAvailabilityRL, signInRL, signInWithMFARL, refreshRL, signOutMeRL, signOutSessionRL, signOutEmailRL, signOutOthersRL, sessionsRL, changePasswordRL, mfaInitRL, mfaVerifyRL, mfaOffRL, mfaForgotRL, resetPasswordInitRL, resetPasswordVerifyRL, resetPasswordCompleteRL, authGuard, h)
}
