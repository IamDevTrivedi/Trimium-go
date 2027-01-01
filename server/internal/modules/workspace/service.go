package workspace

import (
	"context"
	"errors"
	"time"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/pagination"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/queue"
)

type CreateWorkspaceInput struct {
	UserID      string
	Name        string
	Description string
}

type UpdateWorkspaceInput struct {
	UserID      string
	WorkspaceID string
	Name        string
	Description string
}

type GetWorkspacesInput struct {
	UserID string
	Page   int
	Limit  int
}

type DetailResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedBy   string `json:"created_by"`
	CreatedAt   int64  `json:"created_at"`
	UpdatedAt   int64  `json:"updated_at"`
}

// DetailWithRoleResponse is one workspace of the signed-in user with the role of the user in it.
type DetailWithRoleResponse struct {
	DetailResponse
	Role string `json:"role"`
}

type GetWorkspacesResponse struct {
	Workspaces []DetailWithRoleResponse `json:"workspaces"`
	Pagination pagination.Metadata      `json:"pagination"`
}

var ErrWorkspaceNotFound = errors.New("workspace: workspace not found")
var ErrNotWorkspaceAdmin = errors.New("workspace: user is not an admin of the workspace")

type Service interface {
	CreateWorkspace(ctx context.Context, input CreateWorkspaceInput) (*DetailResponse, error)
	UpdateWorkspace(ctx context.Context, input UpdateWorkspaceInput) (*DetailResponse, error)
	GetWorkspaces(ctx context.Context, input GetWorkspacesInput) (*GetWorkspacesResponse, error)
}

type service struct {
	repo  Repository
	queue queue.Queue
}

func NewService(repo Repository, queue queue.Queue) Service {
	return &service{
		repo:  repo,
		queue: queue,
	}
}

func (s *service) CreateWorkspace(ctx context.Context, input CreateWorkspaceInput) (*DetailResponse, error) {
	now := time.Now().UnixMilli()
	w := workspace{
		ID:          s.repo.NewWorkspaceID(),
		Name:        input.Name,
		Description: input.Description,
		CreatedBy:   input.UserID,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	err := s.repo.InTransaction(ctx, func(ctx context.Context) error {
		if err := s.repo.CreateWorkspace(ctx, w); err != nil {
			return err
		}

		if err := s.repo.CreateMember(ctx, workspaceMember{
			WorkspaceID: w.ID,
			UserID:      input.UserID,
			Role:        RoleAdmin,
			CreatedAt:   now,
			UpdatedAt:   now,
		}); err != nil {
			return err
		}

		return s.repo.CreateEvent(ctx, workspaceEvent{
			WorkspaceID: w.ID,
			Event:       eventWorkspaceCreated,
			ActorID:     input.UserID,
			CreatedAt:   now,
		})
	})
	if err != nil {
		return nil, err
	}

	return &DetailResponse{
		ID:          w.ID,
		Name:        w.Name,
		Description: w.Description,
		CreatedBy:   w.CreatedBy,
		CreatedAt:   w.CreatedAt,
		UpdatedAt:   w.UpdatedAt,
	}, nil
}

func (s *service) UpdateWorkspace(ctx context.Context, input UpdateWorkspaceInput) (*DetailResponse, error) {
	updatedAt := time.Now().UnixMilli()

	var before *workspace

	err := s.repo.InTransaction(ctx, func(ctx context.Context) error {
		member, err := s.repo.TouchMember(ctx, input.WorkspaceID, input.UserID)
		if err != nil {
			return err
		}
		if member == nil {
			return ErrWorkspaceNotFound
		}
		if member.Role != RoleAdmin {
			return ErrNotWorkspaceAdmin
		}

		before, err = s.repo.UpdateWorkspace(ctx, input.WorkspaceID, input.Name, input.Description, updatedAt)
		if err != nil {
			return err
		}
		if before == nil {
			return ErrWorkspaceNotFound
		}

		data := changedWorkspaceFields(before, input.Name, input.Description)
		if data == nil {
			return nil
		}

		return s.repo.CreateEvent(ctx, workspaceEvent{
			WorkspaceID: before.ID,
			Event:       eventWorkspaceUpdated,
			ActorID:     input.UserID,
			Data:        data,
			CreatedAt:   updatedAt,
		})
	})
	if err != nil {
		return nil, err
	}

	return &DetailResponse{
		ID:          before.ID,
		Name:        input.Name,
		Description: input.Description,
		CreatedBy:   before.CreatedBy,
		CreatedAt:   before.CreatedAt,
		UpdatedAt:   updatedAt,
	}, nil
}

func (s *service) GetWorkspaces(ctx context.Context, input GetWorkspacesInput) (*GetWorkspacesResponse, error) {
	total, err := s.repo.CountWorkspacesOfUser(ctx, input.UserID)
	if err != nil {
		return nil, err
	}

	rows, err := s.repo.ListWorkspacesOfUser(ctx, input.UserID, pagination.Offset(input.Page, input.Limit), input.Limit)
	if err != nil {
		return nil, err
	}

	workspaces := make([]DetailWithRoleResponse, 0, len(rows))
	for _, row := range rows {
		workspaces = append(workspaces, DetailWithRoleResponse{
			ID:          row.ID,
			Name:        row.Name,
			Description: row.Description,
			CreatedBy:   row.CreatedBy,
			CreatedAt:   row.CreatedAt,
			UpdatedAt:   row.UpdatedAt,
			Role:        row.Role,
		})
	}

	return &GetWorkspacesResponse{
		Workspaces: workspaces,
		Pagination: pagination.NewMetadata(input.Page, input.Limit, total),
	}, nil
}

// changedWorkspaceFields states the name and the description that an update changed, each as its value before and after. It returns nil when the update changes nothing.
func changedWorkspaceFields(before *workspace, name, description string) map[string]any {
	data := map[string]any{}

	if before.Name != name {
		data["name"] = map[string]any{"from": before.Name, "to": name}
	}
	if before.Description != description {
		data["description"] = map[string]any{"from": before.Description, "to": description}
	}

	if len(data) == 0 {
		return nil
	}

	return data
}
