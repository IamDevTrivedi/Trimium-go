package health

import (
	"context"
	"time"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/queue"
)

const pingTimeout = 2 * time.Second

type StatusResponse struct {
	Status string `json:"status"`
}

type Service interface {
	GetAppStatus(ctx context.Context) (*StatusResponse, error)
	GetRedisStatus(ctx context.Context) (*StatusResponse, error)
	GetMongoStatus(ctx context.Context) (*StatusResponse, error)
	GetS3Status(ctx context.Context) (*StatusResponse, error)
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

func (s *service) GetAppStatus(_ context.Context) (*StatusResponse, error) {
	return &StatusResponse{Status: "ok"}, nil
}

func (s *service) GetRedisStatus(ctx context.Context) (*StatusResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()

	if err := s.repo.PingRedis(ctx); err != nil {
		return nil, err
	}
	return &StatusResponse{Status: "ok"}, nil
}

func (s *service) GetMongoStatus(ctx context.Context) (*StatusResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()

	if err := s.repo.PingMongo(ctx); err != nil {
		return nil, err
	}
	return &StatusResponse{Status: "ok"}, nil
}

func (s *service) GetS3Status(ctx context.Context) (*StatusResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()

	if err := s.repo.PingS3(ctx); err != nil {
		return nil, err
	}
	return &StatusResponse{Status: "ok"}, nil
}
