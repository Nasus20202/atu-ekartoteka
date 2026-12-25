package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/auth/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
)

const (
	invalidCredentialsMessage = "Invalid email or password"
	signInFailedMessage       = "Failed to sign in"
	sessionFailedMessage      = "Failed to refresh the session"
)

// readSession answers the session of the cookie with the forced password
// change read from the database, ends the session of a deleted account and
// re-issues the cookie once a day so an active user stays signed in.
func (h *handlers) readSession(c *gin.Context) {
	current, ok := h.Sessions.Read(c.Request)
	if !ok {
		writeNoSession(c)
		return
	}
	identity, exists, err := h.Service.RefreshSession(c.Request.Context(), current.UserID)
	if err != nil {
		logging.FromContext(c.Request.Context(), h.logger).Error("Session refresh failed", zap.Error(err), zap.Any("user_id", current.UserID))
		httpx.WriteErrorCode(c, http.StatusInternalServerError, sessionFailedMessage, httpx.CodeFailed)
		return
	}
	if !exists {
		h.Sessions.SignOut(c.Writer)
		writeNoSession(c)
		return
	}
	refreshed, err := h.Sessions.Refresh(c.Writer, current, toSessionIdentity(identity))
	if err != nil {
		logging.FromContext(c.Request.Context(), h.logger).Error("Session refresh failed", zap.Error(err), zap.Any("user_id", current.UserID))
		refreshed = current
	}
	writeSession(c, refreshed, identity.MustChangePassword)
}

type loginRequest struct {
	Email          string `json:"email" description:"The e-mail address of the account." example:"anna@example.com" required:"true"`
	Password       string `json:"password" description:"The account password as a JSON string, exactly as typed by the user at sign-in." example:"SekretneHaslo1!" required:"true"`
	TurnstileToken string `json:"turnstileToken,omitempty" description:"The Turnstile token of the sign-in form." example:"1x00000000000000000000AA"`
	TotpCode       string `json:"totpCode,omitempty" description:"The 6-digit TOTP code or a recovery code when 2FA is enabled." example:"123456"`
}

// login signs in with email and password. Every refusal gets the same
// answer, so it does not reveal which check failed. When 2FA is enabled and
// no second factor was supplied, it answers with the totp-required code.
func (h *handlers) login(c *gin.Context) {
	var body loginRequest
	if err := httpx.BindJSONValue(c, &body); err != nil {
		httpx.WriteErrorCode(c, http.StatusUnauthorized, invalidCredentialsMessage, httpx.CodeInvalidCredentials)
		return
	}
	identity, result, err := h.Service.Login(c.Request.Context(), usecase.LoginInput{
		Email: body.Email, Password: body.Password, TurnstileToken: body.TurnstileToken,
		TotpCode: body.TotpCode,
	})
	if err != nil {
		logging.FromContext(c.Request.Context(), h.logger).Error("Sign-in failed", zap.Error(err))
		httpx.WriteErrorCode(c, http.StatusInternalServerError, signInFailedMessage, httpx.CodeFailed)
		return
	}
	if result == usecase.LoginTotpRequired {
		httpx.WriteErrorCode(c, http.StatusUnauthorized, invalidCredentialsMessage, httpx.CodeTotpRequired)
		return
	}
	if result != usecase.LoginSuccess {
		httpx.WriteErrorCode(c, http.StatusUnauthorized, invalidCredentialsMessage, httpx.CodeInvalidCredentials)
		return
	}
	h.signIn(c, identity)
}

// signIn sets the session cookie and answers the session.
func (h *handlers) signIn(c *gin.Context, identity usecase.Identity) {
	current, err := h.Sessions.SignIn(c.Writer, toSessionIdentity(identity))
	if err != nil {
		logging.FromContext(c.Request.Context(), h.logger).Error("Sign-in failed", zap.Error(err), zap.Any("user_id", identity.UserID))
		httpx.WriteErrorCode(c, http.StatusInternalServerError, signInFailedMessage, httpx.CodeFailed)
		return
	}
	writeSession(c, current, identity.MustChangePassword)
}

func (h *handlers) logout(c *gin.Context) {
	h.Sessions.SignOut(c.Writer)
	c.Writer.WriteHeader(http.StatusNoContent)
}
