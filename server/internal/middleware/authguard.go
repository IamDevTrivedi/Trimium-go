package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"server/internal/crypto"
	"server/internal/response"
)

const ReqUserIDKey = "reqUserID"

const bearerPrefix = "Bearer "

type AuthGuardConfig struct {
	AccessTokenSecret string
}

// AuthGuard rejects requests without a valid access token and keeps the user id for the handlers that follow.
func AuthGuard(config AuthGuardConfig) gin.HandlerFunc {
	if config.AccessTokenSecret == "" {
		panic("middleware: AuthGuard requires an access token secret")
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

		c.Set(ReqUserIDKey, claims.Subject)
		c.Next()
	}
}

// GetRequestUserID returns the user id of the authenticated request. It is empty unless AuthGuard accepted the request.
func GetRequestUserID(c *gin.Context) string {
	return c.GetString(ReqUserIDKey)
}
