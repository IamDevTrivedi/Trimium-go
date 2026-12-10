package auth

import (
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"server/internal/middleware"
	"server/internal/response"
)

type Handler interface {
	HandleSignUpInit(c *gin.Context)
	HandleSignUpVerify(c *gin.Context)
	HandleCreateUser(c *gin.Context)
	HandleCheckUsernameAvailability(c *gin.Context)
	HandleSignIn(c *gin.Context)
	HandleSignInWithMFA(c *gin.Context)
	HandleRefresh(c *gin.Context)
	HandleSignOut(c *gin.Context)
	HandleSignOutSession(c *gin.Context)
	HandleSignOutEmail(c *gin.Context)
	HandleSignOutOthers(c *gin.Context)
	HandleMFAInit(c *gin.Context)
	HandleMFAVerify(c *gin.Context)
	HandleMFAOff(c *gin.Context)
	HandleMFAForgot(c *gin.Context)
	HandleResetPasswordInit(c *gin.Context)
	HandleResetPasswordVerify(c *gin.Context)
	HandleResetPasswordComplete(c *gin.Context)
}

type handler struct {
	service       Service
	secureCookies bool
}

func NewHandler(s Service, secureCookies bool) Handler {
	return &handler{service: s, secureCookies: secureCookies}
}

type signUpInitRequest struct {
	Email string `json:"email"`
}

type signUpVerifyRequest struct {
	CID string `json:"cid"`
}

type createUserRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
	CID       string `json:"cid"`
	Password  string `json:"password"`
}

type signInRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type signInWithMFARequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Code     string `json:"code"`
}

type signOutSessionRequest struct {
	SessionID string `json:"session_id"`
}

type signOutEmailRequest struct {
	Signature string `json:"signature"`
}

type resetPasswordInitRequest struct {
	Email string `json:"email"`
}

type resetPasswordVerifyRequest struct {
	RID string `json:"rid"`
}

type resetPasswordCompleteRequest struct {
	RID      string `json:"rid"`
	Password string `json:"password"`
}

type mfaInitRequest struct {
	DeviceName string `json:"device_name"`
	Password   string `json:"password"`
}

type mfaVerifyRequest struct {
	Code string `json:"code"`
}

type mfaOffRequest struct {
	Code     string `json:"code"`
	Password string `json:"password"`
}

type mfaForgotRequest struct {
	Email        string `json:"email"`
	Password     string `json:"password"`
	RecoveryCode string `json:"recovery_code"`
}

var (
	errEmailAliasNotAllowed = errors.New("email aliases are not allowed")
	errEmailMustBeLowercase = errors.New("email must be lowercase")
	errEmailInvalid         = errors.New("invalid email address")

	errFirstNameInvalid = errors.New("first name is invalid")
	errLastNameInvalid  = errors.New("last name is invalid")
	errUsernameInvalid  = errors.New("username is invalid")
	errPasswordInvalid  = errors.New("password is invalid")
)

func (h *handler) HandleSignUpInit(c *gin.Context) {
	var req signUpInitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := validateEmail(req.Email); err != nil {
		response.Error(c, http.StatusBadRequest, emailValidationMessage(err))
		return
	}

	input := SignUpInitInput{
		Email:     req.Email,
		IP:        middleware.GetStringRequestIP(c),
		Location:  middleware.GetStringRequestLocation(c),
		UserAgent: middleware.GetStringRequestUA(c),
	}

	if err := h.service.SignUpInit(c.Request.Context(), input); err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to initiate signup")
		return
	}

	response.Success(c, "Verification email sent successfully", nil)
}

func (h *handler) HandleSignUpVerify(c *gin.Context) {
	var req signUpVerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	input := SignUpVerifyInput{
		CID:       req.CID,
		IP:        middleware.GetStringRequestIP(c),
		UserAgent: middleware.GetStringRequestUA(c),
	}

	if err := h.service.SignUpVerify(c.Request.Context(), input); err != nil {
		switch {
		case errors.Is(err, ErrSignUpCIDNotFound):
			response.Error(c, http.StatusBadRequest, "Verification link is invalid or expired")
		case errors.Is(err, ErrSignUpCIDMismatch):
			response.Error(c, http.StatusBadRequest, "Verification must be done on the same internet connection and browser used to sign up")
		default:
			response.Error(c, http.StatusInternalServerError, "Failed to verify signup")
		}
		return
	}

	response.Success(c, "Email verified successfully", nil)
}

