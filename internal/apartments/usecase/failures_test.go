package usecase

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/admin"
	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	apartmentsstore "github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

var errApartmentsBoom = errors.New("boom")

func detailService(mutate func(*Service)) *Service {
	payment := payments.Payment{ID: "p1", ApartmentID: "a1", Year: 2025, OpeningBalance: dec("100")}
	svc := &Service{
		Apartments: fakeApartments{detail: &apartmentsstore.AdminApartment{
			Apartment: apartments.Apartment{ID: "a1", Number: "1"},
			Hoa:       hoa.HomeownersAssociation{ID: "h1", ExternalID: "e1", Name: "One"},
		}},
		Charges:     fakeCharges{},
		Payments:    fakePayments{list: []payments.Payment{payment}},
		Users:       fakeUsers{},
		Settlements: fakeSettlements{result: sharedusecase.Ok(settlements.ApartmentSettlementsDTO{})},
	}
	mutate(svc)
	return svc
}

func TestAdminListAndDetailFailures(t *testing.T) {
	ctx := context.Background()

	svc := detailService(func(s *Service) {
		s.Apartments = fakeApartments{listErr: errApartmentsBoom}
	})
	if r := svc.List(ctx, admin.ApartmentsQuery{}); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("list = %+v", r)
	}

	svc = detailService(func(s *Service) {
		s.Apartments = fakeApartments{noticeErr: errApartmentsBoom}
	})
	query := admin.ParseApartmentsQuery(mustQuery("hoaId=h1"))
	if r := svc.List(ctx, query); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("notice = %+v", r)
	}

	svc = detailService(func(s *Service) {
		s.Apartments = fakeApartments{detailErr: errApartmentsBoom}
	})
	if r := svc.Detail(ctx, "a1", settlements.Selection{}, testNow); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("detail find = %+v", r)
	}

	svc = detailService(func(s *Service) { s.Charges = fakeCharges{chargesErr: errApartmentsBoom} })
	if r := svc.Detail(ctx, "a1", settlements.Selection{}, testNow); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("detail charges = %+v", r)
	}

	svc = detailService(func(s *Service) {
		s.Apartments = fakeApartments{
			detail:   s.Apartments.(fakeApartments).detail,
			notifErr: errApartmentsBoom,
		}
	})
	if r := svc.Detail(ctx, "a1", settlements.Selection{}, testNow); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("detail notifications = %+v", r)
	}

	svc = detailService(func(s *Service) { s.Payments = fakePayments{paymentsErr: errApartmentsBoom} })
	if r := svc.Detail(ctx, "a1", settlements.Selection{}, testNow); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("detail payments = %+v", r)
	}

	svc = detailService(func(s *Service) { s.Charges = fakeCharges{sumsErr: errApartmentsBoom} })
	if r := svc.Detail(ctx, "a1", settlements.Selection{}, testNow); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("detail derive = %+v", r)
	}

	// A settlements failure passes through untouched.
	svc = detailService(func(s *Service) {
		s.Settlements = fakeSettlements{result: sharedusecase.Failed[settlements.ApartmentSettlementsDTO]("settlements down")}
	})
	if r := svc.Detail(ctx, "a1", settlements.Selection{}, testNow); r.OK || r.Message != "settlements down" {
		t.Errorf("detail settlements = %+v", r)
	}

	if got := skipOf(math.MaxInt64, math.MaxInt64); got != 1<<63-1 {
		t.Errorf("saturated skip = %d, want max int64", got)
	}
	if got := skipOf(3, 20); got != 40 {
		t.Errorf("skip = %d, want 40", got)
	}
}

func TestUnassignedFailureStages(t *testing.T) {
	ctx := context.Background()
	cases := map[string]func(*Service){
		"emails": func(s *Service) { s.Users = fakeUsers{err: errApartmentsBoom} },
		"hoa ids": func(s *Service) {
			s.Apartments = fakeApartments{hoaIDsErr: errApartmentsBoom}
		},
		"rows": func(s *Service) {
			s.Apartments = fakeApartments{hoaIDs: []string{"h1"}, rowsErr: errApartmentsBoom}
		},
		"keys": func(s *Service) {
			s.Apartments = fakeApartments{hoaIDs: []string{"h1"}, keysErr: errApartmentsBoom}
		},
	}
	for name, mutate := range cases {
		svc := &Service{Apartments: fakeApartments{}, Users: fakeUsers{}}
		mutate(svc)
		if r := svc.Unassigned(ctx, false, 1, 20); r.OK || r.Code != sharedusecase.CodeFailed {
			t.Errorf("%s: %+v, want failed", name, r)
		}
	}
}
