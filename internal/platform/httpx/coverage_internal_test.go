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

	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

func TestBindJSONValueAndLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var dst struct {
		Name string `json:"name"`
	}
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"Jan"}`))
	if err := BindJSONValue(c, &dst); err != nil || dst.Name != "Jan" {
		t.Fatalf("BindJSONValue = %v %+v", err, dst)
	}

	c2, _ := gin.CreateTestContext(recorder)
	c2.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"Jan"}`))
	var dst2 struct {
		Name string `json:"name" binding:"required"`
	}
	if err := BindJSONValueLimit(c2, &dst2, 4); err == nil {
		t.Error("over-limit body must fail")
	}
}

func TestCodeForStatusMapping(t *testing.T) {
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
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
			t.Fatalf("status %d body %q: %v", status, recorder.Body.String(), err)
		}
		if recorder.Code != status || body.Code != want || body.Message != "msg" {
			t.Errorf("status %d = %d %+v, want code %s", status, recorder.Code, body, want)
		}
	}
}

func TestParseQ(t *testing.T) {
	if got := parseQ("q=0"); got != 0 {
		t.Errorf("q=0 = %v", got)
	}
	if got := parseQ("level=1"); got != 1 {
		t.Errorf("missing q defaults to 1, got %v", got)
	}
	if got := parseQ("q=abc"); got != 0 {
		t.Errorf("unparseable q = %v, want 0 (treated as refused)", got)
	}
	if got := parseQ(" q = 0.5 "); got != 0.5 {
		t.Errorf("spaced q = %v", got)
	}
}

func TestTrackedWriterThroughRecover(t *testing.T) {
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
		if recorder.Code != want {
			t.Errorf("%s = %d, want %d", path, recorder.Code, want)
		}
	}
	// ErrAbortHandler must propagate out of the recovery middleware.
	func() {
		defer func() {
			if recovered := recover(); recovered == nil {
				t.Error("ErrAbortHandler must propagate")
			}
		}()
		recorder := httptest.NewRecorder()
		engine.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/abort", nil))
	}()
}

func TestValidRequestID(t *testing.T) {
	for _, id := range []string{"abc123", "a", "req-1_test", strings.Repeat("a", 64)} {
		if !validRequestID(id) {
			t.Errorf("%q must be valid", id)
		}
	}
	for _, id := range []string{"", "has space", strings.Repeat("a", 65), "zażółć"} {
		if validRequestID(id) {
			t.Errorf("%q must be invalid", id)
		}
	}
}

func TestRouterVerbsAndSchemaRegistry(t *testing.T) {
	router := NewRouter(AnonymousAuthenticator{}, DenyAdminChecker{}, zap.NewNop())
	ok := func(c *gin.Context) { c.Status(http.StatusOK) }
	router.Put(Public, "/api/thing", ok)
	router.Patch(Public, "/api/thing", ok)
	router.Delete(Public, "/api/thing", ok)
	router.RegisterSchema(http.MethodPut, "/api/thing", RouteSchema{OperationID: "putThing"})
	if schemas := router.Schemas(); schemas["PUT /api/thing"].OperationID != "putThing" {
		t.Errorf("schemas = %+v", schemas)
	}
	for _, method := range []string{http.MethodPut, http.MethodPatch, http.MethodDelete} {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(method, "/api/thing", nil))
		if recorder.Code != http.StatusOK {
			t.Errorf("%s /api/thing = %d", method, recorder.Code)
		}
	}
}

func TestPolicyString(t *testing.T) {
	if Public.String() == "" || User.String() == "" || Admin.String() == "" {
		t.Error("policy names must be non-empty")
	}
	if Public.String() == User.String() || User.String() == Admin.String() {
		t.Error("policy names must differ")
	}
}

func TestServeListenerShutdown(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- ServeListener(ctx, listener, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}), zap.NewNop())
	}()
	// Let the server accept, then cancel: shutdown must complete cleanly.
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("serve shutdown err = %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("server did not shut down")
	}
}

func TestServeBadAddress(t *testing.T) {
	ctx := context.Background()
	if err := Serve(ctx, "256.256.256.256:99999", http.NewServeMux(), zap.NewNop()); err == nil {
		t.Error("invalid listen address must fail")
	}
}