func (h *handler) HandleCreateUser(c *gin.Context) {
	var req createUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := validateCreateUser(req); err != nil {
		response.Error(c, http.StatusBadRequest, createUserValidationMessage(err))
		return
	}

	input := CreateUserInput{
		CID:       req.CID,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Username:  req.Username,
		Password:  req.Password,
	}

	if err := h.service.CreateUser(c.Request.Context(), input); err != nil {
		switch {
		case errors.Is(err, ErrSignUpCIDNotFound):
			response.Error(c, http.StatusBadRequest, "Verification is invalid or expired")
		case errors.Is(err, ErrEmailAlreadyRegistered):
			response.Error(c, http.StatusConflict, "Email is already registered")
		case errors.Is(err, ErrUsernameAlreadyTaken):
			response.Error(c, http.StatusConflict, "Username is already taken")
		default:
			response.Error(c, http.StatusInternalServerError, "Failed to create account")
		}
		return
	}

	response.Created(c, "User account created successfully", nil)
}

func (h *handler) HandleCheckUsernameAvailability(c *gin.Context) {
	username := c.Query("username")
	if !isValidUsername(username) {
		response.Error(c, http.StatusBadRequest, usernameValidationMessage())
		return
	}

	data, err := h.service.CheckUsernameAvailability(c.Request.Context(), CheckUsernameAvailabilityInput{
		Username: username,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to check username availability")
		return
	}

	msg := "Username is already taken"
	if data.Available {
		msg = "Username is available"
	}

	response.Success(c, msg, data)
}

func (h *handler) HandleSignIn(c *gin.Context) {
	var req signInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := validateEmail(req.Email); err != nil {
		response.Error(c, http.StatusBadRequest, emailValidationMessage(err))
		return
	}

	if req.Password == "" || utf8.RuneCountInString(req.Password) > maxPasswordLength {
		response.Error(c, http.StatusBadRequest, "Invalid email or password")
		return
	}

	data, err := h.service.SignIn(c.Request.Context(), SignInInput{
		Email:     req.Email,
		Password:  req.Password,
		IP:        middleware.GetStringRequestIP(c),
		Location:  middleware.GetStringRequestLocation(c),
		UserAgent: middleware.GetStringRequestUA(c),
	})
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			response.Error(c, http.StatusUnauthorized, "Invalid email or password")
			return
		}

		response.Error(c, http.StatusInternalServerError, "Failed to sign in")
		return
	}

	msg := "MFA verification required"
	if data.Flow == signInFlowAccessGranted {
		http.SetCookie(c.Writer, &http.Cookie{ // #nosec G124 -- Secure is off only in development, where the API runs on plain http
			Name:     refreshCookieName,
			Value:    data.RefreshToken,
			Path:     refreshCookiePath,
			MaxAge:   int(refreshTokenExpiry.Seconds()),
			HttpOnly: true,
			Secure:   h.secureCookies,
			SameSite: http.SameSiteLaxMode,
		})
		msg = "Signed in successfully"
	}

	response.Success(c, msg, data)
}

func (h *handler) HandleSignInWithMFA(c *gin.Context) {
	var req signInWithMFARequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := validateEmail(req.Email); err != nil {
		response.Error(c, http.StatusBadRequest, emailValidationMessage(err))
		return
	}

	if req.Password == "" || utf8.RuneCountInString(req.Password) > maxPasswordLength {
		response.Error(c, http.StatusBadRequest, "Invalid email or password")
		return
	}

	if !isValidMFACode(req.Code) {
		response.Error(c, http.StatusBadRequest, "Authentication code must be 6 digits")
		return
	}

	data, err := h.service.SignInWithMFA(c.Request.Context(), SignInWithMFAInput{
		Email:     req.Email,
		Password:  req.Password,
		Code:      req.Code,
		IP:        middleware.GetStringRequestIP(c),
		Location:  middleware.GetStringRequestLocation(c),
		UserAgent: middleware.GetStringRequestUA(c),
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidCredentials):
			response.Error(c, http.StatusUnauthorized, "Invalid email or password")
		case errors.Is(err, ErrMFANotEnabled):
			response.Error(c, http.StatusConflict, "MFA is not enabled")
		case errors.Is(err, ErrMFAInvalidCode):
			response.Error(c, http.StatusBadRequest, "Invalid authentication code")
		default:
			response.Error(c, http.StatusInternalServerError, "Failed to sign in")
		}
		return
	}

	http.SetCookie(c.Writer, &http.Cookie{ // #nosec G124 -- Secure is off only in development, where the API runs on plain http
		Name:     refreshCookieName,
		Value:    data.RefreshToken,
		Path:     refreshCookiePath,
		MaxAge:   int(refreshTokenExpiry.Seconds()),
		HttpOnly: true,
		Secure:   h.secureCookies,
		SameSite: http.SameSiteLaxMode,
	})

	response.Success(c, "Signed in successfully", data)
}

