package user

import "github.com/gin-gonic/gin"

func RegisterRoutes(router gin.IRouter, rl RateLimiters, authGuard gin.HandlerFunc, h Handler) {
	router.GET("/api/v1/user/me", rl.Me, authGuard, h.HandleGetProfile)
	router.PATCH("/api/v1/user/me", rl.UpdateMe, authGuard, h.HandleUpdateProfile)
	router.POST("/api/v1/user/profile-photo/upload-url", rl.CreateProfilePhotoUploadURL, authGuard, h.HandleCreateProfilePhotoUploadURL)
	router.POST("/api/v1/user/profile-photo/confirm", rl.ConfirmProfilePhoto, authGuard, h.HandleConfirmProfilePhoto)
}
