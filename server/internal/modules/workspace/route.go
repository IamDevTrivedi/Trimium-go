package workspace

import "github.com/gin-gonic/gin"

func RegisterRoutes(router gin.IRouter, rl RateLimiters, authGuard gin.HandlerFunc, h Handler) {
	router.POST("/api/v1/workspaces", rl.Create, authGuard, h.HandleCreateWorkspace)
	router.PATCH("/api/v1/workspaces", rl.Update, authGuard, h.HandleUpdateWorkspace)
	router.GET("/api/v1/workspaces", rl.List, authGuard, h.HandleGetWorkspaces)
}
