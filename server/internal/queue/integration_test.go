//go:build integration

package queue

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/hibiken/asynq"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/tasks"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/testutil"
)

func TestSendEmail_Integration(t *testing.T) {
	testutil.NewRedis(t)

	redisOpt := asynq.RedisClientOpt{
		Addr: fmt.Sprintf("%s:%d", testutil.RedisHost(), testutil.RedisPort()),
		DB:   0,
	}

	client := asynq.NewClient(redisOpt)
	t.Cleanup(func() { _ = client.Close() })

	inspector := asynq.NewInspector(redisOpt)
	t.Cleanup(func() { _ = inspector.Close() })

	q := New(client)
	want := tasks.EmailPayload{
		ToEmail:  []string{"queue-" + testutil.RandomHex(t, 4) + "@example.com"},
		Subject:  "Queue Integration " + testutil.RandomHex(t, 4),
		HTMLBody: "<p>Queued email</p>",
	}

	if err := q.SendEmail(t.Context(), want); err != nil {
		t.Fatalf("SendEmail failed: %v", err)
	}

	pending, err := inspector.ListPendingTasks("default")
	if err != nil {
		t.Fatalf("ListPendingTasks failed: %v", err)
	}
	if len(pending) != 1 {
		t.Fatalf("expected 1 pending task, got %d", len(pending))
	}

	info := pending[0]
	if info.Type != tasks.TypeEmailSend {
		t.Errorf("expected task type %q, got %q", tasks.TypeEmailSend, info.Type)
	}

	got, err := tasks.ParseEmailPayload(asynq.NewTask(info.Type, info.Payload))
	if err != nil {
		t.Fatalf("ParseEmailPayload failed: %v", err)
	}
	if !reflect.DeepEqual(*got, want) {
		t.Errorf("expected payload %+v, got %+v", want, *got)
	}
}
