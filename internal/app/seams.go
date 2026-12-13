package app

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	authapi "github.com/nasus20202/atu-ekartoteka/internal/auth/httpapi"
	dashboardapi "github.com/nasus20202/atu-ekartoteka/internal/dashboard/httpapi"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/config"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/cron"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/webshell"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
	votingapi "github.com/nasus20202/atu-ekartoteka/internal/voting/httpapi"
)

// Telemetry is what the telemetry package contributes once it is merged.
// The zero value disables it.
type Telemetry struct {
	// HTTPMiddleware wraps every request (server spans). Outermost. It takes
	// the router's pattern lookup, because the pattern of a fallback page is
	// not one Gin matched.
	HTTPMiddleware func(routePattern func(*http.Request) string) gin.HandlerFunc
	// DatabaseOptions carries database.WithQueryTracer(telemetry.QueryTracer()).
	DatabaseOptions []database.Option
	// TraceID returns the trace ID of the active span, for failed requests.
	TraceID httpx.TraceIDFunc
	// Shutdown flushes the exporters.
	Shutdown func(ctx context.Context) error

	// enabled starts the pool metrics and the database gauges.
	enabled bool
}

// Parts are the pieces built outside the platform core. Each field has a safe
// stand-in, so the server starts before the other parts are merged.
type Parts struct {
	// Authenticator reads the session cookie (platform/session).
	Authenticator httpx.Authenticator
	// AdminChecker reads the approved-admin rule from the database (auth/store).
	AdminChecker httpx.AdminChecker
	// PageAccess reads what the page guards need (users and apartments stores).
	PageAccess webshell.PageAccess
	// Jobs are the scheduled jobs (auth and voting domains).
	Jobs cron.Jobs
	// Register adds the routes of every domain: one httpapi.Register call each.
	Register func(r *httpx.Router)
	// CrossOrigin refuses unsafe cross-origin browser requests, trusting the
	// public origin of AUTH_URL. Without it no origin is trusted beyond the
	// request's own host.
	CrossOrigin gin.HandlerFunc
	// StickyWriter marks mutating clients to read from the writer for the
	// read-your-writes window; nil disables it.
	StickyWriter gin.HandlerFunc
}

// Shared are the platform services every domain may take as dependencies.
type Shared struct {
	// Metrics are the custom metric recorders (ekartoteka.auth, .email,
	// .import, .voting). Pass Metrics.EmailRecorder() to email.WithRecorder.
	Metrics telemetry.Recorders
}

// newShared creates the shared services. The recorders use the global meter
// provider, so they record nothing while telemetry is disabled.
func newShared() Shared {
	return Shared{Metrics: telemetry.NewRecorders(nil, logging.New("metrics"))}
}

const moduleCrossOrigin = "cross-origin"

// buildParts is the registration point of the stores behind the guards, the
// scheduled jobs and the domains' HTTP APIs. It fails when the session
// settings are not fit for production.
func buildParts(cfg config.Config, db *database.DB, shared Shared) (Parts, error) {
	sessions, err := newSessions(cfg, logging.New("session"))
	if err != nil {
		return Parts{}, err
	}
	crossOrigin, err := httpx.CrossOrigin(logging.New(moduleCrossOrigin), sessions.Origin())
	if err != nil {
		return Parts{}, err
	}
	auth := newAuthService(cfg, db, shared, sessions)
	voting := newVotingService(db, shared)
	dashboard := newDashboardService(db)
	return Parts{
		CrossOrigin:   crossOrigin,
		StickyWriter:  httpx.StickyWriter(sessions.SigningKey(), cfg.ReaderStickyWindow, sessions.Secure()),
		Authenticator: sessionAuthenticator{sessions: sessions},
		AdminChecker:  auth,
		PageAccess:    pageAccess{users: userstore.NewUsers(db)},
		Jobs: cron.Jobs{
			CleanupExpiredVerifications:  auth.CleanupExpiredVerifications,
			CleanupExpiredPasswordResets: auth.CleanupExpiredPasswordResets,
		},
		Register: func(r *httpx.Router) {
			authapi.Register(r, authapi.Deps{Service: auth, Sessions: sessions, Logger: logging.New})
			votingapi.Register(r, votingapi.Deps{Service: voting})
			dashboardapi.Register(r, dashboardapi.Deps{Service: dashboard})
			registerSettlements(r, db)
			registerHoa(r, db)
			registerAdmin(r, db)
			registerAdminUsers(r, db, shared)
			registerAdminSettings(r, db)
			registerSettlementImport(r, db, shared)
			registerImport(r, db, shared)
		},
	}, nil
}
