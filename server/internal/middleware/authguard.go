package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/crypto"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/logger"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/response"
)

const ReqUserIDKey = "reqUserID"
const ReqSessionIDKey = "reqSessionID"

const bearerPrefix = "Bearer "

const revokedSessionKeyPrefix = "session:revoked:"

// RevokedSessionKey is the Redis key that stands for a revoked session. It lives as long as an access token of that session can.
func RevokedSessionKey(sessionID string) string {
	return revokedSessionKeyPrefix + sessionID
}

type AuthGuardConfig struct {
	AccessTokenSecret string
	Client            redis.UniversalClient
}

// AuthGuard rejects requests without a valid access token of a session that is not revoked, and keeps the user id and session id for the handlers that follow.
func AuthGuard(config AuthGuardConfig) gin.HandlerFunc {
	if config.AccessTokenSecret == "" {
		panic("middleware: AuthGuard requires an access token secret")
	}
	if config.Client == nil {
		panic("middleware: AuthGuard requires a Redis client")
	}

	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, bearerPrefix) || len(header) == len(bearerPrefix) {
			c.Abort()
			response.Error(c, http.StatusUnauthorized, "Access token is missing")
			return
		}

		claims, err := crypto.VerifyAccessToken(strings.TrimPrefix(header, bearerPrefix), config.AccessTokenSecret)
		if err != nil {
			c.Abort()
			response.Error(c, http.StatusUnauthorized, "Access token is invalid or expired")
			return
		}

		blocked, err := config.Client.Exists(c.Request.Context(), RevokedSessionKey(claims.SessionID)).Result()
		if err != nil {
			logger.Get().Error("auth guard: redis unavailable", "error", err)
			c.Abort()
			response.Error(c, http.StatusInternalServerError, "Failed to authenticate the request")
			return
		}
		if blocked > 0 {
			c.Abort()
			response.Error(c, http.StatusUnauthorized, "Access token is invalid or expired")
			return
		}

		c.Set(ReqUserIDKey, claims.Subject)
		c.Set(ReqSessionIDKey, claims.SessionID)
		c.Next()
	}
}

// GetRequestUserID returns the user id of the authenticated request. It is empty unless AuthGuard accepted the request.
func GetRequestUserID(c *gin.Context) string {
	return c.GetString(ReqUserIDKey)
}

// GetRequestSessionID returns the session id of the authenticated request. It is empty unless AuthGuard accepted the request.
func GetRequestSessionID(c *gin.Context) string {
	return c.GetString(ReqSessionIDKey)
}
