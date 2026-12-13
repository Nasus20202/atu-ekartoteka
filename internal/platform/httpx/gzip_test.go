package httpx_test

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

func gzipEngine(handler gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(httpx.Gzip())
	engine.Handle(http.MethodGet, "/x", handler)
	engine.Handle(http.MethodHead, "/x", handler)
	return engine
}

func gzipCall(engine *gin.Engine, method string, headers map[string]string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, "/x", nil)
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, request)
	return recorder
}

func gunzip(t *testing.T, body string) string {
	t.Helper()
	reader, err := gzip.NewReader(strings.NewReader(body))
	require.NoError(t, err, "gunzip: %v", err)
	decoded, err := io.ReadAll(reader)
	require.NoError(t, err, "read gzipped body: %v", err)
	return string(decoded)
}

func bigBody(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	c.JSON(http.StatusOK, map[string]string{"data": strings.Repeat("x", 4096)})
}

func TestGzipNegotiated(t *testing.T) {
	t.Parallel()
	engine := gzipEngine(bigBody)
	recorder := gzipCall(engine, "GET", map[string]string{"Accept-Encoding": "gzip"})
	got := recorder.Header().Get("Content-Encoding")
	require.Equal(t, "gzip", got, "Content-Encoding = %q, body prefix %q", got, recorder.Body.String()[:min(16, recorder.Body.Len())])
	got = recorder.Header().Get("Content-Length")
	assert.False(t, got != "" && got != strconv.Itoa(recorder.Body.Len()), "Content-Length %q must match the gzipped body length %d", got, recorder.Body.Len())
	got = recorder.Header().Get("Vary")
	assert.True(t, strings.Contains(got, "Accept-Encoding"), "Vary = %q, want Accept-Encoding", got)
	decoded := gunzip(t, recorder.Body.String())
	assert.True(t, strings.Contains(decoded, strings.Repeat("x", 4096)), "gunzipped body does not hold the payload")
	assert.Less(t, recorder.Body.Len(), 4096, "gzipped body (%d bytes) is not smaller than the payload", recorder.Body.Len())
}

func TestGzipNotNegotiated(t *testing.T) {
	t.Parallel()
	engine := gzipEngine(bigBody)
	for name, headers := range map[string]map[string]string{
		"absent":         {},
		"br only":        {"Accept-Encoding": "br"},
		"gzip refused":   {"Accept-Encoding": "gzip;q=0"},
		"gzip zero star": {"Accept-Encoding": "br, *;q=0.5, gzip;q=0"},
	} {
		recorder := gzipCall(engine, "GET", headers)
		got := recorder.Header().Get("Content-Encoding")
		assert.Equal(t, "", got, "%s: Content-Encoding = %q, want identity", name, got)
		assert.True(t, strings.Contains(recorder.Body.String(), strings.Repeat("x", 4096)), "%s: identity body lost", name)
	}
}

func TestGzipStarAndPartialQ(t *testing.T) {
	t.Parallel()
	engine := gzipEngine(bigBody)
	for _, value := range []string{"*", "br, gzip;q=0.5"} {
		recorder := gzipCall(engine, "GET", map[string]string{"Accept-Encoding": value})
		got := recorder.Header().Get("Content-Encoding")
		assert.Equal(t, "gzip", got, "Accept-Encoding %q: Content-Encoding = %q, want gzip", value, got)
	}
}

func TestGzipSmallBodyStaysIdentity(t *testing.T) {
	t.Parallel()
	engine := gzipEngine(func(c *gin.Context) {
		c.JSON(http.StatusOK, map[string]string{"ok": "yes"})
	})
	recorder := gzipCall(engine, "GET", map[string]string{"Accept-Encoding": "gzip"})
	got := recorder.Header().Get("Content-Encoding")
	require.Equal(t, "", got, "small body Content-Encoding = %q", got)
	assert.JSONEq(t, `{"ok":"yes"}`, recorder.Body.String(), "body = %q", recorder.Body.String())
}

