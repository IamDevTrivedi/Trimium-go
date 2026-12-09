package auth

import "github.com/gin-gonic/gin"

func RegisterRoutes(router gin.IRouter, signUpInitRL, signUpVerifyRL, signUpCreateRL, signUpUsernameAvailabilityRL, signInRL, refreshRL, mfaInitRL, mfaVerifyRL, resetPasswordInitRL, resetPasswordVerifyRL, resetPasswordCompleteRL, authGuard gin.HandlerFunc, h Handler) {
	router.POST("/api/v1/auth/signup/init", signUpInitRL, h.HandleSignUpInit)
	router.POST("/api/v1/auth/signup/verify", signUpVerifyRL, h.HandleSignUpVerify)
	router.POST("/api/v1/auth/signup/create", signUpCreateRL, h.HandleCreateUser)
	router.GET("/api/v1/auth/signup/username-availability", signUpUsernameAvailabilityRL, h.HandleCheckUsernameAvailability)
	router.POST("/api/v1/auth/signin", signInRL, h.HandleSignIn)
	router.POST("/api/v1/auth/refresh", refreshRL, h.HandleRefresh)
	router.POST("/api/v1/auth/mfa/init", mfaInitRL, authGuard, h.HandleMFAInit)
	router.POST("/api/v1/auth/mfa/verify", mfaVerifyRL, authGuard, h.HandleMFAVerify)
	router.POST("/api/v1/auth/reset-password/init", resetPasswordInitRL, h.HandleResetPasswordInit)
	router.POST("/api/v1/auth/reset-password/verify", resetPasswordVerifyRL, h.HandleResetPasswordVerify)
	router.POST("/api/v1/auth/reset-password/complete", resetPasswordCompleteRL, h.HandleResetPasswordComplete)
}
