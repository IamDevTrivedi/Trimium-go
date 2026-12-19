package emailtemplates

import (
	"fmt"
	"strings"
	"testing"
)

func TestEmails(t *testing.T) {
	const (
		firstName  = "Ada"
		lastName   = "Lovelace"
		email      = "ada@example.com"
		deviceName = "Pixel Authenticator"
		ip         = "203.0.113.10"
		location   = "London, United Kingdom"
		userAgent  = "Firefox on Linux"
		verifyURL  = "https://trimium.example/verify?token=abc"
		signOutURL = "https://trimium.example/signout?token=xyz"
	)

	tests := []struct {
		name        string
		render      func() (string, string, error)
		wantSubject string
		wantInBody  []string
	}{
		{
			name: "mfa disabled acknowledgement",
			render: func() (string, string, error) {
				return MFADisabledAcknowledgementEmail(MFADisabledAcknowledgementData{
					FirstName:  firstName,
					LastName:   lastName,
					Email:      email,
					DeviceName: deviceName,
					IP:         ip,
					Location:   location,
					UserAgent:  userAgent,
				})
			},
			wantSubject: "MFA is turned off on your Trimium account",
			wantInBody:  []string{firstName, lastName, email, deviceName, ip, location, userAgent},
		},
		{
			name: "mfa enabled acknowledgement",
			render: func() (string, string, error) {
				return MFAEnabledAcknowledgementEmail(MFAEnabledAcknowledgementData{
					FirstName:  firstName,
					LastName:   lastName,
					Email:      email,
					DeviceName: deviceName,
					IP:         ip,
					Location:   location,
					UserAgent:  userAgent,
				})
			},
			wantSubject: "MFA is now enabled on your Trimium account",
			wantInBody:  []string{firstName, lastName, email, deviceName, ip, location, userAgent},
		},
		{
			name: "password changed acknowledgement",
			render: func() (string, string, error) {
				return PasswordChangedAcknowledgementEmail(PasswordChangedAcknowledgementData{
					FirstName: firstName,
					LastName:  lastName,
					Email:     email,
					IP:        ip,
					Location:  location,
					UserAgent: userAgent,
				})
			},
			wantSubject: "Your Trimium password was changed",
			wantInBody:  []string{firstName, lastName, email, ip, location, userAgent},
		},
		{
			name: "password reset acknowledgement",
			render: func() (string, string, error) {
				return PasswordResetAcknowledgementEmail(PasswordResetAcknowledgementData{
					FirstName: firstName,
					LastName:  lastName,
					Email:     email,
					IP:        ip,
					Location:  location,
					UserAgent: userAgent,
				})
			},
			wantSubject: "Your Trimium password was reset",
			wantInBody:  []string{firstName, lastName, email, ip, location, userAgent},
		},
		{
			name: "password reset",
			render: func() (string, string, error) {
				return PasswordResetEmail(PasswordResetData{
					FirstName: firstName,
					LastName:  lastName,
					Email:     email,
					IP:        ip,
					Location:  location,
					UserAgent: userAgent,
					VerifyURL: verifyURL,
				})
			},
			wantSubject: "Reset your Trimium password",
			wantInBody:  []string{firstName, lastName, email, ip, location, userAgent, verifyURL},
		},
		{
			name: "signin acknowledgement",
			render: func() (string, string, error) {
				return SignInAcknowledgementEmail(SignInAcknowledgementData{
					FirstName:  firstName,
					LastName:   lastName,
					Email:      email,
					IP:         ip,
					Location:   location,
					UserAgent:  userAgent,
					SignOutURL: signOutURL,
				})
			},
			wantSubject: "New sign-in to your Trimium account",
			wantInBody:  []string{firstName, lastName, email, ip, location, userAgent, signOutURL},
		},
		{
			name: "signup attempt",
			render: func() (string, string, error) {
				return SignUpAttemptEmail(SignUpAttemptData{
					FirstName: firstName,
					LastName:  lastName,
					Email:     email,
					IP:        ip,
					Location:  location,
					UserAgent: userAgent,
				})
			},
			wantSubject: "Unrecognized signup attempt on your Trimium account",
			wantInBody:  []string{firstName, lastName, email, ip, location, userAgent},
		},
		{
			name: "signup verify",
			render: func() (string, string, error) {
				return SignUpVerifyEmail(SignUpVerifyData{
					Email:     email,
					IP:        ip,
					Location:  location,
					UserAgent: userAgent,
					VerifyURL: verifyURL,
				})
			},
			wantSubject: "Verify your email to finish signing up for Trimium",
			wantInBody:  []string{email, ip, location, userAgent, verifyURL},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			subject, body, err := tt.render()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if subject != tt.wantSubject {
				t.Errorf("subject = %q, want %q", subject, tt.wantSubject)
			}
			for _, want := range tt.wantInBody {
				if !strings.Contains(body, want) {
					t.Errorf("body does not contain %q", want)
				}
			}
		})
	}

	t.Run("signin acknowledgement omits sign out button when url is empty", func(t *testing.T) {
		subject, body, err := SignInAcknowledgementEmail(SignInAcknowledgementData{
			FirstName: firstName,
			LastName:  lastName,
			Email:     email,
			IP:        ip,
			Location:  location,
			UserAgent: userAgent,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if subject != "New sign-in to your Trimium account" {
			t.Errorf("subject = %q, want %q", subject, "New sign-in to your Trimium account")
		}
		if strings.Contains(body, "Sign out this session") {
			t.Errorf("expected empty SignOutURL to omit the sign-out button")
		}
	})
}

func TestEmails_EscapeValues(t *testing.T) {
	const (
		rawTag     = "<script>"
		escapedTag = "&lt;script&gt;"
	)

	field := func(label string) string {
		return fmt.Sprintf("<script>%s</script>", label)
	}
	escaped := func(label string) string {
		return fmt.Sprintf("&lt;script&gt;%s&lt;/script&gt;", label)
	}

	tests := []struct {
		name       string
		render     func() (string, string, error)
		wantLabels []string
	}{
		{
			name: "mfa disabled acknowledgement",
			render: func() (string, string, error) {
				return MFADisabledAcknowledgementEmail(MFADisabledAcknowledgementData{
					FirstName:  field("first"),
					LastName:   field("last"),
					Email:      field("email"),
					DeviceName: field("device"),
					IP:         field("ip"),
					Location:   field("location"),
					UserAgent:  field("ua"),
				})
			},
			wantLabels: []string{"first", "last", "email", "device", "ip", "location", "ua"},
		},
		{
			name: "mfa enabled acknowledgement",
			render: func() (string, string, error) {
				return MFAEnabledAcknowledgementEmail(MFAEnabledAcknowledgementData{
					FirstName:  field("first"),
					LastName:   field("last"),
					Email:      field("email"),
					DeviceName: field("device"),
					IP:         field("ip"),
					Location:   field("location"),
					UserAgent:  field("ua"),
				})
			},
			wantLabels: []string{"first", "last", "email", "device", "ip", "location", "ua"},
		},
		{
			name: "password changed acknowledgement",
			render: func() (string, string, error) {
				return PasswordChangedAcknowledgementEmail(PasswordChangedAcknowledgementData{
					FirstName: field("first"),
					LastName:  field("last"),
					Email:     field("email"),
					IP:        field("ip"),
					Location:  field("location"),
					UserAgent: field("ua"),
				})
			},
			wantLabels: []string{"first", "last", "email", "ip", "location", "ua"},
		},
		{
			name: "password reset acknowledgement",
			render: func() (string, string, error) {
				return PasswordResetAcknowledgementEmail(PasswordResetAcknowledgementData{
					FirstName: field("first"),
					LastName:  field("last"),
					Email:     field("email"),
					IP:        field("ip"),
					Location:  field("location"),
					UserAgent: field("ua"),
				})
			},
			wantLabels: []string{"first", "last", "email", "ip", "location", "ua"},
		},
		{
			name: "password reset",
			render: func() (string, string, error) {
				return PasswordResetEmail(PasswordResetData{
					FirstName: field("first"),
					LastName:  field("last"),
					Email:     field("email"),
					IP:        field("ip"),
					Location:  field("location"),
					UserAgent: field("ua"),
					VerifyURL: field("url"),
				})
			},
			wantLabels: []string{"first", "last", "email", "ip", "location", "ua"},
		},
		{
			name: "signin acknowledgement",
			render: func() (string, string, error) {
				return SignInAcknowledgementEmail(SignInAcknowledgementData{
					FirstName:  field("first"),
					LastName:   field("last"),
					Email:      field("email"),
					IP:         field("ip"),
					Location:   field("location"),
					UserAgent:  field("ua"),
					SignOutURL: field("url"),
				})
			},
			wantLabels: []string{"first", "last", "email", "ip", "location", "ua"},
		},
		{
			name: "signup attempt",
			render: func() (string, string, error) {
				return SignUpAttemptEmail(SignUpAttemptData{
					FirstName: field("first"),
					LastName:  field("last"),
					Email:     field("email"),
					IP:        field("ip"),
					Location:  field("location"),
					UserAgent: field("ua"),
				})
			},
			wantLabels: []string{"first", "last", "email", "ip", "location", "ua"},
		},
		{
			name: "signup verify",
			render: func() (string, string, error) {
				return SignUpVerifyEmail(SignUpVerifyData{
					Email:     field("email"),
					IP:        field("ip"),
					Location:  field("location"),
					UserAgent: field("ua"),
					VerifyURL: field("url"),
				})
			},
			wantLabels: []string{"email", "ip", "location", "ua"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, body, err := tt.render()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if strings.Contains(body, rawTag) {
				t.Errorf("body contains unescaped %q", rawTag)
			}
			if !strings.Contains(body, escapedTag) {
				t.Errorf("body does not contain %q", escapedTag)
			}
			for _, label := range tt.wantLabels {
				want := escaped(label)
				if !strings.Contains(body, want) {
					t.Errorf("body does not contain escaped field %q", want)
				}
			}
		})
	}
}

func TestEmails_RejectUnsafeLinks(t *testing.T) {
	templates := []struct {
		name   string
		render func(link string) (string, string, error)
	}{
		{
			name: "password reset",
			render: func(link string) (string, string, error) {
				return PasswordResetEmail(PasswordResetData{
					FirstName: "Ada",
					LastName:  "Lovelace",
					Email:     "ada@example.com",
					IP:        "203.0.113.10",
					Location:  "London, United Kingdom",
					UserAgent: "Firefox on Linux",
					VerifyURL: link,
				})
			},
		},
		{
			name: "signin acknowledgement",
			render: func(link string) (string, string, error) {
				return SignInAcknowledgementEmail(SignInAcknowledgementData{
					FirstName:  "Ada",
					LastName:   "Lovelace",
					Email:      "ada@example.com",
					IP:         "203.0.113.10",
					Location:   "London, United Kingdom",
					UserAgent:  "Firefox on Linux",
					SignOutURL: link,
				})
			},
		},
		{
			name: "signup verify",
			render: func(link string) (string, string, error) {
				return SignUpVerifyEmail(SignUpVerifyData{
					Email:     "ada@example.com",
					IP:        "203.0.113.10",
					Location:  "London, United Kingdom",
					UserAgent: "Firefox on Linux",
					VerifyURL: link,
				})
			},
		},
	}

	cases := []struct {
		name       string
		link       string
		wantHref   string
		rejectSubs []string
	}{
		{
			name:       "javascript scheme",
			link:       "javascript:alert(1)",
			wantHref:   `href="#ZgotmplZ"`,
			rejectSubs: []string{"javascript:"},
		},
		{
			name:       "data scheme",
			link:       "data:text/html,<script>alert(1)</script>",
			wantHref:   `href="#ZgotmplZ"`,
			rejectSubs: []string{"data:", "<script>"},
		},
		{
			name:     "https link with query",
			link:     "https://trimium.example/verify?token=abc&next=home",
			wantHref: `href="https://trimium.example/verify?token=abc&amp;next=home"`,
		},
	}

	for _, tmpl := range templates {
		for _, tc := range cases {
			t.Run(tmpl.name+"/"+tc.name, func(t *testing.T) {
				_, body, err := tmpl.render(tc.link)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if !strings.Contains(body, tc.wantHref) {
					t.Errorf("body does not contain %q", tc.wantHref)
				}
				for _, reject := range tc.rejectSubs {
					if strings.Contains(body, reject) {
						t.Errorf("body contains rejected substring %q", reject)
					}
				}
			})
		}
	}
}
