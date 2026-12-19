package validation

import (
	"math"
	"strconv"
	"testing"
)

func TestWholeNumber(t *testing.T) {
	tests := []struct {
		name      string
		raw       string
		wantValue int
		wantOK    bool
	}{
		{name: "zero", raw: "0", wantValue: 0, wantOK: true},
		{name: "positive", raw: "42", wantValue: 42, wantOK: true},
		{name: "leading zeros", raw: "007", wantValue: 7, wantOK: true},
		{name: "max int", raw: strconv.Itoa(math.MaxInt), wantValue: math.MaxInt, wantOK: true},
		{name: "empty", raw: "", wantValue: 0, wantOK: false},
		{name: "plus sign", raw: "+1", wantValue: 0, wantOK: false},
		{name: "minus sign", raw: "-1", wantValue: 0, wantOK: false},
		{name: "leading space", raw: " 1", wantValue: 0, wantOK: false},
		{name: "trailing space", raw: "1 ", wantValue: 0, wantOK: false},
		{name: "internal space", raw: "1 2", wantValue: 0, wantOK: false},
		{name: "decimal", raw: "1.0", wantValue: 0, wantOK: false},
		{name: "trailing letter", raw: "1a", wantValue: 0, wantOK: false},
		{name: "leading letter", raw: "a1", wantValue: 0, wantOK: false},
		{name: "non-ASCII digit", raw: "١", wantValue: 0, wantOK: false},
		{name: "max int plus one", raw: strconv.FormatUint(math.MaxInt+1, 10), wantValue: 0, wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotValue, gotOK := wholeNumber(tt.raw)
			if gotValue != tt.wantValue || gotOK != tt.wantOK {
				t.Errorf("wholeNumber(%q) = (%d, %t), want (%d, %t)", tt.raw, gotValue, gotOK, tt.wantValue, tt.wantOK)
			}
		})
	}
}
