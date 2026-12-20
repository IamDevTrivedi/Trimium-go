package crypto

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"testing"

	"golang.org/x/crypto/argon2"
)

func TestHashPassword_Format(t *testing.T) {
	hash, err := HashPassword("S3cure-Passw0rd!")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	parts := strings.Split(hash, "$")
	if len(parts) != 6 {
		t.Fatalf("expected 6 $-separated parts, got %d: %q", len(parts), hash)
	}
	if parts[0] != "" {
		t.Errorf("expected empty leading part, got %q", parts[0])
	}
	if parts[1] != "argon2id" {
		t.Errorf("expected algo %q, got %q", "argon2id", parts[1])
	}
	if want := fmt.Sprintf("v=%d", argon2.Version); parts[2] != want {
		t.Errorf("expected version %q, got %q", want, parts[2])
	}
	if want := fmt.Sprintf("m=%d,t=%d,p=%d", argonMemory, argonTime, argonThreads); parts[3] != want {
		t.Errorf("expected params %q, got %q", want, parts[3])
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		t.Fatalf("salt part is not valid raw std base64: %v", err)
	}
	if len(salt) != argonSaltLen {
		t.Errorf("expected salt length %d, got %d", argonSaltLen, len(salt))
	}

	key, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		t.Fatalf("hash part is not valid raw std base64: %v", err)
	}
	if len(key) != int(argonKeyLen) {
		t.Errorf("expected key length %d, got %d", argonKeyLen, len(key))
	}
}

func TestHashPassword_UniqueSalts(t *testing.T) {
	first, err := HashPassword("same-password")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	second, err := HashPassword("same-password")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if first == second {
		t.Error("expected two hashes of the same password to differ (random salt)")
	}
}

func TestHashPassword_VerifyRoundTrip(t *testing.T) {
	password := "C0rrect-Horse!"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	ok, err := VerifyPassword(password, hash)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !ok {
		t.Error("expected the correct password to verify against its hash")
	}

	ok, err = VerifyPassword("wr0ng-Passw0rd!", hash)
	if err != nil {
		t.Fatalf("expected nil error for wrong password, got %v", err)
	}
	if ok {
		t.Error("expected the wrong password not to verify")
	}
}

func TestVerifyPassword(t *testing.T) {
	// A real hash of "correct" produced by HashPassword, so the positive case
	// exercises the full encode/verify round trip.
	realHash, err := HashPassword("correct")
	if err != nil {
		t.Fatalf("failed to build reference hash: %v", err)
	}

	salt := base64.RawStdEncoding.EncodeToString([]byte("0123456789abcdef"))
	key := base64.RawStdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	good := "$argon2id$v=19$m=65536,t=1,p=4$" + salt + "$" + key

	tests := []struct {
		name        string
		password    string
		encodedHash string
		wantOK      bool
		wantErr     error
	}{
		{
			name:        "correct password",
			password:    "correct",
			encodedHash: realHash,
			wantOK:      true,
		},
		{
			name:        "wrong password",
			password:    "wrong",
			encodedHash: good,
			wantOK:      false,
		},
		{
			name:        "tampered key",
			password:    "correct",
			encodedHash: "$argon2id$v=19$m=65536,t=1,p=4$" + salt + "$" + base64.RawStdEncoding.EncodeToString([]byte("XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX")),
			wantOK:      false,
		},
		{
			name:        "empty encoded hash",
			password:    "correct",
			encodedHash: "",
			wantErr:     ErrInvalidHash,
		},
		{
			name:        "too few parts",
			password:    "correct",
			encodedHash: "$argon2id$v=19$m=65536,t=1,p=4",
			wantErr:     ErrInvalidHash,
		},
		{
			name:        "wrong algorithm",
			password:    "correct",
			encodedHash: "$argon2i$v=19$m=65536,t=1,p=4$" + salt + "$" + key,
			wantErr:     ErrInvalidHash,
		},
		{
			name:        "malformed version",
			password:    "correct",
			encodedHash: "$argon2id$v=x$m=65536,t=1,p=4$" + salt + "$" + key,
			wantErr:     ErrInvalidHash,
		},
		{
			name:        "incompatible version",
			password:    "correct",
			encodedHash: "$argon2id$v=16$m=65536,t=1,p=4$" + salt + "$" + key,
			wantErr:     ErrIncompatibleVersion,
		},
		{
			name:        "malformed params",
			password:    "correct",
			encodedHash: "$argon2id$v=19$m=65536$" + salt + "$" + key,
			wantErr:     ErrInvalidHash,
		},
		{
			name:        "invalid salt base64",
			password:    "correct",
			encodedHash: "$argon2id$v=19$m=65536,t=1,p=4$!!!$" + key,
			wantErr:     ErrInvalidHash,
		},
		{
			name:        "invalid key base64",
			password:    "correct",
			encodedHash: "$argon2id$v=19$m=65536,t=1,p=4$" + salt + "$!!!",
			wantErr:     ErrInvalidHash,
		},
		{
			name:        "zero time rounds",
			password:    "correct",
			encodedHash: "$argon2id$v=19$m=65536,t=0,p=4$" + salt + "$" + key,
			wantErr:     ErrInvalidHash,
		},
		{
			name:        "zero threads",
			password:    "correct",
			encodedHash: "$argon2id$v=19$m=65536,t=1,p=0$" + salt + "$" + key,
			wantErr:     ErrInvalidHash,
		},
		{
			name:        "zero memory",
			password:    "correct",
			encodedHash: "$argon2id$v=19$m=0,t=1,p=4$" + salt + "$" + key,
			wantErr:     ErrInvalidHash,
		},
		{
			name:        "memory above maximum",
			password:    "correct",
			encodedHash: fmt.Sprintf("$argon2id$v=19$m=%d,t=1,p=4$%s$%s", maxArgonMemory+1, salt, key),
			wantErr:     ErrInvalidHash,
		},
		{
			name:        "time rounds above maximum",
			password:    "correct",
			encodedHash: fmt.Sprintf("$argon2id$v=19$m=65536,t=%d,p=4$%s$%s", maxArgonTime+1, salt, key),
			wantErr:     ErrInvalidHash,
		},
		{
			name:        "threads above maximum",
			password:    "correct",
			encodedHash: fmt.Sprintf("$argon2id$v=19$m=65536,t=1,p=%d$%s$%s", maxArgonThreads+1, salt, key),
			wantErr:     ErrInvalidHash,
		},
		{
			name:        "time rounds and threads at the maximum are accepted",
			password:    "correct",
			encodedHash: fmt.Sprintf("$argon2id$v=19$m=1024,t=%d,p=%d$%s$%s", maxArgonTime, maxArgonThreads, salt, key),
			wantOK:      false,
		},
		{
			name:        "empty key digest",
			password:    "correct",
			encodedHash: "$argon2id$v=19$m=65536,t=1,p=4$" + salt + "$",
			wantErr:     ErrInvalidHash,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, err := VerifyPassword(tt.password, tt.encodedHash)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				if ok {
					t.Error("expected ok=false when verification errors")
				}
				return
			}

			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
			if ok != tt.wantOK {
				t.Errorf("expected ok=%v, got %v", tt.wantOK, ok)
			}
		})
	}
}
