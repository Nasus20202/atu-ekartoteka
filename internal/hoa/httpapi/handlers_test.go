package httpapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"

	hoaapi "github.com/nasus20202/atu-ekartoteka/internal/hoa/httpapi"
	hoastore "github.com/nasus20202/atu-ekartoteka/internal/hoa/store"
	hoausecase "github.com/nasus20202/atu-ekartoteka/internal/hoa/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
)

type allowAdmin struct{}

type fixedAuth struct{ userID string }

func (a fixedAuth) Authenticate(_ *http.Request) (httpx.Identity, bool) {
	return httpx.Identity{UserID: a.userID}, true
}

func (allowAdmin) HasAdminAccess(_ context.Context, _ string) (bool, error) { return true, nil }

func TestHoaHandlers(t *testing.T) {
	fresh := dbtest.New(t)
	db := fresh.Open(t)
	ctx := context.Background()
	now := time.Now().UTC()
	if _, err := db.Writer().Exec(ctx,
		`INSERT INTO public."HomeownersAssociation" (id, "externalId", name, "createdAt", "updatedAt", header, footer)
		 VALUES ('hoa-1', 'TEST01', 'Wspólnota Lipowa', $1, $1, 'Nagłówek', 'Stopka')`, now); err != nil {
		t.Fatal(err)
	}
	router := httpx.NewRouter(fixedAuth{"admin-1"}, allowAdmin{}, zap.NewNop())
	hoaapi.Register(router, hoaapi.Deps{Service: &hoausecase.Service{
		Hoas: hoastore.NewHoas(db), Logger: logging.New,
	}})

	calls := []struct {
		method, path, body string
		want               int
	}{
		{http.MethodGet, "/api/admin/hoa", "", 200},
		{http.MethodGet, "/api/admin/hoa?search=Lipowa", "", 200},
		{http.MethodGet, "/api/admin/hoa/notices", "", 200},
		{http.MethodPatch, "/api/admin/hoa", `{"id":"hoa-1","name":"Nowa Nazwa"}`, 200},
		{http.MethodPatch, "/api/admin/hoa", `{"id":"hoa-404","name":"Nowa"}`, 500}, // missing association is a failed result,
		{http.MethodPatch, "/api/admin/hoa", `{}`, 400},
	}
	for _, c := range calls {
		req := httptest.NewRequest(c.method, c.path, strings.NewReader(c.body))
		if c.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)
		if c.want != 0 && recorder.Code != c.want {
			t.Errorf("%s %s: status %d, want %d (body %s)", c.method, c.path, recorder.Code, c.want, recorder.Body.String())
		}
		if c.want == 0 && recorder.Code >= 500 {
			t.Errorf("%s %s: status %d", c.method, c.path, recorder.Code)
		}
	}
}

func TestHoaHandlerStoreFailures(t *testing.T) {
	fresh := dbtest.New(t)
	db := fresh.Open(t)
	router := httpx.NewRouter(fixedAuth{"admin-1"}, allowAdmin{}, zap.NewNop())
	router.Use(httpx.Recover(zap.NewNop(), nil))
	hoaapi.Register(router, hoaapi.Deps{Service: &hoausecase.Service{
		Hoas: hoastore.NewHoas(db), Logger: logging.New,
	}})

	cancelled := func(path string) *httptest.ResponseRecorder {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		req := httptest.NewRequest(http.MethodGet, path, nil).WithContext(ctx)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	// Notices answer the failed result as a 500.
	if rec := cancelled("/api/admin/hoa/notices"); rec.Code != http.StatusInternalServerError {
		t.Errorf("notices cancelled: %d %s, want 500", rec.Code, rec.Body.String())
	}
	// The list panics on the store error; recovery aborts silently for a
	// cancelled client instead of answering a body.
	if rec := cancelled("/api/admin/hoa"); strings.Contains(rec.Body.String(), "homeownersAssociations") {
		t.Errorf("list cancelled answered a list: %d %s", rec.Code, rec.Body.String())
	}
}
