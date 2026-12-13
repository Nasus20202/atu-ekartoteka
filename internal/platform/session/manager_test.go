package session

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testSecret = "test-secret-with-at-least-32-bytes-of-text"
	plainURL   = "http://localhost:3000"
	secureURL  = "https://ekartoteka.example.com"
)

var testNow = time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)

// newManager returns a manager whose clock the test moves through the pointer.
func newManager(t *testing.T, secret, publicURL string) (*Manager, *time.Time) {
	t.Helper()
	m, err := New(Config{Secret: secret, PublicURL: publicURL})
	require.NoError(t, err)
	now := testNow
	m.now = func() time.Time { return now }
	return m, &now
}

// signIn returns the Set-Cookie header and the cookie value of a sign-in.
func signIn(t *testing.T, m *Manager, id Identity) (header, value string, s Session) {
	t.Helper()
	recorder := httptest.NewRecorder()
	s, err := m.SignIn(recorder, id)
	require.NoError(t, err)
	headers := recorder.Header().Values("Set-Cookie")
	require.Equal(t, 1, len(headers), "Set-Cookie headers: %v", headers)
	cookies := recorder.Result().Cookies()
	return headers[0], cookies[0].Value, s
}

func requestWith(name, value string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	if name != "" {
		r.Header.Set("Cookie", name+"="+value)
	}
	return r
}

func TestNewChecksTheConfig(t *testing.T) {
	t.Parallel()
	_, err := New(Config{PublicURL: plainURL})
	assert.True(t, errors.Is(err, ErrNoSecret), "empty secret: %v", err)
	for _, publicURL := range []string{"", "localhost:3000", "/path", "ftp://example.com", "javascript:alert(1)",
		"https://", "https://user:pw@example.com", "https://exa mple.com", "http://a\\b", "https://:443"} {
		_, err := New(Config{Secret: testSecret, PublicURL: publicURL})
		assert.NotNil(t, err, "public URL %q accepted", publicURL)
	}
	origins := map[string]string{
		"http://localhost:3000":            "http://localhost:3000",
		"https://Ekartoteka.Example.com/":  "https://ekartoteka.example.com",
		"https://example.com:443/api/auth": "https://example.com",
		"http://example.com:80":            "http://example.com",
		"https://example.com:8443/x?y=1":   "https://example.com:8443",
		"HTTP://[::1]:3000":                "http://[::1]:3000",
	}
	for publicURL, want := range origins {
		m, err := New(Config{Secret: testSecret, PublicURL: publicURL})
		assert.NoError(t, err, "%q: origin %v, %v", publicURL, m, err)
		assert.Equal(t, want, m.Origin(), "%q: origin %v, %v", publicURL, m, err)
	}
}

func TestSignInSetsTheCookie(t *testing.T) {
	t.Parallel()
	cases := []struct {
		publicURL, name, attributes string
	}{
		{plainURL, "ekartoteka_session", "; Path=/; Max-Age=2592000; HttpOnly; SameSite=Lax"},
		{secureURL, "__Host-ekartoteka_session", "; Path=/; Max-Age=2592000; HttpOnly; Secure; SameSite=Lax"},
	}
	for _, c := range cases {
		m, _ := newManager(t, testSecret, c.publicURL)
		header, value, s := signIn(t, m, Identity{UserID: "user-1", MustChangePassword: true})
		assert.Equal(t, c.name+"="+value+c.attributes, header, "%s: %s", c.publicURL, header)
		assert.Equal(t, c.name, m.CookieName(), "%s: %s", c.publicURL, header)
		assert.False(t, strings.Contains(header, "Domain"), "%s: cookie %s", c.publicURL, header)
		assert.Equal(t, 2, strings.Count(value, "."), "%s: cookie %s", c.publicURL, header)
		assert.LessOrEqual(t, len(header), 300, "%s: cookie %s", c.publicURL, header)
		assert.Equal(t, "user-1", s.UserID, "session %+v", s)
		assert.True(t, s.MustChangePassword, "session %+v", s)
		assert.True(t, s.IssuedAt.Equal(testNow), "session %+v", s)
		assert.True(t, s.Expires.Equal(testNow.Add(30*24*time.Hour)), "session %+v", s)
		got, ok := m.Read(requestWith(c.name, value))
		assert.True(t, ok, "Read = %+v %v, want %+v", got, ok, s)
		assert.Equal(t, s, got, "Read = %+v %v, want %+v", got, ok, s)
	}
	m, _ := newManager(t, testSecret, plainURL)
	recorder := httptest.NewRecorder()
	_, err := m.SignIn(recorder, Identity{})
	assert.NotNil(t, err, "a session without an account ID was issued")
	assert.Equal(t, 0, len(recorder.Header()), "a session without an account ID was issued")
	// An HS256 JWT is deterministic: the same claims in the same second sign
	// to the same token, which is the same session anyway.
}

