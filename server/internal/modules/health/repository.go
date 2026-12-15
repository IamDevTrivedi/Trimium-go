package health

import "context"

// Pinger is the health-check operation required from a datastore client.
// database.Redis, database.Mongo, and database.S3 all satisfy it.
type Pinger interface {
	Ping(ctx context.Context) error
}

type Repository interface {
	PingRedis(ctx context.Context) error
	PingMongo(ctx context.Context) error
	PingS3(ctx context.Context) error
}

type repository struct {
	redis Pinger
	mongo Pinger
	s3    Pinger
}

func NewRepository(redis, mongo, s3 Pinger) Repository {
	return &repository{redis: redis, mongo: mongo, s3: s3}
}

func (r *repository) PingRedis(ctx context.Context) error {
	return r.redis.Ping(ctx)
}

func (r *repository) PingMongo(ctx context.Context) error {
	return r.mongo.Ping(ctx)
}

func (r *repository) PingS3(ctx context.Context) error {
	return r.s3.Ping(ctx)
}
