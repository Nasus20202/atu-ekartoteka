// Package app wires the platform and every domain into one server.
package app

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/clock"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/config"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/swagger"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/system"
	systemstore "github.com/nasus20202/atu-ekartoteka/internal/platform/system/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/webshell"
)

// NewRouter builds the HTTP handler of the server: the middleware chain, the
// platform endpoints, the domains' routes and the page shell.
//
// Middleware order, outermost first: gzip, telemetry, panic recovery, the
// cross-origin check, request clock, then the security headers and proxy
// decisions of the shell.
func NewRouter(cfg config.Config, db *database.DB, parts Parts, telemetry Telemetry) *httpx.Router {
	router := httpx.NewRouter(parts.Authenticator, parts.AdminChecker, logging.New("auth.admin-guard"))
	if err := router.TrustProxies(cfg.TrustedProxies); err != nil {
		// Trusting no proxy is the safe fallback: client addresses are then
		// the proxy's, which only makes the per-address limits stricter.
		logging.New("http").Error("TRUSTED_PROXIES is not a list of addresses or CIDR ranges; trusting no proxy", zap.Error(err))
	}
	router.Use(httpx.Gzip())
	if parts.StickyWriter != nil {
		router.Use(parts.StickyWriter)
	}
	router.Use(httpx.RequestID())
	shell := webshell.New(webshell.Config{
		WebDir: cfg.WebDir,
		Security: webshell.SecurityConfig{
			TrackingOrigins: cfg.TrackingOrigins,
			Development:     cfg.IsDevelopment(),
		},
		BrowserTelemetry: telemetry.Browser != nil,
	}, parts.PageAccess, parts.AdminChecker, logging.New("webshell"))

	router.Use(httpx.AccessLog(logging.New("http"), func(c *gin.Context) string {
		return shell.Pattern(c.Request)
	}))
	if telemetry.HTTPMiddleware != nil {
		router.Use(telemetry.HTTPMiddleware())
	}
	router.Use(httpx.Recover(logging.New("http.recover"), telemetry.TraceID))
	router.Use(crossOriginOf(parts))
	router.Use(clock.Middleware(cfg.AllowFixedNow))
	webshell.Register(router, shell)

	system.Register(router, system.Deps{
		Settings: system.Settings{
			TrackingScript:     cfg.TrackingScript,
			TurnstileSiteKey:   cfg.Turnstile.SiteKey,
			TurnstileSecretKey: cfg.Turnstile.SecretKey,
			GoogleClientID:     cfg.Google.ClientID,
			GoogleClientSecret: cfg.Google.ClientSecret,
		},
		Health:    db,
		Admins:    systemstore.NewReads(db),
		NewLogger: logging.New,
	})

	registerVersion(router)
	registerBrowserTelemetry(router, telemetry.Browser)
	parts.Register(router)
	swagger.Register(router, Version)
	return router
}

func crossOriginOf(parts Parts) gin.HandlerFunc {
	if parts.CrossOrigin != nil {
		return parts.CrossOrigin
	}
	protect, _ := httpx.CrossOrigin(logging.New(moduleCrossOrigin)) // no origins to parse
	return protect
}
