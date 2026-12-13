package httpapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/stretchr/testify/assert"

	apartmentsstore "github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	chargesstore "github.com/nasus20202/atu-ekartoteka/internal/charges/store"
	dashboardapi "github.com/nasus20202/atu-ekartoteka/internal/dashboard/httpapi"
	"github.com/nasus20202/atu-ekartoteka/internal/dashboard/usecase"
	paymentsstore "github.com/nasus20202/atu-ekartoteka/internal/payments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	settingsstore "github.com/nasus20202/atu-ekartoteka/internal/settings/store"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"

	"github.com/stretchr/testify/require"
)

type fixedAuth struct{ userID string }

func (a fixedAuth) Authenticate(_ *http.Request) (httpx.Identity, bool) {
	return httpx.Identity{UserID: a.userID}, true
}

func setupDashboardHandlers(t *testing.T) http.Handler {
	return setupDashboardHandlersFor(t, "tenant-1", "APPROVED")
}

func setupDashboardHandlersFor(t *testing.T, userID, status string) http.Handler {
	t.Helper()
	fresh := dbtest.New(t)
	db := fresh.Open(t)
	ctx := context.Background()
	now := time.Now().UTC()
	exec := func(sql string, args ...any) {
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err, "seed: %v", err)
	}
	exec(`INSERT INTO public."HomeownersAssociation" (id, "externalId", name, "createdAt", "updatedAt") VALUES ('hoa-1', 'TEST01', 'Wspólnota', $1, $1)`, now)
	exec(`INSERT INTO public."User" (id, email, password, name, role, status, "createdAt", "updatedAt", "emailVerified")
		VALUES ($2, 'tenant@handlers.test', 'x', 'Jan', 'TENANT', $3, $1, $1, true)`, now, userID, status)
	exec(`INSERT INTO public."Apartment" (id, owner, address, building, number, "homeownersAssociationId", "userId", email,
		"externalApartmentId", "externalOwnerId", "createdAt", "updatedAt")
		VALUES ('apt-1', 'Jan', 'Lipowa', '1', '2', 'hoa-1', 'tenant-1', 'tenant@handlers.test', 'EXT-1', 'OWN-1', $1, $1)`, now)
	exec(`INSERT INTO public."Charge" (id, "externalLineNo", "apartmentId", "dateFrom", "dateTo", period, description, quantity, unit, "unitPrice", "totalAmount", "createdAt", "updatedAt")
		VALUES ('c1', 1, 'apt-1', '2025-06-01', '2025-06-30', '202506', 'Woda', 2, 'm3', 4.85, 9.70, $1, $1)`, now)
	exec(`INSERT INTO public."Charge" (id, "externalLineNo", "apartmentId", "dateFrom", "dateTo", period, description, quantity, unit, "unitPrice", "totalAmount", "createdAt", "updatedAt")
		VALUES ('c2', 1, 'apt-1', '2025-05-01', '2025-05-31', '202505', 'Woda', 1, 'm3', 4.85, 4.85, $1, $1)`, now)
	exec(`INSERT INTO public."Payment" (id, "apartmentId", year, "dateFrom", "dateTo", "openingBalance", "closingBalance", "januaryPayments", "createdAt", "updatedAt")
		VALUES ('pay-1', 'apt-1', 2025, '2025-01-01', '2025-12-31', 0, 0, 100, $1, $1)`, now)

	service := &usecase.Service{
		Users:      userstore.NewUsers(db),
		Settings:   settingsstore.NewSettings(db),
		Apartments: apartmentsstore.NewApartments(db),
		Charges:    chargesstore.NewCharges(db),
		Payments:   paymentsstore.NewPayments(db),
		Logger:     logging.New,
	}
	router := httpx.NewRouter(fixedAuth{userID}, httpx.DenyAdminChecker{}, zap.NewNop())
	dashboardapi.Register(router, dashboardapi.Deps{Service: service})
	return router
}

func TestDashboardHandlers(t *testing.T) {
	router := setupDashboardHandlers(t)
	cases := []struct {
		path string
		want int
	}{
		{"/api/dashboard/context", 200},
		{"/api/dashboard/user", 200},
		{"/api/dashboard/charge-totals", 200},
		{"/api/dashboard/monthly-charges", 200},
		{"/api/charges/overview", 200},
		{"/api/charges/apartments/apt-1", 200},
		{"/api/charges/apartments/apt-404", 404},
		{"/api/payments/overview", 200},
		{"/api/payments/apartments/apt-1/2025", 200},
		{"/api/payments/apartments/apt-1/1800", 404},
	}
	for _, c := range cases {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, c.path, strings.NewReader("")))
		assert.Equal(t, c.want, recorder.Code, "GET %s: status %d, want %d (body %s)", c.path, recorder.Code, c.want, recorder.Body.String())
	}
}

func TestDashboardHandlerForbiddenForPendingUser(t *testing.T) {
	handler := setupDashboardHandlersFor(t, "tenant-1", "PENDING")
	// Context and the dashboard user answer for any signed-in account by
	// design; the data flows are the approved-only ones.
	for _, path := range []string{
		"/api/charges/overview",
		"/api/payments/overview",
		"/api/charges/apartments/apt-1",
		"/api/payments/apartments/apt-1/2025",
	} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusForbidden, rec.Code, "%s: %d %s, want 403", path, rec.Code, rec.Body.String())
	}
}
