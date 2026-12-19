package crypto

import "testing"

func BenchmarkHashPassword(b *testing.B) {
	const input = "C0rrect-Horse-Battery!"

	for b.Loop() {
		if _, err := HashPassword(input); err != nil {
			b.Fatalf("HashPassword failed: %v", err)
		}
	}
}

func BenchmarkVerifyPassword_Match(b *testing.B) {
	const input = "C0rrect-Horse-Battery!"

	encoded, err := HashPassword(input)
	if err != nil {
		b.Fatalf("HashPassword failed: %v", err)
	}

	for b.Loop() {
		ok, err := VerifyPassword(input, encoded)
		if err != nil || !ok {
			b.Fatalf("VerifyPassword = (%v, %v), want (true, nil)", ok, err)
		}
	}
}

func BenchmarkVerifyPassword_Mismatch(b *testing.B) {
	const (
		input = "C0rrect-Horse-Battery!"
		wrong = "Wr0ng-Horse-Battery!"
	)

	encoded, err := HashPassword(input)
	if err != nil {
		b.Fatalf("HashPassword failed: %v", err)
	}

	for b.Loop() {
		ok, err := VerifyPassword(wrong, encoded)
		if err != nil || ok {
			b.Fatalf("VerifyPassword = (%v, %v), want (false, nil)", ok, err)
		}
	}
}
