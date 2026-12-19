package user

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/middleware"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/request"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/response"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/validation"
)

type Handler interface {
	HandleGetProfile(c *gin.Context)
	HandleUpdateProfile(c *gin.Context)
}

type updateProfileRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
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

func (h *handler) HandleUpdateProfile(c *gin.Context) {
	var req updateProfileRequest
	if !request.BindJSON(c, &req) {
		return
	}

	if msg := validateUpdateProfile(req); msg != "" {
		response.Error(c, http.StatusBadRequest, msg)
		return
	}

	data, err := h.service.UpdateProfile(c.Request.Context(), UpdateProfileInput{
		UserID:    middleware.GetRequestUserID(c),
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Username:  req.Username,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrUsernameTaken):
			response.Error(c, http.StatusConflict, "Username is already taken")
		case errors.Is(err, ErrUserNotFound):
			response.Error(c, http.StatusUnauthorized, "User not found")
		default:
			response.Error(c, http.StatusInternalServerError, "Failed to update profile")
		}
		return
	}

	response.Success(c, "Profile updated successfully", data)
}

// validateUpdateProfile returns the message of the first broken rule, or an empty string when the profile is valid.
func validateUpdateProfile(req updateProfileRequest) string {
	if !validation.IsValidName(req.FirstName) {
		return validation.FirstNameValidationMessage()
	}
	if !validation.IsValidName(req.LastName) {
		return validation.LastNameValidationMessage()
	}
	if !validation.IsValidUsername(req.Username) {
		return validation.UsernameValidationMessage()
	}

	return ""
}
