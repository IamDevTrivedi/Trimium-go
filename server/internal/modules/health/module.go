package health

import (
	"github.com/gin-gonic/gin"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/database"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/queue"
)

func Register(router gin.IRouter, redis *database.Redis, mongo *database.Mongo, s3 *database.S3, queue queue.Queue) {
	repo := NewRepository(redis, mongo, s3)
	svc := NewService(repo, queue)
	h := NewHandler(svc)
	indexRL, redisRL, mongoRL, s3RL := NewRateLimiters(redis)

	RegisterRoutes(router, indexRL, redisRL, mongoRL, s3RL, h)
}
