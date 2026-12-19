package validation

import "testing"

func BenchmarkIsValidEmail(b *testing.B) {
	const email = "ada.lovelace@example.com"

	for b.Loop() {
		_ = IsValidEmail(email)
	}
}

func BenchmarkIsValidPassword(b *testing.B) {
	const input = "C0rrect-Horse-Battery!"

	for b.Loop() {
		_ = IsValidPassword(input)
	}
}

func BenchmarkIsValidName(b *testing.B) {
	const name = "Ada Lovelace-Byron"

	for b.Loop() {
		_ = IsValidName(name)
	}
}

func BenchmarkIsValidUsername(b *testing.B) {
	const username = "ada_lovelace_1815"

	for b.Loop() {
		_ = IsValidUsername(username)
	}
}

func BenchmarkIsValidSessionID(b *testing.B) {
	const sessionID = "507f1f77bcf86cd799439011"

	for b.Loop() {
		_ = IsValidSessionID(sessionID)
	}
}
