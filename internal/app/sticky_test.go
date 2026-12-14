package app

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
)

// stickyCookie returns the read-your-writes cookie the browser holds, or nil.
func (c *client) stickyCookie() *http.Cookie {
	c.t.Helper()
	origin, err := url.Parse(c.base)
	require.NoError(c.t, err, "parse %q", c.base)
	for _, cookie := range c.http.Jar.Cookies(origin) {
		if cookie.Name == httpx.StickyCookieName {
			return cookie
		}
	}
	return nil
}

// dropStickyCookie removes the cookie from the browser, so the next request
// shows whether it is set again.
func (c *client) dropStickyCookie() {
	c.t.Helper()
	origin, err := url.Parse(c.base)
	require.NoError(c.t, err, "parse %q", c.base)
	c.http.Jar.SetCookies(origin, []*http.Cookie{{
		Name: httpx.StickyCookieName, Value: "", Path: "/", MaxAge: -1,
	}})
}

// The cookie has to go out with the response headers, which a real server
// sends together with the body; httptest.ResponseRecorder keeps them in memory
// and would accept a Set-Cookie written after the body. It is renewed only by
// a request that changes data.
func TestStickyCookieThroughTheServer(t *testing.T) {
	c, _ := newAuthServer(t)
	const password = "Password123!"

	// Registering answers a JSON body and writes: the client becomes sticky.
	c.do(http.MethodPost, "/api/auth/register",
		`{"email":"boss@example.com","password":"`+password+`","isFirstAdmin":true,"turnstileToken":null}`).
		expect(http.StatusOK, `{"ok":true,"data":{"requiresVerification":false}}`)
	require.NotNil(t, c.stickyCookie(), "register: no sticky cookie after a write with a body")

	// A read-only POST must not renew it.
	c.dropStickyCookie()
	c.do(http.MethodPost, "/api/auth/session", "").expect(http.StatusOK, "")
	assert.Nil(t, c.stickyCookie(), "POST /api/auth/session: a read-only route set the cookie")

	// A mutating request renews it, with the body of the answer.
	c.do(http.MethodPatch, "/api/admin/settings", `{"tenantHistoryYearsBack":5}`).expect(http.StatusOK, "")
	assert.NotNil(t, c.stickyCookie(), "PATCH /api/admin/settings: no sticky cookie after a write")

	// The admin validation answers a large body and writes nothing either.
	c.dropStickyCookie()
	c.do(http.MethodPost, "/api/admin/import/validate", `{"skipFullValidation":true}`).
		expect(http.StatusOK, "")
	assert.Nil(t, c.stickyCookie(), "POST /api/admin/import/validate: a read-only route set the cookie")

	// Signing out and in writes nothing to the database.
	c.do(http.MethodPost, "/api/auth/logout", "").expect(http.StatusNoContent, "")
	c.do(http.MethodPost, "/api/auth/login", `{"email":"boss@example.com","password":"`+password+`"}`).
		expect(http.StatusOK, "")
	assert.Nil(t, c.stickyCookie(), "POST /api/auth/login: a read-only route set the cookie")

	// The SPA posts browser telemetry every few seconds, so a cookie there
	// would keep every tab on the writer.
	c.do(http.MethodPost, telemetry.BrowserLogsPath, "").expect(http.StatusNoContent, "")
	assert.Nil(t, c.stickyCookie(), "POST %s: a read-only route set the cookie", telemetry.BrowserLogsPath)
}
