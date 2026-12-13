package swagger

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

func decodeSpec(t *testing.T, data []byte) map[string]any {
	t.Helper()
	var spec map[string]any
	if err := json.Unmarshal(data, &spec); err != nil {
		t.Fatalf("spec is not JSON: %v", err)
	}
	return spec
}

func TestBuildSpecFromRoutes(t *testing.T) {
	spec := decodeSpec(t, BuildSpec([]httpx.Route{
		{Method: "GET", Path: "/api/health/liveness", Policy: "Public"},
		{Method: "POST", Path: "/api/auth/login", Policy: "Public"},
		{Method: "GET", Path: "/api/admin/apartments", Policy: "Admin"},
		{Method: "DELETE", Path: "/api/admin/votings/:votingId", Policy: "Admin"},
		{Method: "GET", Path: "/api/dashboard/user", Policy: "User"},
		{Method: "GET", Path: "/swagger/doc.json", Policy: "Admin"},
	}, nil, "1.2.3"))
	if spec["openapi"] != "3.0.3" {
		t.Errorf("openapi = %v", spec["openapi"])
	}
	paths := spec["paths"].(map[string]any)
	if len(paths) != 5 {
		t.Fatalf("paths = %d, want 5 (swagger itself excluded)", len(paths))
	}
	admin := paths["/api/admin/apartments"].(map[string]any)["get"].(map[string]any)
	if _, ok := admin["security"]; !ok {
		t.Error("Admin operation carries no security requirement")
	}
	public := paths["/api/health/liveness"].(map[string]any)["get"].(map[string]any)
	if _, ok := public["security"]; ok {
		t.Error("public operation carries a security requirement")
	}
	login := paths["/api/auth/login"].(map[string]any)["post"].(map[string]any)
	if _, ok := login["requestBody"]; !ok {
		t.Error("POST operation carries no requestBody")
	}
	voting := paths["/api/admin/votings/{votingId}"].(map[string]any)["delete"].(map[string]any)
	params := voting["parameters"].([]any)
	if len(params) != 1 || params[0].(map[string]any)["name"] != "votingId" {
		t.Errorf("path parameters = %v", params)
	}
	if !strings.Contains(spec["info"].(map[string]any)["description"].(string), "ENABLE_SWAGGER") {
		t.Error("info description does not mention the opt-in")
	}
}

func TestRegisterServesSpecAndUI(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := httpx.NewRouter(httpx.AnonymousAuthenticator{}, httpx.DenyAdminChecker{}, zap.NewNop())
	router.Get(httpx.Public, "/api/health/liveness", func(c *gin.Context) { c.Status(http.StatusOK) })
	Register(router, "test")

	listed := map[string]bool{}
	for _, route := range router.Routes() {
		listed[route.Method+" "+route.Path] = true
	}
	if !listed["GET /swagger/*rest"] {
		t.Fatalf("swagger routes missing from registry: %v", router.Routes())
	}
	// The spec route is Admin-guarded: anonymous callers are refused.
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, DocPath, nil))
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("anonymous doc.json = %d, want 401", rec.Code)
	}
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health/liveness", nil))
	if rec.Code != http.StatusOK {
		t.Errorf("public route = %d", rec.Code)
	}
}
