// Package system serves the endpoints that belong to the platform: health
// probes, the tracking snippet, the public configuration and the setup check.
package system

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
)

const (
	trackingCacheControl = "public, max-age=3600"
	configCacheControl   = "public, max-age=300"
	setupCheckFailed     = "Failed to check the setup state"
)

// HealthChecker confirms that every database pool answers a query.
type HealthChecker interface {
	Check(ctx context.Context) database.Health
}

// AdminFinder reports whether any admin account exists, whatever its status.
type AdminFinder interface {
	AdminExists(ctx context.Context) (bool, error)
}

// Settings is the environment the endpoints expose.
type Settings struct {
	TrackingScript     string
	TurnstileSiteKey   string
	TurnstileSecretKey string
	GoogleClientID     string
	GoogleClientSecret string
}

// Deps are what the endpoints need. NewLogger creates a module logger
// (logging.New).
type Deps struct {
	Settings  Settings
	Health    HealthChecker
	Admins    AdminFinder
	NewLogger func(module string) *zap.Logger
}

type handlers struct {
	Deps
	healthLogger    *zap.Logger
	readinessLogger *zap.Logger
	setupLogger     *zap.Logger
}

// Register adds the platform endpoints. All of them are public: probes carry
// no session, and the rest is needed before anyone can sign in.
func Register(r *httpx.Router, deps Deps) {
	h := &handlers{
		Deps:            deps,
		healthLogger:    deps.NewLogger("api.health"),
		readinessLogger: deps.NewLogger("api.health.readiness"),
		setupLogger:     deps.NewLogger("api.setup-check"),
	}
	r.Get(httpx.Public, "/api/health", h.health)
	r.Get(httpx.Public, "/api/health/liveness", h.liveness)
	r.Get(httpx.Public, "/api/health/readiness", h.readiness)
	r.Get(httpx.Public, "/api/tracking", h.tracking)
	r.Get(httpx.Public, "/api/config/turnstile", h.turnstile)
	r.Get(httpx.Public, "/api/config/google", h.google)
	r.Get(httpx.Public, "/api/setup/check", h.setupCheck)
	registerSchemas(r)
}

func timestamp() string {
	return isotime.Format(time.Now())
}

type healthChecks struct {
	_           struct{} `description:"Per-component results of the health probe (database writer, application)."`
	Database    bool     `json:"database" description:"True when the health probe could answer a query on the writer database." example:"true" required:"true"`
	Application *bool    `json:"application,omitempty" description:"Liveness of the application process itself on the health probe; true while the process answers." example:"true"`
}

type healthBody struct {
	_         struct{}      `description:"Health probe answer: status text, UTC timestamp and per-component checks; also used for 503 answers."`
	Status    string        `json:"status" example:"Lipowa 5/1" required:"true" description:"Probe status: healthy, degraded or unhealthy for the health probe; alive for liveness; ready or not_ready for readiness."`
	Timestamp string        `json:"timestamp" example:"2025-01-15T10:30:00.000Z" required:"true" description:"When the probe answered, as an ISO 8601 date-time in UTC."`
	Checks    *healthChecks `json:"checks,omitempty" description:"Per-component health results of the health probe (database, application); see the health schema."`
}

// health checks both liveness and readiness. A failing reader degrades
// the answer but does not fail it: reads fall back to the writer.
func (h *handlers) health(c *gin.Context) {
	now := timestamp()
	alive := true
	databaseOK, degraded := h.checkDatabase(c.Request.Context(), h.healthLogger, "Database health check failed")

	status, code := "healthy", http.StatusOK
	switch {
	case !databaseOK:
		status, code = "unhealthy", http.StatusServiceUnavailable
	case degraded:
		status = "degraded"
	}
	httpx.WriteJSON(c.Writer, code, healthBody{
		Status: status, Timestamp: now,
		Checks: &healthChecks{Database: databaseOK, Application: &alive},
	})
}

