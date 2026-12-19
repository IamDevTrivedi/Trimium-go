package queue

import (
	"strings"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/hibiken/asynq"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/tasks"
)

func TestNew(t *testing.T) {
	mr := miniredis.RunT(t)
	client := asynq.NewClient(asynq.RedisClientOpt{Addr: mr.Addr()})
	t.Cleanup(func() { _ = client.Close() })

	q := New(client)
	if q == nil {
		t.Fatal("expected New to return a non-nil queue")
	}
}

func TestQueue_SendEmail(t *testing.T) {
	mr := miniredis.RunT(t)
	opt := asynq.RedisClientOpt{Addr: mr.Addr()}

	client := asynq.NewClient(opt)
	t.Cleanup(func() { _ = client.Close() })

	q := New(client)

	payload := tasks.EmailPayload{
		ToEmail:  []string{"user@example.com"},
		Subject:  "Welcome to Trimium",
		HTMLBody: "<p>Hello</p>",
	}

	if err := q.SendEmail(t.Context(), payload); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	inspector := asynq.NewInspector(opt)
	t.Cleanup(func() { _ = inspector.Close() })

	infos, err := inspector.ListPendingTasks("default")
	if err != nil {
		t.Fatalf("expected to list enqueued tasks, got %v", err)
	}
	if len(infos) != 1 {
		t.Fatalf("expected exactly 1 enqueued task, got %d", len(infos))
	}
	if infos[0].Type != tasks.TypeEmailSend {
		t.Errorf("expected task type %q, got %q", tasks.TypeEmailSend, infos[0].Type)
	}

	got, err := tasks.ParseEmailPayload(asynq.NewTask(infos[0].Type, infos[0].Payload))
	if err != nil {
		t.Fatalf("expected enqueued payload to parse, got %v", err)
	}
	if len(got.ToEmail) != 1 || got.ToEmail[0] != payload.ToEmail[0] {
		t.Errorf("expected recipients %v, got %v", payload.ToEmail, got.ToEmail)
	}
	if got.Subject != payload.Subject || got.HTMLBody != payload.HTMLBody {
		t.Errorf("payload did not round-trip: got %+v, want %+v", got, payload)
	}
}

func TestQueue_SendEmail_EnqueueFailure(t *testing.T) {
	mr := miniredis.RunT(t)
	client := asynq.NewClient(asynq.RedisClientOpt{Addr: mr.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	mr.Close() // pull the in-memory server out from under the client

	q := New(client)
	err := q.SendEmail(t.Context(), tasks.EmailPayload{
		ToEmail: []string{"user@example.com"},
		Subject: "Hello",
	})
	if err == nil {
		t.Fatal("expected enqueue error against closed redis, got nil")
	}
	if !strings.Contains(err.Error(), "queue: enqueue email task") {
		t.Errorf("expected wrapped enqueue error, got %q", err.Error())
	}
}
