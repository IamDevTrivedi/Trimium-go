package auth

import "github.com/gin-gonic/gin"

func RegisterRoutes(router gin.IRouter, signUpInitRL, signUpVerifyRL, signUpCreateRL, signUpUsernameAvailabilityRL, signInRL, signInWithMFARL, refreshRL, signOutMeRL, signOutSessionRL, signOutEmailRL, signOutOthersRL, sessionsRL, changePasswordRL, mfaInitRL, mfaVerifyRL, mfaOffRL, mfaForgotRL, mfaStateRL, resetPasswordInitRL, resetPasswordVerifyRL, resetPasswordCompleteRL, authGuard gin.HandlerFunc, h Handler) {
	router.POST("/api/v1/auth/signup/init", signUpInitRL, h.HandleSignUpInit)
	router.POST("/api/v1/auth/signup/verify", signUpVerifyRL, h.HandleSignUpVerify)
	router.POST("/api/v1/auth/signup/create", signUpCreateRL, h.HandleCreateUser)
	router.GET("/api/v1/auth/signup/username-availability", signUpUsernameAvailabilityRL, h.HandleCheckUsernameAvailability)

	router.POST("/api/v1/auth/signin/common", signInRL, h.HandleSignIn)
	router.POST("/api/v1/auth/signin/with-mfa", signInWithMFARL, h.HandleSignInWithMFA)

	router.POST("/api/v1/auth/refresh", refreshRL, h.HandleRefresh)

	router.POST("/api/v1/auth/signout/me", signOutMeRL, authGuard, h.HandleSignOut)
	router.POST("/api/v1/auth/signout/session", signOutSessionRL, authGuard, h.HandleSignOutSession)
	router.POST("/api/v1/auth/signout/others", signOutOthersRL, authGuard, h.HandleSignOutOthers)
	router.POST("/api/v1/auth/signout/email", signOutEmailRL, h.HandleSignOutEmail)

	router.GET("/api/v1/auth/sessions", sessionsRL, authGuard, h.HandleGetSessions)

	router.POST("/api/v1/auth/mfa/init", mfaInitRL, authGuard, h.HandleMFAInit)
	router.POST("/api/v1/auth/mfa/verify", mfaVerifyRL, authGuard, h.HandleMFAVerify)
	router.POST("/api/v1/auth/mfa/off", mfaOffRL, authGuard, h.HandleMFAOff)
	router.POST("/api/v1/auth/mfa/forgot", mfaForgotRL, h.HandleMFAForgot)
	router.GET("/api/v1/auth/mfa/state", mfaStateRL, authGuard, h.HandleMFAState)

	router.POST("/api/v1/auth/reset-password/init", resetPasswordInitRL, h.HandleResetPasswordInit)
	router.POST("/api/v1/auth/reset-password/verify", resetPasswordVerifyRL, h.HandleResetPasswordVerify)
	router.POST("/api/v1/auth/reset-password/complete", resetPasswordCompleteRL, h.HandleResetPasswordComplete)

	router.POST("/api/v1/auth/change-password", changePasswordRL, authGuard, h.HandleChangePassword)
}
