package user

import (
	"github.com/gin-gonic/gin"

	"server/internal/database"
)

func Register(router gin.IRouter, authGuard gin.HandlerFunc, redis *database.Redis, mongo *database.Mongo) {
	repo := NewRepository(mongo)
	svc := NewService(repo)
	h := NewHandler(svc)
	meRL, updateMeRL := NewRateLimiters(redis)

	RegisterRoutes(router, meRL, updateMeRL, authGuard, h)
}
