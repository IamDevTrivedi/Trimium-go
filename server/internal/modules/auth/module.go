package auth

import (
	"github.com/gin-gonic/gin"

	"server/internal/database"
	"server/internal/queue"
)

func Register(router gin.IRouter, frontendAppURL string, redis *database.Redis, mongo *database.Mongo, queue queue.Queue) {
	repo := NewRepository(redis, mongo)
	svc := NewService(repo, queue, frontendAppURL)
	h := NewHandler(svc)
	signUpInitRL, signUpVerifyRL, signUpCreateRL, signUpUsernameAvailabilityRL, resetPasswordInitRL, resetPasswordVerifyRL, resetPasswordCompleteRL := NewRateLimiters(redis)

	RegisterRoutes(router, signUpInitRL, signUpVerifyRL, signUpCreateRL, signUpUsernameAvailabilityRL, resetPasswordInitRL, resetPasswordVerifyRL, resetPasswordCompleteRL, h)
}
