package app

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/config"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

// Coverage matrix: one seeded database, both sessions, every registered
// route exercised end-to-end (handler, use case and store). Statuses are
// asserted loosely (the endpoint must answer, not 404/405/500) except
// where the outcome is the point of the call.
func TestEveryRouteAnswers(t *testing.T) {
	fresh := dbtest.New(t)
	cfg := config.FromEnv(func(key string) string {
		return map[string]string{
			"DATABASE_URL": fresh.URL,
			"WEB_DIR":      t.TempDir(),
			"AUTH_SECRET":  "test-secret-for-matrix-coverage-32by",
		}[key]
	})
	db := fresh.Open(t)
	parts, err := buildParts(cfg, db, newShared())
	require.NoError(t, err)
	router := NewRouter(cfg, db, parts, Telemetry{})

	seedMatrixData(t, db)
	admin := loginMatrix(t, router, "admin@matrix.test")
	tenant := loginMatrix(t, router, "tenant@matrix.test")

	type call struct {
		method, path string
		body         string
		cookie       string
		wantStatus   int // 0 = any except 404/405/500
	}
	calls := []call{
		// Public surface.
		{http.MethodGet, "/api/health", "", "", 200},
		{http.MethodGet, "/api/health/liveness", "", "", 200},
		{http.MethodGet, "/api/health/readiness", "", "", 200},
		{http.MethodGet, "/api/setup/check", "", "", 200},
		{http.MethodGet, "/api/tracking", "", "", 200},
		{http.MethodGet, "/api/config/turnstile", "", "", 200},
		{http.MethodGet, "/api/config/google", "", "", 200},
		{http.MethodGet, "/api/privacy", "", "", 200},
		{http.MethodGet, "/api/privacy-policy", "", "", 200},
		{http.MethodGet, "/api/version", "", "", 200},
		{http.MethodGet, "/api/auth/session", "", "", 200},
		{http.MethodPost, "/api/auth/session", "", "", 200},
		{http.MethodPost, "/api/auth/register", `{"email":"registered@matrix.test","password":"AdminPassword123!","name":"Nowy"}`, "", 200},
		{http.MethodPost, "/api/auth/password/forgot", `{"email":"tenant@matrix.test"}`, "", 200},
		{http.MethodPost, "/api/auth/password/reset", `{"token":"bogus","password":"AdminPassword123!"}`, "", 200},
		{http.MethodPost, "/api/auth/email/verify", `{"token":"bogus"}`, "", 200},
		{http.MethodGet, "/api/auth/google", "", "", 404},
		{http.MethodGet, "/api/auth/callback/google?code=x&state=y", "", "", 0},
		{http.MethodGet, "/api/votings/confirm/bogus-token", "", "", 0},
		// Tenant surface.
		{http.MethodGet, "/api/account/me", "", tenant, 200},
		{http.MethodPatch, "/api/account/profile", `{}`, tenant, 0},
		{http.MethodPatch, "/api/account/profile", `{"name":"Jan Kowalski"}`, tenant, 200},
		{http.MethodPost, "/api/account/verification", "", tenant, 0},
		{http.MethodGet, "/api/dashboard/context", "", tenant, 200},
		{http.MethodGet, "/api/dashboard/user", "", tenant, 200},
		{http.MethodGet, "/api/dashboard/charge-totals", "", tenant, 200},
		{http.MethodGet, "/api/dashboard/monthly-charges", "", tenant, 200},
		{http.MethodGet, "/api/dashboard/votings", "", tenant, 200},
		{http.MethodGet, "/api/charges/overview", "", tenant, 200},
		{http.MethodGet, "/api/charges/apartments/apt-1", "", tenant, 200},
		{http.MethodGet, "/api/charges/apartments/apt-404", "", tenant, 404},
		{http.MethodGet, "/api/payments/overview", "", tenant, 200},
		{http.MethodGet, "/api/payments/apartments/apt-1/2025", "", tenant, 200},
		{http.MethodGet, "/api/payments/apartments/apt-1/1800", "", tenant, 404},
		{http.MethodGet, "/api/settlements/default-apartment", "", tenant, 200},
		{http.MethodGet, "/api/settlements/apartments/apt-1", "", tenant, 200},
		{http.MethodGet, "/api/votings", "", tenant, 200},
		{http.MethodGet, "/api/votings/awaiting", "", tenant, 200},
		{http.MethodGet, "/api/votings/v1", "", tenant, 200},
		{http.MethodPost, "/api/votings/v1/confirmation", `{"answers":{"apt-1":{"q1":"FOR"}}}`, tenant, 200},
		// Admin surface.
		{http.MethodGet, "/api/admin/stats", "", admin, 200},
		{http.MethodGet, "/api/admin/stats?associations=true", "", admin, 200},
		{http.MethodGet, "/api/admin/hoa", "", admin, 200},
		{http.MethodGet, "/api/admin/hoa?search=Lipowa", "", admin, 200},
		{http.MethodGet, "/api/admin/hoa/notices", "", admin, 200},
		{http.MethodPatch, "/api/admin/hoa", `{"id":"hoa-1","name":"Wspólnota Lipowa"}`, admin, 200},
		{http.MethodGet, "/api/admin/apartments", "", admin, 200},
		{http.MethodGet, "/api/admin/apartments?page=1&limit=2&search=Lipowa&sort=label&order=asc", "", admin, 200},
		{http.MethodGet, "/api/admin/apartments/hoa-1/apt-1", "", admin, 200},
		{http.MethodPatch, "/api/admin/apartments", `{"apartmentId":"apt-3","isActive":false}`, admin, 200},
		{http.MethodPatch, "/api/admin/apartments", `{"apartmentId":"apt-3","isActive":true}`, admin, 200},
		{http.MethodGet, "/api/admin/unassigned-apartments", "", admin, 200},
		{http.MethodGet, "/api/admin/users", "", admin, 200},
		{http.MethodGet, "/api/admin/users?role=TENANT&status=APPROVED&sort=email&order=desc&page=1&limit=5", "", admin, 200},
		{http.MethodPost, "/api/admin/users", `{"email":"created@matrix.test","password":"AdminPassword123!","name":"Utworzony","role":"TENANT","status":"APPROVED"}`, admin, 200},
		{http.MethodPatch, "/api/admin/users", `{"userId":"tenant-1","status":"APPROVED"}`, admin, 200},
		{http.MethodPost, "/api/admin/users/bulk-create", `{"apartmentIds":["apt-2"]}`, admin, 200},
		{http.MethodPost, "/api/admin/users/bulk-assign", `{"apartmentIds":["apt-4"]}`, admin, 200},
		{http.MethodGet, "/api/admin/settings", "", admin, 200},
		{http.MethodPatch, "/api/admin/settings", `{"tenantHistoryYearsBack":5}`, admin, 200},
		{http.MethodPut, "/api/admin/settings", `{"tenantHistoryYearsBack":3}`, admin, 200},
		{http.MethodPost, "/api/admin/import/validate", `{}`, admin, 0},
		{http.MethodPost, "/api/admin/import/validate", `{"skipFullValidation":true}`, admin, 0},
		{http.MethodPost, "/api/admin/import", `{}`, admin, 400},
		{http.MethodGet, "/api/admin/votings", "", admin, 200},
		{http.MethodGet, "/api/admin/votings?hoaId=hoa-1&status=ACTIVE", "", admin, 200},
		{http.MethodGet, "/api/admin/votings/v1", "", admin, 200},
		{http.MethodGet, "/api/admin/votings/v1/apartments", "", admin, 200},
		{http.MethodPost, "/api/admin/votings/v1/notify", `{"userIds":["tenant-1"]}`, admin, 200},
		{http.MethodPost, "/api/admin/votings/v1/meeting-ballots", `{"apartmentId":"apt-2","answers":{"q1":"FOR"}}`, admin, 0},
		{http.MethodPost, "/api/auth/logout", "", tenant, 204},
	}
	for _, c := range calls {
		var body *strings.Reader
		if c.body != "" {
			body = strings.NewReader(c.body)
		} else {
			body = strings.NewReader("")
		}
		req := httptest.NewRequest(c.method, c.path, body)
		if c.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if c.cookie != "" {
			req.Header.Set("Cookie", c.cookie)
		}
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)
		if c.wantStatus != 0 {
			assert.Equal(t, c.wantStatus, recorder.Code, "%s %s: status %d, want %d (body %s)", c.method, c.path, recorder.Code, c.wantStatus, recorder.Body.String())
			continue
		}
		assert.NotEqual(t, http.StatusNotFound, recorder.Code, "%s %s: status %d (body %s)", c.method, c.path, recorder.Code, recorder.Body.String())
		assert.NotEqual(t, http.StatusMethodNotAllowed, recorder.Code, "%s %s: status %d (body %s)", c.method, c.path, recorder.Code, recorder.Body.String())
		assert.Less(t, recorder.Code, 500, "%s %s: status %d (body %s)", c.method, c.path, recorder.Code, recorder.Body.String())
	}

	// Voting lifecycle and settlement import need created ids / files.
	votingLifecycleMatrix(t, router, admin)
	settlementImportMatrix(t, router, admin)
}

