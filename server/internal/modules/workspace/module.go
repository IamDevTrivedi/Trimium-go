package workspace

import (
	"github.com/gin-gonic/gin"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/database"
)

func Register(router gin.IRouter, authGuard gin.HandlerFunc, redis *database.Redis, mongo *database.Mongo) {
	repo := NewRepository(mongo)
	svc := NewService(repo)
	h := NewHandler(svc)
	rl := NewRateLimiters(redis)

	RegisterRoutes(router, rl, authGuard, h)
}
