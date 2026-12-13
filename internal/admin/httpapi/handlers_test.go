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

	adminapi "github.com/nasus20202/atu-ekartoteka/internal/admin/httpapi"
	adminstore "github.com/nasus20202/atu-ekartoteka/internal/admin/store"
	adminusecase "github.com/nasus20202/atu-ekartoteka/internal/admin/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"

	"github.com/stretchr/testify/require"
)

type allowAdmin struct{}

type fixedAuth struct{ userID string }

func (a fixedAuth) Authenticate(_ *http.Request) (httpx.Identity, bool) {
	return httpx.Identity{UserID: a.userID}, true
}

func (allowAdmin) HasAdminAccess(_ context.Context, _ string) (bool, error) { return true, nil }

func TestAdminStatsHandler(t *testing.T) {
	fresh := dbtest.New(t)
	db := fresh.Open(t)
	ctx := context.Background()
	now := time.Now().UTC()
	exec := func(sql string, args ...any) {
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err, "seed: %v", err)
	}
	exec(`INSERT INTO public."HomeownersAssociation" (id, "externalId", name, "createdAt", "updatedAt") VALUES ('hoa-1', 'TEST01', 'Wspólnota', $1, $1)`, now)
	exec(`INSERT INTO public."Apartment" (id, owner, address, building, number, "homeownersAssociationId", email,
		"externalApartmentId", "externalOwnerId", "createdAt", "updatedAt")
		VALUES ('apt-1', 'Jan', 'Lipowa', '1', '2', 'hoa-1', 'jan@test.local', 'EXT-1', 'OWN-1', $1, $1)`, now)

	router := httpx.NewRouter(fixedAuth{"admin-1"}, allowAdmin{}, zap.NewNop())
	adminapi.Register(router, adminapi.Deps{Service: &adminusecase.Service{
		Store: adminstore.NewStats(db), Logger: logging.New,
	}})

	for _, path := range []string{"/api/admin/stats", "/api/admin/stats?associations=true"} {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, strings.NewReader("")))
		assert.Equal(t, http.StatusOK, recorder.Code, "GET %s: status %d body %s", path, recorder.Code, recorder.Body.String())
	}
}
