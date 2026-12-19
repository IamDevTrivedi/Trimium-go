package health

import (
	"time"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/database"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/middleware"

	"github.com/gin-gonic/gin"
)

const (
	indexRatePerMinute = 120
	redisRatePerMinute = 30
	mongoRatePerMinute = 30
	s3RatePerMinute    = 20
)

func NewRateLimiters(store *database.Redis) (indexRL, redisRL, mongoRL, s3RL gin.HandlerFunc) {
	indexRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  indexRatePerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "health:index:" + middleware.GetRequestIP(c)
		},
	})

	redisRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  redisRatePerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "health:redis:" + middleware.GetRequestIP(c)
		},
	})

	mongoRL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  mongoRatePerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "health:mongo:" + middleware.GetRequestIP(c)
		},
	})

	s3RL = middleware.RateLimiter(middleware.RateLimiterConfig{
		Client: store.Client(),
		Limit:  s3RatePerMinute,
		Window: 1 * time.Minute,
		KeyGen: func(c *gin.Context) string {
			return "health:s3:" + middleware.GetRequestIP(c)
		},
	})

	return indexRL, redisRL, mongoRL, s3RL
}