// checkDatabase checks the writer and every reader and reports whether the
// writer answered and whether any reader failed. Which pool failed and why
// goes to the log, one line per pool.
func (h *handlers) checkDatabase(ctx context.Context, logger *zap.Logger, message string) (writerOK, degraded bool) {
	health := h.Health.Check(ctx)
	for _, failed := range health.Failed() {
		logging.FromContext(ctx, logger).Error(message, zap.Any("pool", failed.Pool), zap.Error(failed.Err))
	}
	return health.OK(), health.Degraded()
}

// liveness reports that the process is running; it checks no dependency.
func (h *handlers) liveness(c *gin.Context) {
	httpx.WriteJSON(c.Writer, http.StatusOK, healthBody{Status: "alive", Timestamp: timestamp()})
}

// readiness reports whether the application can serve traffic. A failing
// reader degrades but does not fail readiness (reads fall back to the
// writer); a failing writer is not ready.
func (h *handlers) readiness(c *gin.Context) {
	now := timestamp()
	databaseOK, degraded := h.checkDatabase(c.Request.Context(), h.readinessLogger, "Database readiness check failed")

	status, code := "ready", http.StatusOK
	switch {
	case !databaseOK:
		status, code = "not_ready", http.StatusServiceUnavailable
	case degraded:
		status = "degraded"
	}
	httpx.WriteJSON(c.Writer, code, healthBody{
		Status: status, Timestamp: now, Checks: &healthChecks{Database: databaseOK},
	})
}

// tracking serves the operator's analytics snippet as a same-origin script.
// An unset variable serves an empty script.
func (h *handlers) tracking(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	c.Writer.Header().Set("Cache-Control", trackingCacheControl)
	_, _ = c.Writer.Write([]byte(h.Settings.TrackingScript))
}

type turnstileBody struct {
	_       struct{} `description:"Public Turnstile configuration: site key and whether captcha is enabled."`
	SiteKey *string  `json:"siteKey" example:"1x00000000000000000000AA" required:"true" description:"The public Turnstile site key; null when the captcha is off."`
	Enabled bool     `json:"enabled" example:"true" required:"true" description:"Whether the Turnstile captcha is switched on for the sign-in and registration forms."`
}

func (h *handlers) turnstile(c *gin.Context) {
	body := turnstileBody{Enabled: h.Settings.TurnstileSiteKey != "" && h.Settings.TurnstileSecretKey != ""}
	if h.Settings.TurnstileSiteKey != "" {
		body.SiteKey = &h.Settings.TurnstileSiteKey
	}
	c.Writer.Header().Set("Cache-Control", configCacheControl)
	httpx.WriteJSON(c.Writer, http.StatusOK, body)
}

type googleBody struct {
	_       struct{} `description:"Public Google sign-in configuration: client id and whether Google sign-in is enabled."`
	Enabled bool     `json:"enabled" example:"true" required:"true" description:"Whether sign-in with Google is switched on for the login page."`
}

func (h *handlers) google(c *gin.Context) {
	c.Writer.Header().Set("Cache-Control", configCacheControl)
	httpx.WriteJSON(c.Writer, http.StatusOK, googleBody{
		Enabled: h.Settings.GoogleClientID != "" && h.Settings.GoogleClientSecret != "",
	})
}

type setupBody struct {
	_          struct{} `description:"Setup check answer: needsSetup and hasAdmin flags for first-admin registration."`
	NeedsSetup bool     `json:"needsSetup" description:"True when no administrator account exists yet and first-admin registration is offered." example:"true" required:"true"`
	HasAdmin   bool     `json:"hasAdmin" description:"True when at least one administrator account already exists, so first-admin registration is closed." example:"true" required:"true"`
}

// setupCheck tells the login page whether first-admin setup is needed.
func (h *handlers) setupCheck(c *gin.Context) {
	adminExists, err := h.Admins.AdminExists(c.Request.Context())
	if err != nil {
		logging.FromContext(c.Request.Context(), h.setupLogger).Error("Failed to check admin existence", zap.Error(err))
		httpx.WriteError(c.Writer, http.StatusInternalServerError, setupCheckFailed)
		return
	}

	logging.FromContext(c.Request.Context(), h.setupLogger).Info("Checked if admin user exists", zap.Any("adminExists", adminExists))
	httpx.WriteJSON(c.Writer, http.StatusOK, setupBody{NeedsSetup: !adminExists, HasAdmin: adminExists})
}
