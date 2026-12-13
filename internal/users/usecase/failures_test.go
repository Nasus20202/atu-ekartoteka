package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

var errUsersBoom = errors.New("boom")

func TestBulkCreateFailurePaths(t *testing.T) {
	ctx := context.Background()
	ids := []string{"a1"}

	apts := &fakeApartments{err: errUsersBoom}
	svc := newService(&fakeUsers{}, apts, &fakeMailer{}, &fakeMetrics{})
	if r := svc.BulkCreate(ctx, ids); r.Code != sharedusecase.CodeFailed || r.Message != BulkCreateFailedMessage {
		t.Errorf("list failure = %+v", r)
	}

	apts = &fakeApartments{unassigned: []apartments.UnassignedApartment{unassigned("a1", "new@example.com", "Nowy")}}
	svc = newService(&fakeUsers{err: errUsersBoom}, apts, &fakeMailer{}, &fakeMetrics{})
	if r := svc.BulkCreate(ctx, ids); !r.OK || r.Data.Errors != 1 || r.Data.Created != 0 {
		t.Errorf("find failure = %+v, want one error", r.Data)
	}

	svc = newService(&fakeUsers{failCreate: true}, apts, &fakeMailer{}, &fakeMetrics{})
	if r := svc.BulkCreate(ctx, ids); !r.OK || r.Data.Errors != 1 || r.Data.Created != 0 {
		t.Errorf("create failure = %+v, want one error", r.Data)
	}
}

func TestBulkAssignFailurePaths(t *testing.T) {
	ctx := context.Background()
	ids := []string{"a1", "a2"}
	existing := &users.User{ID: "old", Email: "old@example.com"}

	apts := &fakeApartments{err: errUsersBoom}
	svc := newService(&fakeUsers{}, apts, &fakeMailer{}, &fakeMetrics{})
	if r := svc.BulkAssign(ctx, ids); r.Code != sharedusecase.CodeFailed || r.Message != BulkAssignFailedMessage {
		t.Errorf("list failure = %+v", r)
	}

	apts = &fakeApartments{unassigned: []apartments.UnassignedApartment{
		unassigned("a1", "old@example.com", "Old"), unassigned("a2", "old@example.com", "Old"),
	}}
	svc = newService(&fakeUsers{err: errUsersBoom}, apts, &fakeMailer{}, &fakeMetrics{})
	if r := svc.BulkAssign(ctx, ids); !r.OK || r.Data.Errors != 2 || r.Data.Assigned != 0 {
		t.Errorf("find failure = %+v, want two errors", r.Data)
	}

	apts.assignErr = errUsersBoom
	svc = newService(&fakeUsers{byEmail: map[string]*users.User{"old@example.com": existing}}, apts, &fakeMailer{}, &fakeMetrics{})
	if r := svc.BulkAssign(ctx, ids); !r.OK || r.Data.Errors != 2 || r.Data.Assigned != 0 {
		t.Errorf("assign failure = %+v, want two errors", r.Data)
	}
}

func TestListAndCreateFailurePaths(t *testing.T) {
	ctx := context.Background()

	// A nil Logger falls back to a no-op in the failure log.
	svc := &Service{Users: &fakeUsers{err: errUsersBoom}}
	if r := svc.List(ctx, url.Values{}); r.OK || r.Code != sharedusecase.CodeFailed || r.Message != LoadFailedMessage {
		t.Errorf("list failure = %+v", r)
	}

	svc = newService(&fakeUsers{}, &fakeApartments{}, &fakeMailer{}, &fakeMetrics{})
	for _, tc := range []struct {
		params  url.Values
		message string
	}{
		{url.Values{"role": {"BOSS"}}, InvalidRoleMessage},
		{url.Values{"status": {"MAYBE"}}, InvalidStatusMessage},
		{url.Values{"sort": {"random"}}, InvalidSortingMessage},
		{url.Values{"order": {"sideways"}}, InvalidSortingMessage},
	} {
		if r := svc.List(ctx, tc.params); r.OK || r.Message != tc.message {
			t.Errorf("list %v = %+v, want %q", tc.params, r, tc.message)
		}
	}

	valid := CreateInput{
		Email: "new@example.com", Password: "Secret123!",
		Name: json.RawMessage(`"Nowy"`), Role: json.RawMessage(`"TENANT"`), Status: json.RawMessage(`"PENDING"`),
	}
	svc = newService(&fakeUsers{err: errUsersBoom}, &fakeApartments{}, &fakeMailer{}, &fakeMetrics{})
	if r := svc.Create(ctx, valid); r.OK || r.Code != sharedusecase.CodeFailed || r.Message != CreateFailedMessage {
		t.Errorf("find failure = %+v", r)
	}
	svc = newService(&fakeUsers{failCreate: true}, &fakeApartments{}, &fakeMailer{}, &fakeMetrics{})
	if r := svc.Create(ctx, valid); r.OK || r.Code != sharedusecase.CodeFailed || r.Message != CreateFailedMessage {
		t.Errorf("create failure = %+v", r)
	}
}

func TestCreateVanishedAndDefaults(t *testing.T) {
	ctx := context.Background()
	svc := newService(&fakeUsers{createNil: true}, &fakeApartments{}, &fakeMailer{}, &fakeMetrics{})
	r := svc.Create(ctx, CreateInput{
		Email: "new@example.com", Password: "Secret123!",
		Name: json.RawMessage(`"Nowy"`),
	})
	if r.OK || r.Code != sharedusecase.CodeInvalid {
		t.Errorf("vanished create = %+v, want invalid (email taken)", r)
	}

	svc = newService(&fakeUsers{}, &fakeApartments{}, &fakeMailer{}, &fakeMetrics{})
	r = svc.Create(ctx, CreateInput{Email: "new@example.com", Password: "Secret123!"})
	if !r.OK || r.Data.Role != users.RoleTenant || r.Data.Status != users.StatusPending {
		t.Errorf("defaults = %+v, want TENANT/PENDING", r.Data)
	}
}
