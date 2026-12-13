package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx/httpxtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging/logtest"
)

func TestCrossOrigin(t *testing.T) {
	capture := logtest.Start(t)
	protect, err := httpx.CrossOrigin(logging.New("http"), "https://ekartoteka.example.com")
	if err != nil {
		t.Fatal(err)
	}
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(protect)
	engine.Any("/api/account/profile", func(c *gin.Context) {
		c.Writer.WriteHeader(http.StatusNoContent)
	})
	handler := engine

	cases := []struct {
		name, method, site, origin string
		want                       int
	}{
		{"same-origin form post", http.MethodPost, "same-origin", "", http.StatusNoContent},
		{"typed address", http.MethodPost, "none", "", http.StatusNoContent},
		{"a script or another server", http.MethodPatch, "", "", http.StatusNoContent},
		{"cross-site post", http.MethodPost, "cross-site", "https://evil.example", http.StatusForbidden},
		{"same-site but another origin", http.MethodDelete, "same-site", "https://sub.example.com", http.StatusForbidden},
		{"old browser, foreign origin", http.MethodPut, "", "https://evil.example", http.StatusForbidden},
		{"public origin behind a proxy", http.MethodPost, "cross-site", "https://ekartoteka.example.com", http.StatusNoContent},
		{"cross-site read", http.MethodGet, "cross-site", "https://evil.example", http.StatusNoContent},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "http://internal:3000/api/account/profile", nil)
			if tc.site != "" {
				req.Header.Set("Sec-Fetch-Site", tc.site)
			}
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
			if tc.want == http.StatusForbidden && !httpxtest.JSONEqual(rec.Body.String(), `{"code":"forbidden","message":"Forbidden"}`) {
				t.Errorf("body = %s", rec.Body.String())
			}
		})
	}

	refused := capture.Find(t, "Cross-origin request refused")
	if len(refused) != 3 || refused[0]["path"] != "/api/account/profile" || refused[0]["level"] != "warn" {
		t.Errorf("log: %s", capture.String())
	}

	if _, err := httpx.CrossOrigin(logging.New("http"), "not an origin"); err == nil {
		t.Error("an invalid trusted origin was accepted")
	}
}
