package crypto

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var ErrAccessTokenInvalid = errors.New("crypto: access token is invalid or expired")

// AccessTokenClaims are the claims carried by an access token.
type AccessTokenClaims struct {
	jwt.RegisteredClaims
	SessionID string `json:"sid"`
}

// NewAccessToken signs the user id and session id into an HS256 token that expires after ttl.
func NewAccessToken(userID, sessionID, secret string, ttl time.Duration) (string, error) {
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, AccessTokenClaims{
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		SessionID: sessionID,
	})

	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", fmt.Errorf("crypto: sign access token: %w", err)
	}

	return signed, nil
}

// VerifyAccessToken checks the signature and the expiry of an access token and returns its claims.
func VerifyAccessToken(token, secret string) (AccessTokenClaims, error) {
	claims := &AccessTokenClaims{}

	_, err := jwt.ParseWithClaims(token, claims, func(_ *jwt.Token) (any, error) {
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		return AccessTokenClaims{}, ErrAccessTokenInvalid
	}

	return *claims, nil
}
