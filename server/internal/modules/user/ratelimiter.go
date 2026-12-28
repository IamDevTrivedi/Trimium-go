package user

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/database"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/middleware"
)

const meRateLimitPerMinute = 60
const updateMeRateLimitPerMinute = 10
const createProfilePhotoUploadURLRateLimitPerMinute = 10
const confirmProfilePhotoRateLimitPerMinute = 10

// RateLimiters holds one rate limiter per route of the module.
type RateLimiters struct {
	Me                          gin.HandlerFunc
	UpdateMe                    gin.HandlerFunc
	CreateProfilePhotoUploadURL gin.HandlerFunc
	ConfirmProfilePhoto         gin.HandlerFunc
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
		Me:                          perIP("user:me:", meRateLimitPerMinute),
		UpdateMe:                    perIP("user:me:update:", updateMeRateLimitPerMinute),
		CreateProfilePhotoUploadURL: perIP("user:profile-photo:upload-url:", createProfilePhotoUploadURLRateLimitPerMinute),
		ConfirmProfilePhoto:         perIP("user:profile-photo:confirm:", confirmProfilePhotoRateLimitPerMinute),
	}
}
