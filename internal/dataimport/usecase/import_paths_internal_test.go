package usecase

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/parse"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/pipeline"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
)

var errImportBoom = errors.New("boom")

func isoDate(year int) *isotime.Time {
	when := isotime.Time(time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC))
	return &when
}

func decimalMonths(count int) []decimal.Decimal {
	months := make([]decimal.Decimal, count)
	for i := range months {
		months[i] = decimal.Zero
	}
	return months
}

func validPaymentEntry() parse.PaymentEntry {
	return parse.PaymentEntry{
		ExternalID: "W001", ApartmentCode: "APT001", Year: 2025,
		DateFrom: isoDate(2025), DateTo: isoDate(2025),
		OpeningBalance: dataimport.MustDecimal("100"), ClosingBalance: dataimport.MustDecimal("100"),
		MonthlyPayments: decimalMonths(12), MonthlyCharges: decimalMonths(12),
	}
}

func TestImportPaymentsPaths(t *testing.T) {
	ctx := context.Background()
	apartmentMap := map[string]string{"W001#APT001": "apt-1"}
	result := func() *dataimport.HOAImportResult {
		return &dataimport.HOAImportResult{Payments: &dataimport.EntityStats{}}
	}

	// Nothing mapped: everything is skipped, no store calls.
	svc := newService(&fakeDB{})
	r := result()
	if err := svc.importPayments(ctx, nil, map[string]string{}, []parse.PaymentEntry{validPaymentEntry()}, r); err != nil {
		t.Fatal(err)
	}
	if r.Payments.Skipped != 1 {
		t.Errorf("skipped = %+v", r.Payments)
	}

	// Create, then an identical re-import changes nothing.
	db := &fakeDB{}
	svc = newService(db)
	r = result()
	if err := svc.importPayments(ctx, nil, apartmentMap, []parse.PaymentEntry{validPaymentEntry()}, r); err != nil {
		t.Fatal(err)
	}
	if r.Payments.Created != 1 || len(db.paymentsList) != 1 {
		t.Fatalf("created = %+v stored=%d", r.Payments, len(db.paymentsList))
	}
	r = result()
	if err := svc.importPayments(ctx, nil, apartmentMap, []parse.PaymentEntry{validPaymentEntry()}, r); err != nil {
		t.Fatal(err)
	}
	if r.Payments.Created != 0 || r.Payments.Updated != 0 {
		t.Errorf("re-import = %+v, want no changes", r.Payments)
	}

	// A changed opening balance updates the stored row.
	changed := validPaymentEntry()
	changed.OpeningBalance = dataimport.MustDecimal("250")
	r = result()
	if err := svc.importPayments(ctx, nil, apartmentMap, []parse.PaymentEntry{changed}, r); err != nil {
		t.Fatal(err)
	}
	if r.Payments.Updated != 1 || db.paymentsList[0].OpeningBalance.String() != "250" {
		t.Errorf("updated = %+v stored=%v", r.Payments, db.paymentsList[0].OpeningBalance)
	}

	// Unmappable rows inside paymentRow fail the whole import.
	bad := validPaymentEntry()
	bad.DateFrom = nil
	r = result()
	if err := svc.importPayments(ctx, nil, apartmentMap, []parse.PaymentEntry{bad}, r); err == nil {
		t.Error("nil dateFrom must fail")
	}
	bad = validPaymentEntry()
	bad.Year = math.MaxInt32 + 1
	r = result()
	if err := svc.importPayments(ctx, nil, apartmentMap, []parse.PaymentEntry{bad}, r); err == nil {
		t.Error("year overflow must fail")
	}
	bad = validPaymentEntry()
	bad.MonthlyPayments = decimalMonths(6)
	r = result()
	if err := svc.importPayments(ctx, nil, apartmentMap, []parse.PaymentEntry{bad}, r); err == nil {
		t.Error("short months must fail")
	}

	// Store failures at each step.
	db = &fakeDB{paymentListErr: errImportBoom}
	svc = newService(db)
	if err := svc.importPayments(ctx, nil, apartmentMap, []parse.PaymentEntry{validPaymentEntry()}, result()); err == nil {
		t.Error("list failure must propagate")
	}
	db = &fakeDB{failPaymentCreate: true}
	svc = newService(db)
	if err := svc.importPayments(ctx, nil, apartmentMap, []parse.PaymentEntry{validPaymentEntry()}, result()); err == nil {
		t.Error("create failure must propagate")
	}
	seeded := stored2024("150", "2024-12-31")
	db = &fakeDB{
		paymentsList:     []payments.ImportedPayment{seeded},
		paymentUpdateErr: errImportBoom,
	}
	// The seeded row is 2024; import a changed 2024 entry instead.
	entry2024 := validPaymentEntry()
	entry2024.Year = 2024
	entry2024.OpeningBalance = dataimport.MustDecimal("777")
	svc = newService(db)
	if err := svc.importPayments(ctx, nil, apartmentMap, []parse.PaymentEntry{entry2024}, result()); err == nil {
		t.Error("update failure must propagate")
	}
}

