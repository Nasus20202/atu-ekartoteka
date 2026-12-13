package usecase

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/parse"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/pipeline"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"

	"github.com/stretchr/testify/require"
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
	t.Parallel()
	ctx := context.Background()
	apartmentMap := map[string]string{"W001#APT001": "apt-1"}
	result := func() *dataimport.HOAImportResult {
		return &dataimport.HOAImportResult{Payments: &dataimport.EntityStats{}}
	}

	// Nothing mapped: everything is skipped, no store calls.
	svc := newService(&fakeDB{})
	r := result()
	err := svc.importPayments(ctx, nil, map[string]string{}, []parse.PaymentEntry{validPaymentEntry()}, r)
	require.NoError(t, err)
	assert.Equal(t, 1, r.Payments.Skipped, "skipped = %+v", r.Payments)

	// Create, then an identical re-import changes nothing.
	db := &fakeDB{}
	svc = newService(db)
	r = result()
	err = svc.importPayments(ctx, nil, apartmentMap, []parse.PaymentEntry{validPaymentEntry()}, r)
	require.NoError(t, err)
	require.Equal(t, 1, r.Payments.Created, "created = %+v stored=%d", r.Payments, len(db.paymentsList))
	require.Equal(t, 1, len(db.paymentsList), "created = %+v stored=%d", r.Payments, len(db.paymentsList))
	r = result()
	err = svc.importPayments(ctx, nil, apartmentMap, []parse.PaymentEntry{validPaymentEntry()}, r)
	require.NoError(t, err)
	assert.Equal(t, 0, r.Payments.Created, "re-import = %+v, want no changes", r.Payments)
	assert.Equal(t, 0, r.Payments.Updated, "re-import = %+v, want no changes", r.Payments)

	// A changed opening balance updates the stored row.
	changed := validPaymentEntry()
	changed.OpeningBalance = dataimport.MustDecimal("250")
	r = result()
	err = svc.importPayments(ctx, nil, apartmentMap, []parse.PaymentEntry{changed}, r)
	require.NoError(t, err)
	assert.Equal(t, 1, r.Payments.Updated, "updated = %+v stored=%v", r.Payments, db.paymentsList[0].OpeningBalance)
	assert.Equal(t, "250", db.paymentsList[0].OpeningBalance.String(), "updated = %+v stored=%v", r.Payments, db.paymentsList[0].OpeningBalance)

	// Unmappable rows inside paymentRow fail the whole import.
	bad := validPaymentEntry()
	bad.DateFrom = nil
	r = result()
	err = svc.importPayments(ctx, nil, apartmentMap, []parse.PaymentEntry{bad}, r)
	assert.NotNil(t, err, "nil dateFrom must fail")
	bad = validPaymentEntry()
	bad.Year = math.MaxInt32 + 1
	r = result()
	err = svc.importPayments(ctx, nil, apartmentMap, []parse.PaymentEntry{bad}, r)
	assert.NotNil(t, err, "year overflow must fail")
	bad = validPaymentEntry()
	bad.MonthlyPayments = decimalMonths(6)
	r = result()
	err = svc.importPayments(ctx, nil, apartmentMap, []parse.PaymentEntry{bad}, r)
	assert.NotNil(t, err, "short months must fail")

	// Store failures at each step.
	db = &fakeDB{paymentListErr: errImportBoom}
	svc = newService(db)
	err = svc.importPayments(ctx, nil, apartmentMap, []parse.PaymentEntry{validPaymentEntry()}, result())
	assert.NotNil(t, err, "list failure must propagate")
	db = &fakeDB{failPaymentCreate: true}
	svc = newService(db)
	err = svc.importPayments(ctx, nil, apartmentMap, []parse.PaymentEntry{validPaymentEntry()}, result())
	assert.NotNil(t, err, "create failure must propagate")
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
	err = svc.importPayments(ctx, nil, apartmentMap, []parse.PaymentEntry{entry2024}, result())
	assert.NotNil(t, err, "update failure must propagate")
}

