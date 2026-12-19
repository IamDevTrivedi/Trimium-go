package tasks

import (
	"testing"

	"github.com/hibiken/asynq"
)

func FuzzParseEmailPayload(f *testing.F) {
	f.Add([]byte(``))
	f.Add([]byte(`{}`))
	f.Add([]byte(`null`))
	f.Add([]byte(`{"ToEmail":["a@example.com"],"Subject":"Hi","HTMLBody":"<p>Hello</p>"}`))
	f.Add([]byte(`{"to_email": nope`))
	f.Add([]byte(`{"ToEmail":123}`))
	f.Add([]byte(`{"ToEmail":[null,"b@example.com"],"Subject":"\u0000"}`))
	f.Add([]byte(`[[[[[]]]]]`))

	f.Fuzz(func(t *testing.T, raw []byte) {
		task := asynq.NewTask(TypeEmailSend, raw)
		payload, err := ParseEmailPayload(task)
		if err != nil && payload != nil {
			t.Errorf("expected nil payload on error %v, got %+v", err, payload)
		}
		if err == nil && payload == nil {
			t.Error("expected non-nil payload when err is nil")
		}
	})
}
