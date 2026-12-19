package validation

import "testing"

func TestIsValidSessionID(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want bool
	}{
		{name: "empty", id: "", want: false},
		{name: "23 chars", id: "0123456789abcdef0123456", want: false},
		{name: "24 lowercase hex", id: "0123456789abcdef01234567", want: true},
		{name: "all zeros", id: "000000000000000000000000", want: true},
		{name: "all f", id: "ffffffffffffffffffffffff", want: true},
		{name: "25 chars", id: "0123456789abcdef012345678", want: false},
		{name: "all uppercase hex", id: "0123456789ABCDEF01234567", want: false},
		{name: "single uppercase hex", id: "0123456789abcdef0123456A", want: false},
		{name: "letter g", id: "0123456789abcdef0123456g", want: false},
		{name: "leading space", id: " 123456789abcdef01234567", want: false},
		{name: "trailing space", id: "0123456789abcdef0123456 ", want: false},
		{name: "non-ASCII totaling 24 bytes", id: "é123456789abcdef0123456", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidSessionID(tt.id); got != tt.want {
				t.Errorf("IsValidSessionID(%q) = %t, want %t", tt.id, got, tt.want)
			}
		})
	}
}

func TestSessionIDValidationMessage(t *testing.T) {
	const want = "Invalid session id"
	if got := SessionIDValidationMessage(); got != want {
		t.Errorf("SessionIDValidationMessage() = %q, want %q", got, want)
	}
}
