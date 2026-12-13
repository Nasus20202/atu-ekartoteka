package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/auth/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

// actionBody is the whole result object the public account forms answer
// with status 200, so the answer never reveals whether an account exists.
type actionBody struct {
	OK    bool   `json:"ok"`
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
	Code  string `json:"code,omitempty"`
}

// actionResult is the typed form of actionBody for the OpenAPI spec.
type actionResult[T any] struct {
	OK    bool   `json:"ok" doc:"Whether the form succeeded."`
	Data  *T     `json:"data,omitempty" doc:"The result data when ok is true."`
	Error string `json:"error,omitempty" doc:"The refusal message when ok is false."`
	Code  string `json:"code,omitempty" doc:"The failure code when ok is false."`
}

type registeredBody struct {
	RequiresVerification bool `json:"requiresVerification" doc:"Whether the new account must confirm its e-mail address before signing in."`
}

// Request bodies of the forms, bound with Gin binding (BindJSON).

type registerRequest struct {
	Email          string `json:"email" doc:"The e-mail address of the new account." example:"anna@example.com"`
	Password       string `json:"password" doc:"The password; its rules are checked by the server."`
	Name           string `json:"name,omitempty" doc:"The display name of the account." example:"Anna Kowalska"`
	IsFirstAdmin   bool   `json:"isFirstAdmin,omitempty" doc:"Asks to create the first administrator when none exists yet."`
	TurnstileToken string `json:"turnstileToken,omitempty" doc:"The Turnstile token of the form."`
}

type forgotPasswordRequest struct {
	Email          string `json:"email" doc:"The address to send the reset link to." example:"anna@example.com"`
	TurnstileToken string `json:"turnstileToken,omitempty" doc:"The Turnstile token of the form."`
}

type resetPasswordRequest struct {
	Token          string `json:"token" doc:"The single-use reset token from the e-mail link."`
	Password       string `json:"password" doc:"The new password chosen for the account, as a JSON string; the password rules apply (length and strength)."`
	TurnstileToken string `json:"turnstileToken,omitempty" doc:"The Turnstile token of the form."`
}

type verifyEmailRequest struct {
	Token string `json:"token" doc:"The single-use verification token from the e-mail link."`
}

type profileRequest struct {
	Name            json.RawMessage `json:"name,omitempty" doc:"The new display name as a JSON string."`
	CurrentPassword json.RawMessage `json:"currentPassword,omitempty" doc:"The current password as a JSON string; required to change the password unless a forced change is pending."`
	NewPassword     json.RawMessage `json:"newPassword,omitempty" doc:"The new password as a JSON string."`
}

func writeAction(w http.ResponseWriter, ok bool, data any, code sharedusecase.Code, message string) {
	if !ok {
		httpx.WriteJSON(w, http.StatusOK, actionBody{Error: message, Code: string(code)})
		return
	}
	httpx.WriteJSON(w, http.StatusOK, actionBody{OK: true, Data: data})
}

func writeEmptyAction(w http.ResponseWriter, result sharedusecase.Result[*usecase.Nothing]) {
	writeAction(w, result.OK, nil, result.Code, result.Message)
}

// register creates the account and signs it in with the same answer.
func (h *handlers) register(c *gin.Context) {
	var body registerRequest
	if !httpx.BindJSON(c, &body) {
		return
	}
	result := h.Service.Register(c.Request.Context(), usecase.RegisterInput{
		Email: body.Email, Password: body.Password, Name: body.Name,
		IsFirstAdmin: body.IsFirstAdmin, TurnstileToken: body.TurnstileToken,
	})
	if !result.OK {
		writeAction(c.Writer, false, nil, result.Code, result.Message)
		return
	}
	if _, err := h.Sessions.SignIn(c.Writer, toSessionIdentity(result.Data.Identity)); err != nil {
		// The account exists; the user signs in by hand.
		logging.FromContext(c.Request.Context(), h.logger).Error("Sign-in after registration failed", zap.Error(err), zap.Any("user_id", result.Data.Identity.UserID))
	}
	writeAction(c.Writer, true, registeredBody{RequiresVerification: result.Data.RequiresVerification}, "", "")
}

func (h *handlers) forgotPassword(c *gin.Context) {
	var body forgotPasswordRequest
	if !httpx.BindJSON(c, &body) {
		return
	}
	writeEmptyAction(c.Writer, h.Service.RequestPasswordReset(c.Request.Context(), body.Email, body.TurnstileToken))
}

func (h *handlers) resetPassword(c *gin.Context) {
	var body resetPasswordRequest
	if !httpx.BindJSON(c, &body) {
		return
	}
	writeEmptyAction(c.Writer, h.Service.ResetPassword(c.Request.Context(), usecase.ResetPasswordInput{
		Token: body.Token, Password: body.Password, TurnstileToken: body.TurnstileToken,
	}))
}

func (h *handlers) verifyEmail(c *gin.Context) {
	var body verifyEmailRequest
	if !httpx.BindJSON(c, &body) {
		return
	}
	writeEmptyAction(c.Writer, h.Service.VerifyEmail(c.Request.Context(), body.Token))
}

// me answers the caller as the database sees them; 401 when the account
// no longer exists.
func (h *handlers) me(c *gin.Context) {
	identity, _ := httpx.Session(c.Request.Context())
	me, err := h.Service.FindMe(c.Request.Context(), identity.UserID)
	if err != nil {
		panic(err) // reported by the recovery middleware as a failed request
	}
	if me == nil {
		httpx.WriteError(c.Writer, http.StatusUnauthorized, httpx.AuthRequiredMessage)
		return
	}
	httpx.WriteJSON(c.Writer, http.StatusOK, me)
}

func (h *handlers) updateProfile(c *gin.Context) {
	var body profileRequest
	if !httpx.BindJSON(c, &body) {
		return
	}
	identity, _ := httpx.Session(c.Request.Context())
	httpx.WriteResult(c.Writer, h.Service.UpdateProfile(c.Request.Context(), identity.UserID, usecase.ProfileChanges{
		Name: body.Name, CurrentPassword: body.CurrentPassword, NewPassword: body.NewPassword,
	}))
}

func (h *handlers) resendVerification(c *gin.Context) {
	identity, _ := httpx.Session(c.Request.Context())
	httpx.WriteResult(c.Writer, h.Service.ResendVerification(c.Request.Context(), identity.UserID))
}
