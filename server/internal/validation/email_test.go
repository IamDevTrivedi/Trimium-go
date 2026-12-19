package validation

import "testing"

func TestIsValidEmail(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want bool
	}{
		{name: "standard address", raw: "john@example.com", want: true},
		{name: "subdomain and dots", raw: "user.name@sub.example.co.uk", want: true},
		{name: "underscore and hyphen", raw: "user_1-2@example.com", want: true},
		{name: "apostrophe in local part", raw: "o'brien@x.com", want: true},
		// Finding 6: IsValidEmail accepts domains without a dot via net/mail.ParseAddress.
		{name: "single-label domain (finding 6)", raw: "a@b", want: true},
		{name: "localhost domain (finding 6)", raw: "john@localhost", want: true},
		{name: "domain literal IP (finding 6)", raw: "user@[127.0.0.1]", want: true},
		{name: "underscore in domain (finding 6)", raw: "john@exam_ple.com", want: true},
		{name: "empty", raw: "", want: false},
		{name: "angle bracket form", raw: "<john@example.com>", want: false},
		{name: "display name", raw: "John <john@example.com>", want: false},
		{name: "plus alias", raw: "john+tag@x.com", want: false},
		{name: "uppercase", raw: "John@x.com", want: false},
		{name: "uppercase with space", raw: "John Doe@x.com", want: false},
		{name: "non-ASCII local part", raw: "jöhn@x.com", want: false},
		{name: "non-ASCII domain", raw: "john@exämple.com", want: false},
		{name: "double dot in local part", raw: "a..b@x.com", want: false},
		{name: "trailing dot in domain", raw: "a@x.com.", want: false},
		{name: "internal space", raw: "john doe@x.com", want: false},
		{name: "leading space", raw: " john@x.com", want: false},
		{name: "trailing space", raw: "john@x.com ", want: false},
		{name: "missing at sign", raw: "john.example.com", want: false},
		{name: "missing local part", raw: "@example.com", want: false},
		{name: "missing domain", raw: "john@", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidEmail(tt.raw); got != tt.want {
				t.Errorf("IsValidEmail(%q) = %t, want %t", tt.raw, got, tt.want)
			}
		})
	}
}

func TestEmailValidationMessage(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "non-ASCII before alias and lowercase", raw: "jöhn+tag@x.com", want: "Invalid email address"},
		{name: "alias before lowercase", raw: "John+tag@x.com", want: "Email aliases are not allowed"},
		{name: "alias only", raw: "john+tag@x.com", want: "Email aliases are not allowed"},
		{name: "lowercase before parse error", raw: "John Doe@x.com", want: "Email must be lowercase"},
		{name: "uppercase only", raw: "John@x.com", want: "Email must be lowercase"},
		{name: "empty", raw: "", want: "Invalid email address"},
		{name: "angle bracket form", raw: "<john@x.com>", want: "Invalid email address"},
		{name: "display name", raw: "john <john@x.com>", want: "Invalid email address"},
		{name: "double dot", raw: "a..b@x.com", want: "Invalid email address"},
		{name: "trailing dot", raw: "a@x.com.", want: "Invalid email address"},
		{name: "internal space", raw: "john doe@x.com", want: "Invalid email address"},
		{name: "leading space", raw: " john@x.com", want: "Invalid email address"},
		{name: "trailing space", raw: "john@x.com ", want: "Invalid email address"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EmailValidationMessage(tt.raw); got != tt.want {
				t.Errorf("EmailValidationMessage(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}