func (h *handler) HandleRefresh(c *gin.Context) {
	refreshToken, err := c.Cookie(refreshCookieName)
	if err != nil || refreshToken == "" {
		response.Error(c, http.StatusUnauthorized, "Refresh token is missing")
		return
	}

	data, err := h.service.Refresh(c.Request.Context(), RefreshInput{
		RefreshToken: refreshToken,
	})
	if err != nil {
		if errors.Is(err, ErrRefreshTokenInvalid) || errors.Is(err, ErrRefreshTokenReused) {
			http.SetCookie(c.Writer, &http.Cookie{ // #nosec G124 -- Secure is off only in development, where the API runs on plain http
				Name:     refreshCookieName,
				Value:    "",
				Path:     refreshCookiePath,
				MaxAge:   -1,
				HttpOnly: true,
				Secure:   h.secureCookies,
				SameSite: http.SameSiteLaxMode,
			})
			response.Error(c, http.StatusUnauthorized, "Refresh token is invalid or expired")
			return
		}

		response.Error(c, http.StatusInternalServerError, "Failed to refresh access token")
		return
	}

	http.SetCookie(c.Writer, &http.Cookie{ // #nosec G124 -- Secure is off only in development, where the API runs on plain http
		Name:     refreshCookieName,
		Value:    data.RefreshToken,
		Path:     refreshCookiePath,
		MaxAge:   int(data.RefreshTokenTTL.Seconds()),
		HttpOnly: true,
		Secure:   h.secureCookies,
		SameSite: http.SameSiteLaxMode,
	})

	response.Success(c, "Access token refreshed successfully", data)
}

func (h *handler) HandleSignOut(c *gin.Context) {
	if err := h.service.SignOut(c.Request.Context(), SignOutInput{
		SessionID: middleware.GetRequestSessionID(c),
	}); err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to sign out")
		return
	}

	http.SetCookie(c.Writer, &http.Cookie{ // #nosec G124 -- Secure is off only in development, where the API runs on plain http
		Name:     refreshCookieName,
		Value:    "",
		Path:     refreshCookiePath,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.secureCookies,
		SameSite: http.SameSiteLaxMode,
	})

	response.Success(c, "Signed out successfully", nil)
}

func (h *handler) HandleSignOutSession(c *gin.Context) {
	var req signOutSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if !isValidSessionID(req.SessionID) {
		response.Error(c, http.StatusBadRequest, "Invalid session id")
		return
	}

	if err := h.service.SignOutSession(c.Request.Context(), SignOutSessionInput{
		UserID:    middleware.GetRequestUserID(c),
		SessionID: req.SessionID,
	}); err != nil {
		if errors.Is(err, ErrSessionNotActive) {
			response.Error(c, http.StatusBadRequest, "Session not found or no longer active")
			return
		}

		response.Error(c, http.StatusInternalServerError, "Failed to sign out the session")
		return
	}

	response.Success(c, "Session signed out successfully", nil)
}

func (h *handler) HandleSignOutEmail(c *gin.Context) {
	var req signOutEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Signature == "" {
		response.Error(c, http.StatusBadRequest, "Sign-out link is invalid or expired")
		return
	}

	if err := h.service.SignOutEmail(c.Request.Context(), SignOutEmailInput(req)); err != nil {
		if errors.Is(err, ErrSignOutTokenInvalid) {
			response.Error(c, http.StatusBadRequest, "Sign-out link is invalid or expired")
			return
		}

		response.Error(c, http.StatusInternalServerError, "Failed to sign out the session")
		return
	}

	response.Success(c, "Session signed out successfully", nil)
}

