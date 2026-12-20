package emailtemplates

import (
	"html"
	"strings"
	"testing"
)

func extractHrefValues(body string) []string {
	var hrefs []string
	remaining := body
	for {
		idx := strings.Index(remaining, `href="`)
		if idx < 0 {
			break
		}
		remaining = remaining[idx+len(`href="`):]
		end := strings.IndexByte(remaining, '"')
		if end < 0 {
			hrefs = append(hrefs, remaining)
			break
		}
		hrefs = append(hrefs, remaining[:end])
		remaining = remaining[end+1:]
	}
	return hrefs
}

func hasUnsafeHrefScheme(raw string) bool {
	unescaped := html.UnescapeString(raw)
	var normalized strings.Builder
	for i := 0; i < len(unescaped); i++ {
		b := unescaped[i]
		// Strip ASCII whitespace and control characters browsers ignore before scheme parsing.
		if b <= 0x20 {
			continue
		}
		normalized.WriteByte(b)
	}
	s := strings.ToLower(normalized.String())
	return strings.HasPrefix(s, "javascript:") || strings.HasPrefix(s, "data:") || strings.HasPrefix(s, "vbscript:")
}

func assertEmailSafe(t *testing.T, name, body string) {
	t.Helper()

	if strings.Contains(strings.ToLower(body), "<script") {
		t.Errorf("%s: rendered body contains unescaped <script tag", name)
	}

	for _, href := range extractHrefValues(body) {
		if hasUnsafeHrefScheme(href) {
			t.Errorf("%s: rendered body contains unsafe href %q", name, href)
		}
	}
}

func FuzzEmailTemplatesEscape(f *testing.F) {
	f.Add("Ada", "Lovelace", "ada@example.com", "Pixel", "203.0.113.10", "London", "Firefox", "https://trimium.example/verify?a=1&b=2")
	f.Add("<script>alert(1)</script>", "</script><script>", "<SCRIPT>x</SCRIPT>", "<b>dev</b>", "127.0.0.1", "<img>", "ua\"onclick=\"x", "javascript:alert(1)")
	f.Add("Ada", "Lovelace", "ada@example.com", "Pixel", "1.1.1.1", "Paris", "Chrome", "data:text/html,<script>alert(1)</script>")
	f.Add("Ada", "Lovelace", "ada@example.com", "Pixel", "1.1.1.1", "Paris", "Chrome", "JaVaScRiPt:alert(1)")
	f.Add("Ada", "Lovelace", "ada@example.com", "Pixel", "1.1.1.1", "Paris", "Chrome", "  \tjavascript:alert(1)")
	f.Add("Ada", "Lovelace", "ada@example.com", "Pixel", "1.1.1.1", "Paris", "Chrome", "vbscript:msgbox(1)")
	f.Add("Ada", "Lovelace", "ada@example.com", "Pixel", "1.1.1.1", "Paris", "Chrome", `"><script>alert(1)</script><a href="javascript:alert(1)`)
	f.Add("Ada", "Lovelace", "ada@example.com", "Pixel", "1.1.1.1", "Paris", "Chrome", "&#106;avascript:alert(1)")
	f.Add("", "", "", "", "", "", "", "")

	f.Fuzz(func(t *testing.T, firstName, lastName, email, deviceName, ip, location, userAgent, link string) {
		renders := []struct {
			name   string
			render func() (string, string, error)
		}{
			{
				name: "mfa-disabled",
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
			},
			{
				name: "mfa-enabled",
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
			},
			{
				name: "password-changed",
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
			},
			{
				name: "password-reset-ack",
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
			},
			{
				name: "password-reset",
				render: func() (string, string, error) {
					return PasswordResetEmail(PasswordResetData{
						FirstName: firstName,
						LastName:  lastName,
						Email:     email,
						IP:        ip,
						Location:  location,
						UserAgent: userAgent,
						VerifyURL: link,
					})
				},
			},
			{
				name: "signin-ack",
				render: func() (string, string, error) {
					return SignInAcknowledgementEmail(SignInAcknowledgementData{
						FirstName:  firstName,
						LastName:   lastName,
						Email:      email,
						IP:         ip,
						Location:   location,
						UserAgent:  userAgent,
						SignOutURL: link,
					})
				},
			},
			{
				name: "signup-attempt",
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
			},
			{
				name: "signup-verify",
				render: func() (string, string, error) {
					return SignUpVerifyEmail(SignUpVerifyData{
						Email:     email,
						IP:        ip,
						Location:  location,
						UserAgent: userAgent,
						VerifyURL: link,
					})
				},
			},
		}

		for _, r := range renders {
			_, body, err := r.render()
			if err != nil {
				t.Fatalf("%s returned error: %v", r.name, err)
			}
			assertEmailSafe(t, r.name, body)
		}
	})
}
