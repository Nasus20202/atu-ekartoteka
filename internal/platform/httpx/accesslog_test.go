package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging/logtest"
)

func accessEngine() *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(httpx.RequestID())
	engine.Use(httpx.AccessLog(logging.New("http")))
	engine.GET("/api/things/:id", func(c *gin.Context) {
		httpx.WriteJSON(c.Writer, http.StatusOK, map[string]string{"id": c.Param("id")})
	})
	engine.GET("/api/health/readiness", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	engine.GET("/assets/app.js", func(c *gin.Context) {
		_, _ = c.Writer.WriteString("console.log(1)")
	})
	engine.GET("/api/broken", func(c *gin.Context) {
		c.Status(http.StatusInternalServerError)
	})
	return engine
}

func TestAccessLogPageRoutePatternWithoutMethod(t *testing.T) {
	capture := logtest.Start(t)
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(httpx.RequestID())
	engine.Use(httpx.AccessLog(logging.New("http"), func(_ *gin.Context) string {
		return "GET /login"
	}))
	engine.NoRoute(func(c *gin.Context) { c.Status(http.StatusOK) })

	accessCall(t, engine, http.MethodGet, "/login")

	entries := capture.Find(t, "request")
	if len(entries) != 1 || entries[0]["route"] != "/login" || entries[0]["method"] != "GET" {
		t.Fatalf("entries: %s", capture.String())
	}
}

func accessCall(t *testing.T, engine *gin.Engine, method, target string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, httptest.NewRequest(method, target, nil))
	return recorder
}

func TestAccessLogInfoForSuccess(t *testing.T) {
	capture := logtest.Start(t)
	engine := accessEngine()
	accessCall(t, engine, http.MethodGet, "/api/things/123?secret=query")

	entries := capture.Find(t, "request")
	if len(entries) != 1 {
		t.Fatalf("entries: %s", capture.String())
	}
	entry := entries[0]
	if entry["level"] != "info" || entry["logger"] != "http" || entry["method"] != "GET" ||
		entry["route"] != "/api/things/:id" || entry["status"] != float64(200) {
		t.Errorf("entry: %v", entry)
	}
	if _, ok := entry["duration_ms"]; !ok {
		t.Errorf("no duration_ms: %v", entry)
	}
	if requestID, _ := entry["request_id"].(string); requestID == "" {
		t.Errorf("no request_id: %v", entry)
	}
	if strings.Contains(entry["route"].(string), "123") || strings.Contains(entry["route"].(string), "secret") {
		t.Errorf("route carries the raw path or query: %v", entry["route"])
	}
}

func TestAccessLogLevels(t *testing.T) {
	capture := logtest.Start(t)
	engine := accessEngine()

	accessCall(t, engine, http.MethodGet, "/api/nope")
	accessCall(t, engine, http.MethodGet, "/api/broken")
	accessCall(t, engine, http.MethodGet, "/api/health/readiness")
	accessCall(t, engine, http.MethodGet, "/assets/app.js")

	entries := capture.Find(t, "request")
	if len(entries) != 4 {
		t.Fatalf("entries: %s", capture.String())
	}
	want := []string{"warn", "error", "debug", "debug"}
	for i, level := range want {
		if entries[i]["level"] != level {
			t.Errorf("entry %d level = %v, want %s (%v)", i, entries[i]["level"], level, entries[i])
		}
	}
}
