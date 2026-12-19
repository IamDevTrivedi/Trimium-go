package user

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/database"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/middleware"
)

const meRateLimitPerMinute = 60
const updateMeRateLimitPerMinute = 10

func NewRateLimiters(store *database.Redis) (meRL, updateMeRL gin.HandlerFunc) {
	meRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  meRateLimitPerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "user:me:" + middleware.GetRequestIP(c)
		},
	})

	updateMeRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  updateMeRateLimitPerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "user:me:update:" + middleware.GetRequestIP(c)
		},
	})

	return meRL, updateMeRL
}