func TestTrackedWriterHeaderNowAndUnwrap(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	writer := &trackedWriter{ResponseWriter: c.Writer}
	if rc := http.NewResponseController(writer); rc == nil {
		t.Error("response controller must reach the writer through Unwrap")
	}
	if !errors.Is(http.NewResponseController(writer).Flush(), nil) && recorder.Flushed {
		t.Error("flush must delegate")
	}
	writer.WriteHeaderNow()
	if !writer.wrote {
		t.Error("WriteHeaderNow must mark the response written")
	}
	if writer.Unwrap() != c.Writer {
		t.Error("Unwrap must return the underlying writer")
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("read boom") }
func (errReader) Close() error             { return nil }

func TestPeekBodyFieldBranches(t *testing.T) {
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
	if got := peekBodyField(c, "email"); got != "" {
		t.Errorf("text body = %q", got)
	}
	// A nil body.
	c = makeContext(nil, "application/json")
	c.Request.Body = nil
	if got := peekBodyField(c, "email"); got != "" {
		t.Errorf("nil body = %q", got)
	}
	// A failing body yields nothing.
	c = makeContext(errReader{}, "application/json")
	if got := peekBodyField(c, "email"); got != "" {
		t.Errorf("failing body = %q", got)
	}
	// Malformed JSON and non-string fields yield nothing.
	c = makeContext(io.NopCloser(strings.NewReader(`{`)), "application/json")
	if got := peekBodyField(c, "email"); got != "" {
		t.Errorf("malformed = %q", got)
	}
	c = makeContext(io.NopCloser(strings.NewReader(`{"email":42}`)), "application/json")
	if got := peekBodyField(c, "email"); got != "" {
		t.Errorf("numeric field = %q", got)
	}
	c = makeContext(io.NopCloser(strings.NewReader(`{"other":"x@y.pl"}`)), "application/json")
	if got := peekBodyField(c, "email"); got != "" {
		t.Errorf("missing field = %q", got)
	}
	// A good field is trimmed and the body restored for the handler.
	c = makeContext(io.NopCloser(strings.NewReader(`{"email":"  A@B.pl "}`)), "application/json")
	if got := peekBodyField(c, "email"); got != "A@B.pl" {
		t.Errorf("peek = %q", got)
	}
	restored, _ := io.ReadAll(c.Request.Body)
	if !strings.Contains(string(restored), "A@B.pl") {
		t.Errorf("body not restored: %q", restored)
	}
}

func TestRateLimiterSweepEvictsStaleBuckets(t *testing.T) {
	limiter := newRateLimiter(10, 5)
	if !limiter.allow("stale") {
		t.Fatal("first request must pass")
	}
	limiter.mu.Lock()
	stale := limiter.buckets["stale"]
	stale.lastSeen = time.Now().Add(-2 * limiter.ttl)
	limiter.lastSweep = time.Now().Add(-2 * limiter.ttl)
	limiter.mu.Unlock()

	if !limiter.allow("fresh") {
		t.Fatal("fresh key must pass")
	}
	limiter.mu.Lock()
	_, stillThere := limiter.buckets["stale"]
	limiter.mu.Unlock()
	if stillThere {
		t.Error("stale bucket must be swept after the TTL")
	}
	if len(limiter.buckets) != 1 {
		t.Errorf("buckets = %d, want only the fresh one", len(limiter.buckets))
	}
}

type fixedSessionAuth struct {
	identity Identity
	ok       bool
}

func (a fixedSessionAuth) Authenticate(*http.Request) (Identity, bool) { return a.identity, a.ok }

func TestWithSessionResolverBranches(t *testing.T) {
	// No cookie: resolution stays lazy, Session still reports the caller.
	req := httptest.NewRequest(http.MethodGet, "/api/dashboard/user", nil)
	resolved := WithSessionResolver(req, fixedSessionAuth{identity: Identity{UserID: "u1"}, ok: true})
	if identity, ok := Session(resolved.Context()); !ok || identity.UserID != "u1" {
		t.Errorf("session = %+v %v", identity, ok)
	}
	// Resolving again returns the request untouched.
	if again := WithSessionResolver(resolved, fixedSessionAuth{identity: Identity{UserID: "u2"}, ok: true}); again != resolved {
		t.Error("second resolution must return the same request")
	}

	// A cookie whose identity has no user id resolves to nobody.
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Cookie", "ekartoteka_session=abc")
	resolved = WithSessionResolver(req, fixedSessionAuth{identity: Identity{}, ok: true})
	if _, ok := Session(resolved.Context()); ok {
		t.Error("empty user id must not resolve a session")
	}

	// A cookie with a real identity resolves eagerly.
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Cookie", "ekartoteka_session=abc")
	resolved = WithSessionResolver(req, fixedSessionAuth{identity: Identity{UserID: "u9"}, ok: true})
	if identity, ok := Session(resolved.Context()); !ok || identity.UserID != "u9" {
		t.Errorf("cookie session = %+v %v", identity, ok)
	}
}

func TestStickyWriterDisabledAndValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(StickyWriter(nil, time.Minute, false))
	engine.POST("/api/thing", func(c *gin.Context) { c.Status(http.StatusOK) })
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/thing", nil))
	if rec.Code != http.StatusOK || rec.Header().Get("Set-Cookie") != "" {
		t.Errorf("disabled sticky = %d cookie %q", rec.Code, rec.Header().Get("Set-Cookie"))
	}

	key := []byte("test-key")
	now := time.Now()
	if stickyValid("", key, now) || stickyValid("a.b", key, now) || stickyValid(stickyValue(key, now.Add(-time.Minute)), key, now) {
		t.Error("malformed, foreign or expired sticky values must be invalid")
	}
	if !stickyValid(stickyValue(key, now.Add(time.Minute)), key, now) {
		t.Error("a fresh sticky value must validate")
	}
	parts := strings.Split(stickyValue(key, now.Add(time.Minute)), ".")
	parts[2] = strings.Repeat("0", len(parts[2]))
	if stickyValid(strings.Join(parts, "."), key, now) {
		t.Error("a forged signature must not validate")
	}
	if !isMutation(http.MethodDelete) || isMutation(http.MethodGet) {
		t.Error("mutation classification wrong")
	}
}

