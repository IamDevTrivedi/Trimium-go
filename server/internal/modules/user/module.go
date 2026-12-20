package user

import (
	"github.com/gin-gonic/gin"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/database"
)

func Register(router gin.IRouter, authGuard gin.HandlerFunc, redis *database.Redis, mongo *database.Mongo, s3 *database.S3) {
	repo := NewRepository(redis, mongo, s3)
	svc := NewService(repo)
	h := NewHandler(svc)
	meRL, updateMeRL, createProfilePhotoUploadURLRL, confirmProfilePhotoRL := NewRateLimiters(redis)

	RegisterRoutes(router, meRL, updateMeRL, createProfilePhotoUploadURLRL, confirmProfilePhotoRL, authGuard, h)
}