func TestGzipSkipsRangeHeadAndNoBodyStatuses(t *testing.T) {
	t.Parallel()
	engine := gzipEngine(bigBody)
	recorder := gzipCall(engine, "GET", map[string]string{"Accept-Encoding": "gzip", "Range": "bytes=0-99"})
	got := recorder.Header().Get("Content-Encoding")
	assert.Equal(t, "", got, "Range request Content-Encoding = %q, want identity so ServeFile can answer 206", got)
	recorder = gzipCall(engine, "HEAD", map[string]string{"Accept-Encoding": "gzip"})
	got = recorder.Header().Get("Content-Encoding")
	assert.Equal(t, "", got, "HEAD Content-Encoding = %q", got)

	for _, status := range []int{http.StatusNoContent, http.StatusNotModified} {
		statusEngine := gzipEngine(func(c *gin.Context) {
			c.Writer.WriteHeader(status)
		})
		recorder = gzipCall(statusEngine, "GET", map[string]string{"Accept-Encoding": "gzip"})
		assert.Equal(t, status, recorder.Code, "status = %d, want %d", recorder.Code, status)
		assert.Equal(t, 0, recorder.Body.Len(), "status %d body = %q, want empty", status, recorder.Body.String())
	}
}

func TestGzipSkipsAlreadyEncoded(t *testing.T) {
	t.Parallel()
	engine := gzipEngine(func(c *gin.Context) {
		c.Writer.Header().Set("Content-Encoding", "br")
		c.Writer.Header().Set("ETag", `"strong"`)
		_, _ = c.Writer.Write([]byte(strings.Repeat("x", 4096)))
	})
	recorder := gzipCall(engine, "GET", map[string]string{"Accept-Encoding": "gzip"})
	// The middleware strips its own gzip markers for an already-encoded
	// response; the body itself must pass through unprocessed.
	got := recorder.Header().Get("Content-Encoding")
	require.NotEqual(t, "gzip", got, "already-encoded body was gzipped again")
	assert.Equal(t, strings.Repeat("x", 4096), recorder.Body.String(), "already-encoded body was re-processed")
}

func TestGzipLeavesHandlerETagAlone(t *testing.T) {
	t.Parallel()
	engine := gzipEngine(func(c *gin.Context) {
		c.Writer.Header().Set("ETag", `"abc123"`)
		_, _ = c.Writer.Write([]byte(strings.Repeat("x", 4096)))
	})
	recorder := gzipCall(engine, "GET", map[string]string{"Accept-Encoding": "gzip"})
	got := recorder.Header().Get("ETag")
	assert.Equal(t, `"abc123"`, got, "ETag = %q, want the handler's strong tag unchanged", got)
}

func TestGzipServeFileRangeAndCompression(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	file := filepath.Join(dir, "asset.js")
	content := strings.Repeat("console.log('hello');\n", 300)
	err := os.WriteFile(file, []byte(content), 0o600)
	require.NoError(t, err)
	engine := gzipEngine(func(c *gin.Context) {
		http.ServeFile(c.Writer, c.Request, file)
	})

	recorder := gzipCall(engine, "GET", map[string]string{"Accept-Encoding": "gzip"})
	got := recorder.Header().Get("Content-Encoding")
	require.Equal(t, "gzip", got, "static file Content-Encoding = %q", got)
	decoded := gunzip(t, recorder.Body.String())
	assert.Equal(t, content, decoded, "static file did not round-trip through gzip")

	recorder = gzipCall(engine, "GET", map[string]string{"Accept-Encoding": "gzip", "Range": "bytes=0-9"})
	got = recorder.Header().Get("Content-Encoding")
	require.Equal(t, "", got, "range Content-Encoding = %q, want identity", got)
	assert.Equal(t, http.StatusPartialContent, recorder.Code, "range answer: %d %q", recorder.Code, recorder.Body.String())
	assert.Equal(t, content[:10], recorder.Body.String(), "range answer: %d %q", recorder.Code, recorder.Body.String())
}
