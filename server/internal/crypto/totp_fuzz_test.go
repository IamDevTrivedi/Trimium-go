package crypto

import (
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
)

func FuzzVerifyTOTP(f *testing.F) {
	const testKey = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"
	const seedAt int64 = 1_700_000_000

	validCode, err := totp.GenerateCode(testKey, time.Unix(seedAt, 0).UTC())
	if err != nil {
		f.Fatalf("seed GenerateCode failed: %v", err)
	}

	f.Add(validCode, testKey, seedAt)
	f.Add(validCode, testKey, seedAt-30)
	f.Add(validCode, testKey, seedAt+30)
	f.Add("", testKey, seedAt)
	f.Add("abcdef", testKey, seedAt)
	f.Add("12345", testKey, seedAt)
	f.Add("1234567", testKey, seedAt)
	f.Add(validCode, "not!base32", seedAt)
	f.Add(validCode, "", int64(0))
	f.Add(validCode, testKey, int64(-1))

	f.Fuzz(func(_ *testing.T, code, key string, unixSec int64) {
		_ = VerifyTOTP(code, key, time.Unix(unixSec, 0).UTC())
	})
}
