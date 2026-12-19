package root

import "github.com/IamDevTrivedi/Trimium-go/server/internal/database"

type Repository interface{}

type repository struct {
	redis *database.Redis
	mongo *database.Mongo
	s3    *database.S3
}

func NewRepository(redis *database.Redis, mongo *database.Mongo, s3 *database.S3) Repository {
	return &repository{
		redis: redis,
		mongo: mongo,
		s3:    s3,
	}
}
