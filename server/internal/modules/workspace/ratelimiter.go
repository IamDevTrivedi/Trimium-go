package workspace

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/database"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/middleware"
)

const (
	createRateLimitPerMinute = 10
	updateRateLimitPerMinute = 10
	listRateLimitPerMinute   = 60
)

// RateLimiters holds one rate limiter per route of the module.
type RateLimiters struct {
	Create gin.HandlerFunc
	Update gin.HandlerFunc
	List   gin.HandlerFunc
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
		Create: perIP("workspace:create:", createRateLimitPerMinute),
		Update: perIP("workspace:update:", updateRateLimitPerMinute),
		List:   perIP("workspace:list:", listRateLimitPerMinute),
	}
}
