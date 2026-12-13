package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

var errSettlementsBoom = errors.New("boom")

func failingService(mutate func(*Service)) *Service {
	svc := newService(approvedUser(), fakeApartments{options: []apartments.ApartmentOption{option("a1", "1")}}, happyStore())
	mutate(svc)
	return svc
}

func TestTenantSettlementFailures(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	selection := settlements.Selection{}

	cases := map[string]func(*Service){
		"user lookup": func(s *Service) { s.Users = fakeUsers{err: errSettlementsBoom} },
		"apartments":  func(s *Service) { s.Apartments = fakeApartments{err: errSettlementsBoom} },
		"settings":    func(s *Service) { s.Settings = fakeSettings{err: errSettlementsBoom} },
		"utility periods": func(s *Service) {
			s.Settlements.(*fakeSettlements).utilityPeriodsErr = errSettlementsBoom
		},
		"annual periods": func(s *Service) {
			s.Settlements.(*fakeSettlements).annualPeriodsErr = errSettlementsBoom
		},
		"readings": func(s *Service) {
			s.Settlements.(*fakeSettlements).readingsErr = errSettlementsBoom
		},
		"meters": func(s *Service) {
			s.Settlements.(*fakeSettlements).metersErr = errSettlementsBoom
		},
		"find utility": func(s *Service) {
			s.Settlements.(*fakeSettlements).findUtilityErr = errSettlementsBoom
		},
		"find annual": func(s *Service) {
			s.Settlements.(*fakeSettlements).findAnnualErr = errSettlementsBoom
		},
	}
	for name, mutate := range cases {
		svc := failingService(mutate)
		r := svc.ApartmentSettlements(ctx, "u1", "a1", selection, now)
		assert.False(t, r.OK, "%s: %+v, want failed", name, r)
		assert.Equal(t, sharedusecase.CodeFailed, r.Code, "%s: %+v, want failed", name, r)
	}

	// The default-apartment flow fails the same way at its two lookups.
	svc := failingService(func(s *Service) { s.Users = fakeUsers{err: errSettlementsBoom} })
	r := svc.DefaultApartment(ctx, "u1")
	assert.False(t, r.OK, "default user = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "default user = %+v", r)
	svc = failingService(func(s *Service) { s.Apartments = fakeApartments{err: errSettlementsBoom} })
	r = svc.DefaultApartment(ctx, "u1")
	assert.False(t, r.OK, "default apartments = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "default apartments = %+v", r)

	// A pending account is forbidden (not failed) on both flows.
	pending := &users.User{ID: "u2", Role: users.RoleTenant, Status: users.StatusPending}
	svc = newService(pending, fakeApartments{options: []apartments.ApartmentOption{option("a1", "1")}}, happyStore())
	r = svc.DefaultApartment(ctx, "u2")
	assert.False(t, r.OK, "default pending = %+v", r)
	assert.Equal(t, CodeForbidden, r.Code, "default pending = %+v", r)
	r2 := svc.ApartmentSettlements(ctx, "u2", "a1", selection, now)
	assert.False(t, r2.OK, "pending = %+v", r2)
	assert.Equal(t, CodeForbidden, r2.Code, "pending = %+v", r2)

	// Unknown account: requireApproved treats a missing user as not approved.
	svc = newService(nil, fakeApartments{}, happyStore())
	r = svc.DefaultApartment(ctx, "nobody")
	assert.False(t, r.OK, "unknown user = %+v", r)
	assert.Equal(t, CodeForbidden, r.Code, "unknown user = %+v", r)
}

func TestApartmentSettlementsSelectedRecordVanished(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// The utility period was listed but its record is gone.
	store := happyStore()
	store.utility = nil
	svc := newService(approvedUser(), fakeApartments{options: []apartments.ApartmentOption{option("a1", "1")}}, store)
	r := svc.ApartmentSettlements(ctx, "u1", "a1", settlements.Selection{}, now)
	assert.Equal(t, sharedusecase.CodeNotFound, r.Code, "utility vanished = %+v, want not-found", r)

	// Same for the annual record.
	store = happyStore()
	store.annual = nil
	svc = newService(approvedUser(), fakeApartments{options: []apartments.ApartmentOption{option("a1", "1")}}, store)
	r = svc.ApartmentSettlements(ctx, "u1", "a1", settlements.Selection{}, now)
	assert.Equal(t, sharedusecase.CodeNotFound, r.Code, "annual vanished = %+v, want not-found", r)

	// No periods at all: an empty, successful view.
	store = &fakeSettlements{}
	svc = newService(approvedUser(), fakeApartments{options: []apartments.ApartmentOption{option("a1", "1")}}, store)
	r = svc.ApartmentSettlements(ctx, "u1", "a1", settlements.Selection{}, now)
	assert.True(t, r.OK, "empty view = %+v", r)
	assert.Nil(t, r.Data.Data.Utility, "empty view = %+v", r)
	assert.Nil(t, r.Data.Data.Annual, "empty view = %+v", r)
}
