package workspace

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/middleware"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/pagination"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/request"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/response"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/validation"
)

type Handler interface {
	HandleCreateWorkspace(c *gin.Context)
	HandleUpdateWorkspace(c *gin.Context)
	HandleGetWorkspaces(c *gin.Context)
}

type createWorkspaceRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type updateWorkspaceRequest struct {
	WorkspaceID string `json:"workspace_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type handler struct {
	service Service
}

func NewHandler(s Service) Handler {
	return &handler{service: s}
}

func (h *handler) HandleCreateWorkspace(c *gin.Context) {
	var req createWorkspaceRequest
	if !request.BindJSON(c, &req) {
		return
	}

	if msg := validateWorkspaceText(req.Name, req.Description); msg != "" {
		response.Error(c, http.StatusBadRequest, msg)
		return
	}

	data, err := h.service.CreateWorkspace(c.Request.Context(), CreateWorkspaceInput{
		UserID:      middleware.GetRequestUserID(c),
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to create workspace")
		return
	}

	response.Created(c, "Workspace created successfully", data)
}

func (h *handler) HandleUpdateWorkspace(c *gin.Context) {
	var req updateWorkspaceRequest
	if !request.BindJSON(c, &req) {
		return
	}

	if msg := validateUpdateWorkspace(req); msg != "" {
		response.Error(c, http.StatusBadRequest, msg)
		return
	}

	data, err := h.service.UpdateWorkspace(c.Request.Context(), UpdateWorkspaceInput{
		UserID:      middleware.GetRequestUserID(c),
		WorkspaceID: req.WorkspaceID,
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrWorkspaceNotFound):
			response.Error(c, http.StatusNotFound, "Workspace not found")
		case errors.Is(err, ErrNotWorkspaceAdmin):
			response.Error(c, http.StatusForbidden, "Only workspace admins can update the workspace")
		default:
			response.Error(c, http.StatusInternalServerError, "Failed to update workspace")
		}
		return
	}

	response.Success(c, "Workspace updated successfully", data)
}

func (h *handler) HandleGetWorkspaces(c *gin.Context) {
	page, limit, msg := pagination.FromQuery(c)
	if msg != "" {
		response.Error(c, http.StatusBadRequest, msg)
		return
	}

	data, err := h.service.GetWorkspaces(c.Request.Context(), GetWorkspacesInput{
		UserID: middleware.GetRequestUserID(c),
		Page:   page,
		Limit:  limit,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to fetch workspaces")
		return
	}

	response.Success(c, "Workspaces fetched successfully", data)
}

// validateUpdateWorkspace returns the message of the first broken rule, or an empty string when the request is valid.
func validateUpdateWorkspace(req updateWorkspaceRequest) string {
	if !validation.IsValidWorkspaceID(req.WorkspaceID) {
		return validation.WorkspaceIDValidationMessage()
	}

	return validateWorkspaceText(req.Name, req.Description)
}

// validateWorkspaceText returns the message of the first broken rule of a workspace name and description, or an empty string when both follow their rules.
func validateWorkspaceText(name, description string) string {
	if !validation.IsValidWorkspaceName(name) {
		return validation.WorkspaceNameValidationMessage()
	}
	if !validation.IsValidWorkspaceDescription(description) {
		return validation.WorkspaceDescriptionValidationMessage()
	}

	return ""
}