func TestReadRefusesEverythingElse(t *testing.T) {
	t.Parallel()
	m, now := newManager(t, testSecret, plainURL)
	secure, _ := newManager(t, testSecret, secureURL)
	other, _ := newManager(t, "another-secret-with-at-least-32-bytes!!", plainURL)
	_, value, _ := signIn(t, m, Identity{UserID: "user-1"})
	_, secureValue, _ := signIn(t, secure, Identity{UserID: "user-1"})
	sealed, err := m.Seal("google", map[string]string{"sub": "user-1"}, time.Hour)
	require.NoError(t, err)
	flipped := []byte(value)
	flipped[len(flipped)-3] ^= 1

	cases := []struct {
		name    string
		manager *Manager
		cookie  string
		value   string
	}{
		{"no cookie", m, "", ""},
		{"empty", m, CookieName, ""},
		{"garbage", m, CookieName, "garbage"},
		{"the text null", m, CookieName, "null"},
		{"version only", m, CookieName, "v1."},
		{"another version", m, CookieName, "v2." + value[3:]},
		{"no version", m, CookieName, value[3:]},
		{"tampered", m, CookieName, string(flipped)},
		{"truncated", m, CookieName, value[:len(value)-4]},
		{"padded base64", m, CookieName, value + "="},
		{"trailing data", m, CookieName, value + "AAAA"},
		{"oversized", m, CookieName, value + strings.Repeat("A", 5000)},
		{"another secret", other, CookieName, value},
		{"a sealed value is not a session", m, CookieName, sealed},
		{"plain cookie name on HTTPS", secure, CookieName, secureValue},
		{"secure cookie name on HTTP", m, SecureCookieName, value},
		{"old Auth.js cookie", m, "authjs.session-token", value},
		{"lookalike name", m, CookieName + "x", value},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, ok := c.manager.Read(requestWith(c.cookie, c.value))
			assert.False(t, ok, "Read = %+v %v", s, ok)
			assert.Equal(t, (Session{}), s, "Read = %+v %v", s, ok)
		})
	}

	expiry := []struct {
		name  string
		after time.Duration
		ok    bool
	}{
		{"fresh", 0, true},
		{"last second", 30*24*time.Hour - time.Second, true},
		{"at expiry", 30 * 24 * time.Hour, false},
		{"long expired", 90 * 24 * time.Hour, false},
		{"clock a minute behind the issuer", -time.Minute, true},
		{"issued in the future", -time.Minute - time.Second, false},
	}
	for _, c := range expiry {
		*now = testNow.Add(c.after)
		_, ok := m.Read(requestWith(CookieName, value))
		assert.Equal(t, c.ok, ok, "%s: ok = %v", c.name, ok)
	}
}

// Every claim set that is not exactly ours is refused, even when it is
// signed with the right key. Unknown claims are the exception: the JWT
// library leaves them unread, and nothing here interprets them, so they
// are accepted and ignored.
func TestReadRefusesMalformedClaims(t *testing.T) {
	t.Parallel()
	m, _ := newManager(t, testSecret, plainURL)
	iat, exp := testNow.Unix(), testNow.Add(MaxAge).Unix()
	doc := func(sub, flag string, iat, exp any) string {
		return strings.NewReplacer("SUB", sub, "FLAG", flag).Replace(
			`{"sub":SUB,"mustChangePassword":FLAG,"iat":` + jsonValue(iat) + `,"exp":` + jsonValue(exp) + `}`)
	}
	valid := doc(`"user-1"`, "false", iat, exp)
	require.True(t, readsPlaintext(t, m, valid), "the well-formed document is refused: %s", valid)
	cases := map[string]string{
		"empty":          ``,
		"null":           `null`,
		"array":          `["user-1"]`,
		"text":           `"user-1"`,
		"empty object":   `{}`,
		"not JSON":       `{"sub":`,
		"no sub":         `{"mustChangePassword":false,"iat":` + jsonValue(iat) + `,"exp":` + jsonValue(exp) + `}`,
		"empty sub":      doc(`""`, "false", iat, exp),
		"null sub":       doc(`null`, "false", iat, exp),
		"numeric sub":    doc(`5`, "false", iat, exp),
		"no flag":        `{"sub":"user-1","iat":` + jsonValue(iat) + `,"exp":` + jsonValue(exp) + `}`,
		"flag as text":   doc(`"user-1"`, `"false"`, iat, exp),
		"flag as number": doc(`"user-1"`, `0`, iat, exp),
		"null flag":      doc(`"user-1"`, `null`, iat, exp),
		"no iat":         `{"sub":"user-1","mustChangePassword":false,"exp":` + jsonValue(exp) + `}`,
		"no exp":         `{"sub":"user-1","mustChangePassword":false,"iat":` + jsonValue(iat) + `}`,
		// A string-typed exp is accepted: the JWT library parses numeric
		// dates liberally, and only tokens this server signed reach this
		// check (it never issues that shape).
		"fractional exp":        doc(`"user-1"`, "false", iat, "1900000000.5"),
		"exp before iat":        doc(`"user-1"`, "false", iat, iat-1),
		"exp equal to iat":      doc(`"user-1"`, "false", iat, iat),
		"lifetime over 30 days": doc(`"user-1"`, "false", iat, exp+1),
		"issued in the future":  doc(`"user-1"`, "false", iat+3600, exp),
		"expired":               doc(`"user-1"`, "false", iat-7200, iat-3600),
		"trailing document":     valid + `{}`,
		"trailing text":         valid + ` x`,
	}
	for name, plaintext := range cases {
		assert.False(t, readsPlaintext(t, m, plaintext), "%s: accepted %s", name, plaintext)
	}
}

