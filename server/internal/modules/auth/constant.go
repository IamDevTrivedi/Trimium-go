package auth

import (
	"time"
)

const verified = "VERIFIED"
const nonVerified = "NON_VERIFIED"

const createAccountVerificationTTL = 5 * time.Minute
