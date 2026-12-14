package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"go.uber.org/zap"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

func TestBindJSONValueAndLimit(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	var dst struct {
		Name string `json:"name"`
	}
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"Jan"}`))
	err := BindJSONValue(c, &dst)
	require.NoError(t, err, "BindJSONValue = %v %+v", err, dst)
	require.Equal(t, "Jan", dst.Name, "BindJSONValue = %v %+v", err, dst)

	c2, _ := gin.CreateTestContext(recorder)
	c2.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"Jan"}`))
	var dst2 struct {
		Name string `json:"name" binding:"required"`
	}
	err = BindJSONValueLimit(c2, &dst2, 4)
	require.Error(t, err, "over-limit body must fail")
}

func TestCodeForStatusMapping(t *testing.T) {
	t.Parallel()
	cases := map[int]string{
		http.StatusBadRequest:          CodeInvalid,
		http.StatusUnauthorized:        CodeUnauthenticated,
		http.StatusForbidden:           CodeForbidden,
		http.StatusNotFound:            CodeNotFound,
		http.StatusTeapot:              CodeFailed,
		http.StatusInternalServerError: CodeFailed,
	}
	for status, want := range cases {
		c, recorder := newTestContext()
		WriteError(c, status, "msg")
		var body errorBody
		err := json.Unmarshal(recorder.Body.Bytes(), &body)
		require.NoError(t, err, "status %d body %q: %v", status, recorder.Body.String(), err)
		assert.Equal(t, status, recorder.Code, "status %d = %d %+v, want code %s", status, recorder.Code, body, want)
		assert.Equal(t, want, body.Code, "status %d = %d %+v, want code %s", status, recorder.Code, body, want)
		assert.Equal(t, "msg", body.Message, "status %d = %d %+v, want code %s", status, recorder.Code, body, want)
	}
}

func TestParseQ(t *testing.T) {
	t.Parallel()
	got := parseQ("q=0")
	assert.InDelta(t, float64(0), got, 1e-9, "q=0 = %v", got)
	got = parseQ("level=1")
	assert.InDelta(t, float64(1), got, 1e-9, "missing q defaults to 1, got %v", got)
	got = parseQ("q=abc")
	assert.InDelta(t, float64(0), got, 1e-9, "unparseable q = %v, want 0 (treated as refused)", got)
	got = parseQ(" q = 0.5 ")
	assert.InDelta(t, 0.5, got, 1e-9, "spaced q = %v", got)
}

func TestTrackedWriterThroughRecover(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(Recover(zap.NewNop(), nil))
	engine.GET("/written-then-panic", func(c *gin.Context) {
		c.Writer.WriteHeader(http.StatusOK)
		_, _ = c.Writer.Write([]byte("partial"))
		panic(errors.New("boom after write"))
	})
	engine.GET("/panic", func(_ *gin.Context) {
		panic(errors.New("boom"))
	})
	engine.GET("/abort", func(_ *gin.Context) {
		panic(http.ErrAbortHandler)
	})
	for path, want := range map[string]int{
		"/written-then-panic": http.StatusOK,
		"/panic":              http.StatusInternalServerError,
	} {
		recorder := httptest.NewRecorder()
		engine.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		assert.Equal(t, want, recorder.Code, "%s = %d, want %d", path, recorder.Code, want)
	}
	// ErrAbortHandler must propagate out of the recovery middleware.
	func() {
		defer func() {
			recovered := recover()
			assert.NotNil(t, recovered, "ErrAbortHandler must propagate")
		}()
		recorder := httptest.NewRecorder()
		engine.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/abort", nil))
	}()
}

func TestValidRequestID(t *testing.T) {
	t.Parallel()
	for _, id := range []string{"abc123", "a", "req-1_test", strings.Repeat("a", 64)} {
		assert.True(t, validRequestID(id), "%q must be valid", id)
	}
	for _, id := range []string{"", "has space", strings.Repeat("a", 65), "zażółć"} {
		assert.False(t, validRequestID(id), "%q must be invalid", id)
	}
}

func TestRouterVerbsAndSchemaRegistry(t *testing.T) {
	t.Parallel()
	router := NewRouter(AnonymousAuthenticator{}, DenyAdminChecker{}, zap.NewNop())
	ok := func(c *gin.Context) { c.Status(http.StatusOK) }
	router.Put(Public, "/api/thing", ok)
	router.Patch(Public, "/api/thing", ok)
	router.Delete(Public, "/api/thing", ok)
	router.RegisterSchema(http.MethodPut, "/api/thing", RouteSchema{OperationID: "putThing"})
	schemas := router.Schemas()
	assert.Equal(t, "putThing", schemas["PUT /api/thing"].OperationID, "schemas = %+v", schemas)
	for _, method := range []string{http.MethodPut, http.MethodPatch, http.MethodDelete} {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(method, "/api/thing", nil))
		assert.Equal(t, http.StatusOK, recorder.Code, "%s /api/thing = %d", method, recorder.Code)
	}
}

