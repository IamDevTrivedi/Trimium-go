package validation

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func FuzzValidators(f *testing.F) {
	seeds := []string{
		"",
		"a",
		"user@example.com",
		"user+alias@example.com",
		"User@Example.com",
		"User+Alias@Example.com",
		"tést@example.com",
		"not-an-email",
		"Str0ng!Pass",
		"weakpass",
		strings.Repeat("Aa1!", 33),
		"Ada Lovelace",
		"O'Brien-Smith",
		"  spaced  ",
		"123456",
		"000000",
		"12345",
		"1234567",
		"ABCDEFGHJK",
		"507f1f77bcf86cd799439011",
		"507F1F77BCF86CD799439011",
		"0",
		"1",
		"100",
		"101",
		"-5",
		"999999999999999999999999999999",
		"alice_01",
		"ab",
		strings.Repeat("a", 51),
		"é\u0301",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, s string) {
		emailValid := IsValidEmail(s)
		emailMsg := EmailValidationMessage(s)
		if emailValid {
			if strings.Contains(s, "+") {
				t.Errorf("IsValidEmail(%q) accepted alias", s)
			}
			if s != strings.ToLower(s) {
				t.Errorf("IsValidEmail(%q) accepted uppercase", s)
			}
			for i := 0; i < len(s); i++ {
				if s[i] >= utf8.RuneSelf {
					t.Errorf("IsValidEmail(%q) accepted non-ASCII byte", s)
					break
				}
			}
		} else {
			isASCII := true
			for i := 0; i < len(s); i++ {
				if s[i] >= utf8.RuneSelf {
					isASCII = false
					break
				}
			}
			switch {
			case !isASCII:
				if emailMsg != "Invalid email address" {
					t.Errorf("EmailValidationMessage(%q) = %q, want non-ASCII invalid message", s, emailMsg)
				}
			case strings.Contains(s, "+"):
				if emailMsg != "Email aliases are not allowed" {
					t.Errorf("EmailValidationMessage(%q) = %q, want alias message", s, emailMsg)
				}
			case s != strings.ToLower(s):
				if emailMsg != "Email must be lowercase" {
					t.Errorf("EmailValidationMessage(%q) = %q, want lowercase message", s, emailMsg)
				}
			default:
				if emailMsg != "Invalid email address" {
					t.Errorf("EmailValidationMessage(%q) = %q, want invalid message", s, emailMsg)
				}
			}
		}

		if IsValidPassword(s) && !IsValidPasswordInput(s) {
			t.Errorf("IsValidPassword(%q) is true but IsValidPasswordInput is false", s)
		}
		_ = PasswordValidationMessage()

		if IsValidName(s) {
			n := utf8.RuneCountInString(s)
			if n < MinNameLength || n > MaxNameLength {
				t.Errorf("IsValidName(%q) accepted out-of-range length %d", s, n)
			}
			if s != strings.TrimSpace(s) {
				t.Errorf("IsValidName(%q) accepted untrimmed string", s)
			}
		}
		_ = FirstNameValidationMessage()
		_ = LastNameValidationMessage()

		if IsValidUsername(s) {
			n := utf8.RuneCountInString(s)
			if n < MinUsernameLength || n > MaxUsernameLength {
				t.Errorf("IsValidUsername(%q) accepted out-of-range length %d", s, n)
			}
		}
		_ = UsernameValidationMessage()

		if IsValidMFACode(s) && len(s) != MFACodeLength {
			t.Errorf("IsValidMFACode(%q) accepted length %d", s, len(s))
		}
		_ = MFACodeValidationMessage()

		if IsValidMFADeviceName(s) {
			n := utf8.RuneCountInString(s)
			if n < 1 || n > MaxMFADeviceNameLength {
				t.Errorf("IsValidMFADeviceName(%q) accepted out-of-range length %d", s, n)
			}
			if s != strings.TrimSpace(s) {
				t.Errorf("IsValidMFADeviceName(%q) accepted untrimmed string", s)
			}
		}
		_ = MFADeviceNameValidationMessage()

		if IsValidMFARecoveryCode(s) && len(s) != RecoveryCodeLength {
			t.Errorf("IsValidMFARecoveryCode(%q) accepted length %d", s, len(s))
		}
		_ = MFARecoveryCodeValidationMessage()

		if IsValidSessionID(s) && len(s) != SessionIDLength {
			t.Errorf("IsValidSessionID(%q) accepted length %d", s, len(s))
		}
		_ = SessionIDValidationMessage()

		val, ok := wholeNumber(s)
		pageValid := IsValidPage(s)
		limitValid := IsValidLimit(s)
		if pageValid && (!ok || val < MinPage) {
			t.Errorf("IsValidPage(%q) disagrees with wholeNumber=(%d,%v)", s, val, ok)
		}
		if limitValid {
			if !ok || val < MinLimit || val > MaxLimit {
				t.Errorf("IsValidLimit(%q) disagrees with wholeNumber=(%d,%v)", s, val, ok)
			}
			if !pageValid {
				t.Errorf("IsValidLimit(%q) is true but IsValidPage is false", s)
			}
		}
		_ = PageValidationMessage()
		_ = LimitValidationMessage()
	})
}
