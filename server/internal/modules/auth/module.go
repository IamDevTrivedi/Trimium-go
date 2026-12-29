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
	rl := NewRateLimiters(redis)

	RegisterRoutes(router, rl, authGuard, h)
}
