package user

import "github.com/gin-gonic/gin"

func RegisterRoutes(router gin.IRouter, meRL, updateMeRL, authGuard gin.HandlerFunc, h Handler) {
	router.GET("/api/v1/user/me", meRL, authGuard, h.HandleGetProfile)
	router.PATCH("/api/v1/user/me", updateMeRL, authGuard, h.HandleUpdateProfile)
}
