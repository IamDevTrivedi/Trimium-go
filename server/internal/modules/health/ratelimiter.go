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

// RateLimiters holds one rate limiter per route of the module.
type RateLimiters struct {
	Index gin.HandlerFunc
	Redis gin.HandlerFunc
	Mongo gin.HandlerFunc
	S3    gin.HandlerFunc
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
		Index: perIP("health:index:", indexRatePerMinute),
		Redis: perIP("health:redis:", redisRatePerMinute),
		Mongo: perIP("health:mongo:", mongoRatePerMinute),
		S3:    perIP("health:s3:", s3RatePerMinute),
	}
}
