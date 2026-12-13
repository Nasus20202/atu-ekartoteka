package httpx

import (
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Route describes a registered route for the listing.
type Route struct {
	Method  string
	Path    string
	Policy  string
	Attempt string
}

// Router registers routes on a Gin engine. Every route has an access policy,
// which the router enforces before the handler runs. Middleware must be
// added with Use before the first route is registered.
type Router struct {
	auth     Authenticator
	admins   AdminChecker
	logger   *zap.Logger
	engine   *gin.Engine
	fallback gin.HandlerFunc
	routes   []Route
	schemas  map[schemaKey]RouteSchema
}

var ginModeOnce sync.Once

func setGinMode() {
	ginModeOnce.Do(func() { gin.SetMode(gin.ReleaseMode) })
}

// NewRouter creates a router. The logger receives the "attempt" warnings of
// the Admin policy.
func NewRouter(auth Authenticator, admins AdminChecker, logger *zap.Logger) *Router {
	setGinMode()
	rt := &Router{
		auth:     auth,
		admins:   admins,
		logger:   logger,
		fallback: func(c *gin.Context) { http.NotFound(c.Writer, c.Request) },
	}
	rt.engine = gin.New()
	// No proxy is trusted until TrustProxies names one, so a client cannot
	// pick its own address with X-Forwarded-For.
	_ = rt.engine.SetTrustedProxies(nil)
	rt.engine.HandleMethodNotAllowed = true
	rt.engine.RedirectTrailingSlash = false
	rt.engine.RedirectFixedPath = false
	rt.engine.Use(rt.sessionResolver())
	rt.engine.NoRoute(func(c *gin.Context) { rt.fallback(c) })
	rt.engine.NoMethod(rt.noMethod)
	return rt
}

// noMethod answers a wrong-method API request with 405 (Gin has already set
// the Allow header); anything else goes to the fallback.
func (rt *Router) noMethod(c *gin.Context) {
	if strings.HasPrefix(c.Request.URL.Path, apiPrefix) {
		c.AbortWithStatus(http.StatusMethodNotAllowed)
		return
	}
	rt.fallback(c)
}

// Use adds a Gin middleware around every request, routed or not. It must be
// called before any route is registered.
// TrustProxies names the proxies (addresses or CIDR ranges) whose
// X-Forwarded-For header gives the client address; the client is the
// nearest address in that header that is not a trusted proxy. With none,
// the client is the address of the connection.
func (rt *Router) TrustProxies(proxies []string) error {
	return rt.engine.SetTrustedProxies(proxies)
}

func (rt *Router) Use(middleware gin.HandlerFunc) {
	rt.engine.Use(middleware)
}

// Fallback sets the handler of requests no route matches (the page shell).
func (rt *Router) Fallback(handler gin.HandlerFunc) {
	rt.fallback = handler
}

// Handle registers a handler for a method and a Gin path with its access
// policy, for example "/api/admin/votings/:votingId".
func (rt *Router) Handle(policy Policy, method, path string, handlers ...gin.HandlerFunc) {
	if policy.access == accessUnset {
		panic(fmt.Sprintf("httpx: route %q registered without an access policy", method+" "+path))
	}
	if method == "" {
		panic(fmt.Sprintf("httpx: route %q registered without a method", path))
	}
	if !strings.HasPrefix(path, "/") || strings.ContainsAny(path, "{}") {
		panic(fmt.Sprintf("httpx: route path %q must start with / and use Gin :param and *wildcard segments", path))
	}
	rt.routes = append(rt.routes, Route{Method: method, Path: path, Policy: policy.String(), Attempt: policy.attempt})
	guard := rt.guard(policy)
	chain := append([]gin.HandlerFunc{guard}, handlers...)
	rt.engine.Handle(method, path, chain...)
	if method == http.MethodGet {
		rt.engine.Handle(http.MethodHead, path, chain...)
	}
}

// Get registers a GET (and HEAD) route.
func (rt *Router) Get(policy Policy, path string, handlers ...gin.HandlerFunc) {
	rt.Handle(policy, http.MethodGet, path, handlers...)
}

// Post registers a POST route.
func (rt *Router) Post(policy Policy, path string, handlers ...gin.HandlerFunc) {
	rt.Handle(policy, http.MethodPost, path, handlers...)
}

// Put registers a PUT route.
func (rt *Router) Put(policy Policy, path string, handlers ...gin.HandlerFunc) {
	rt.Handle(policy, http.MethodPut, path, handlers...)
}

// Patch registers a PATCH route.
func (rt *Router) Patch(policy Policy, path string, handlers ...gin.HandlerFunc) {
	rt.Handle(policy, http.MethodPatch, path, handlers...)
}

// Delete registers a DELETE route.
func (rt *Router) Delete(policy Policy, path string, handlers ...gin.HandlerFunc) {
	rt.Handle(policy, http.MethodDelete, path, handlers...)
}

// Routes lists every registered route with its policy.
func (rt *Router) Routes() []Route {
	return append([]Route{}, rt.routes...)
}

// ServeHTTP implements http.Handler.
func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rt.engine.ServeHTTP(w, r)
}

// sessionResolver resolves the session lazily before any other middleware.
func (rt *Router) sessionResolver() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request = WithSessionResolver(c.Request, rt.auth)
		c.Next()
	}
}

const apiPrefix = "/api/"
