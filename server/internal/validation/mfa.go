package validation

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	MaxMFADeviceNameLength = 50
	MFACodeLength          = 6
	RecoveryCodeLength     = 10
)

// IsValidMFADeviceName accepts 1 to 50 characters without leading or trailing spaces.
func IsValidMFADeviceName(name string) bool {
	length := utf8.RuneCountInString(name)
	if length < 1 || length > MaxMFADeviceNameLength {
		return false
	}

	return name == strings.TrimSpace(name)
}

// MFADeviceNameValidationMessage states the IsValidMFADeviceName rule.
func MFADeviceNameValidationMessage() string {
	return fmt.Sprintf("Device name must be 1-%d characters", MaxMFADeviceNameLength)
}

// IsValidMFACode accepts exactly 6 digits.
func IsValidMFACode(code string) bool {
	if len(code) != MFACodeLength {
		return false
	}

	for i := 0; i < len(code); i++ {
		if code[i] < '0' || code[i] > '9' {
			return false
		}
	}

	return true
}

// MFACodeValidationMessage states the IsValidMFACode rule.
func MFACodeValidationMessage() string {
	return fmt.Sprintf("Authentication code must be %d digits", MFACodeLength)
}

// IsValidMFARecoveryCode accepts exactly 10 characters. Whether they are one of the account's recovery codes is not checked here.
func IsValidMFARecoveryCode(code string) bool {
	return len(code) == RecoveryCodeLength
}

// MFARecoveryCodeValidationMessage states the IsValidMFARecoveryCode rule.
func MFARecoveryCodeValidationMessage() string {
	return "Invalid recovery code"
}