func TestImportNotificationsPaths(t *testing.T) {
	t.Parallel()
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
	err := svc.importNotifications(ctx, nil, "hoa-1", apartmentMap, data(entry), result())
	assert.NotNil(t, err, "header failure must propagate")

	apartment := apartments.Apartment{ID: "apt-1", HomeownersAssociationID: "hoa-1"}

	// Create, re-import unchanged, then update a changed line.
	db := &fakeDB{apartments: []apartments.Apartment{apartment}}
	svc = newService(db)
	r := result()
	err = svc.importNotifications(ctx, nil, "hoa-1", apartmentMap, data(entry), r)
	require.NoError(t, err)
	require.Equal(t, 1, r.Notifications.Created, "created = %+v stored=%d", r.Notifications, len(db.notifications))
	require.Equal(t, 1, len(db.notifications), "created = %+v stored=%d", r.Notifications, len(db.notifications))
	r = result()
	err = svc.importNotifications(ctx, nil, "hoa-1", apartmentMap, data(entry), r)
	require.NoError(t, err)
	assert.Equal(t, 0, r.Notifications.Created, "unchanged = %+v", r.Notifications)
	assert.Equal(t, 0, r.Notifications.Updated, "unchanged = %+v", r.Notifications)
	changedEntry := entry
	changedEntry.Description = "Ciepła woda"
	r = result()
	err = svc.importNotifications(ctx, nil, "hoa-1", apartmentMap, data(changedEntry), r)
	require.NoError(t, err)
	assert.Equal(t, 1, r.Notifications.Updated, "updated = %+v stored=%+v", r.Notifications, db.notifications[0])
	assert.Equal(t, "Ciepła woda", db.notifications[0].Description, "updated = %+v stored=%+v", r.Notifications, db.notifications[0])

	// An empty file deletes the stored lines.
	r = result()
	err = svc.importNotifications(ctx, nil, "hoa-1", apartmentMap, data(), r)
	require.NoError(t, err)
	assert.Equal(t, 1, r.Notifications.Deleted, "deleted = %+v stored=%d", r.Notifications, len(db.notifications))
	assert.Equal(t, 0, len(db.notifications), "deleted = %+v stored=%d", r.Notifications, len(db.notifications))

	// A line number that does not fit fails.
	overflow := entry
	overflow.LineNo = math.MaxInt32 + 1
	svc = newService(db)
	err = svc.importNotifications(ctx, nil, "hoa-1", apartmentMap, data(overflow), result())
	assert.NotNil(t, err, "line number overflow must fail")

	// Store failures at each remaining step.
	existing := charges.Notification{ID: "n1", ApartmentID: "apt-1", LineNo: 1, Description: "Stara"}
	db = &fakeDB{apartments: []apartments.Apartment{apartment}, notifListErr: errImportBoom}
	svc = newService(db)
	err = svc.importNotifications(ctx, nil, "hoa-1", apartmentMap, data(entry), result())
	assert.NotNil(t, err, "list failure must propagate")
	db = &fakeDB{apartments: []apartments.Apartment{apartment}, notifCreateErr: errImportBoom}
	svc = newService(db)
	err = svc.importNotifications(ctx, nil, "hoa-1", apartmentMap, data(entry), result())
	assert.NotNil(t, err, "create failure must propagate")
	db = &fakeDB{
		apartments:     []apartments.Apartment{apartment},
		notifications:  []charges.Notification{existing},
		notifUpdateErr: errImportBoom,
	}
	svc = newService(db)
	err = svc.importNotifications(ctx, nil, "hoa-1", apartmentMap, data(entry), result())
	assert.NotNil(t, err, "update failure must propagate")
	db = &fakeDB{
		apartments:     []apartments.Apartment{apartment},
		notifications:  []charges.Notification{existing},
		notifDeleteErr: errImportBoom,
	}
	svc = newService(db)
	err = svc.importNotifications(ctx, nil, "hoa-1", apartmentMap, data(), result())
	assert.NotNil(t, err, "delete failure must propagate")
}