func (h *handler) HandleSignOutOthers(c *gin.Context) {
	data, err := h.service.SignOutOthers(c.Request.Context(), SignOutOthersInput{
		UserID:    middleware.GetRequestUserID(c),
		SessionID: middleware.GetRequestSessionID(c),
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to sign out other sessions")
		return
	}

	response.Success(c, "All other sessions signed out", data)
}

func (h *handler) HandleMFAInit(c *gin.Context) {
	var req mfaInitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if !isValidMFADeviceName(req.DeviceName) {
		response.Error(c, http.StatusBadRequest, fmt.Sprintf("Device name must be 1-%d characters", maxMFADeviceNameLength))
		return
	}

	if !isValidMFAPassword(req.Password) {
		response.Error(c, http.StatusBadRequest, "Invalid password")
		return
	}

	data, err := h.service.MFAInit(c.Request.Context(), MFAInitInput{
		UserID:     middleware.GetRequestUserID(c),
		DeviceName: req.DeviceName,
		Password:   req.Password,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrMFAAlreadyEnabled):
			response.Error(c, http.StatusConflict, "MFA is already enabled")
		case errors.Is(err, ErrInvalidPassword):
			response.Error(c, http.StatusBadRequest, "Invalid password")
		case errors.Is(err, ErrUserNotFound):
			response.Error(c, http.StatusUnauthorized, "User not found")
		default:
			response.Error(c, http.StatusInternalServerError, "Failed to start MFA setup")
		}
		return
	}

	response.Success(c, "MFA setup started successfully", data)
}

func (h *handler) HandleMFAVerify(c *gin.Context) {
	var req mfaVerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if !isValidMFACode(req.Code) {
		response.Error(c, http.StatusBadRequest, "Authentication code must be 6 digits")
		return
	}

	data, err := h.service.MFAVerify(c.Request.Context(), MFAVerifyInput{
		UserID:    middleware.GetRequestUserID(c),
		Code:      req.Code,
		IP:        middleware.GetStringRequestIP(c),
		Location:  middleware.GetStringRequestLocation(c),
		UserAgent: middleware.GetStringRequestUA(c),
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrMFAAlreadyEnabled):
			response.Error(c, http.StatusConflict, "MFA is already enabled")
		case errors.Is(err, ErrMFANotStarted):
			response.Error(c, http.StatusBadRequest, "MFA setup has not started")
		case errors.Is(err, ErrMFAEnrollmentExpired):
			response.Error(c, http.StatusBadRequest, "MFA setup has expired, start again")
		case errors.Is(err, ErrMFAInvalidCode):
			response.Error(c, http.StatusBadRequest, "Invalid authentication code")
		case errors.Is(err, ErrUserNotFound):
			response.Error(c, http.StatusUnauthorized, "User not found")
		default:
			response.Error(c, http.StatusInternalServerError, "Failed to verify MFA code")
		}
		return
	}

	response.Success(c, "MFA enabled successfully", data)
}

func (h *handler) HandleMFAOff(c *gin.Context) {
	var req mfaOffRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if !isValidMFACode(req.Code) {
		response.Error(c, http.StatusBadRequest, "Authentication code must be 6 digits")
		return
	}

	if !isValidMFAPassword(req.Password) {
		response.Error(c, http.StatusBadRequest, "Invalid password")
		return
	}

	data, err := h.service.MFAOff(c.Request.Context(), MFAOffInput{
		UserID:    middleware.GetRequestUserID(c),
		Code:      req.Code,
		Password:  req.Password,
		IP:        middleware.GetStringRequestIP(c),
		Location:  middleware.GetStringRequestLocation(c),
		UserAgent: middleware.GetStringRequestUA(c),
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidPassword):
			response.Error(c, http.StatusBadRequest, "Invalid password")
		case errors.Is(err, ErrMFAInvalidCode):
			response.Error(c, http.StatusBadRequest, "Invalid authentication code")
		case errors.Is(err, ErrMFANotEnabled):
			response.Error(c, http.StatusConflict, "MFA is not enabled")
		case errors.Is(err, ErrUserNotFound):
			response.Error(c, http.StatusUnauthorized, "User not found")
		default:
			response.Error(c, http.StatusInternalServerError, "Failed to turn off MFA")
		}
		return
	}

	msg := "MFA is already off"
	if data.TurnedOff {
		msg = "MFA disabled successfully"
	}

	response.Success(c, msg, data)
}

