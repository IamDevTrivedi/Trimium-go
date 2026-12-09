package user

import (
	"time"

	"github.com/gin-gonic/gin"

	"server/internal/database"
	"server/internal/middleware"
)

const meRateLimitPerMinute = 50

func NewRateLimiters(store *database.Redis) (meRL gin.HandlerFunc) {
	meRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  meRateLimitPerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "user:me:" + middleware.GetRequestIP(c)
		},
	})

	return meRL
}
