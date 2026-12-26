package auth

import (
	"github.com/gin-gonic/gin"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/database"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/queue"
)

func Register(router gin.IRouter, authGuard gin.HandlerFunc, frontendAppURL, accessTokenSecret, mfaEncryptionKey, emailSignOutSecret string, secureCookies bool, redis *database.Redis, mongo *database.Mongo, s3 *database.S3, queue queue.Queue) {
	repo := NewRepository(redis, mongo, s3)
	svc := NewService(repo, queue, frontendAppURL, accessTokenSecret, mfaEncryptionKey, emailSignOutSecret)
	h := NewHandler(svc, secureCookies)
	signUpInitRL, signUpVerifyRL, signUpCreateRL, signUpUsernameAvailabilityRL, signInRL, signInWithMFARL, refreshRL, signOutMeRL, signOutSessionRL, signOutEmailRL, signOutOthersRL, sessionsRL, changePasswordRL, mfaInitRL, mfaVerifyRL, mfaOffRL, mfaForgotRL, mfaStateRL, resetPasswordInitRL, resetPasswordVerifyRL, resetPasswordCompleteRL := NewRateLimiters(redis)

	RegisterRoutes(router, signUpInitRL, signUpVerifyRL, signUpCreateRL, signUpUsernameAvailabilityRL, signInRL, signInWithMFARL, refreshRL, signOutMeRL, signOutSessionRL, signOutEmailRL, signOutOthersRL, sessionsRL, changePasswordRL, mfaInitRL, mfaVerifyRL, mfaOffRL, mfaForgotRL, mfaStateRL, resetPasswordInitRL, resetPasswordVerifyRL, resetPasswordCompleteRL, authGuard, h)
}
