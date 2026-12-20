//go:build integration

package template

import (
	"fmt"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/queue"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/testutil"
)

func TestRegister_Integration(t *testing.T) {
	redisStore := testutil.NewRedis(t)
	mongoStore := testutil.NewMongo(t)
	s3Store := testutil.NewS3(t)

	asynqClient := asynq.NewClient(asynq.RedisClientOpt{
		Addr: fmt.Sprintf("%s:%d", testutil.RedisHost(), testutil.RedisPort()),
		DB:   0,
	})
	t.Cleanup(func() { _ = asynqClient.Close() })

	router := gin.New()
	Register(router, redisStore, mongoStore, s3Store, queue.New(asynqClient))

	if got := len(router.Routes()); got != 0 {
		t.Errorf("expected 0 registered routes for template scaffold, got %d: %+v", got, router.Routes())
	}
}
