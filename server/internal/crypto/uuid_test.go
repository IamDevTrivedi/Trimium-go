package crypto

import (
	"testing"

	"github.com/google/uuid"
)

func TestNewUUID(t *testing.T) {
	id, err := NewUUID()
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	parsed, err := uuid.Parse(id)
	if err != nil {
		t.Fatalf("expected generated id to parse as a UUID, got %q: %v", id, err)
	}
	if parsed.Version() != 7 {
		t.Errorf("expected UUID version 7, got %d", parsed.Version())
	}
	if id != parsed.String() {
		t.Errorf("expected canonical string form, got %q", id)
	}
}

func TestNewUUID_Unique(t *testing.T) {
	first, err := NewUUID()
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	second, err := NewUUID()
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if first == second {
		t.Error("expected two generated UUIDs to differ")
	}
}
