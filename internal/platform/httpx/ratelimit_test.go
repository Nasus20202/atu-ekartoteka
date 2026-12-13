package httpx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRateLimitRefusesOverBudgetPerIP(t *testing.T) {
	t.Parallel()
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
		require.Equal(t, http.StatusOK, recorder.Code, "request %d: status %d, want 200", i, recorder.Code)
	}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("POST", "/login", strings.NewReader(`{"email":"a@example.pl"}`))
	request.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(recorder, request)
	assert.Equal(t, http.StatusTooManyRequests, recorder.Code, "over-budget status = %d, want 429", recorder.Code)
	assert.True(t, strings.Contains(recorder.Body.String(), `"code":"failed"`), "body = %s, want the shared error shape", recorder.Body.String())
}

func TestRateLimitPerAccountSurvivesIPChange(t *testing.T) {
	t.Parallel()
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
	code := send("203.0.113.1", "Jan@Example.pl")
	require.Equal(t, http.StatusOK, code, "first status = %d", code)
	code = send("203.0.113.2", "jan@example.pl")
	assert.Equal(t, http.StatusTooManyRequests, code, "same account from another IP: status = %d, want 429", code)
	code = send("203.0.113.3", "other@example.pl")
	assert.Equal(t, http.StatusOK, code, "other account: status = %d, want 200", code)
}

func TestRateLimitRestoresBody(t *testing.T) {
	t.Parallel()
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
	assert.Equal(t, http.StatusOK, recorder.Code, "handler status = %d, want 200 (body must survive the peek)", recorder.Code)
}
