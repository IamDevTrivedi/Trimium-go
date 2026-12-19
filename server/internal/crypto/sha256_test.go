package crypto

import "testing"

func TestSHA256Hex(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "empty",
			input: "",
			want:  "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		},
		{
			name:  "abc",
			input: "abc",
			want:  "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
		},
		{
			name:  "56 bytes",
			input: "abcdbcdecdefdefgefghfghighijhijkijkljklmklmnlmnomnopnopq",
			want:  "248d6a61d20638b8e5c026930c3e6039a33ce45964ff2167f6ecedd419db06c1",
		},
		{
			name:  "quick brown fox",
			input: "The quick brown fox jumps over the lazy dog",
			want:  "d7a8fbb307d7809469ca9abcb0082e4f8d5651e46d3cdb762d02d0bf37c9e592",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SHA256Hex(tt.input)
			if got != tt.want {
				t.Errorf("SHA256Hex(%q) = %q, want %q", tt.input, got, tt.want)
			}
			if len(got) != 64 {
				t.Errorf("expected 64 hex characters, got %d", len(got))
			}
			for _, ch := range got {
				isHex := (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f')
				if !isHex {
					t.Errorf("expected lowercase hex character, got %q in %q", ch, got)
				}
			}
		})
	}
}