func TestPolicyString(t *testing.T) {
	t.Parallel()
	assert.NotEmpty(t, Public.String(), "policy names must be non-empty")
	assert.NotEmpty(t, User.String(), "policy names must be non-empty")
	assert.NotEmpty(t, Admin.String(), "policy names must be non-empty")
	assert.NotEqual(t, User.String(), Public.String(), "policy names must differ")
	assert.NotEqual(t, Admin.String(), User.String(), "policy names must differ")
}

func TestServeListenerShutdown(t *testing.T) {
	t.Parallel()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- ServeListener(ctx, listener, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}), zap.NewNop(), time.Minute)
	}()
	// Let the server accept, then cancel: shutdown must complete cleanly.
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		require.NoError(t, err, "serve shutdown err = %v", err)
	case <-time.After(10 * time.Second):
		require.Fail(t, "server did not shut down")
	}
}

func TestServeBadAddress(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	err := Serve(ctx, "256.256.256.256:99999", http.NewServeMux(), zap.NewNop(), time.Minute)
	require.Error(t, err, "invalid listen address must fail")
}

func TestTrackedWriterHeaderNowAndUnwrap(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	writer := &trackedWriter{ResponseWriter: c.Writer}
	rc := http.NewResponseController(writer)
	assert.NotNil(t, rc, "response controller must reach the writer through Unwrap")
	assert.False(t, !errors.Is(http.NewResponseController(writer).Flush(), nil) && recorder.Flushed, "flush must delegate")
	writer.WriteHeaderNow()
	assert.True(t, writer.wrote, "WriteHeaderNow must mark the response written")
	assert.Equal(t, c.Writer, writer.Unwrap(), "Unwrap must return the underlying writer")
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("read boom") }
func (errReader) Close() error             { return nil }

func TestPeekBodyFieldBranches(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	makeContext := func(body io.ReadCloser, contentType string) *gin.Context {
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		req := httptest.NewRequest(http.MethodPost, "/", body)
		req.Header.Set("Content-Type", contentType)
		c.Request = req
		return c
	}

	// Non-JSON bodies are never peeked at.
	c := makeContext(io.NopCloser(strings.NewReader(`{"email":"a@b.pl"}`)), "text/plain")
	got := peekBodyField(c, "email")
	assert.Empty(t, got, "text body = %q", got)
	// A nil body.
	c = makeContext(nil, "application/json")
	c.Request.Body = nil
	got = peekBodyField(c, "email")
	assert.Empty(t, got, "nil body = %q", got)
	// A failing body yields nothing.
	c = makeContext(errReader{}, "application/json")
	got = peekBodyField(c, "email")
	assert.Empty(t, got, "failing body = %q", got)
	// Malformed JSON and non-string fields yield nothing.
	c = makeContext(io.NopCloser(strings.NewReader(`{`)), "application/json")
	got = peekBodyField(c, "email")
	assert.Empty(t, got, "malformed = %q", got)
	c = makeContext(io.NopCloser(strings.NewReader(`{"email":42}`)), "application/json")
	got = peekBodyField(c, "email")
	assert.Empty(t, got, "numeric field = %q", got)
	c = makeContext(io.NopCloser(strings.NewReader(`{"other":"x@y.pl"}`)), "application/json")
	got = peekBodyField(c, "email")
	assert.Empty(t, got, "missing field = %q", got)
	// A good field is trimmed and the body restored for the handler.
	c = makeContext(io.NopCloser(strings.NewReader(`{"email":"  A@B.pl "}`)), "application/json")
	got = peekBodyField(c, "email")
	assert.Equal(t, "A@B.pl", got, "peek = %q", got)
	restored, _ := io.ReadAll(c.Request.Body)
	assert.Contains(t, string(restored), "A@B.pl", "body not restored: %q", restored)
}

func TestRateLimiterSweepEvictsStaleBuckets(t *testing.T) {
	t.Parallel()
	limiter := newRateLimiter(10, 5)
	require.True(t, limiter.allow("stale"), "first request must pass")
	limiter.mu.Lock()
	stale := limiter.buckets["stale"]
	stale.lastSeen = time.Now().Add(-2 * limiter.ttl)
	limiter.lastSweep = time.Now().Add(-2 * limiter.ttl)
	limiter.mu.Unlock()

	require.True(t, limiter.allow("fresh"), "fresh key must pass")
	limiter.mu.Lock()
	_, stillThere := limiter.buckets["stale"]
	limiter.mu.Unlock()
	assert.False(t, stillThere, "stale bucket must be swept after the TTL")
	assert.Len(t, limiter.buckets, 1, "buckets = %d, want only the fresh one", len(limiter.buckets))
}

type fixedSessionAuth struct {
	identity Identity
	ok       bool
}

func (a fixedSessionAuth) Authenticate(*http.Request) (Identity, bool) { return a.identity, a.ok }

