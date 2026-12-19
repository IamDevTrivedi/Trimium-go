package crypto

import (
	"encoding/base64"
	"errors"
	"fmt"
	"testing"
)

func FuzzVerifyPassword(f *testing.F) {
	salt := base64.RawStdEncoding.EncodeToString([]byte("0123456789abcdef"))
	digest := base64.RawStdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))

	f.Add("correct", "")
	f.Add("correct", "$argon2id$v=19$m=8,t=1,p=1$"+salt+"$"+digest)
	f.Add("wrong", "$argon2id$v=19$m=8,t=1,p=1$"+salt+"$"+digest)
	f.Add("correct", "$argon2i$v=19$m=8,t=1,p=1$"+salt+"$"+digest)
	f.Add("correct", "$argon2id$v=16$m=8,t=1,p=1$"+salt+"$"+digest)
	f.Add("correct", "$argon2id$v=x$m=8,t=1,p=1$"+salt+"$"+digest)
	f.Add("correct", "$argon2id$v=19$m=8$"+salt+"$"+digest)
	f.Add("correct", "$argon2id$v=19$m=8,t=1,p=1$!!!$"+digest)
	f.Add("correct", "$argon2id$v=19$m=8,t=1,p=1$"+salt+"$!!!")
	f.Add("correct", "$argon2id$v=19$m=65536,t=0,p=4$"+salt+"$"+digest)
	f.Add("correct", "$argon2id$v=19$m=65536,t=1,p=0$"+salt+"$"+digest)
	f.Add("correct", "$argon2id$v=19$m=0,t=1,p=4$"+salt+"$"+digest)
	f.Add("correct", fmt.Sprintf("$argon2id$v=19$m=%d,t=1,p=4$%s$%s", maxArgonMemory+1, salt, digest))
	f.Add("correct", fmt.Sprintf("$argon2id$v=19$m=65536,t=%d,p=4$%s$%s", maxArgonTime+1, salt, digest))
	f.Add("correct", fmt.Sprintf("$argon2id$v=19$m=65536,t=1,p=%d$%s$%s", maxArgonThreads+1, salt, digest))
	f.Add("correct", "$argon2id$v=19$m=65536,t=1,p=4$"+salt+"$")
	f.Add("", "$argon2id$v=19$m=8,t=1,p=1$$"+digest)

	f.Fuzz(func(t *testing.T, input, encoded string) {
		ok, err := VerifyPassword(input, encoded)
		if err != nil {
			if ok {
				t.Errorf("expected ok=false on error %v", err)
			}
			if !errors.Is(err, ErrInvalidHash) && !errors.Is(err, ErrIncompatibleVersion) {
				t.Errorf("unexpected error %v", err)
			}
		}
	})
}
