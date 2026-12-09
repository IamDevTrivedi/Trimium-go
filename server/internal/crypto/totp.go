package crypto

import (
	"fmt"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

// totpOptions is shared by key generation and validation, so both always use the same parameters.
var totpOptions = totp.ValidateOpts{
	Period:    30,
	Skew:      1,
	Digits:    otp.DigitsSix,
	Algorithm: otp.AlgorithmSHA1,
}

// NewTOTPKey returns a new random secret and the otpauth URL that an authenticator app reads from the QR code.
func NewTOTPKey(issuer, accountName string) (secret, url string, err error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      issuer,
		AccountName: accountName,
		Period:      totpOptions.Period,
		SecretSize:  20,
		Digits:      totpOptions.Digits,
		Algorithm:   totpOptions.Algorithm,
	})
	if err != nil {
		return "", "", fmt.Errorf("crypto: generate totp key: %w", err)
	}

	return key.Secret(), key.URL(), nil
}

// VerifyTOTP reports whether the code is valid for the secret at the given time. The codes of the previous and the next step are accepted.
func VerifyTOTP(code, secret string, at time.Time) bool {
	match, err := totp.ValidateCustom(code, secret, at, totpOptions)
	if err != nil {
		return false
	}

	return match
}
