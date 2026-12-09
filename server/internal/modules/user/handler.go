package user

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"server/internal/middleware"
	"server/internal/response"
)

type Handler interface {
	HandleGetProfile(c *gin.Context)
}

type handler struct {
	service Service
}

func NewHandler(s Service) Handler {
	return &handler{service: s}
}

func (h *handler) HandleGetProfile(c *gin.Context) {
	data, err := h.service.GetProfile(c.Request.Context(), GetProfileInput{
		UserID: middleware.GetRequestUserID(c),
	})
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			response.Error(c, http.StatusUnauthorized, "User not found")
			return
		}

		response.Error(c, http.StatusInternalServerError, "Failed to fetch profile")
		return
	}

	response.Success(c, "User profile fetched successfully", data)
}
