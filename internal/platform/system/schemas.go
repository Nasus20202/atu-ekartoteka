package system

import (
	"net/http"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

func registerSchemas(r *httpx.Router) {
	r.RegisterSchema(http.MethodGet, "/api/health", httpx.RouteSchema{
		OperationID: "getHealth", Summary: "Health of the app and the database",
		Description: "Public probe. 200 healthy when the writer answers, 200 degraded when only a reader is down (reads fall back to the writer), 503 unhealthy when the writer is down.",
		Response:    healthBody{},
		ErrorCodes:  []string{httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodGet, "/api/health/liveness", httpx.RouteSchema{
		OperationID: "getLiveness", Summary: "Liveness probe",
		Description: "Public probe. Always answers alive while the process runs; checks no dependency.",
		Response:    healthBody{},
	})
	r.RegisterSchema(http.MethodGet, "/api/health/readiness", httpx.RouteSchema{
		OperationID: "getReadiness", Summary: "Readiness probe",
		Description: "Public probe. 200 ready when the writer answers, 200 degraded when only a reader is down, 503 not_ready when the writer is down.",
		Response:    healthBody{},
		ErrorCodes:  []string{httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodGet, "/api/tracking", httpx.RouteSchema{
		OperationID: "getTrackingScript", Summary: "Read the analytics snippet",
		Description: "Public endpoint; no session is required. Serves the configured tracking script as a same-origin script (empty when not configured).",
		Response:    "",
	})
	r.RegisterSchema(http.MethodGet, "/api/config/turnstile", httpx.RouteSchema{
		OperationID: "getTurnstileConfig", Summary: "Read the Turnstile configuration",
		Description: "Public endpoint; no session is required. The public site key and whether captcha is on, for the sign-in and registration forms.",
		Response:    turnstileBody{},
	})
	r.RegisterSchema(http.MethodGet, "/api/config/google", httpx.RouteSchema{
		OperationID: "getGoogleConfig", Summary: "Read the Google sign-in configuration",
		Description: "Public endpoint; no session is required. The Google client id and whether Google sign-in is on, for the login page.",
		Response:    googleBody{},
	})
	r.RegisterSchema(http.MethodGet, "/api/setup/check", httpx.RouteSchema{
		OperationID: "getSetupCheck", Summary: "Check whether setup is needed",
		Description: "Public endpoint; no session is required. Whether any administrator account exists yet (the login page offers first-admin registration only then).",
		Response:    setupBody{},
		ErrorCodes:  []string{httpx.CodeFailed},
	})
}
