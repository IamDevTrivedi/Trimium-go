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
	HandleCreateProfilePhotoUploadURL(c *gin.Context)
	HandleConfirmProfilePhoto(c *gin.Context)
}

type updateProfileRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
}

type createProfilePhotoUploadURLRequest struct {
	ContentType string `json:"content_type"`
}

type confirmProfilePhotoRequest struct {
	UploadID string `json:"upload_id"`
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

func (h *handler) HandleCreateProfilePhotoUploadURL(c *gin.Context) {
	var req createProfilePhotoUploadURLRequest
	if !request.BindJSON(c, &req) {
		return
	}

	if msg := validateCreateProfilePhotoUploadURL(req); msg != "" {
		response.Error(c, http.StatusBadRequest, msg)
		return
	}

	data, err := h.service.CreateProfilePhotoUploadURL(c.Request.Context(), CreateProfilePhotoUploadURLInput{
		UserID:      middleware.GetRequestUserID(c),
		ContentType: req.ContentType,
	})
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			response.Error(c, http.StatusUnauthorized, "User not found")
			return
		}

		response.Error(c, http.StatusInternalServerError, "Failed to create profile photo upload URL")
		return
	}

	response.Success(c, "Profile photo upload URL created successfully", data)
}

func (h *handler) HandleConfirmProfilePhoto(c *gin.Context) {
	var req confirmProfilePhotoRequest
	if !request.BindJSON(c, &req) {
		return
	}

	if msg := validateConfirmProfilePhoto(req); msg != "" {
		response.Error(c, http.StatusBadRequest, msg)
		return
	}

	data, err := h.service.ConfirmProfilePhoto(c.Request.Context(), ConfirmProfilePhotoInput{
		UserID:   middleware.GetRequestUserID(c),
		UploadID: req.UploadID,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrUploadNotFound):
			response.Error(c, http.StatusBadRequest, "Upload not found")
		case errors.Is(err, ErrUploadNotPending):
			response.Error(c, http.StatusConflict, "Upload is not pending")
		case errors.Is(err, ErrInvalidProfilePhotoSize):
			response.Error(c, http.StatusBadRequest, validation.ProfilePhotoSizeValidationMessage())
		case errors.Is(err, ErrInvalidProfilePhotoImage):
			response.Error(c, http.StatusBadRequest, validation.ProfilePhotoImageValidationMessage())
		case errors.Is(err, ErrInvalidProfilePhotoDimensions):
			response.Error(c, http.StatusBadRequest, validation.ProfilePhotoDimensionsValidationMessage())
		case errors.Is(err, ErrUserNotFound):
			response.Error(c, http.StatusUnauthorized, "User not found")
		default:
			response.Error(c, http.StatusInternalServerError, "Failed to confirm profile photo")
		}
		return
	}

	response.Success(c, "Profile photo confirmed successfully", data)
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

// validateCreateProfilePhotoUploadURL returns the message of the first broken rule, or an empty string when the request is valid.
func validateCreateProfilePhotoUploadURL(req createProfilePhotoUploadURLRequest) string {
	if !validation.IsValidProfilePhotoContentType(req.ContentType) {
		return validation.ProfilePhotoContentTypeValidationMessage()
	}

	return ""
}

// validateConfirmProfilePhoto returns the message of the first broken rule, or an empty string when the request is valid.
func validateConfirmProfilePhoto(req confirmProfilePhotoRequest) string {
	if !validation.IsValidUploadID(req.UploadID) {
		return validation.UploadIDValidationMessage()
	}

	return ""
}
