package validation

import (
	"errors"
	"net/mail"
	"strings"
	"unicode/utf8"
)

var (
	errEmailAliasNotAllowed = errors.New("validation: email aliases are not allowed")
	errEmailMustBeLowercase = errors.New("validation: email must be lowercase")
	errEmailInvalid         = errors.New("validation: invalid email address")
)

// IsValidEmail accepts a plain ASCII address written in lowercase and without a "+" alias.
func IsValidEmail(raw string) bool {
	return emailRule(raw) == nil
}

// EmailValidationMessage states the first IsValidEmail rule the address breaks.
func EmailValidationMessage(raw string) string {
	err := emailRule(raw)
	switch {
	case errors.Is(err, errEmailAliasNotAllowed):
		return "Email aliases are not allowed"
	case errors.Is(err, errEmailMustBeLowercase):
		return "Email must be lowercase"
	default:
		return "Invalid email address"
	}
}

func emailRule(raw string) error {
	for i := 0; i < len(raw); i++ {
		if raw[i] >= utf8.RuneSelf {
			return errEmailInvalid
		}
	}

	if strings.Contains(raw, "+") {
		return errEmailAliasNotAllowed
	}

	if raw != strings.ToLower(raw) {
		return errEmailMustBeLowercase
	}

	addr, err := mail.ParseAddress(raw)
	if err != nil || addr.Address != raw {
		return errEmailInvalid
	}

	return nil
}
