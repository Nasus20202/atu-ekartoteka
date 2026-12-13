package usecase

import (
	"context"
	"errors"
	"testing"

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
		if r := svc.ApartmentSettlements(ctx, "u1", "a1", selection, now); r.OK || r.Code != sharedusecase.CodeFailed {
			t.Errorf("%s: %+v, want failed", name, r)
		}
	}

	// The default-apartment flow fails the same way at its two lookups.
	svc := failingService(func(s *Service) { s.Users = fakeUsers{err: errSettlementsBoom} })
	if r := svc.DefaultApartment(ctx, "u1"); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("default user = %+v", r)
	}
	svc = failingService(func(s *Service) { s.Apartments = fakeApartments{err: errSettlementsBoom} })
	if r := svc.DefaultApartment(ctx, "u1"); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("default apartments = %+v", r)
	}

	// A pending account is forbidden (not failed) on both flows.
	pending := &users.User{ID: "u2", Role: users.RoleTenant, Status: users.StatusPending}
	svc = newService(pending, fakeApartments{options: []apartments.ApartmentOption{option("a1", "1")}}, happyStore())
	if r := svc.DefaultApartment(ctx, "u2"); r.OK || r.Code != CodeForbidden {
		t.Errorf("default pending = %+v", r)
	}
	if r := svc.ApartmentSettlements(ctx, "u2", "a1", selection, now); r.OK || r.Code != CodeForbidden {
		t.Errorf("pending = %+v", r)
	}

	// Unknown account: requireApproved treats a missing user as not approved.
	svc = newService(nil, fakeApartments{}, happyStore())
	if r := svc.DefaultApartment(ctx, "nobody"); r.OK || r.Code != CodeForbidden {
		t.Errorf("unknown user = %+v", r)
	}
}

func TestApartmentSettlementsSelectedRecordVanished(t *testing.T) {
	ctx := context.Background()

	// The utility period was listed but its record is gone.
	store := happyStore()
	store.utility = nil
	svc := newService(approvedUser(), fakeApartments{options: []apartments.ApartmentOption{option("a1", "1")}}, store)
	if r := svc.ApartmentSettlements(ctx, "u1", "a1", settlements.Selection{}, now); r.Code != sharedusecase.CodeNotFound {
		t.Errorf("utility vanished = %+v, want not-found", r)
	}

	// Same for the annual record.
	store = happyStore()
	store.annual = nil
	svc = newService(approvedUser(), fakeApartments{options: []apartments.ApartmentOption{option("a1", "1")}}, store)
	if r := svc.ApartmentSettlements(ctx, "u1", "a1", settlements.Selection{}, now); r.Code != sharedusecase.CodeNotFound {
		t.Errorf("annual vanished = %+v, want not-found", r)
	}

	// No periods at all: an empty, successful view.
	store = &fakeSettlements{}
	svc = newService(approvedUser(), fakeApartments{options: []apartments.ApartmentOption{option("a1", "1")}}, store)
	r := svc.ApartmentSettlements(ctx, "u1", "a1", settlements.Selection{}, now)
	if !r.OK || r.Data.Data.Utility != nil || r.Data.Data.Annual != nil {
		t.Errorf("empty view = %+v", r)
	}
}
