package workers

import (
	"bufio"
	"errors"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/hibiken/asynq"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/mailer"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/tasks"
)

// smtpSink is a minimal in-process SMTP server that accepts every message so
// the email worker can be exercised without any external mail infrastructure.
type smtpSink struct {
	mu       sync.Mutex
	commands []string
}

func (s *smtpSink) record(cmd string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.commands = append(s.commands, cmd)
}

func (s *smtpSink) hasCommand(prefix string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	want := strings.ToUpper(prefix)
	for _, c := range s.commands {
		if strings.HasPrefix(strings.ToUpper(c), want) {
			return true
		}
	}
	return false
}

func startSMTPSink(t *testing.T) (string, *smtpSink) {
	t.Helper()

	sink := &smtpSink{}
	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to start smtp sink: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		reader := bufio.NewReader(conn)
		_, _ = io.WriteString(conn, "220 smtp.test ESMTP\r\n")

		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			cmd := strings.TrimSpace(line)
			sink.record(cmd)

			upper := strings.ToUpper(cmd)
			switch {
			case strings.HasPrefix(upper, "EHLO"), strings.HasPrefix(upper, "HELO"):
				_, _ = io.WriteString(conn, "250-smtp.test\r\n250 OK\r\n")
			case strings.HasPrefix(upper, "MAIL"), strings.HasPrefix(upper, "RCPT"):
				_, _ = io.WriteString(conn, "250 OK\r\n")
			case strings.HasPrefix(upper, "DATA"):
				_, _ = io.WriteString(conn, "354 Go ahead\r\n")
				for {
					dataLine, err := reader.ReadString('\n')
					if err != nil {
						return
					}
					if strings.TrimSpace(dataLine) == "." {
						break
					}
				}
				_, _ = io.WriteString(conn, "250 OK\r\n")
			case strings.HasPrefix(upper, "QUIT"):
				_, _ = io.WriteString(conn, "221 Bye\r\n")
				return
			default:
				_, _ = io.WriteString(conn, "250 OK\r\n")
			}
		}
	}()

	return ln.Addr().String(), sink
}

func TestNewEmailWorker(t *testing.T) {
	w := NewEmailWorker("no-reply@trimium.test", nil)
	if w == nil {
		t.Fatal("expected NewEmailWorker to return a non-nil worker")
	}
}

func TestHandleEmailSend_MalformedPayload(t *testing.T) {
	w := NewEmailWorker("no-reply@trimium.test", nil)

	task := asynq.NewTask(tasks.TypeEmailSend, []byte(`{"to_email": nope`))
	err := w.HandleEmailSend(t.Context(), task)

	if err == nil {
		t.Fatal("expected error for malformed payload, got nil")
	}
	if !errors.Is(err, asynq.SkipRetry) {
		t.Errorf("expected error to wrap asynq.SkipRetry, got %v", err)
	}
	if !strings.Contains(err.Error(), "parse email task") {
		t.Errorf("expected parse error context, got %q", err.Error())
	}
}

func TestHandleEmailSend_InvalidRecipient(t *testing.T) {
	addr, _ := startSMTPSink(t)

	m, err := mailer.New(mailer.Options{Host: "127.0.0.1", Port: portOf(addr), TLS: mailer.TLSNone})
	if err != nil {
		t.Fatalf("failed to create mailer: %v", err)
	}
	t.Cleanup(func() { _ = m.Close() })

	w := NewEmailWorker("no-reply@trimium.test", m)

	payload := &tasks.EmailPayload{ToEmail: []string{"not-an-email"}, Subject: "Hello", HTMLBody: "<p/>"}
	task, err := tasks.NewEmailTask(payload)
	if err != nil {
		t.Fatalf("failed to build task: %v", err)
	}

	err = w.HandleEmailSend(t.Context(), task)
	if err == nil {
		t.Fatal("expected error for invalid recipient, got nil")
	}
	if !errors.Is(err, mailer.ErrInvalidRecipient) {
		t.Errorf("expected error to wrap mailer.ErrInvalidRecipient, got %v", err)
	}
	if !strings.Contains(err.Error(), "send email to") {
		t.Errorf("expected send error context, got %q", err.Error())
	}
}

func TestHandleEmailSend_Success(t *testing.T) {
	addr, sink := startSMTPSink(t)

	m, err := mailer.New(mailer.Options{Host: "127.0.0.1", Port: portOf(addr), TLS: mailer.TLSNone})
	if err != nil {
		t.Fatalf("failed to create mailer: %v", err)
	}
	t.Cleanup(func() { _ = m.Close() })

	w := NewEmailWorker("no-reply@trimium.test", m)

	payload := &tasks.EmailPayload{
		ToEmail:  []string{"user@example.com"},
		Subject:  "Your verification code",
		HTMLBody: "<p>Your code</p>",
	}
	task, err := tasks.NewEmailTask(payload)
	if err != nil {
		t.Fatalf("failed to build task: %v", err)
	}

	if err := w.HandleEmailSend(t.Context(), task); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if !sink.hasCommand("MAIL FROM:") {
		t.Error("expected the sink to receive a MAIL FROM command")
	}
	if !sink.hasCommand("RCPT TO:<user@example.com>") {
		t.Error("expected the sink to receive the recipient in RCPT TO")
	}
	if !sink.hasCommand("DATA") {
		t.Error("expected the sink to receive a DATA command")
	}
}

func portOf(addr string) int {
	_, portStr, _ := net.SplitHostPort(addr)
	port, _ := strconv.Atoi(portStr)
	return port
}
