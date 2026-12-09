package auth

import (
	"github.com/gin-gonic/gin"

	"server/internal/database"
	"server/internal/queue"
)

func Register(router gin.IRouter, authGuard gin.HandlerFunc, frontendAppURL, accessTokenSecret, mfaEncryptionKey string, secureCookies bool, redis *database.Redis, mongo *database.Mongo, queue queue.Queue) {
	repo := NewRepository(redis, mongo)
	svc := NewService(repo, queue, frontendAppURL, accessTokenSecret, mfaEncryptionKey)
	h := NewHandler(svc, secureCookies)
	signUpInitRL, signUpVerifyRL, signUpCreateRL, signUpUsernameAvailabilityRL, signInRL, refreshRL, mfaInitRL, mfaVerifyRL, resetPasswordInitRL, resetPasswordVerifyRL, resetPasswordCompleteRL := NewRateLimiters(redis)

	RegisterRoutes(router, signUpInitRL, signUpVerifyRL, signUpCreateRL, signUpUsernameAvailabilityRL, signInRL, refreshRL, mfaInitRL, mfaVerifyRL, resetPasswordInitRL, resetPasswordVerifyRL, resetPasswordCompleteRL, authGuard, h)
}
