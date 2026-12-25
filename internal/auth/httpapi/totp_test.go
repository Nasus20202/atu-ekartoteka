package httpapi_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type totpSetupResponse struct {
	Secret          string   `json:"secret"`
	ProvisioningURI string   `json:"provisioningUri"`
	RecoveryCodes   []string `json:"recoveryCodes"`
}

func currentTotpCode(t *testing.T, secret string) string {
	t.Helper()
	code, err := totp.GenerateCode(secret, time.Now())
	require.NoError(t, err)
	return code
}

func decodeBody[T any](t *testing.T, body string) T {
	t.Helper()
	var out T
	require.NoError(t, json.Unmarshal([]byte(body), &out), "body: %s", body)
	return out
}

func TestTotpHandlersEndToEnd(t *testing.T) {
	router := setupAuthHandlers(t)

	// Every endpoint refuses an anonymous caller.
	for _, path := range []string{
		"/api/account/totp/setup",
		"/api/account/totp/confirm",
		"/api/account/totp/disable",
		"/api/account/totp/recovery-codes",
	} {
		rec := doAuth(t, router, http.MethodPost, path, "", `{}`)
		require.Equal(t, http.StatusUnauthorized, rec.Code, "anonymous %s: %d %s", path, rec.Code, rec.Body.String())
	}

	login := doAuth(t, router, http.MethodPost, "/api/auth/login", "", `{"email":"tenant@handlers.test","password":"AdminPassword123!"}`)
	require.Equal(t, http.StatusOK, login.Code, "login: %d %s", login.Code, login.Body.String())
	cookie := strings.SplitN(login.Header().Get("Set-Cookie"), ";", 2)[0]
	require.NotEmpty(t, cookie, "login set no cookie")

	// Setup returns the secret, the provisioning URI and ten recovery codes.
	setup := doAuth(t, router, http.MethodPost, "/api/account/totp/setup", cookie, "")
	require.Equal(t, http.StatusOK, setup.Code, "setup: %d %s", setup.Code, setup.Body.String())
	enrollment := decodeBody[totpSetupResponse](t, setup.Body.String())
	assert.NotEmpty(t, enrollment.Secret, "setup: %+v", enrollment)
	assert.Contains(t, enrollment.ProvisioningURI, "otpauth://totp/", "setup: %+v", enrollment)
	assert.Len(t, enrollment.RecoveryCodes, 10, "setup: %+v", enrollment)

	// A malformed body is refused before the use case runs.
	rec := doAuth(t, router, http.MethodPost, "/api/account/totp/confirm", cookie, `{`)
	require.Equal(t, http.StatusBadRequest, rec.Code, "malformed confirm: %d %s", rec.Code, rec.Body.String())

	// A wrong code keeps the enrollment pending.
	rec = doAuth(t, router, http.MethodPost, "/api/account/totp/confirm", cookie,
		`{"code":"000000","recoveryCodes":["AAAA-BBBB-CCCC"]}`)
	require.Equal(t, http.StatusBadRequest, rec.Code, "wrong confirm code: %d %s", rec.Code, rec.Body.String())

	// The valid code enables 2FA and answers with the stored codes.
	confirm := doAuth(t, router, http.MethodPost, "/api/account/totp/confirm", cookie,
		`{"code":"`+currentTotpCode(t, enrollment.Secret)+`","recoveryCodes":`+
			`["`+strings.Join(enrollment.RecoveryCodes, `","`)+`"]}`)
	require.Equal(t, http.StatusOK, confirm.Code, "confirm: %d %s", confirm.Code, confirm.Body.String())
	confirmed := decodeBody[totpSetupResponse](t, confirm.Body.String())
	assert.Len(t, confirmed.RecoveryCodes, 10, "confirm: %+v", confirmed)

	// Login now demands the second factor, then accepts it.
	rec = doAuth(t, router, http.MethodPost, "/api/auth/login", "", `{"email":"tenant@handlers.test","password":"AdminPassword123!"}`)
	require.Equal(t, http.StatusUnauthorized, rec.Code, "login without code: %d %s", rec.Code, rec.Body.String())
	assert.Contains(t, rec.Body.String(), "totp-required", "login without code: %s", rec.Body.String())

	secondLogin := doAuth(t, router, http.MethodPost, "/api/auth/login", "",
		`{"email":"tenant@handlers.test","password":"AdminPassword123!","totpCode":"`+currentTotpCode(t, enrollment.Secret)+`"}`)
	require.Equal(t, http.StatusOK, secondLogin.Code, "login with code: %d %s", secondLogin.Code, secondLogin.Body.String())

	// Login with a recovery code works too.
	recoveryLogin := doAuth(t, router, http.MethodPost, "/api/auth/login", "",
		`{"email":"tenant@handlers.test","password":"AdminPassword123!","totpCode":"`+enrollment.RecoveryCodes[0]+`"}`)
	require.Equal(t, http.StatusOK, recoveryLogin.Code, "login with recovery code: %d %s", recoveryLogin.Code, recoveryLogin.Body.String())

	// Regenerating demands the current code and answers with fresh codes.
	rec = doAuth(t, router, http.MethodPost, "/api/account/totp/recovery-codes", cookie, `{"code":"000000"}`)
	require.Equal(t, http.StatusBadRequest, rec.Code, "wrong regenerate code: %d %s", rec.Code, rec.Body.String())
	regenerated := doAuth(t, router, http.MethodPost, "/api/account/totp/recovery-codes", cookie,
		`{"code":"`+currentTotpCode(t, enrollment.Secret)+`"}`)
	require.Equal(t, http.StatusOK, regenerated.Code, "regenerate: %d %s", regenerated.Code, regenerated.Body.String())
	fresh := decodeBody[totpSetupResponse](t, regenerated.Body.String())
	assert.Len(t, fresh.RecoveryCodes, 10, "regenerate: %+v", fresh)
	assert.NotEqual(t, enrollment.RecoveryCodes, fresh.RecoveryCodes, "regenerate returned the old codes")

	// Disabling demands the current code and clears the state.
	rec = doAuth(t, router, http.MethodPost, "/api/account/totp/disable", cookie, `{"code":"000000"}`)
	require.Equal(t, http.StatusBadRequest, rec.Code, "wrong disable code: %d %s", rec.Code, rec.Body.String())
	disabled := doAuth(t, router, http.MethodPost, "/api/account/totp/disable", cookie,
		`{"code":"`+currentTotpCode(t, enrollment.Secret)+`"}`)
	require.Equal(t, http.StatusOK, disabled.Code, "disable: %d %s", disabled.Code, disabled.Body.String())
	assert.JSONEq(t, `{"ok":true}`, disabled.Body.String(), "disable: %s", disabled.Body.String())

	// With 2FA disabled the login is a plain password login again.
	rec = doAuth(t, router, http.MethodPost, "/api/auth/login", "", `{"email":"tenant@handlers.test","password":"AdminPassword123!"}`)
	require.Equal(t, http.StatusOK, rec.Code, "login after disable: %d %s", rec.Code, rec.Body.String())
}
