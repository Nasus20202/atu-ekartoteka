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

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/email"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/labels"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	"github.com/nasus20202/atu-ekartoteka/internal/voting/httpapi"
	votingstore "github.com/nasus20202/atu-ekartoteka/internal/voting/store"
	"github.com/nasus20202/atu-ekartoteka/internal/voting/usecase"
)

type fakeStore struct {
	usecase.Votings
}

func (fakeStore) ListTenantVotings(_ context.Context, _ string, _ []voting.Status) ([]voting.TenantSource, error) {
	return []voting.TenantSource{}, nil
}

func (fakeStore) FindTenantVoting(_ context.Context, _, _ string) (*voting.Source, error) {
	return &voting.Source{
		ID: "v1", Title: "Ważne", Status: voting.StatusActive, AllowAbstain: true,
		Hoa:       voting.HoaRef{ID: "h1", Name: "Wspólnota"},
		Questions: []voting.QuestionDto{{ID: "q1", Text: "Pytanie"}},
	}, nil
}

func (fakeStore) ListVotableApartments(_ context.Context, _, _, _ string) ([]votingstore.VoterApartmentInfo, error) {
	return []votingstore.VoterApartmentInfo{{
		ID: "a1",
		Apartment: labels.Apartment{
			Address: strptr("Lipowa"), Building: strptr("1"), Number: "2",
		},
	}}, nil
}

func (fakeStore) FindRecentConfirmation(_ context.Context, _ string, _ time.Time) (*time.Time, error) {
	return nil, nil
}

func (fakeStore) SaveConfirmation(_ context.Context, _, _, _ string, _ voting.BallotAnswers, _ time.Time) (string, error) {
	return "c1", nil
}

func (fakeStore) FindConfirmationByTokenHash(_ context.Context, _ string) (*votingstore.Confirmation, error) {
	return nil, nil
}

func strptr(value string) *string { return &value }

type fakeAccounts struct{}

func (fakeAccounts) FindAccess(_ context.Context, _ string) (*auth.Access, error) {
	return &auth.Access{Role: auth.RoleTenant, Status: auth.StatusApproved}, nil
}

func (fakeAccounts) FindContact(_ context.Context, _ string) (*voting.AccountContact, error) {
	return &voting.AccountContact{Email: "owner@example.com"}, nil
}

type fakeMailer struct{}

func (fakeMailer) SendVoteConfirmation(_ context.Context, _, _, _ string, _ []email.BallotSummary, _ int, _ string) email.Result {
	return email.Result{OK: true, Delivery: email.DeliverySent}
}

func (fakeMailer) SendVotingNotification(_ context.Context, _, _, _, _, _, _ string) email.Result {
	return email.Result{OK: true, Delivery: email.DeliverySent}
}

type authenticator struct{ signedIn bool }

func (a authenticator) Authenticate(_ *http.Request) (httpx.Identity, bool) {
	if !a.signedIn {
		return httpx.Identity{}, false
	}
	return httpx.Identity{UserID: "u"}, true
}

type adminChecker struct{ admin bool }

func (c adminChecker) HasAdminAccess(_ context.Context, _ string) (bool, error) {
	return c.admin, nil
}

func newServer(signedIn, admin bool) http.Handler {
	service := &usecase.Service{Votings: fakeStore{}, Accounts: fakeAccounts{}, Mail: fakeMailer{}}
	router := httpx.NewRouter(authenticator{signedIn: signedIn}, adminChecker{admin: admin}, zap.NewNop())
	httpapi.Register(router, httpapi.Deps{Service: service})
	return router
}

func call(t *testing.T, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestVotingRoutesThroughHTTP(t *testing.T) {
	t.Parallel()
	server := newServer(true, false)

	response := call(t, server, http.MethodGet, "/api/votings", "")
	assert.Equal(t, http.StatusOK, response.Code, "tenant list = %d %s", response.Code, response.Body.String())
	assert.Equal(t, "[]", response.Body.String(), "tenant list = %d %s", response.Code, response.Body.String())
	// The confirmation request and the link confirmation share one route
	// pattern (see Register); both spellings must reach their flow.
	response = call(t, server, http.MethodPost, "/api/votings/v1/confirmation", `{"answers":{"a1":{"q1":"FOR"}}}`)
	assert.Equal(t, http.StatusOK, response.Code, "request confirmation = %d %s", response.Code, response.Body.String())
	assert.True(t, strings.Contains(response.Body.String(), "expiresAt"), "request confirmation = %d %s", response.Code, response.Body.String())
	token := strings.Repeat("a", 43)
	response = call(t, server, http.MethodPost, "/api/votings/confirm/"+token, `{"declared":true}`)
	assert.Equal(t, http.StatusBadRequest, response.Code, "confirm unknown link = %d %s", response.Code, response.Body.String())
	assert.True(t, strings.Contains(response.Body.String(), "invalid"), "confirm unknown link = %d %s", response.Code, response.Body.String())
	response = call(t, server, http.MethodPost, "/api/votings/confirm/"+token, `{"declared":false}`)
	assert.Equal(t, http.StatusBadRequest, response.Code, "confirm without declaration = %d %s", response.Code, response.Body.String())
	assert.True(t, strings.Contains(response.Body.String(), "declaration"), "confirm without declaration = %d %s", response.Code, response.Body.String())
	response = call(t, server, http.MethodPost, "/api/votings/v1/bogus", `{}`)
	assert.Equal(t, http.StatusNotFound, response.Code, "unknown vote action = %d %s, want 404", response.Code, response.Body.String())
	// Admin routes refuse a tenant; anonymous callers are refused everywhere.
	response = call(t, server, http.MethodGet, "/api/admin/votings", "")
	assert.Equal(t, http.StatusForbidden, response.Code, "tenant admin list = %d %s, want 403", response.Code, response.Body.String())
	response = call(t, newServer(false, false), http.MethodGet, "/api/votings", "")
	assert.Equal(t, http.StatusUnauthorized, response.Code, "anonymous list = %d %s, want 401", response.Code, response.Body.String())
}