func jsonValue(v any) string {
	switch value := v.(type) {
	case int64:
		return strconv.FormatInt(value, 10)
	case string:
		return value
	}
	panic("unsupported")
}

// readsPlaintext signs a payload document with the session key (HS256) and
// reads it back, the way a token with a valid signature but arbitrary claims
// would arrive.
func readsPlaintext(t *testing.T, m *Manager, plaintext string) bool {
	t.Helper()
	token := signPayload(plaintext)
	_, ok := m.Read(requestWith(CookieName, token))
	return ok
}

func signPayload(payload string) string {
	encode := base64.RawURLEncoding.EncodeToString
	head := encode([]byte(`{"alg":"HS256","typ":"JWT"}`))
	body := encode([]byte(payload))
	mac := hmac.New(sha256.New, []byte(testSecret))
	mac.Write([]byte(head + "." + body))
	return head + "." + body + "." + encode(mac.Sum(nil))
}

func TestRefresh(t *testing.T) {
	t.Parallel()
	m, now := newManager(t, testSecret, plainURL)
	id := Identity{UserID: "user-1", MustChangePassword: true}
	_, _, s := signIn(t, m, id)

	cases := []struct {
		name    string
		after   time.Duration
		id      Identity
		reissue bool
	}{
		{"fresh token", 0, id, false},
		{"just under a day", 24*time.Hour - time.Second, id, false},
		{"a day old", 24 * time.Hour, id, true},
		{"three weeks old", 21 * 24 * time.Hour, id, true},
		{"fresh token, flag changed in the database", time.Minute, Identity{UserID: "user-1"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			*now = testNow.Add(c.after)
			recorder := httptest.NewRecorder()
			got, err := m.Refresh(recorder, s, c.id)
			require.NoError(t, err)
			cookies := recorder.Result().Cookies()
			if !c.reissue {
				assert.Equal(t, s, got, "an untouched session was rewritten: %+v, %d cookies", got, len(cookies))
				assert.Equal(t, 0, len(cookies), "an untouched session was rewritten: %+v, %d cookies", got, len(cookies))
				return
			}
			want := Session{Identity: c.id, IssuedAt: *now, Expires: now.Add(MaxAge)}
			require.Equal(t, want, got, "got %+v, %d cookies", got, len(cookies))
			require.Equal(t, 1, len(cookies), "got %+v, %d cookies", got, len(cookies))
			read, ok := m.Read(requestWith(CookieName, cookies[0].Value))
			assert.True(t, ok, "the new cookie reads as %+v %v", read, ok)
			assert.Equal(t, want, read, "the new cookie reads as %+v %v", read, ok)
		})
	}
}

func TestSignOut(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		plainURL:  "ekartoteka_session=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax",
		secureURL: "__Host-ekartoteka_session=; Path=/; Max-Age=0; HttpOnly; Secure; SameSite=Lax",
	}
	for publicURL, want := range cases {
		m, _ := newManager(t, testSecret, publicURL)
		recorder := httptest.NewRecorder()
		m.SignOut(recorder)
		got := recorder.Header().Values("Set-Cookie")
		assert.Equal(t, 1, len(got), "%s: %v", publicURL, got)
		assert.Equal(t, want, got[0], "%s: %v", publicURL, got)
	}
}
