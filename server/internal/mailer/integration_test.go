//go:build integration

package mailer

import (
	"strings"
	"testing"
	"time"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/testutil"
)

func TestSend_Integration(t *testing.T) {
	mailpit := testutil.NewMailpitClient()
	mailpit.Clear(t)

	client, err := New(Options{
		Host: testutil.SMTPHost(),
		Port: testutil.SMTPPort(),
		TLS:  TLSNone,
	})
	if err != nil {
		t.Fatalf("mailer.New failed: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })

	recipient := "mailer-" + testutil.RandomHex(t, 4) + "@example.com"
	subject := "Trimium Mailer Integration " + testutil.RandomHex(t, 4)
	htmlBody := "<h1>Hello</h1><p>Integration test body</p>"

	if err := client.Send(t.Context(), "no-reply@trimium.test", []string{recipient}, subject, htmlBody); err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	msg := mailpit.WaitForMessage(t, recipient, subject, 5*time.Second)
	if msg.Subject != subject {
		t.Errorf("expected subject %q, got %q", subject, msg.Subject)
	}
	if !strings.Contains(msg.HTML, "Integration test body") {
		t.Errorf("expected HTML body to contain test text, got %q", msg.HTML)
	}
	if len(msg.To) != 1 || !strings.EqualFold(msg.To[0], recipient) {
		t.Errorf("expected To=[%q], got %v", recipient, msg.To)
	}
}
