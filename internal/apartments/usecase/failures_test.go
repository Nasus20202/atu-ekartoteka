package usecase

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"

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
	t.Parallel()
	ctx := context.Background()

	svc := detailService(func(s *Service) {
		s.Apartments = fakeApartments{listErr: errApartmentsBoom}
	})
	r := svc.List(ctx, admin.ApartmentsQuery{})
	assert.False(t, r.OK, "list = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "list = %+v", r)

	svc = detailService(func(s *Service) {
		s.Apartments = fakeApartments{noticeErr: errApartmentsBoom}
	})
	query := admin.ParseApartmentsQuery(mustQuery("hoaId=h1"))
	r = svc.List(ctx, query)
	assert.False(t, r.OK, "notice = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "notice = %+v", r)

	svc = detailService(func(s *Service) {
		s.Apartments = fakeApartments{detailErr: errApartmentsBoom}
	})
	r2 := svc.Detail(ctx, "a1", settlements.Selection{}, testNow)
	assert.False(t, r2.OK, "detail find = %+v", r2)
	assert.Equal(t, sharedusecase.CodeFailed, r2.Code, "detail find = %+v", r2)

	svc = detailService(func(s *Service) { s.Charges = fakeCharges{chargesErr: errApartmentsBoom} })
	r22 := svc.Detail(ctx, "a1", settlements.Selection{}, testNow)
	assert.False(t, r22.OK, "detail charges = %+v", r22)
	assert.Equal(t, sharedusecase.CodeFailed, r22.Code, "detail charges = %+v", r22)

	svc = detailService(func(s *Service) {
		s.Apartments = fakeApartments{
			detail:   s.Apartments.(fakeApartments).detail,
			notifErr: errApartmentsBoom,
		}
	})
	r222 := svc.Detail(ctx, "a1", settlements.Selection{}, testNow)
	assert.False(t, r222.OK, "detail notifications = %+v", r222)
	assert.Equal(t, sharedusecase.CodeFailed, r222.Code, "detail notifications = %+v", r222)

	svc = detailService(func(s *Service) { s.Payments = fakePayments{paymentsErr: errApartmentsBoom} })
	r2222 := svc.Detail(ctx, "a1", settlements.Selection{}, testNow)
	assert.False(t, r2222.OK, "detail payments = %+v", r2222)
	assert.Equal(t, sharedusecase.CodeFailed, r2222.Code, "detail payments = %+v", r2222)

	svc = detailService(func(s *Service) { s.Charges = fakeCharges{sumsErr: errApartmentsBoom} })
	r22222 := svc.Detail(ctx, "a1", settlements.Selection{}, testNow)
	assert.False(t, r22222.OK, "detail derive = %+v", r22222)
	assert.Equal(t, sharedusecase.CodeFailed, r22222.Code, "detail derive = %+v", r22222)

	// A settlements failure passes through untouched.
	svc = detailService(func(s *Service) {
		s.Settlements = fakeSettlements{result: sharedusecase.Failed[settlements.ApartmentSettlementsDTO]("settlements down")}
	})
	r222222 := svc.Detail(ctx, "a1", settlements.Selection{}, testNow)
	assert.False(t, r222222.OK, "detail settlements = %+v", r222222)
	assert.Equal(t, "settlements down", r222222.Message, "detail settlements = %+v", r222222)

	got := skipOf(math.MaxInt64, math.MaxInt64)
	assert.Equal(t, int64(1<<63-1), got, "saturated skip = %d, want max int64", got)
	got = skipOf(3, 20)
	assert.Equal(t, int64(40), got, "skip = %d, want 40", got)
}

func TestUnassignedFailureStages(t *testing.T) {
	t.Parallel()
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
		r := svc.Unassigned(ctx, false, 1, 20)
		assert.False(t, r.OK, "%s: %+v, want failed", name, r)
		assert.Equal(t, sharedusecase.CodeFailed, r.Code, "%s: %+v, want failed", name, r)
	}
}
