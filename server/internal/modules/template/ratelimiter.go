package template

import (
	"time"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/database"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/middleware"

	"github.com/gin-gonic/gin"
)

const (
	indexRateLimitPerMinute = 60
)

// RateLimiters holds one rate limiter per route of the module.
type RateLimiters struct {
	Index gin.HandlerFunc
}

func NewRateLimiters(store *database.Redis) RateLimiters {
	perIP := func(key string, limit int) gin.HandlerFunc {
		return middleware.RateLimiter(middleware.RateLimiterConfig{
			Client: store.Client(),
			Limit:  limit,
			Window: 1 * time.Minute,
			KeyGen: func(c *gin.Context) string {
				return key + middleware.GetRequestIP(c)
			},
		})
	}

	return RateLimiters{
		Index: perIP("template:index:", indexRateLimitPerMinute),
	}
}