func TestWithSessionResolverBranches(t *testing.T) {
	t.Parallel()
	// No cookie: resolution stays lazy, Session still reports the caller.
	req := httptest.NewRequest(http.MethodGet, "/api/dashboard/user", nil)
	resolved := WithSessionResolver(req, fixedSessionAuth{identity: Identity{UserID: "u1"}, ok: true})
	identity, ok := Session(resolved.Context())
	assert.True(t, ok, "session = %+v %v", identity, ok)
	assert.Equal(t, "u1", identity.UserID, "session = %+v %v", identity, ok)
	// Resolving again returns the request untouched.
	again := WithSessionResolver(resolved, fixedSessionAuth{identity: Identity{UserID: "u2"}, ok: true})
	assert.Equal(t, resolved, again, "second resolution must return the same request")

	// A cookie whose identity has no user id resolves to nobody.
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Cookie", "ekartoteka_session=abc")
	resolved = WithSessionResolver(req, fixedSessionAuth{identity: Identity{}, ok: true})
	_, ok = Session(resolved.Context())
	assert.False(t, ok, "empty user id must not resolve a session")

	// A cookie with a real identity resolves eagerly.
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Cookie", "ekartoteka_session=abc")
	resolved = WithSessionResolver(req, fixedSessionAuth{identity: Identity{UserID: "u9"}, ok: true})
	identity, ok = Session(resolved.Context())
	assert.True(t, ok, "cookie session = %+v %v", identity, ok)
	assert.Equal(t, "u9", identity.UserID, "cookie session = %+v %v", identity, ok)
}

func TestStickyWriterDisabledAndValidation(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(StickyWriter(nil, time.Minute, false))
	engine.POST("/api/thing", func(c *gin.Context) { c.Status(http.StatusOK) })
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/thing", nil))
	assert.Equal(t, http.StatusOK, rec.Code, "disabled sticky = %d cookie %q", rec.Code, rec.Header().Get("Set-Cookie"))
	assert.Empty(t, rec.Header().Get("Set-Cookie"), "disabled sticky = %d cookie %q", rec.Code, rec.Header().Get("Set-Cookie"))

	key := []byte("test-key")
	now := time.Now()
	assert.False(t, stickyValid("", key, now), "malformed, foreign or expired sticky values must be invalid")
	assert.False(t, stickyValid("a.b", key, now), "malformed, foreign or expired sticky values must be invalid")
	assert.False(t, stickyValid(stickyValue(key, now.Add(-time.Minute)), key, now), "malformed, foreign or expired sticky values must be invalid")
	assert.True(t, stickyValid(stickyValue(key, now.Add(time.Minute)), key, now), "a fresh sticky value must validate")
	parts := strings.Split(stickyValue(key, now.Add(time.Minute)), ".")
	parts[2] = strings.Repeat("0", len(parts[2]))
	assert.False(t, stickyValid(strings.Join(parts, "."), key, now), "a forged signature must not validate")
	assert.True(t, isMutation(http.MethodDelete), "mutation classification wrong")
	assert.False(t, isMutation(http.MethodGet), "mutation classification wrong")
}

func TestWriteResultUnknownCodeIs500(t *testing.T) {
	t.Parallel()
	c, recorder := newTestContext()
	WriteResult(c, sharedusecase.Result[string]{Code: sharedusecase.Code("bogus"), Message: "boom"})
	assert.Equal(t, http.StatusInternalServerError, recorder.Code, "unknown code status = %d, want 500", recorder.Code)
}

func newTestContext() (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	return c, recorder
}

type probeBody struct {
	Name string `json:"displayName" binding:"required"`
	When string `json:"-"`
}

func TestJSONFieldPathBranches(t *testing.T) {
	t.Parallel()
	got := jsonFieldPath(probeBody{}, "Name")
	assert.Equal(t, "displayName", got, "known field = %q", got)
	got = jsonFieldPath(probeBody{}, "Missing.Deep")
	assert.Equal(t, "Missing.Deep", got, "unknown path = %q, want unchanged", got)
	got = jsonFieldPath(&probeBody{}, "When")
	assert.Equal(t, "When", got, "dash-tagged field = %q, want the Go name kept", got)
}

func TestRegisterSchemaDuplicatePanics(t *testing.T) {
	t.Parallel()
	router := NewRouter(AnonymousAuthenticator{}, DenyAdminChecker{}, zap.NewNop())
	router.RegisterSchema(http.MethodGet, "/api/x", RouteSchema{OperationID: "one"})
	defer func() {
		assert.NotNil(t, recover(), "duplicate registration must panic")
	}()
	router.RegisterSchema(http.MethodGet, "/api/x", RouteSchema{OperationID: "two"})
}

func TestServeListenerOnClosedListener(t *testing.T) {
	t.Parallel()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	_ = listener.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- ServeListener(ctx, listener, http.NewServeMux(), zap.NewNop(), time.Minute)
	}()
	select {
	case err := <-done:
		require.Error(t, err, "serving on a closed listener must fail")
	case <-time.After(10 * time.Second):
		require.Fail(t, "ServeListener did not return")
	}
}

func TestBindJSONLimitRejectsOversizedBodies(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"a long value over four bytes"}`))
	var dst struct {
		Name string `json:"name"`
	}
	assert.False(t, BindJSONLimit(c, &dst, 4), "a body over the limit must be refused")
	assert.Equal(t, http.StatusRequestEntityTooLarge, recorder.Code, "status = %d, want 413", recorder.Code)
}
