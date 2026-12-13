package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

var errUsersBoom = errors.New("boom")

func TestBulkCreateFailurePaths(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ids := []string{"a1"}

	apts := &fakeApartments{err: errUsersBoom}
	svc := newService(&fakeUsers{}, apts, &fakeMailer{}, &fakeMetrics{})
	r := svc.BulkCreate(ctx, ids)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "list failure = %+v", r)
	assert.Equal(t, BulkCreateFailedMessage, r.Message, "list failure = %+v", r)

	apts = &fakeApartments{unassigned: []apartments.UnassignedApartment{unassigned("a1", "new@example.com", "Nowy")}}
	svc = newService(&fakeUsers{err: errUsersBoom}, apts, &fakeMailer{}, &fakeMetrics{})
	r = svc.BulkCreate(ctx, ids)
	assert.True(t, r.OK, "find failure = %+v, want one error", r.Data)
	assert.Equal(t, 1, r.Data.Errors, "find failure = %+v, want one error", r.Data)
	assert.Equal(t, 0, r.Data.Created, "find failure = %+v, want one error", r.Data)

	svc = newService(&fakeUsers{failCreate: true}, apts, &fakeMailer{}, &fakeMetrics{})
	r = svc.BulkCreate(ctx, ids)
	assert.True(t, r.OK, "create failure = %+v, want one error", r.Data)
	assert.Equal(t, 1, r.Data.Errors, "create failure = %+v, want one error", r.Data)
	assert.Equal(t, 0, r.Data.Created, "create failure = %+v, want one error", r.Data)
}

func TestBulkAssignFailurePaths(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ids := []string{"a1", "a2"}
	existing := &users.User{ID: "old", Email: "old@example.com"}

	apts := &fakeApartments{err: errUsersBoom}
	svc := newService(&fakeUsers{}, apts, &fakeMailer{}, &fakeMetrics{})
	r := svc.BulkAssign(ctx, ids)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "list failure = %+v", r)
	assert.Equal(t, BulkAssignFailedMessage, r.Message, "list failure = %+v", r)

	apts = &fakeApartments{unassigned: []apartments.UnassignedApartment{
		unassigned("a1", "old@example.com", "Old"), unassigned("a2", "old@example.com", "Old"),
	}}
	svc = newService(&fakeUsers{err: errUsersBoom}, apts, &fakeMailer{}, &fakeMetrics{})
	r = svc.BulkAssign(ctx, ids)
	assert.True(t, r.OK, "find failure = %+v, want two errors", r.Data)
	assert.Equal(t, 2, r.Data.Errors, "find failure = %+v, want two errors", r.Data)
	assert.Equal(t, 0, r.Data.Assigned, "find failure = %+v, want two errors", r.Data)

	apts.assignErr = errUsersBoom
	svc = newService(&fakeUsers{byEmail: map[string]*users.User{"old@example.com": existing}}, apts, &fakeMailer{}, &fakeMetrics{})
	r = svc.BulkAssign(ctx, ids)
	assert.True(t, r.OK, "assign failure = %+v, want two errors", r.Data)
	assert.Equal(t, 2, r.Data.Errors, "assign failure = %+v, want two errors", r.Data)
	assert.Equal(t, 0, r.Data.Assigned, "assign failure = %+v, want two errors", r.Data)
}

func TestListAndCreateFailurePaths(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// A nil Logger falls back to a no-op in the failure log.
	svc := &Service{Users: &fakeUsers{err: errUsersBoom}}
	r := svc.List(ctx, url.Values{})
	assert.False(t, r.OK, "list failure = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "list failure = %+v", r)
	assert.Equal(t, LoadFailedMessage, r.Message, "list failure = %+v", r)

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
		r := svc.List(ctx, tc.params)
		assert.False(t, r.OK, "list %v = %+v, want %q", tc.params, r, tc.message)
		assert.Equal(t, tc.message, r.Message, "list %v = %+v, want %q", tc.params, r, tc.message)
	}

	valid := CreateInput{
		Email: "new@example.com", Password: "Secret123!",
		Name: json.RawMessage(`"Nowy"`), Role: json.RawMessage(`"TENANT"`), Status: json.RawMessage(`"PENDING"`),
	}
	svc = newService(&fakeUsers{err: errUsersBoom}, &fakeApartments{}, &fakeMailer{}, &fakeMetrics{})
	r2 := svc.Create(ctx, valid)
	assert.False(t, r2.OK, "find failure = %+v", r2)
	assert.Equal(t, sharedusecase.CodeFailed, r2.Code, "find failure = %+v", r2)
	assert.Equal(t, CreateFailedMessage, r2.Message, "find failure = %+v", r2)
	svc = newService(&fakeUsers{failCreate: true}, &fakeApartments{}, &fakeMailer{}, &fakeMetrics{})
	r22 := svc.Create(ctx, valid)
	assert.False(t, r22.OK, "create failure = %+v", r22)
	assert.Equal(t, sharedusecase.CodeFailed, r22.Code, "create failure = %+v", r22)
	assert.Equal(t, CreateFailedMessage, r22.Message, "create failure = %+v", r22)
}

func TestCreateVanishedAndDefaults(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc := newService(&fakeUsers{createNil: true}, &fakeApartments{}, &fakeMailer{}, &fakeMetrics{})
	r := svc.Create(ctx, CreateInput{
		Email: "new@example.com", Password: "Secret123!",
		Name: json.RawMessage(`"Nowy"`),
	})
	assert.False(t, r.OK, "vanished create = %+v, want invalid (email taken)", r)
	assert.Equal(t, sharedusecase.CodeInvalid, r.Code, "vanished create = %+v, want invalid (email taken)", r)

	svc = newService(&fakeUsers{}, &fakeApartments{}, &fakeMailer{}, &fakeMetrics{})
	r = svc.Create(ctx, CreateInput{Email: "new@example.com", Password: "Secret123!"})
	assert.True(t, r.OK, "defaults = %+v, want TENANT/PENDING", r.Data)
	assert.Equal(t, users.RoleTenant, r.Data.Role, "defaults = %+v, want TENANT/PENDING", r.Data)
	assert.Equal(t, users.StatusPending, r.Data.Status, "defaults = %+v, want TENANT/PENDING", r.Data)
}
