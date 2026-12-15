package app

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The API sends no CORS headers: the SPA is served from the same origin, and
// cross-site writes are refused by the cross-origin check. A foreign origin
// therefore cannot read responses, even for a preflight request.
func TestAPIHasNoCORSHeaders(t *testing.T) {
	c, _ := newAuthServer(t)
	const foreign = "https://evil.example"

	for _, method := range []string{http.MethodGet, http.MethodOptions} {
		req, err := http.NewRequestWithContext(context.Background(), method, c.base+"/api/account/me", nil)
		require.NoError(t, err)
		req.Header.Set("Origin", foreign)
		req.Header.Set("Access-Control-Request-Method", http.MethodPost)
		req.Header.Set("Access-Control-Request-Headers", "content-type")
		res, err := c.http.Do(req)
		require.NoError(t, err)
		_ = res.Body.Close()

		for name := range res.Header {
			assert.NotContains(t, name, "Access-Control-", "%s %s answered %s", method, "/api/account/me", name)
		}
	}
}
