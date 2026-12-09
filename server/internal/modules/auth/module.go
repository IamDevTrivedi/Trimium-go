package auth

import (
	"github.com/gin-gonic/gin"

	"server/internal/database"
	"server/internal/queue"
)

func Register(router gin.IRouter, frontendAppURL, accessTokenSecret string, secureCookies bool, redis *database.Redis, mongo *database.Mongo, queue queue.Queue) {
	repo := NewRepository(redis, mongo)
	svc := NewService(repo, queue, frontendAppURL, accessTokenSecret)
	h := NewHandler(svc, secureCookies)
	signUpInitRL, signUpVerifyRL, signUpCreateRL, signUpUsernameAvailabilityRL, signInRL, refreshRL, resetPasswordInitRL, resetPasswordVerifyRL, resetPasswordCompleteRL := NewRateLimiters(redis)

	RegisterRoutes(router, signUpInitRL, signUpVerifyRL, signUpCreateRL, signUpUsernameAvailabilityRL, signInRL, refreshRL, resetPasswordInitRL, resetPasswordVerifyRL, resetPasswordCompleteRL, h)
}
