package validation

import (
	"math"
	"strconv"
	"testing"
)

func TestIsValidPage(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want bool
	}{
		{name: "empty", raw: "", want: false},
		{name: "below min", raw: "0", want: false},
		{name: "min", raw: "1", want: true},
		{name: "typical", raw: "42", want: true},
		{name: "leading zeros", raw: "007", want: true},
		{name: "max int", raw: strconv.Itoa(math.MaxInt), want: true},
		{name: "overflow", raw: strconv.FormatUint(math.MaxInt+1, 10), want: false},
		{name: "plus sign", raw: "+1", want: false},
		{name: "minus sign", raw: "-1", want: false},
		{name: "leading space", raw: " 1", want: false},
		{name: "trailing space", raw: "1 ", want: false},
		{name: "decimal", raw: "1.5", want: false},
		{name: "letter", raw: "1a", want: false},
		{name: "non-ASCII digit", raw: "١", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidPage(tt.raw); got != tt.want {
				t.Errorf("IsValidPage(%q) = %t, want %t", tt.raw, got, tt.want)
			}
		})
	}
}

func TestPageValidationMessage(t *testing.T) {
	const want = "Page must be a whole number of 1 or more"
	if got := PageValidationMessage(); got != want {
		t.Errorf("PageValidationMessage() = %q, want %q", got, want)
	}
}
