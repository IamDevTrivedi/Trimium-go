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

const signInFlowShowMFA = "SHOW_MFA_PAGE"
const signInFlowAccessGranted = "ACCESS_GRANTED"

const accessTokenExpiry = 15 * time.Minute
const refreshTokenExpiry = 7 * 24 * time.Hour
const sessionAbsoluteExpiry = 30 * 24 * time.Hour

const sessionRevokedReasonReuseDetected = "reuse_detected"
const sessionRevokedReasonLogout = "logout"
const sessionRevokedReasonUserRevoked = "user_revoked"
const sessionRevokedReasonPasswordChange = "password_change"

const dummyPassword = "dummy-password"
const refreshTokenByteLength = 32

const usersCollection = "users"
const mfaCollection = "mfa"
const sessionsCollection = "sessions"
const refreshTokensCollection = "refresh_tokens"

const nonVerifiedCIDKeyPrefix = "signup:cid:" + nonVerified + ":"
const verifiedCIDKeyPrefix = "signup:cid:" + verified + ":"

const nonVerifiedRIDKeyPrefix = "reset:rid:" + nonVerified + ":"
const verifiedRIDKeyPrefix = "reset:rid:" + verified + ":"

const passwordResetEmailCooldownKeyPrefix = "reset:email:cooldown:"

const refreshCookieName = "refresh_token"
const refreshCookiePath = "/api/v1/auth"

const mfaEnrollmentTTL = 10 * time.Minute

const emailSignOutTokenExpiry = 15 * time.Minute

const mfaIssuer = "Trimium"

const recoveryCodeCount = 8
const recoveryCodeLength = 10

const maxMFADeviceNameLength = 50

const (
	minNameLength     = 1
	maxNameLength     = 50
	minUsernameLength = 3
	maxUsernameLength = 30
	minPasswordLength = 10
	maxPasswordLength = 128
)