func TestImportNotificationsPaths(t *testing.T) {
	ctx := context.Background()
	apartmentMap := map[string]string{"W001#APT001": "apt-1"}
	entry := parse.NotificationEntry{
		ExternalID: "W001", ApartmentCode: "APT001", LineNo: 1, Description: "Woda",
		Quantity: decimal.NewFromInt(2), Unit: "m3", UnitPrice: decimal.NewFromInt(5), TotalAmount: decimal.NewFromInt(10),
	}
	result := func() *dataimport.HOAImportResult {
		return &dataimport.HOAImportResult{Notifications: &dataimport.EntityStats{}}
	}
	data := func(entries ...parse.NotificationEntry) *pipeline.NotificationData {
		return &pipeline.NotificationData{Entries: entries, Header: []string{"Nagłówek"}, Footer: []string{"Stopka"}}
	}

	// Header failure stops everything.
	svc := newService(&fakeDB{headerErr: errImportBoom})
	if err := svc.importNotifications(ctx, nil, "hoa-1", apartmentMap, data(entry), result()); err == nil {
		t.Error("header failure must propagate")
	}

	apartment := apartments.Apartment{ID: "apt-1", HomeownersAssociationID: "hoa-1"}

	// Create, re-import unchanged, then update a changed line.
	db := &fakeDB{apartments: []apartments.Apartment{apartment}}
	svc = newService(db)
	r := result()
	if err := svc.importNotifications(ctx, nil, "hoa-1", apartmentMap, data(entry), r); err != nil {
		t.Fatal(err)
	}
	if r.Notifications.Created != 1 || len(db.notifications) != 1 {
		t.Fatalf("created = %+v stored=%d", r.Notifications, len(db.notifications))
	}
	r = result()
	if err := svc.importNotifications(ctx, nil, "hoa-1", apartmentMap, data(entry), r); err != nil {
		t.Fatal(err)
	}
	if r.Notifications.Created != 0 || r.Notifications.Updated != 0 {
		t.Errorf("unchanged = %+v", r.Notifications)
	}
	changedEntry := entry
	changedEntry.Description = "Ciepła woda"
	r = result()
	if err := svc.importNotifications(ctx, nil, "hoa-1", apartmentMap, data(changedEntry), r); err != nil {
		t.Fatal(err)
	}
	if r.Notifications.Updated != 1 || db.notifications[0].Description != "Ciepła woda" {
		t.Errorf("updated = %+v stored=%+v", r.Notifications, db.notifications[0])
	}

	// An empty file deletes the stored lines.
	r = result()
	if err := svc.importNotifications(ctx, nil, "hoa-1", apartmentMap, data(), r); err != nil {
		t.Fatal(err)
	}
	if r.Notifications.Deleted != 1 || len(db.notifications) != 0 {
		t.Errorf("deleted = %+v stored=%d", r.Notifications, len(db.notifications))
	}

	// A line number that does not fit fails.
	overflow := entry
	overflow.LineNo = math.MaxInt32 + 1
	svc = newService(db)
	if err := svc.importNotifications(ctx, nil, "hoa-1", apartmentMap, data(overflow), result()); err == nil {
		t.Error("line number overflow must fail")
	}

	// Store failures at each remaining step.
	existing := charges.Notification{ID: "n1", ApartmentID: "apt-1", LineNo: 1, Description: "Stara"}
	db = &fakeDB{apartments: []apartments.Apartment{apartment}, notifListErr: errImportBoom}
	svc = newService(db)
	if err := svc.importNotifications(ctx, nil, "hoa-1", apartmentMap, data(entry), result()); err == nil {
		t.Error("list failure must propagate")
	}
	db = &fakeDB{apartments: []apartments.Apartment{apartment}, notifCreateErr: errImportBoom}
	svc = newService(db)
	if err := svc.importNotifications(ctx, nil, "hoa-1", apartmentMap, data(entry), result()); err == nil {
		t.Error("create failure must propagate")
	}
	db = &fakeDB{
		apartments:     []apartments.Apartment{apartment},
		notifications:  []charges.Notification{existing},
		notifUpdateErr: errImportBoom,
	}
	svc = newService(db)
	if err := svc.importNotifications(ctx, nil, "hoa-1", apartmentMap, data(entry), result()); err == nil {
		t.Error("update failure must propagate")
	}
	db = &fakeDB{
		apartments:     []apartments.Apartment{apartment},
		notifications:  []charges.Notification{existing},
		notifDeleteErr: errImportBoom,
	}
	svc = newService(db)
	if err := svc.importNotifications(ctx, nil, "hoa-1", apartmentMap, data(), result()); err == nil {
		t.Error("delete failure must propagate")
	}
}
