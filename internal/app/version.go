package app

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

// versionBody is the answer of the version endpoint.
type versionBody struct {
	Version string `json:"version" description:"The application version injected at build time from the git tag (for example 0.12.0), or dev in local builds." example:"0.12.0" required:"true"`
}

// registerVersion adds the public version endpoint: the SPA footer reads
// the displayed version from here, never from a build-time constant of
// its own.
func registerVersion(r *httpx.Router) {
	r.Get(httpx.Public, "/api/version", func(c *gin.Context) {
		httpx.WriteJSON(c.Writer, http.StatusOK, versionBody{Version: Version})
	})
	r.RegisterSchema(http.MethodGet, "/api/version", httpx.RouteSchema{
		OperationID: "getVersion", Summary: "Read the app version",
		Description: "Public endpoint; no session is required and no database is touched. Answers the version injected into the binary at build time from the git tag, which is the single source of truth for the release version.",
		Response:    versionBody{},
		ErrorCodes:  []string{httpx.CodeFailed},
	})
}
