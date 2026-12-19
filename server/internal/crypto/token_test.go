package crypto

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestNewToken(t *testing.T) {
	tests := []struct {
		name       string
		byteLength int
	}{
		{name: "zero", byteLength: 0},
		{name: "one", byteLength: 1},
		{name: "sixteen", byteLength: 16},
		{name: "thirty two", byteLength: 32},
		{name: "sixty four", byteLength: 64},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := NewToken(tt.byteLength)
			if err != nil {
				t.Fatalf("NewToken(%d) failed: %v", tt.byteLength, err)
			}
			if tt.byteLength == 0 {
				if token != "" {
					t.Errorf("expected empty token, got %q", token)
				}
				return
			}
			if strings.ContainsAny(token, "=+/") {
				t.Errorf("token %q must use unpadded URL-safe base64 alphabet", token)
			}

			decoded, err := base64.RawURLEncoding.Strict().DecodeString(token)
			if err != nil {
				t.Fatalf("token %q is not valid raw URL base64: %v", token, err)
			}
			if len(decoded) != tt.byteLength {
				t.Errorf("expected %d decoded bytes, got %d", tt.byteLength, len(decoded))
			}
		})
	}

	t.Run("two tokens differ", func(t *testing.T) {
		first, err := NewToken(32)
		if err != nil {
			t.Fatalf("first NewToken failed: %v", err)
		}
		second, err := NewToken(32)
		if err != nil {
			t.Fatalf("second NewToken failed: %v", err)
		}
		if first == second {
			t.Errorf("expected two tokens to differ, both were %q", first)
		}
	})
}
