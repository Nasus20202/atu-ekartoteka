// Package httpapi serves the account endpoints: the session and the public
// forms under /api/auth/, and the signed-in user's account under
// /api/account/.
package httpapi

import (
	"net/http"
	"reflect"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/auth/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/session"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

// Sessions issues, reads and ends session cookies (platform/session.Manager).
type Sessions interface {
	Read(r *http.Request) (session.Session, bool)
	SignIn(w http.ResponseWriter, id session.Identity) (session.Session, error)
	Refresh(w http.ResponseWriter, s session.Session, id session.Identity) (session.Session, error)
	SignOut(w http.ResponseWriter)
	Seal(purpose string, v any, ttl time.Duration) (string, error)
	Open(purpose, token string, v any) error
	Origin() string
}

// Deps are what the endpoints need.
type Deps struct {
	Service  *usecase.Service
	Sessions Sessions
	Logger   func(module string) *zap.Logger
}

type handlers struct {
	Deps
	logger *zap.Logger
}

const (
	moduleAuth = "auth"
)

// Register adds the account endpoints.
func Register(r *httpx.Router, deps Deps) {
	h := &handlers{Deps: deps, logger: deps.Logger(moduleAuth)}

	r.Get(httpx.Public, "/api/auth/session", h.readSession)
	r.Post(httpx.Public, "/api/auth/session", h.refreshSession)
	r.Post(httpx.Public, "/api/auth/login", httpx.RateLimit(600, 60, "email"), h.login)
	r.Post(httpx.Public, "/api/auth/logout", h.logout)
	r.Get(httpx.Public, "/api/auth/google", h.startGoogle)
	r.Get(httpx.Public, "/api/auth/callback/google", h.finishGoogle)

	// The edge allows 10 registrations a minute per client; a burst of the
	// same size keeps several people behind one address (an office, CI) working.
	r.Post(httpx.Public, "/api/auth/register", httpx.RateLimit(10, 10, "email"), h.register)
	r.Post(httpx.Public, "/api/auth/password/forgot", httpx.RateLimit(4, 2, "email"), h.forgotPassword)
	r.Post(httpx.Public, "/api/auth/password/reset", httpx.RateLimit(8, 4, ""), h.resetPassword)
	r.Post(httpx.Public, "/api/auth/email/verify", httpx.RateLimit(8, 4, ""), h.verifyEmail)

	r.Get(httpx.User, "/api/account/me", h.me)
	r.Patch(httpx.User, "/api/account/profile", h.updateProfile)
	r.Post(httpx.User, "/api/account/verification", h.resendVerification)
	registerSchemas(r)
}

// sessionBody is the answer of the session endpoints.
type sessionBody struct {
	_       struct{}    `description:"Current session answer: the signed-in user id, the mustChangePassword hint and the cookie expiry (UTC ISO date-time)."`
	User    sessionUser `json:"user" description:"The account this section describes; see the user schema for its fields." required:"true"`
	Expires string      `json:"expires" example:"2025-01-15T10:30:00.000Z" required:"true" description:"When the session cookie expires, as an ISO date-time in UTC."`
}

type sessionUser struct {
	_                  struct{} `description:"Session identity carried by the cookie: account id and the mustChangePassword redirect hint (never authorization)."`
	ID                 string   `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	MustChangePassword bool     `json:"mustChangePassword" description:"True when the account must set a new password at next sign-in (initial or forced change); authorization always re-reads this from the database." example:"true" required:"true"`
}

func writeSession(c *gin.Context, current session.Session) {
	c.JSON(http.StatusOK, sessionBody{
		User:    sessionUser{ID: current.UserID, MustChangePassword: current.MustChangePassword},
		Expires: isotime.Format(current.Expires),
	})
}

func writeNoSession(c *gin.Context) {
	c.JSON(http.StatusOK, nil)
}

func toSessionIdentity(id usecase.Identity) session.Identity {
	return session.Identity{UserID: id.UserID, MustChangePassword: id.MustChangePassword}
}

type emptyData struct{}

// registerSchemas documents every auth operation for the OpenAPI spec.
func registerSchemas(r *httpx.Router) {
	httpx.EnumTypes[reflect.TypeOf(users.Role(""))] = []string{"ADMIN", "TENANT"}
	httpx.EnumTypes[reflect.TypeOf(users.Status(""))] = []string{"PENDING", "APPROVED", "REJECTED"}
	httpx.EnumTypes[reflect.TypeOf(users.AuthMethod(""))] = []string{"CREDENTIALS", "GOOGLE"}

	noContent := httpx.RouteSchema{SuccessStatus: http.StatusNoContent}
	unused := httpx.RouteSchema{SuccessStatus: http.StatusFound}
	_ = unused
	r.RegisterSchema(http.MethodGet, "/api/auth/session", httpx.RouteSchema{
		OperationID: "getSession", Summary: "Read the current session",
		Description: "Public endpoint; no session is required. Answers the signed-in account from the session cookie without touching the database, re-issuing the cookie once a day; a null body means no session. The mustChangePassword flag is only a hint: authorization always re-reads the account from the database.",
		Response:    (*sessionBody)(nil),
		ErrorCodes:  []string{httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodPost, "/api/auth/session", httpx.RouteSchema{
		OperationID: "refreshSession", Summary: "Refresh the session from the database",
		Description: "Public endpoint; no session is required. Re-reads the account (including mustChangePassword) from the database and re-issues the cookie; a deleted account is signed out and answered with null.",
		Response:    (*sessionBody)(nil),
		ErrorCodes:  []string{httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodPost, "/api/auth/login", httpx.RouteSchema{
		OperationID: "login", Summary: "Sign in with e-mail and password",
		Description: "Public endpoint; no session is required. Sets the session cookie on success. Every refusal (unknown address, wrong password, malformed body) gets the same 401 invalid-credentials answer, so it does not reveal which check failed. Rate limited by Turnstile when configured.",
		Request:     loginRequest{}, Response: sessionBody{},
		ErrorCodes: []string{httpx.CodeInvalidCredentials, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodPost, "/api/auth/logout", httpx.RouteSchema{
		OperationID: "logout", Summary: "Sign out",
		Description:   "Public endpoint; no session is required. Clears the session cookie and always answers 204 (no content).",
		SuccessStatus: noContent.SuccessStatus,
	})
	r.RegisterSchema(http.MethodGet, "/api/auth/google", httpx.RouteSchema{
		OperationID: "startGoogleSignIn", Summary: "Start Google sign-in",
		Description:   "Public endpoint; no session is required. Redirects to Google with a PKCE S256 challenge, with state and nonce bound to the sealed flow cookie.",
		SuccessStatus: http.StatusFound,
		ErrorCodes:    []string{httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodGet, "/api/auth/callback/google", httpx.RouteSchema{
		OperationID: "finishGoogleSignIn", Summary: "Finish Google sign-in",
		Description:   "Public endpoint; no session is required. Verifies the Google callback (state, PKCE verifier, ID token), signs in or registers the account and redirects into the app; failures redirect to the login page with an error note.",
		SuccessStatus: http.StatusFound,
		ErrorCodes:    []string{httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodPost, "/api/auth/register", httpx.RouteSchema{
		OperationID: "register", Summary: "Register a new account",
		Description: "Public endpoint; no session is required. Creates the account and signs it in; requiresVerification tells whether the e-mail must be confirmed first. Answers 200 with a result object for every business outcome so the answer does not reveal existing addresses; malformed bodies get 422. The first account may claim the administrator role with isFirstAdmin.",
		Request:     registerRequest{}, Response: actionResult[registeredBody]{},
		ErrorCodes: []string{httpx.CodeInvalid, httpx.CodeValidation},
	})
	r.RegisterSchema(http.MethodPost, "/api/auth/password/forgot", httpx.RouteSchema{
		OperationID: "requestPasswordReset", Summary: "Request a password-reset e-mail",
		Description: "Public endpoint; no session is required. Sends a single-use reset link when the account exists and answers ok either way, so the response does not reveal registered addresses.",
		Request:     forgotPasswordRequest{}, Response: actionResult[emptyData]{},
		ErrorCodes: []string{httpx.CodeInvalid, httpx.CodeValidation},
	})
	r.RegisterSchema(http.MethodPost, "/api/auth/password/reset", httpx.RouteSchema{
		OperationID: "resetPassword", Summary: "Reset the password with a token",
		Description: "Public endpoint; no session is required. Consumes the single-use, expiring token from the reset e-mail and sets the new password; signing in afterwards is required.",
		Request:     resetPasswordRequest{}, Response: actionResult[emptyData]{},
		ErrorCodes: []string{httpx.CodeInvalid, httpx.CodeValidation},
	})
	r.RegisterSchema(http.MethodPost, "/api/auth/email/verify", httpx.RouteSchema{
		OperationID: "verifyEmail", Summary: "Confirm an e-mail address",
		Description: "Public endpoint; no session is required. Consumes the single-use, expiring verification token from the confirmation e-mail.",
		Request:     verifyEmailRequest{}, Response: actionResult[emptyData]{},
		ErrorCodes: []string{httpx.CodeInvalid, httpx.CodeValidation},
	})
	r.RegisterSchema(http.MethodGet, "/api/account/me", httpx.RouteSchema{
		OperationID: "getAccountMe", Summary: "Read the signed-in account as stored",
		Description: "Requires a signed-in session. Answers the caller account exactly as the database sees it (role, status, mustChangePassword); 401 when the account no longer exists.",
		Response:    usecase.Me{},
		ErrorCodes:  []string{httpx.CodeUnauthenticated, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodPatch, "/api/account/profile", httpx.RouteSchema{
		OperationID: "updateProfile", Summary: "Update name or password",
		Description: "Requires a signed-in session. Changes the display name and/or the password of the caller; changing the password requires the current one unless a forced change is pending on the account. Field types are checked one by one so a wrong type is ignored only where the rules say so.",
		Request:     profileRequest{}, Response: users.Dto{},
		ErrorCodes: []string{httpx.CodeInvalid, httpx.CodeValidation, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodPost, "/api/account/verification", httpx.RouteSchema{
		OperationID: "resendVerificationEmail", Summary: "Resend the verification e-mail",
		Description: "Requires a signed-in session. Sends a fresh single-use verification link to the caller's address; answers 400 when the address is already verified.",
		Response:    usecase.Resent{},
		ErrorCodes:  []string{httpx.CodeInvalid, httpx.CodeFailed},
	})
}