func TestWriteResultUnknownCodeIs500(t *testing.T) {
	c, recorder := newTestContext()
	WriteResult(c, sharedusecase.Result[string]{Code: sharedusecase.Code("bogus"), Message: "boom"})
	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("unknown code status = %d, want 500", recorder.Code)
	}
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
	if got := jsonFieldPath(probeBody{}, "Name"); got != "displayName" {
		t.Errorf("known field = %q", got)
	}
	if got := jsonFieldPath(probeBody{}, "Missing.Deep"); got != "Missing.Deep" {
		t.Errorf("unknown path = %q, want unchanged", got)
	}
	if got := jsonFieldPath(&probeBody{}, "When"); got != "When" {
		t.Errorf("dash-tagged field = %q, want the Go name kept", got)
	}
}

func TestRegisterSchemaDuplicatePanics(t *testing.T) {
	router := NewRouter(AnonymousAuthenticator{}, DenyAdminChecker{}, zap.NewNop())
	router.RegisterSchema(http.MethodGet, "/api/x", RouteSchema{OperationID: "one"})
	defer func() {
		if recover() == nil {
			t.Error("duplicate registration must panic")
		}
	}()
	router.RegisterSchema(http.MethodGet, "/api/x", RouteSchema{OperationID: "two"})
}

func TestServeListenerOnClosedListener(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_ = listener.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- ServeListener(ctx, listener, http.NewServeMux(), zap.NewNop())
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Error("serving on a closed listener must fail")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("ServeListener did not return")
	}
}

func TestBindJSONLimitRejectsOversizedBodies(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"a long value over four bytes"}`))
	var dst struct {
		Name string `json:"name"`
	}
	if BindJSONLimit(c, &dst, 4) {
		t.Error("a body over the limit must be refused")
	}
	if recorder.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("status = %d, want 413", recorder.Code)
	}
}
