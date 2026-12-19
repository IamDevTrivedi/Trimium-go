package emailtemplates

import "testing"

func BenchmarkSignInAcknowledgementEmail(b *testing.B) {
	data := SignInAcknowledgementData{
		FirstName:  "Ada",
		LastName:   "Lovelace",
		Email:      "ada@example.com",
		IP:         "203.0.113.10",
		Location:   "London, United Kingdom",
		UserAgent:  "Firefox on Linux",
		SignOutURL: "https://trimium.example/signout?token=xyz",
	}

	for b.Loop() {
		if _, _, err := SignInAcknowledgementEmail(data); err != nil {
			b.Fatalf("SignInAcknowledgementEmail failed: %v", err)
		}
	}
}

func BenchmarkSignUpVerifyEmail(b *testing.B) {
	data := SignUpVerifyData{
		Email:     "ada@example.com",
		IP:        "203.0.113.10",
		Location:  "London, United Kingdom",
		UserAgent: "Firefox on Linux",
		VerifyURL: "https://trimium.example/verify?token=abc",
	}

	for b.Loop() {
		if _, _, err := SignUpVerifyEmail(data); err != nil {
			b.Fatalf("SignUpVerifyEmail failed: %v", err)
		}
	}
}
