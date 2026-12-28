package auth

import "github.com/gin-gonic/gin"

func RegisterRoutes(router gin.IRouter, rl RateLimiters, authGuard gin.HandlerFunc, h Handler) {
	router.POST("/api/v1/auth/signup/init", rl.SignUpInit, h.HandleSignUpInit)
	router.POST("/api/v1/auth/signup/verify", rl.SignUpVerify, h.HandleSignUpVerify)
	router.POST("/api/v1/auth/signup/create", rl.SignUpCreate, h.HandleCreateUser)
	router.GET("/api/v1/auth/signup/username-availability", rl.SignUpUsernameAvailability, h.HandleCheckUsernameAvailability)

	router.POST("/api/v1/auth/signin/common", rl.SignIn, h.HandleSignIn)
	router.POST("/api/v1/auth/signin/with-mfa", rl.SignInWithMFA, h.HandleSignInWithMFA)

	router.POST("/api/v1/auth/refresh", rl.Refresh, h.HandleRefresh)

	router.POST("/api/v1/auth/signout/me", rl.SignOutMe, authGuard, h.HandleSignOut)
	router.POST("/api/v1/auth/signout/session", rl.SignOutSession, authGuard, h.HandleSignOutSession)
	router.POST("/api/v1/auth/signout/others", rl.SignOutOthers, authGuard, h.HandleSignOutOthers)
	router.POST("/api/v1/auth/signout/email", rl.SignOutEmail, h.HandleSignOutEmail)

	router.GET("/api/v1/auth/sessions", rl.Sessions, authGuard, h.HandleGetSessions)

	router.POST("/api/v1/auth/mfa/init", rl.MFAInit, authGuard, h.HandleMFAInit)
	router.POST("/api/v1/auth/mfa/verify", rl.MFAVerify, authGuard, h.HandleMFAVerify)
	router.POST("/api/v1/auth/mfa/off", rl.MFAOff, authGuard, h.HandleMFAOff)
	router.POST("/api/v1/auth/mfa/forgot", rl.MFAForgot, h.HandleMFAForgot)
	router.GET("/api/v1/auth/mfa/state", rl.MFAState, authGuard, h.HandleMFAState)

	router.POST("/api/v1/auth/reset-password/init", rl.ResetPasswordInit, h.HandleResetPasswordInit)
	router.POST("/api/v1/auth/reset-password/verify", rl.ResetPasswordVerify, h.HandleResetPasswordVerify)
	router.POST("/api/v1/auth/reset-password/complete", rl.ResetPasswordComplete, h.HandleResetPasswordComplete)

	router.POST("/api/v1/auth/change-password", rl.ChangePassword, authGuard, h.HandleChangePassword)
}
