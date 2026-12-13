package httpx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRateLimitRefusesOverBudgetPerIP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.POST("/login", RateLimit(60, 2, "email"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	for i := 0; i < 2; i++ {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest("POST", "/login", strings.NewReader(`{"email":"a@example.pl"}`))
		request.Header.Set("Content-Type", "application/json")
		engine.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusOK {
			t.Fatalf("request %d: status %d, want 200", i, recorder.Code)
		}
	}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("POST", "/login", strings.NewReader(`{"email":"a@example.pl"}`))
	request.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusTooManyRequests {
		t.Errorf("over-budget status = %d, want 429", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), `"code":"failed"`) {
		t.Errorf("body = %s, want the shared error shape", recorder.Body.String())
	}
}

func TestRateLimitPerAccountSurvivesIPChange(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.POST("/login", RateLimit(6000, 1, "email"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	send := func(ip, email string) int {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest("POST", "/login", strings.NewReader(`{"email":"`+email+`"}`))
		request.Header.Set("Content-Type", "application/json")
		request.RemoteAddr = ip + ":1234"
		engine.ServeHTTP(recorder, request)
		return recorder.Code
	}
	if code := send("203.0.113.1", "Jan@Example.pl"); code != http.StatusOK {
		t.Fatalf("first status = %d", code)
	}
	if code := send("203.0.113.2", "jan@example.pl"); code != http.StatusTooManyRequests {
		t.Errorf("same account from another IP: status = %d, want 429", code)
	}
	if code := send("203.0.113.3", "other@example.pl"); code != http.StatusOK {
		t.Errorf("other account: status = %d, want 200", code)
	}
}

func TestRateLimitRestoresBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.POST("/login", RateLimit(60, 5, "email"), func(c *gin.Context) {
		var body map[string]string
		if err := c.ShouldBindJSON(&body); err != nil || body["email"] != "a@example.pl" {
			c.Status(http.StatusBadRequest)
			return
		}
		c.Status(http.StatusOK)
	})
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("POST", "/login", strings.NewReader(`{"email":"a@example.pl"}`))
	request.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Errorf("handler status = %d, want 200 (body must survive the peek)", recorder.Code)
	}
}