func loginMatrix(t *testing.T, router http.Handler, email string) string {
	t.Helper()
	body := strings.NewReader(`{"email":"` + email + `","password":"AdminPassword123!"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", body)
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	require.Equal(t, http.StatusOK, recorder.Code, "login %s: status %d body %s", email, recorder.Code, recorder.Body.String())
	cookie := recorder.Header().Get("Set-Cookie")
	require.NotEqual(t, "", cookie, "login %s: no session cookie", email)
	return strings.SplitN(cookie, ";", 2)[0]
}

func seedMatrixData(t *testing.T, db *database.DB) {
	t.Helper()
	ctx := context.Background()
	hash, err := auth.HashPassword("AdminPassword123!")
	require.NoError(t, err)
	now := time.Now().UTC()
	exec := func(sql string, args ...any) {
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err, "seed %q: %v", sql[:60], err)
	}
	exec(`INSERT INTO public."AppSettings" (id, "tenantHistoryYearsBack", "updatedAt") VALUES (1, 2, $1) ON CONFLICT (id) DO NOTHING`, now)
	exec(`INSERT INTO public."HomeownersAssociation" (id, "externalId", name, "createdAt", "updatedAt", header, footer)
		VALUES ('hoa-1', 'TEST01', 'Wspólnota Lipowa', $1, $1, 'Nagłówek', 'Stopka')`, now)
	users := []struct {
		id, email, name, role, status string
		verified                      bool
	}{
		{"admin-1", "admin@matrix.test", "Admin Matrix", "ADMIN", "APPROVED", true},
		{"tenant-1", "tenant@matrix.test", "Jan Kowalski", "TENANT", "APPROVED", true},
		{"pending-1", "pending@matrix.test", "Piotr Pending", "TENANT", "PENDING", false},
	}
	for _, u := range users {
		exec(`INSERT INTO public."User" (id, email, password, name, role, status, "createdAt", "updatedAt", "emailVerified", "authMethod", "mustChangePassword")
			VALUES ($1, $2, $3, $4, $5, $6, $7, $7, $8, 'CREDENTIALS', false)`,
			u.id, u.email, hash, u.name, u.role, u.status, now, u.verified)
	}
	apartments := []struct {
		id, owner, email, userID string
	}{
		{"apt-1", "Jan Kowalski", "tenant@matrix.test", "tenant-1"},
		{"apt-2", "Anna Nowak", "anna@matrix.test", ""},
		{"apt-3", "Bartek Lis", "bartek@matrix.test", ""},
		{"apt-4", "Jan Kowalski", "tenant@matrix.test", ""},
	}
	for i, a := range apartments {
		var userArg any
		if a.userID != "" {
			userArg = a.userID
		}
		exec(`INSERT INTO public."Apartment" (id, owner, address, building, number, "postalCode", city,
			"homeownersAssociationId", "userId", email, "externalApartmentId", "externalOwnerId",
			"shareNumerator", "shareDenominator", "createdAt", "updatedAt")
			VALUES ($1, $2, 'Lipowa', '1', $3, '00-001', 'Warszawa', 'hoa-1', $4, $5, $6, $7, 1, 4, $8, $8)`,
			a.id, a.owner, string(rune('0'+i+1)), userArg, a.email, "EXT-"+a.id, "OWN-"+a.id, now)
	}
	for _, period := range []string{"202505", "202506"} {
		exec(`INSERT INTO public."Charge" (id, "externalLineNo", "apartmentId", "dateFrom", "dateTo", period,
			description, quantity, unit, "unitPrice", "totalAmount", "createdAt", "updatedAt")
			VALUES ($1, 1, 'apt-1', '2025-06-01', '2025-06-30', $2, 'Woda', 2, 'm3', 4.85, 9.70, $3, $3)`,
			"charge-"+period, period, now)
	}
	exec(`INSERT INTO public."ChargeNotification" (id, "lineNo", "apartmentId", description, quantity, unit,
		"unitPrice", "totalAmount", "createdAt", "updatedAt")
		VALUES ('notif-1', 1, 'apt-1', 'Woda', 2, 'm3', 4.85, 9.70, $1, $1)`, now)
	exec(`INSERT INTO public."Payment" (id, "apartmentId", year, "dateFrom", "dateTo", "openingBalance", "closingBalance",
		"januaryPayments", "createdAt", "updatedAt")
		VALUES ('pay-1', 'apt-1', 2025, '2025-01-01', '2025-12-31', 0, 0, 100, $1, $1)`, now)
	exec(`INSERT INTO public."UtilitySettlement" (id, "apartmentId", "periodFrom", "periodTo", "issuedOn", "printedOwner",
		"sourceFileName", "totalAmount", "createdAt", "updatedAt")
		VALUES ('us-1', 'apt-1', '2025-01-01', '2025-01-31', '2025-02-01', 'Jan Kowalski', 'printout.pdf', 49.96, $1, $1)`, now)
	exec(`INSERT INTO public."UtilitySettlementLine" (id, "lineNo", "settlementId", kind, description, "dateFrom", "dateTo",
		quantity, "unitPrice", amount) VALUES ('usl-1', 1, 'us-1', 'CONSUMPTION', 'Woda', '2025-01-01', '2025-01-31', 10.3, 4.85, 49.96)`)
	exec(`INSERT INTO public."UtilitySettlementSummary" (id, "lineNo", "settlementId", code, consumption,
		"advanceQuantity", difference, amount) VALUES ('uss-1', 1, 'us-1', 'water', 10.3, 10, 0.3, 49.96)`)
	exec(`INSERT INTO public."MeterReading" (id, "lineNo", "settlementId", device, "serialNumber", label, unit,
		"startDate", "startValue", "endDate", "endValue", consumption)
		VALUES ('mr-1', 1, 'us-1', 'Wodomierz', 'S1', 'licznik', 'm3', '2025-01-01', 100, '2025-01-31', 110.3, 10.3)`)
	exec(`INSERT INTO public."AnnualCostSettlement" (id, "apartmentId", "periodFrom", "periodTo", "issuedOn", "printedOwner",
		"sourceFileName", "totalAmount", "createdAt", "updatedAt")
		VALUES ('ac-1', 'apt-1', '2025-01-01', '2025-12-31', '2026-01-10', 'Jan Kowalski', 'annual.pdf', -32, $1, $1)`, now)
	exec(`INSERT INTO public."AnnualCostSettlementItem" (id, "lineNo", "settlementId", title, "basisDescription",
		"periodFrom", "periodTo", "communityAmount", "flatBasis", "communityBasis", coefficient, amount)
		VALUES ('aci-1', 1, 'ac-1', 'Zaliczka', 'b', '2025-01-01', '2025-12-31', 10, 50, 50, 1, -32)`)
	endsAt := now.Add(24 * time.Hour)
	exec(`INSERT INTO public."Voting" (id, "hoaId", title, status, "endsAt", "allowAbstain", "createdAt", "updatedAt")
		VALUES ('v1', 'hoa-1', 'Remont dachu', 'ACTIVE', $1, true, $2, $2)`, endsAt, now)
	exec(`INSERT INTO public."VotingQuestion" (id, "votingId", position, text) VALUES ('q1', 'v1', 0, 'Czy remont?')`)
	exec(`INSERT INTO public."VotingBallot" (id, "votingId", "apartmentId", "userId", "createdAt")
		VALUES ('b1', 'v1', 'apt-2', NULL, $1)`, now)
	exec(`INSERT INTO public."VotingVote" (id, "ballotId", "questionId", choice) VALUES ('vv1', 'b1', 'q1', 'FOR')`)
}

func doMatrix(t *testing.T, router http.Handler, method, path, cookie, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *strings.Reader
	if body != "" {
		reader = strings.NewReader(body)
	} else {
		reader = strings.NewReader("")
	}
	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	return recorder
}

func votingLifecycleMatrix(t *testing.T, router http.Handler, admin string) {
	t.Helper()
	created := doMatrix(t, router, http.MethodPost, "/api/admin/votings", admin,
		`{"hoaId":"hoa-1","title":"Budżet 2027","questions":[{"text":"Czy budżet?"}]}`)
	require.Equal(t, http.StatusOK, created.Code, "create voting: %d %s", created.Code, created.Body.String())
	var createdBody struct {
		ID string `json:"id"`
	}
	err := json.Unmarshal(created.Body.Bytes(), &createdBody)
	require.NoError(t, err, "create voting body: %s (%v)", created.Body.String(), err)
	require.NotEqual(t, "", createdBody.ID, "create voting body: %s (%v)", created.Body.String(), err)
	id := createdBody.ID
	steps := []struct{ method, path, body string }{
		{http.MethodGet, "/api/admin/votings/" + id, ""},
		{http.MethodPut, "/api/admin/votings/" + id, `{"hoaId":"hoa-1","title":"Budżet 2027 poprawiony","questions":[{"text":"Czy budżet?"}]}`},
		{http.MethodPost, "/api/admin/votings/" + id + "/status", `{"status":"ACTIVE"}`},
		{http.MethodPost, "/api/admin/votings/" + id + "/status", `{"status":"DRAFT"}`},
		{http.MethodDelete, "/api/admin/votings/" + id, ""},
		{http.MethodPost, "/api/admin/votings/v1/meeting-ballots", `{"apartmentId":"apt-3","answers":{"q1":"AGAINST"}}`},
		{http.MethodDelete, "/api/admin/votings/v1/meeting-ballots/apt-3", ""},
	}
	for _, step := range steps {
		recorder := doMatrix(t, router, step.method, step.path, admin, step.body)
		assert.Less(t, recorder.Code, 500, "%s %s: status %d body %s", step.method, step.path, recorder.Code, recorder.Body.String())
	}
}

func settlementImportMatrix(t *testing.T, router http.Handler, admin string) {
	t.Helper()
	pdfBytes, err := os.ReadFile("../settlements/parse/testdata/printouts/utility-negative-total.pdf")
	require.NoError(t, err)
	var gzipped bytes.Buffer
	gz := gzip.NewWriter(&gzipped)
	_, err = gz.Write(pdfBytes)
	require.NoError(t, err)
	err = gz.Close()
	require.NoError(t, err)
	body, err := json.Marshal(map[string]any{
		"files": []map[string]string{{
			"name":    "utility-negative-total.pdf",
			"content": base64.StdEncoding.EncodeToString(gzipped.Bytes()),
		}},
	})
	require.NoError(t, err)
	for _, path := range []string{
		"/api/admin/import/settlements/preview",
		"/api/admin/import/settlements",
	} {
		recorder := doMatrix(t, router, http.MethodPost, path, admin, string(body))
		assert.Less(t, recorder.Code, 500, "%s: status %d body %s", path, recorder.Code, recorder.Body.String())
	}
}
