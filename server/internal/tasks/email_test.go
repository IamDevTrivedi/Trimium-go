package tasks

import (
	"testing"

	"github.com/hibiken/asynq"
)

func TestTypeEmailSend(t *testing.T) {
	if TypeEmailSend != "email:send" {
		t.Errorf("expected task type %q, got %q", "email:send", TypeEmailSend)
	}
}

func TestNewEmailTask(t *testing.T) {
	payload := &EmailPayload{
		ToEmail:  []string{"user@example.com", "other@example.com"},
		Subject:  "Welcome",
		HTMLBody: "<p>Hello</p>",
	}

	task, err := NewEmailTask(payload)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if task.Type() != TypeEmailSend {
		t.Errorf("expected task type %q, got %q", TypeEmailSend, task.Type())
	}

	got, err := ParseEmailPayload(task)
	if err != nil {
		t.Fatalf("expected nil error parsing created task, got %v", err)
	}
	if len(got.ToEmail) != 2 || got.ToEmail[0] != "user@example.com" || got.ToEmail[1] != "other@example.com" {
		t.Errorf("recipients did not round-trip: %v", got.ToEmail)
	}
	if got.Subject != payload.Subject {
		t.Errorf("expected subject %q, got %q", payload.Subject, got.Subject)
	}
	if got.HTMLBody != payload.HTMLBody {
		t.Errorf("expected HTML body %q, got %q", payload.HTMLBody, got.HTMLBody)
	}
}

func TestParseEmailPayload(t *testing.T) {
	tests := []struct {
		name    string
		payload *EmailPayload
	}{
		{
			name:    "single recipient",
			payload: &EmailPayload{ToEmail: []string{"user@example.com"}, Subject: "S", HTMLBody: "<b/>"},
		},
		{
			name:    "empty fields",
			payload: &EmailPayload{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task, err := NewEmailTask(tt.payload)
			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}

			got, err := ParseEmailPayload(task)
			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
			if len(got.ToEmail) != len(tt.payload.ToEmail) {
				t.Fatalf("expected %d recipients, got %d", len(tt.payload.ToEmail), len(got.ToEmail))
			}
			for i, want := range tt.payload.ToEmail {
				if got.ToEmail[i] != want {
					t.Errorf("recipient %d: expected %q, got %q", i, want, got.ToEmail[i])
				}
			}
			if got.Subject != tt.payload.Subject || got.HTMLBody != tt.payload.HTMLBody {
				t.Errorf("payload did not round-trip: got %+v, want %+v", got, tt.payload)
			}
		})
	}
}

func TestParseEmailPayload_InvalidPayload(t *testing.T) {
	task := asynq.NewTask(TypeEmailSend, []byte(`{"to_email": nope`))

	got, err := ParseEmailPayload(task)
	if err == nil {
		t.Fatal("expected error for malformed payload, got nil")
	}
	if got != nil {
		t.Errorf("expected nil payload on error, got %+v", got)
	}
}