func (h *handler) HandleMFAForgot(c *gin.Context) {
	var req mfaForgotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := validateEmail(req.Email); err != nil {
		response.Error(c, http.StatusBadRequest, emailValidationMessage(err))
		return
	}

	if !isValidMFAPassword(req.Password) {
		response.Error(c, http.StatusBadRequest, "Invalid password")
		return
	}

	if !isValidMFARecoveryCode(req.RecoveryCode) {
		response.Error(c, http.StatusBadRequest, "Invalid recovery code")
		return
	}

	err := h.service.MFAForgot(c.Request.Context(), MFAForgotInput{
		Email:        req.Email,
		Password:     req.Password,
		RecoveryCode: req.RecoveryCode,
		IP:           middleware.GetStringRequestIP(c),
		Location:     middleware.GetStringRequestLocation(c),
		UserAgent:    middleware.GetStringRequestUA(c),
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidCredentials):
			response.Error(c, http.StatusUnauthorized, "Invalid email, password or recovery code")
		case errors.Is(err, ErrMFANotEnabled):
			response.Error(c, http.StatusConflict, "MFA is not enabled")
		case errors.Is(err, ErrMFAInvalidRecoveryCode):
			response.Error(c, http.StatusBadRequest, "Invalid recovery code")
		default:
			response.Error(c, http.StatusInternalServerError, "Failed to recover the MFA account")
		}
		return
	}

	response.Success(c, "MFA disabled successfully", nil)
}

func (h *handler) HandleResetPasswordInit(c *gin.Context) {
	var req resetPasswordInitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := validateEmail(req.Email); err != nil {
		response.Error(c, http.StatusBadRequest, emailValidationMessage(err))
		return
	}

	input := ResetPasswordInitInput{
		Email:     req.Email,
		IP:        middleware.GetStringRequestIP(c),
		Location:  middleware.GetStringRequestLocation(c),
		UserAgent: middleware.GetStringRequestUA(c),
	}

	if err := h.service.ResetPasswordInit(c.Request.Context(), input); err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to initiate password reset")
		return
	}

	response.Success(c, "If an account exists for this email, further instructions will be sent to it", nil)
}

func (h *handler) HandleResetPasswordVerify(c *gin.Context) {
	var req resetPasswordVerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	input := ResetPasswordVerifyInput{
		RID:       req.RID,
		IP:        middleware.GetStringRequestIP(c),
		UserAgent: middleware.GetStringRequestUA(c),
	}

	if err := h.service.ResetPasswordVerify(c.Request.Context(), input); err != nil {
		switch {
		case errors.Is(err, ErrResetRIDNotFound):
			response.Error(c, http.StatusBadRequest, "Reset link is invalid or expired")
		case errors.Is(err, ErrResetRIDMismatch):
			response.Error(c, http.StatusBadRequest, "Password reset must be done on the same internet connection and browser used to request it")
		default:
			response.Error(c, http.StatusInternalServerError, "Failed to verify password reset")
		}
		return
	}

	response.Success(c, "Reset link verified successfully", nil)
}

func (h *handler) HandleResetPasswordComplete(c *gin.Context) {
	var req resetPasswordCompleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if !isValidPassword(req.Password) {
		response.Error(c, http.StatusBadRequest, passwordValidationMessage())
		return
	}

	input := ResetPasswordCompleteInput{
		RID:       req.RID,
		Password:  req.Password,
		IP:        middleware.GetStringRequestIP(c),
		Location:  middleware.GetStringRequestLocation(c),
		UserAgent: middleware.GetStringRequestUA(c),
	}

	if err := h.service.ResetPasswordComplete(c.Request.Context(), input); err != nil {
		switch {
		case errors.Is(err, ErrResetRIDNotFound):
			response.Error(c, http.StatusBadRequest, "Reset link is invalid or expired")
		case errors.Is(err, ErrPasswordUnchanged):
			response.Error(c, http.StatusBadRequest, "New password must be different from the current password")
		default:
			response.Error(c, http.StatusInternalServerError, "Failed to reset password")
		}
		return
	}

	response.Success(c, "Password reset successfully", nil)
}

