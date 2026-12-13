package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/parse"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/pipeline"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	sharedpayments "github.com/nasus20202/atu-ekartoteka/internal/shared/payments"
)

func yearEntry(opening string) parse.PaymentEntry {
	return parse.PaymentEntry{
		ExternalID: "W001", ApartmentCode: "APT001", Year: 2025,
		OpeningBalance: dataimport.MustDecimal(opening),
	}
}

func stored2024(closing, dateTo string) payments.ImportedPayment {
	when, _ := time.Parse("2006-01-02", dateTo)
	var months sharedpayments.Months
	for i := range months {
		months[i] = decimal.Zero
	}
	months[0] = dataimport.MustDecimal("50")
	return payments.ImportedPayment{
		ID: "p2024", ApartmentID: "apt-1", Year: 2024, DateTo: when,
		OpeningBalance: dataimport.MustDecimal("100"), LegacyClosingBalance: dataimport.MustDecimal(closing),
		MonthlyPayments: months,
	}
}

func TestCrossYearWarningsPaths(t *testing.T) {
	ctx := context.Background()
	apartmentMap := map[string]string{"W001#APT001": "apt-1"}

	// No mapped apartment: no queries, no warnings.
	svc := newService(&fakeDB{})
	warnings, err := svc.crossYearWarnings(ctx, nil, map[string]string{}, []parse.PaymentEntry{yearEntry("999")})
	if err != nil || len(warnings) != 0 {
		t.Fatalf("unmapped = %v %v", warnings, err)
	}

	// Stored closing 150 against an opening of 999 warns.
	db := &fakeDB{paymentsList: []payments.ImportedPayment{stored2024("150", "2024-12-31")}}
	svc = newService(db)
	warnings, err = svc.crossYearWarnings(ctx, nil, apartmentMap, []parse.PaymentEntry{yearEntry("999")})
	if err != nil || len(warnings) != 1 || warnings[0].ApartmentExternalID != "APT001" {
		t.Fatalf("cross-year = %+v %v", warnings, err)
	}

	// Matching balances stay silent.
	warnings, err = svc.crossYearWarnings(ctx, nil, apartmentMap, []parse.PaymentEntry{yearEntry("150")})
	if err != nil || len(warnings) != 0 {
		t.Errorf("matching = %+v %v", warnings, err)
	}

	// A partial previous year has nothing to compare.
	db = &fakeDB{paymentsList: []payments.ImportedPayment{stored2024("150", "2024-06-30")}}
	svc = newService(db)
	warnings, err = svc.crossYearWarnings(ctx, nil, apartmentMap, []parse.PaymentEntry{yearEntry("999")})
	if err != nil || len(warnings) != 0 {
		t.Errorf("partial year = %+v %v", warnings, err)
	}

	// Store failures propagate.
	db = &fakeDB{prevErr: errors.New("down")}
	svc = newService(db)
	if _, err := svc.crossYearWarnings(ctx, nil, apartmentMap, []parse.PaymentEntry{yearEntry("999")}); err == nil {
		t.Error("store failure must propagate")
	}
}

func TestDriftWarningsPaths(t *testing.T) {
	ctx := context.Background()
	apartmentMap := map[string]string{"W001#APT001": "apt-1"}

	svc := newService(&fakeDB{})
	warnings, err := svc.driftWarnings(ctx, nil, map[string]string{}, []parse.PaymentEntry{yearEntry("999")})
	if err != nil || len(warnings) != 0 {
		t.Fatalf("unmapped = %v %v", warnings, err)
	}

	// Previous year: opening 100 + January payment 50 - January charges 120 = 30.
	db := &fakeDB{
		paymentsList: []payments.ImportedPayment{stored2024("150", "2024-12-31")},
		chargesList: []charges.Charge{{
			ID: "c1", ApartmentID: "apt-1", Period: "202401",
			TotalAmount: dataimport.MustDecimal("120"),
		}},
	}
	svc = newService(db)
	warnings, err = svc.driftWarnings(ctx, nil, apartmentMap, []parse.PaymentEntry{yearEntry("999")})
	if err != nil || len(warnings) != 1 || warnings[0].Kind != dataimport.WarningOpeningBalanceCalculated {
		t.Fatalf("drift = %+v %v", warnings, err)
	}
	if warnings[0].Difference == nil || *warnings[0].Difference != "969.0000" {
		t.Errorf("difference = %v", warnings[0].Difference)
	}

	// Opening equal to the derived closing stays silent.
	warnings, err = svc.driftWarnings(ctx, nil, apartmentMap, []parse.PaymentEntry{yearEntry("30")})
	if err != nil || len(warnings) != 0 {
		t.Errorf("matching drift = %+v %v", warnings, err)
	}

	// No complete previous year stored: nothing to compare.
	db = &fakeDB{paymentsList: []payments.ImportedPayment{stored2024("150", "2024-06-30")}}
	svc = newService(db)
	warnings, err = svc.driftWarnings(ctx, nil, apartmentMap, []parse.PaymentEntry{yearEntry("999")})
	if err != nil || len(warnings) != 0 {
		t.Errorf("partial previous = %+v %v", warnings, err)
	}

	db = &fakeDB{prevErr: errors.New("down")}
	svc = newService(db)
	if _, err := svc.driftWarnings(ctx, nil, apartmentMap, []parse.PaymentEntry{yearEntry("999")}); err == nil {
		t.Error("previous-year failure must propagate")
	}

	db = &fakeDB{
		paymentsList: []payments.ImportedPayment{stored2024("150", "2024-12-31")},
		sumsErr:      errors.New("down"),
	}
	svc = newService(db)
	if _, err := svc.driftWarnings(ctx, nil, apartmentMap, []parse.PaymentEntry{yearEntry("999")}); err == nil {
		t.Error("charge-sums failure must propagate")
	}
}

func TestCompletePreviousFiltersRows(t *testing.T) {
	full := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)
	partial := time.Date(2024, 6, 30, 0, 0, 0, 0, time.UTC)
	rows := []payments.PreviousYearPayment{
		{ApartmentID: "apt-1", Year: 2024, DateTo: full},
		{ApartmentID: "apt-1", Year: 2024, DateTo: partial},
		{ApartmentID: "apt-2", Year: 2024, DateTo: full},
		{ApartmentID: "apt-1", Year: 2023, DateTo: time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)},
	}
	complete := completePrevious(rows, []pipeline.PreviousYearQuery{
		{ApartmentID: "apt-1", Year: 2024, DateToFrom: full},
	})
	if len(complete) != 1 || complete[0].ApartmentID != "apt-1" || complete[0].Year != 2024 {
		t.Errorf("complete = %+v", complete)
	}
	if got := completePrevious(nil, nil); len(got) != 0 {
		t.Errorf("empty = %+v", got)
	}
}
