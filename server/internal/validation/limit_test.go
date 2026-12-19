package validation

import (
	"math"
	"strconv"
	"testing"
)

func TestIsValidLimit(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want bool
	}{
		{name: "empty", raw: "", want: false},
		{name: "below min", raw: "0", want: false},
		{name: "min", raw: "1", want: true},
		{name: "default", raw: "10", want: true},
		{name: "max", raw: "100", want: true},
		{name: "above max", raw: "101", want: false},
		{name: "leading zeros", raw: "007", want: true},
		{name: "plus sign", raw: "+1", want: false},
		{name: "minus sign", raw: "-1", want: false},
		{name: "leading space", raw: " 1", want: false},
		{name: "trailing space", raw: "1 ", want: false},
		{name: "decimal", raw: "1.0", want: false},
		{name: "letter", raw: "1a", want: false},
		{name: "non-ASCII digit", raw: "١", want: false},
		{name: "overflow", raw: strconv.FormatUint(math.MaxInt+1, 10), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidLimit(tt.raw); got != tt.want {
				t.Errorf("IsValidLimit(%q) = %t, want %t", tt.raw, got, tt.want)
			}
		})
	}
}

func TestLimitValidationMessage(t *testing.T) {
	const want = "Limit must be a whole number from 1 to 100"
	if got := LimitValidationMessage(); got != want {
		t.Errorf("LimitValidationMessage() = %q, want %q", got, want)
	}
}