func validateEmail(raw string) error {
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

func emailValidationMessage(err error) string {
	switch {
	case errors.Is(err, errEmailAliasNotAllowed):
		return "Email aliases are not allowed"
	case errors.Is(err, errEmailMustBeLowercase):
		return "Email must be lowercase"
	default:
		return "Invalid email address"
	}
}

func validateCreateUser(req createUserRequest) error {
	if !isValidName(req.FirstName) {
		return errFirstNameInvalid
	}
	if !isValidName(req.LastName) {
		return errLastNameInvalid
	}
	if !isValidUsername(req.Username) {
		return errUsernameInvalid
	}
	if !isValidPassword(req.Password) {
		return errPasswordInvalid
	}

	return nil
}

func isValidName(name string) bool {
	length := utf8.RuneCountInString(name)
	if length < minNameLength || length > maxNameLength {
		return false
	}
	if name != strings.TrimSpace(name) {
		return false
	}

	hasLetter := false
	for _, r := range name {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case unicode.IsMark(r), r == ' ', r == '-', r == '\'':
		default:
			return false
		}
	}

	return hasLetter
}

func isValidUsername(username string) bool {
	length := utf8.RuneCountInString(username)
	if length < minUsernameLength || length > maxUsernameLength {
		return false
	}

	for _, r := range username {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
		default:
			return false
		}
	}

	return true
}

func isValidPassword(password string) bool {
	length := utf8.RuneCountInString(password)
	if length < minPasswordLength || length > maxPasswordLength {
		return false
	}

	var hasLower, hasUpper, hasDigit, hasSpecial bool
	for _, r := range password {
		switch {
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsDigit(r):
			hasDigit = true
		case unicode.IsSpace(r):
		default:
			hasSpecial = true
		}
	}

	return hasLower && hasUpper && hasDigit && hasSpecial
}

func isValidMFADeviceName(name string) bool {
	length := utf8.RuneCountInString(name)
	if length < 1 || length > maxMFADeviceNameLength {
		return false
	}

	return name == strings.TrimSpace(name)
}

func isValidSessionID(id string) bool {
	if len(id) != 24 {
		return false
	}

	for i := 0; i < len(id); i++ {
		switch {
		case id[i] >= '0' && id[i] <= '9', id[i] >= 'a' && id[i] <= 'f':
		default:
			return false
		}
	}

	return true
}

func isValidMFACode(code string) bool {
	if len(code) != 6 {
		return false
	}

	for i := 0; i < len(code); i++ {
		if code[i] < '0' || code[i] > '9' {
			return false
		}
	}

	return true
}

func isValidMFAPassword(password string) bool {
	length := utf8.RuneCountInString(password)
	return length >= 1 && length <= maxPasswordLength
}

func isValidMFARecoveryCode(code string) bool {
	return len(code) == recoveryCodeLength
}

func createUserValidationMessage(err error) string {
	switch {
	case errors.Is(err, errFirstNameInvalid):
		return fmt.Sprintf(
			"First name must be %d-%d characters and contain only letters, spaces, hyphens and apostrophes",
			minNameLength, maxNameLength,
		)
	case errors.Is(err, errLastNameInvalid):
		return fmt.Sprintf(
			"Last name must be %d-%d characters and contain only letters, spaces, hyphens and apostrophes",
			minNameLength, maxNameLength,
		)
	case errors.Is(err, errUsernameInvalid):
		return usernameValidationMessage()
	case errors.Is(err, errPasswordInvalid):
		return passwordValidationMessage()
	default:
		return "Invalid request body"
	}
}

func usernameValidationMessage() string {
	return fmt.Sprintf(
		"Username must be %d-%d characters and contain only letters, numbers and underscores",
		minUsernameLength, maxUsernameLength,
	)
}

func passwordValidationMessage() string {
	return fmt.Sprintf(
		"Password must be %d-%d characters and include an uppercase letter, a lowercase letter, a number and a special character",
		minPasswordLength, maxPasswordLength,
	)
}
