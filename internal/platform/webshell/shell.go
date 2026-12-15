package webshell

import (
	"context"
	_ "embed" // the served favicon
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

//go:embed favicon.ico
var favicon []byte

const (
	indexFile = "index.html"
	// fallbackShell is served while WEB_DIR has no build, so the server
	// starts and the guards work before the SPA exists.
	fallbackShell = `<!doctype html><html lang="pl"><head><meta charset="utf-8"/>` +
		`<meta name="viewport" content="width=device-width, initial-scale=1"/>` +
		headStart + headEnd + `</head><body><div id="root"></div></body></html>`

	// RoleAdmin is the role of an administrator account.
	RoleAdmin = "ADMIN"
	// StatusApproved is the only account status that grants access.
	StatusApproved = "APPROVED"
)

// Account is what the page guards need to know about the caller.
type Account struct {
	Role               string
	Status             string
	MustChangePassword bool
}

// PageAccess reads the data the page guards need. Domain stores implement it.
type PageAccess interface {
	// FindAccount returns the role, status and forced password change of the
	// user as the database has them; found is false when the account no longer
	// exists.
	FindAccount(ctx context.Context, userID string) (account Account, found bool, err error)
	// DefaultApartmentID returns the first of the user's own apartments
	// (ordered by address, number, id); found is false when they have none.
	DefaultApartmentID(ctx context.Context, userID string) (id string, found bool, err error)
}

// Config says where the SPA build is and what the CSP depends on.
type Config struct {
	WebDir   string
	Security SecurityConfig
	// BrowserTelemetry announces /api/telemetry to the SPA in the page head.
	BrowserTelemetry bool
}

// Shell answers page requests and static files.
type Shell struct {
	webDir string
	csp    string
	// extraHead is added to every page's head (the telemetry announcement).
	extraHead string
	routes    Routes
	robots    string
	access    PageAccess
	admins    httpx.AdminChecker
	logger    *zap.Logger

	mu          sync.Mutex
	shell       string
	shellStamp  time.Time
	shellLoaded bool
}

// New creates the shell.
func New(cfg Config, access PageAccess, admins httpx.AdminChecker, logger *zap.Logger) *Shell {
	routes := LoadRoutes()
	return &Shell{
		webDir:    cfg.WebDir,
		csp:       ContentSecurityPolicy(cfg.Security),
		extraHead: browserTelemetryHead(cfg.BrowserTelemetry),
		routes:    routes,
		robots:    robotsBody(routes),
		access:    access,
		admins:    admins,
		logger:    logger,
	}
}

// Register installs the shell on the router: the security headers and proxy
// decisions around every request (robots.txt and the favicon are served by
// the middleware's static handling, not as routes), and the page handler
// for everything no route matches.
func Register(r *httpx.Router, shell *Shell) {
	r.Use(shell.Middleware)
	r.Fallback(shell.Serve)
}

// index returns index.html, re-read when the build changes.
func (s *Shell) index() string {
	path := filepath.Join(s.webDir, indexFile)
	info, err := os.Stat(path)

	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		if !s.shellLoaded || !s.shellStamp.IsZero() {
			s.logger.Warn("SPA build not found, serving the built-in shell", zap.Any("webDir", s.webDir))
		}
		s.shell, s.shellStamp, s.shellLoaded = fallbackShell, time.Time{}, true
		return s.shell
	}
	if s.shellLoaded && info.ModTime().Equal(s.shellStamp) {
		return s.shell
	}
	content, err := os.ReadFile(path) //nolint:gosec // G304: operator-configured directory
	if err != nil {
		panic(err)
	}
	s.shell, s.shellStamp, s.shellLoaded = string(content), info.ModTime(), true
	return s.shell
}

func (s *Shell) serveShell(w http.ResponseWriter, r *http.Request, route *Route, status int) {
	body := injectHead(s.index(), renderHead(route)+s.extraHead)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(status)
	if r.Method != http.MethodHead {
		_, _ = w.Write([]byte(body)) // nosemgrep: go.lang.security.audit.xss.no-direct-write-to-responsewriter.no-direct-write-to-responsewriter -- static shell with head values escaped via html.EscapeString in renderHead
	}
}
