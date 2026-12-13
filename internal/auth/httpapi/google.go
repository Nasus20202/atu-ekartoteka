package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/auth/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/weburl"
)

const (
	googleFlowPurpose     = "google-sign-in"
	googleFlowCookie      = "ekartoteka_google"
	googleFlowCookieHTTPS = "__Host-ekartoteka_google"
	googleFlowLifetime    = 10 * time.Minute
	googleNotConfigured   = "Not found"
	googleFailedTarget    = "/login?error=AccessDenied"
	callbackURLParam      = "callbackUrl"
)

func (h *handlers) flowCookieName() (string, bool) {
	if strings.HasPrefix(h.Sessions.Origin(), "https:") {
		return googleFlowCookieHTTPS, true
	}
	return googleFlowCookie, false
}

func (h *handlers) setFlowCookie(w http.ResponseWriter, value string, maxAge int) {
	name, secure := h.flowCookieName()
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // G124: Secure follows the origin; it cannot be set on plain-HTTP development // nosemgrep: go.lang.security.audit.net.cookie-missing-secure.cookie-missing-secure -- Secure is set from the configured origin (m.secure equivalent in this handler)
		Name: name, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode,
	})
}

// startGoogle sends the browser to Google. The flow secrets and the page to
// open afterwards travel in a sealed, short-lived cookie.
func (h *handlers) startGoogle(c *gin.Context) {
	if !h.Service.GoogleEnabled() {
		httpx.WriteError(c.Writer, http.StatusNotFound, googleNotConfigured)
		return
	}
	callbackPath, ok := weburl.SafeCallbackPath(c.Query(callbackURLParam))
	if !ok {
		callbackPath = weburl.DefaultAfterLoginPath
	}
	flow, address, err := h.Service.StartGoogleSignIn(c.Request.Context(), callbackPath)
	if err != nil {
		http.Redirect(c.Writer, c.Request, googleFailedTarget, http.StatusFound)
		return
	}
	sealed, err := h.Sessions.Seal(googleFlowPurpose, flow, googleFlowLifetime)
	if err != nil {
		logging.FromContext(c.Request.Context(), h.logger).Error("Google sign-in could not start", zap.Error(err))
		http.Redirect(c.Writer, c.Request, googleFailedTarget, http.StatusFound)
		return
	}
	h.setFlowCookie(c.Writer, sealed, int(googleFlowLifetime.Seconds()))
	http.Redirect(c.Writer, c.Request, address, http.StatusFound) // the authorization endpoint of the configured issuer
}

// finishGoogle is the redirect URI registered at Google.
func (h *handlers) finishGoogle(c *gin.Context) {
	var flow usecase.GoogleFlow
	name, _ := h.flowCookieName()
	cookie, err := c.Request.Cookie(name)
	if err == nil {
		err = h.Sessions.Open(googleFlowPurpose, cookie.Value, &flow)
	}
	h.setFlowCookie(c.Writer, "", -1)
	query := c.Request.URL.Query()
	if err != nil || !h.Service.GoogleEnabled() || query.Get("error") != "" {
		logging.FromContext(c.Request.Context(), h.logger).Warn("Google sign-in refused: no matching sign-in or an error from Google", zap.Any("googleError", query.Get("error")))
		http.Redirect(c.Writer, c.Request, googleFailedTarget, http.StatusFound)
		return
	}
	identity, ok := h.Service.FinishGoogleSignIn(c.Request.Context(), flow, query.Get("state"), query.Get("code"))
	if !ok {
		http.Redirect(c.Writer, c.Request, googleFailedTarget, http.StatusFound)
		return
	}
	if _, err := h.Sessions.SignIn(c.Writer, toSessionIdentity(identity)); err != nil {
		logging.FromContext(c.Request.Context(), h.logger).Error("Sign-in failed", zap.Error(err), zap.Any("user_id", identity.UserID))
		http.Redirect(c.Writer, c.Request, googleFailedTarget, http.StatusFound)
		return
	}
	target, safe := weburl.SafeCallbackPath(flow.CallbackPath)
	if !safe {
		target = weburl.DefaultAfterLoginPath
	}
	http.Redirect(c.Writer, c.Request, target, http.StatusFound)
}
