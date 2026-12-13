package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

const (
	proxyAddress  = "10.0.0.7"
	clientAddress = "203.0.113.9"
	forgedAddress = "198.51.100.1"
)

func clientIPRouter(t *testing.T, proxies []string) *httpx.Router {
	t.Helper()
	router := httpx.NewRouter(httpx.AnonymousAuthenticator{}, httpx.DenyAdminChecker{}, zap.NewNop())
	require.NoError(t, router.TrustProxies(proxies))
	router.Get(httpx.Public, "/ip", func(c *gin.Context) { c.String(http.StatusOK, c.ClientIP()) })
	return router
}

func clientIP(router *httpx.Router, forwardedFor string) string {
	request := httptest.NewRequest(http.MethodGet, "/ip", nil)
	request.RemoteAddr = proxyAddress + ":4000"
	request.Header.Set("X-Forwarded-For", forwardedFor)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder.Body.String()
}

func TestClientIPIgnoresForwardedForWithoutTrustedProxies(t *testing.T) {
	t.Parallel()
	assert.Equal(t, proxyAddress, clientIP(clientIPRouter(t, nil), clientAddress))
}

func TestClientIPTakesTheAddressBeforeTheTrustedProxy(t *testing.T) {
	t.Parallel()
	router := clientIPRouter(t, []string{"10.0.0.0/8"})
	// A client-written entry on the left cannot replace the address the proxy appended
	assert.Equal(t, clientAddress, clientIP(router, forgedAddress+", "+clientAddress))
}

func TestTrustProxiesRejectsInvalidEntries(t *testing.T) {
	t.Parallel()
	router := httpx.NewRouter(httpx.AnonymousAuthenticator{}, httpx.DenyAdminChecker{}, zap.NewNop())
	assert.Error(t, router.TrustProxies([]string{"not-an-address"}))
}
