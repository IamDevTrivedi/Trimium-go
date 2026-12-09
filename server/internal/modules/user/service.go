package user

import (
	"context"
	"errors"
	"fmt"
)

type GetProfileInput struct {
	UserID string
}

type ProfileResponse struct {
	ID        string `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Username  string `json:"username"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

var ErrUserNotFound = errors.New("user: user not found")

type Service interface {
	GetProfile(ctx context.Context, input GetProfileInput) (*ProfileResponse, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetProfile(ctx context.Context, input GetProfileInput) (*ProfileResponse, error) {
	existing, err := s.repo.GetUserByID(ctx, input.UserID)
	if err != nil {
		return nil, fmt.Errorf("user: get user by id: %w", err)
	}
	if existing == nil {
		return nil, ErrUserNotFound
	}

	return &ProfileResponse{
		ID:        existing.ID,
		FirstName: existing.FirstName,
		LastName:  existing.LastName,
		Email:     existing.Email,
		Username:  existing.Username,
		CreatedAt: existing.CreatedAt,
		UpdatedAt: existing.UpdatedAt,
	}, nil
}
