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

	apartmentsapi "github.com/nasus20202/atu-ekartoteka/internal/apartments/httpapi"
	apartmentsstore "github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	apartmentsusecase "github.com/nasus20202/atu-ekartoteka/internal/apartments/usecase"
	chargesstore "github.com/nasus20202/atu-ekartoteka/internal/charges/store"
	paymentsstore "github.com/nasus20202/atu-ekartoteka/internal/payments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	settlementsstore "github.com/nasus20202/atu-ekartoteka/internal/settlements/store"
	settlementsusecase "github.com/nasus20202/atu-ekartoteka/internal/settlements/usecase"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"

	"github.com/stretchr/testify/require"
)

type fixedAuth struct{ userID string }

func (a fixedAuth) Authenticate(_ *http.Request) (httpx.Identity, bool) {
	return httpx.Identity{UserID: a.userID}, true
}

type allowAdmin struct{}

func (allowAdmin) HasAdminAccess(_ context.Context, _ string) (bool, error) { return true, nil }

func setupApartmentsHandlers(t *testing.T) http.Handler {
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
		VALUES ('tenant-1', 'tenant@handlers.test', 'x', 'Jan', 'TENANT', 'APPROVED', $1, $1, true)`, now)
	exec(`INSERT INTO public."Apartment" (id, owner, address, building, number, "homeownersAssociationId", "userId", email,
		"externalApartmentId", "externalOwnerId", "createdAt", "updatedAt")
		VALUES ('apt-1', 'Jan', 'Lipowa', '1', '2', 'hoa-1', 'tenant-1', 'tenant@handlers.test', 'EXT-1', 'OWN-1', $1, $1)`, now)
	exec(`INSERT INTO public."Apartment" (id, owner, address, building, number, "homeownersAssociationId", "userId", email,
		"externalApartmentId", "externalOwnerId", "createdAt", "updatedAt")
		VALUES ('apt-2', 'Anna', 'Lipowa', '1', '3', 'hoa-1', NULL, 'anna@handlers.test', 'EXT-2', 'OWN-2', $1, $1)`, now)
	exec(`INSERT INTO public."Charge" (id, "externalLineNo", "apartmentId", "dateFrom", "dateTo", period, description, quantity, unit, "unitPrice", "totalAmount", "createdAt", "updatedAt")
		VALUES ('c1', 1, 'apt-1', '2025-06-01', '2025-06-30', '202506', 'Woda', 2, 'm3', 4.85, 9.70, $1, $1)`, now)

	settlementsService := &settlementsusecase.Service{
		AdminSettlementsStore: settlementsstore.NewSettlements(db),
		Logger:                logging.New,
	}
	service := &apartmentsusecase.Service{
		Apartments:  apartmentsstore.NewApartments(db),
		Charges:     chargesstore.NewCharges(db),
		Payments:    paymentsstore.NewPayments(db),
		Users:       userstore.NewUsers(db),
		Settlements: settlementsService,
		Logger:      logging.New,
	}
	router := httpx.NewRouter(fixedAuth{"admin-1"}, allowAdmin{}, zap.NewNop())
	apartmentsapi.Register(router, apartmentsapi.Deps{Service: service})
	return router
}

func doApartments(t *testing.T, router http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	return recorder
}

func TestApartmentAdminHandlers(t *testing.T) {
	router := setupApartmentsHandlers(t)

	cases := []struct {
		method, path, body string
		want               int
	}{
		{http.MethodGet, "/api/admin/apartments", "", 200},
		{http.MethodGet, "/api/admin/apartments?search=Lipowa&sort=label&order=desc&page=1&limit=1", "", 200},
		{http.MethodGet, "/api/admin/apartments?hoaId=hoa-1&activeOnly=true", "", 200},
		{http.MethodGet, "/api/admin/apartments/hoa-1/apt-1", "", 200},
		{http.MethodGet, "/api/admin/apartments/hoa-1/apt-404", "", 404},
		{http.MethodPatch, "/api/admin/apartments", `{"apartmentId":"apt-2","isActive":false}`, 200},
		{http.MethodPatch, "/api/admin/apartments", `{"apartmentId":"apt-2","isActive":true}`, 200},
		{http.MethodPatch, "/api/admin/apartments", `{"apartmentId":"apt-404","isActive":true}`, 500}, // missing apartment is a failed result (pinned by usecase tests),
		{http.MethodPatch, "/api/admin/apartments", `{}`, 400},
		{http.MethodGet, "/api/admin/unassigned-apartments", "", 200},
		{http.MethodGet, "/api/admin/unassigned-apartments?mode=assignable&limit=2", "", 200},
	}
	for _, c := range cases {
		rec := doApartments(t, router, c.method, c.path, c.body)
		assert.Equal(t, c.want, rec.Code, "%s %s: status %d, want %d (body %s)", c.method, c.path, rec.Code, c.want, rec.Body.String())
	}
}
