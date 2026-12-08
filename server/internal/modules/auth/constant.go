package auth

import (
	"time"
)

const verified = "VERIFIED"
const nonVerified = "NON_VERIFIED"

const accountVerificationTTL = 5 * time.Minute
const accountCreationTTL = 10 * time.Minute

const passwordResetVerificationTTL = 5 * time.Minute
const passwordResetCompletionTTL = 10 * time.Minute

const passwordResetEmailCooldown = 1 * time.Minute

const usersCollection = "users"

const nonVerifiedCIDKeyPrefix = "signup:cid:" + nonVerified + ":"
const verifiedCIDKeyPrefix = "signup:cid:" + verified + ":"

const nonVerifiedRIDKeyPrefix = "reset:rid:" + nonVerified + ":"
const verifiedRIDKeyPrefix = "reset:rid:" + verified + ":"

const passwordResetEmailCooldownKeyPrefix = "reset:email:cooldown:"

const (
	minNameLength     = 1
	maxNameLength     = 50
	minUsernameLength = 3
	maxUsernameLength = 30
	minPasswordLength = 10
	maxPasswordLength = 128
)
