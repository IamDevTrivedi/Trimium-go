package crypto

import (
	"strings"
	"testing"
)

func TestNewRecoveryCode(t *testing.T) {
	tests := []struct {
		name   string
		length int
	}{
		{name: "zero", length: 0},
		{name: "one", length: 1},
		{name: "ten", length: 10},
		{name: "hundred", length: 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, err := NewRecoveryCode(tt.length)
			if err != nil {
				t.Fatalf("NewRecoveryCode(%d) failed: %v", tt.length, err)
			}
			if len(code) != tt.length {
				t.Fatalf("expected length %d, got %d (%q)", tt.length, len(code), code)
			}
			if tt.length == 0 {
				if code != "" {
					t.Errorf("expected empty string, got %q", code)
				}
				return
			}
			for i := range len(code) {
				ch := code[i]
				if !strings.ContainsRune(recoveryCodeCharset, rune(ch)) {
					t.Errorf("code %q contains disallowed character %q", code, ch)
				}
				if strings.ContainsRune("0O1IL", rune(ch)) {
					t.Errorf("code %q contains ambiguous character %q", code, ch)
				}
			}
		})
	}

	t.Run("long code covers full charset", func(t *testing.T) {
		code, err := NewRecoveryCode(1000)
		if err != nil {
			t.Fatalf("NewRecoveryCode(1000) failed: %v", err)
		}
		for _, ch := range recoveryCodeCharset {
			if !strings.ContainsRune(code, ch) {
				t.Errorf("expected 1000-char recovery code to contain %q", ch)
			}
		}
	})

	t.Run("two codes differ", func(t *testing.T) {
		first, err := NewRecoveryCode(10)
		if err != nil {
			t.Fatalf("first NewRecoveryCode failed: %v", err)
		}
		second, err := NewRecoveryCode(10)
		if err != nil {
			t.Fatalf("second NewRecoveryCode failed: %v", err)
		}
		if first == second {
			t.Errorf("expected two recovery codes to differ, both were %q", first)
		}
	})
}
