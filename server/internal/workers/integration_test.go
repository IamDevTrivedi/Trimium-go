//go:build integration

package workers

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/hibiken/asynq"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/mailer"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/queue"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/tasks"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/testutil"
)

func TestEmailWorker_Integration(t *testing.T) {
	testutil.NewRedis(t)
	mailpit := testutil.NewMailpitClient()
	mailpit.Clear(t)

	mailClient, err := mailer.New(mailer.Options{
		Host: testutil.SMTPHost(),
		Port: testutil.SMTPPort(),
		TLS:  mailer.TLSNone,
	})
	if err != nil {
		t.Fatalf("mailer.New failed: %v", err)
	}
	t.Cleanup(func() { _ = mailClient.Close() })

	redisOpt := asynq.RedisClientOpt{
		Addr: fmt.Sprintf("%s:%d", testutil.RedisHost(), testutil.RedisPort()),
		DB:   0,
	}

	asynqClient := asynq.NewClient(redisOpt)
	t.Cleanup(func() { _ = asynqClient.Close() })

	srv := asynq.NewServer(redisOpt, asynq.Config{Concurrency: 2})
	mux := asynq.NewServeMux()
	mux.HandleFunc(tasks.TypeEmailSend, NewEmailWorker("no-reply@trimium.test", mailClient).HandleEmailSend)

	if err := srv.Start(mux); err != nil {
		t.Fatalf("asynq server Start failed: %v", err)
	}
	t.Cleanup(srv.Shutdown)

	recipient := "worker-" + testutil.RandomHex(t, 4) + "@example.com"
	subject := "Worker Integration " + testutil.RandomHex(t, 4)
	htmlBody := "<p>Delivered by real email worker</p>"

	if err := queue.New(asynqClient).SendEmail(t.Context(), tasks.EmailPayload{
		ToEmail:  []string{recipient},
		Subject:  subject,
		HTMLBody: htmlBody,
	}); err != nil {
		t.Fatalf("SendEmail failed: %v", err)
	}

	msg := mailpit.WaitForMessage(t, recipient, subject, 10*time.Second)
	if msg.Subject != subject {
		t.Errorf("expected subject %q, got %q", subject, msg.Subject)
	}
	if !strings.Contains(msg.HTML, "Delivered by real email worker") {
		t.Errorf("expected HTML body to contain delivered text, got %q", msg.HTML)
	}
}
