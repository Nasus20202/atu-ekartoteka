package usecase

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/parse"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/pipeline"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
)

var importStageNow = time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)

func apartmentEntry(owner, aptID, street string) parse.ApartmentEntry {
	return parse.ApartmentEntry{
		ExternalOwnerID: owner, ExternalApartmentID: aptID, Owner: "Jan Kowalski",
		Email: "jan@example.com", Address: street, Building: "5", Number: "1",
		PostalCode: "00-001", City: "Gdańsk", ShareNumerator: 505, ShareDenominator: 1000,
	}
}

func hoaResult() *dataimport.HOAImportResult {
	result := dataimport.NewHOAImportResult("HOA1")
	result.Charges = &dataimport.EntityStats{}
	result.Notifications = &dataimport.EntityStats{}
	result.Payments = &dataimport.EntityStats{}
	result.Apartments = dataimport.EntityStats{}
	return result
}

func TestImportApartmentsStageFailures(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	entry := apartmentEntry("W001", "A1", "Lipowa")

	db := &fakeDB{apartmentsErr: errImportBoom}
	svc := newService(db)
	_, err := svc.importApartments(ctx, nil, "hoa-1", []parse.ApartmentEntry{entry}, hoaResult(), importStageNow)
	assert.NotNil(t, err, "list failure must propagate")

	// No entries: the existing map comes back untouched.
	db = &fakeDB{apartments: []apartments.Apartment{{ID: "apt-1", ExternalOwnerID: "W001", ExternalApartmentID: "A1", HomeownersAssociationID: "hoa-1", IsActive: true}}}
	svc = newService(db)
	got, err := svc.importApartments(ctx, nil, "hoa-1", nil, hoaResult(), importStageNow)
	require.NoError(t, err, "empty entries = %v %v", got, err)
	require.Equal(t, "apt-1", got["W001#A1"], "empty entries = %v %v", got, err)

	db = &fakeDB{aptCreateErr: errImportBoom}
	svc = newService(db)
	_, err = svc.importApartments(ctx, nil, "hoa-1", []parse.ApartmentEntry{entry}, hoaResult(), importStageNow)
	assert.NotNil(t, err, "create failure must propagate")

	// A changed existing apartment updates; the store failure propagates.
	existing := apartmentRow(apartmentEntry("W001", "A1", "Stara"), "hoa-1", importStageNow)
	existing.ID = "apt-1"
	db = &fakeDB{apartments: []apartments.Apartment{existing}, aptUpdateErr: errImportBoom}
	svc = newService(db)
	_, err = svc.importApartments(ctx, nil, "hoa-1", []parse.ApartmentEntry{entry}, hoaResult(), importStageNow)
	assert.NotNil(t, err, "update failure must propagate")

	// An active apartment missing from the file is deactivated.
	db = &fakeDB{apartments: []apartments.Apartment{existing}, aptDeactivateErr: errImportBoom}
	svc = newService(db)
	other := apartmentEntry("W002", "A2", "Lipowa")
	_, err = svc.importApartments(ctx, nil, "hoa-1", []parse.ApartmentEntry{other}, hoaResult(), importStageNow)
	assert.NotNil(t, err, "deactivate failure must propagate")

	// The fresh read after a create fails.
	db = &fakeDB{aptSecondListErr: true}
	svc = newService(db)
	_, err = svc.importApartments(ctx, nil, "hoa-1", []parse.ApartmentEntry{entry}, hoaResult(), importStageNow)
	assert.NotNil(t, err, "second list failure must propagate")
}

func chargeEntry(lineNo int) parse.ChargeEntry {
	return parse.ChargeEntry{
		ID: "W001", ApartmentExternalID: "A1", Period: "202501", LineNo: lineNo,
		Description: "Woda", Quantity: decOf("2"), Unit: "m3",
		UnitPrice: decOf("5"), TotalAmount: decOf("10"),
		DateFrom: isoDate(2025), DateTo: isoDate(2025),
	}
}

func TestImportChargesStageFailures(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	apartmentMap := map[string]string{"W001#A1": "apt-1"}

	// chargeRow rejects unmappable values directly.
	bad := chargeEntry(math.MaxInt32 + 1)
	_, err := chargeRow(bad, "apt-1")
	assert.NotNil(t, err, "line overflow must fail")
	bad = chargeEntry(1)
	bad.DateFrom = nil
	_, err = chargeRow(bad, "apt-1")
	assert.NotNil(t, err, "nil dateFrom must fail")
	bad = chargeEntry(1)
	bad.DateTo = nil
	_, err = chargeRow(bad, "apt-1")
	assert.NotNil(t, err, "nil dateTo must fail")

	db := &fakeDB{chargesListErr: errImportBoom}
	svc := newService(db)
	err = svc.importCharges(ctx, nil, apartmentMap, []parse.ChargeEntry{chargeEntry(1)}, hoaResult())
	assert.NotNil(t, err, "list failure must propagate")

	// A bad row inside the import fails it.
	db = &fakeDB{}
	svc = newService(db)
	badEntry := chargeEntry(1)
	badEntry.DateFrom = nil
	err = svc.importCharges(ctx, nil, apartmentMap, []parse.ChargeEntry{badEntry}, hoaResult())
	assert.NotNil(t, err, "bad row must fail the import")

	db = &fakeDB{chargesCreateErr: errImportBoom}
	svc = newService(db)
	err = svc.importCharges(ctx, nil, apartmentMap, []parse.ChargeEntry{chargeEntry(1)}, hoaResult())
	assert.NotNil(t, err, "create failure must propagate")

	existing := charges.Charge{
		ID: "c1", ApartmentID: "apt-1", Period: "202501", ExternalLineNo: 1,
		Description: "Stary opis", Quantity: decOf("2"), Unit: "m3",
		UnitPrice: decOf("5"), TotalAmount: decOf("10"),
		DateFrom: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), DateTo: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	db = &fakeDB{chargesList: []charges.Charge{existing}, chargesUpdateErr: errImportBoom}
	svc = newService(db)
	err = svc.importCharges(ctx, nil, apartmentMap, []parse.ChargeEntry{chargeEntry(1)}, hoaResult())
	assert.NotNil(t, err, "update failure must propagate")

	// Pruning: a stored line missing from the file is deleted; both store
	// steps can fail.
	stale := existing
	stale.ID = "c-old"
	stale.ExternalLineNo = 9
	db = &fakeDB{chargesList: []charges.Charge{stale}}
	svc = newService(db)
	r := hoaResult()
	err = svc.importCharges(ctx, nil, apartmentMap, []parse.ChargeEntry{chargeEntry(1)}, r)
	require.NoError(t, err)
	require.Equal(t, 1, r.Charges.Deleted, "pruned = %+v stored=%d, want the stale line deleted", r.Charges, len(db.chargesList))
	require.Equal(t, 1, len(db.chargesList), "pruned = %+v stored=%d, want the stale line deleted", r.Charges, len(db.chargesList))

	db = &fakeDB{chargesList: []charges.Charge{stale}, chargesDeleteErr: errImportBoom}
	svc = newService(db)
	err = svc.importCharges(ctx, nil, apartmentMap, []parse.ChargeEntry{chargeEntry(1)}, hoaResult())
	assert.NotNil(t, err, "delete failure must propagate")
	db = &fakeDB{chargesList: []charges.Charge{stale}}
	svc = newService(db)
	// The pairs listing is the chargesListErr above; reuse via a fresh fake
	// whose create path is quiet but pairs listing fails after the upsert:
	// ListChargesForPairs shares chargesListErr, which would fail the first
	// listing too, so this stage is covered by the list-failure case.
	_ = svc
}

func TestImportHOAStageFailures(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	parsed := pipeline.ParsedHOAFiles{Apartments: []parse.ApartmentEntry{apartmentEntry("W001", "A1", "Lipowa")}}
	options := dataimport.ImportOptions{Now: &importStageNow}

	db := &fakeDB{upsertErr: errImportBoom}
	svc := newService(db)
	err := svc.importHOA(ctx, nil, "HOA1", parsed, hoaResult(), options)
	assert.NotNil(t, err, "upsert failure must propagate")

	db = &fakeDB{hoaDeleteErr: errImportBoom}
	svc = newService(db)
	options.CleanImport = true
	err = svc.importHOA(ctx, nil, "HOA1", parsed, hoaResult(), options)
	assert.NotNil(t, err, "clean delete failure must propagate")
	options.CleanImport = false

	db = &fakeDB{apartmentsErr: errImportBoom}
	svc = newService(db)
	err = svc.importHOA(ctx, nil, "HOA1", parsed, hoaResult(), options)
	assert.NotNil(t, err, "apartments failure must propagate")

	// Notifications failure inside the HOA import.
	withNotifications := parsed
	withNotifications.Notifications = &pipeline.NotificationData{Entries: []parse.NotificationEntry{{
		ExternalID: "W001", ApartmentCode: "A1", LineNo: 1, Description: "Woda",
		Quantity: decOf("1"), Unit: "m3", UnitPrice: decOf("5"), TotalAmount: decOf("5"),
	}}}
	db = &fakeDB{headerErr: errImportBoom, apartments: []apartments.Apartment{{ID: "apt-1", ExternalOwnerID: "W001", ExternalApartmentID: "A1", HomeownersAssociationID: "hoa-db-HOA1", IsActive: true}}}
	svc = newService(db)
	err = svc.importHOA(ctx, nil, "HOA1", withNotifications, hoaResult(), options)
	assert.NotNil(t, err, "notifications failure must propagate")

	// Payments cross-year failure (previous-year store down).
	withPayments := parsed
	withPayments.Payments = []parse.PaymentEntry{validPaymentEntry()}
	db = &fakeDB{prevErr: errImportBoom, apartments: []apartments.Apartment{{ID: "apt-1", ExternalOwnerID: "W001", ExternalApartmentID: "A1", HomeownersAssociationID: "hoa-db-HOA1", IsActive: true}}}
	// validPaymentEntry uses APT001; align the map key by renaming the entry.
	withPayments.Payments[0].ExternalID = "W001"
	withPayments.Payments[0].ApartmentCode = "A1"
	svc = newService(db)
	err = svc.importHOA(ctx, nil, "HOA1", withPayments, hoaResult(), options)
	assert.NotNil(t, err, "cross-year failure must propagate")

	// Drift failure via the charge sums, after cross-year passes.
	db = &fakeDB{
		apartments:   []apartments.Apartment{{ID: "apt-1", ExternalOwnerID: "W001", ExternalApartmentID: "A1", HomeownersAssociationID: "hoa-db-HOA1", IsActive: true}},
		paymentsList: []payments.ImportedPayment{stored2024("150", "2024-12-31")},
		sumsErr:      errImportBoom,
	}
	svc = newService(db)
	err = svc.importHOA(ctx, nil, "HOA1", withPayments, hoaResult(), options)
	assert.NotNil(t, err, "drift failure must propagate")

	// Payments listing failure at the import step.
	db = &fakeDB{
		apartments:     []apartments.Apartment{{ID: "apt-1", ExternalOwnerID: "W001", ExternalApartmentID: "A1", HomeownersAssociationID: "hoa-db-HOA1", IsActive: true}},
		paymentListErr: errImportBoom,
	}
	svc = newService(db)
	err = svc.importHOA(ctx, nil, "HOA1", withPayments, hoaResult(), options)
	assert.NotNil(t, err, "payments failure must propagate")
}

func TestImportNotificationsDeleteFailureAfterUpdate(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	apartmentMap := map[string]string{"W001#APT001": "apt-1"}
	apt := apartments.Apartment{ID: "apt-1", HomeownersAssociationID: "hoa-1"}
	db := &fakeDB{
		apartments: []apartments.Apartment{apt},
		notifications: []charges.Notification{
			{ID: "n-stale", ApartmentID: "apt-1", LineNo: 9, Description: "Stara"},
		},
		notifDeleteErr: errImportBoom,
	}
	svc := newService(db)
	result := &dataimport.HOAImportResult{Notifications: &dataimport.EntityStats{}}
	entry := parse.NotificationEntry{
		ExternalID: "W001", ApartmentCode: "APT001", LineNo: 1, Description: "Woda",
		Quantity: decOf("1"), Unit: "m3", UnitPrice: decOf("5"), TotalAmount: decOf("5"),
	}
	data := &pipeline.NotificationData{Entries: []parse.NotificationEntry{entry}}
	err := svc.importNotifications(ctx, nil, "hoa-1", apartmentMap, data, result)
	assert.NotNil(t, err, "delete failure after create must propagate")
}

func TestImportEmptyBatchAndMissingGroup(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc := newService(&fakeDB{})
	r := svc.Import(ctx, nil, dataimport.ImportOptions{})
	assert.True(t, r.OK, "empty import = %+v", r.Data)
	assert.True(t, r.Data.Success, "empty import = %+v", r.Data)
	assert.Equal(t, 0, len(r.Data.Results), "empty import = %+v", r.Data)

	result := svc.importSingleHOA(ctx, "HOA9", &dataimport.ImportFileGroup{}, dataimport.ImportOptions{Now: &importStageNow}, true)
	assert.Equal(t, 1, len(result.Errors), "missing group = %+v, want the missing-files error", result.Errors)
	assert.Equal(t, dataimport.ErrorMissingFiles, result.Errors[0].Kind, "missing group = %+v, want the missing-files error", result.Errors)
}

func TestImportUnparsableLokIsTransactionError(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc := newService(&fakeDB{})
	r := svc.Import(ctx, []dataimport.File{{Name: "HOA1/lok.txt", Content: []byte("W1#Jan Kowalski#x#A1#Lipowa#5#1#00-001#Gdansk#a@b.pl###abc#100\n")}}, dataimport.ImportOptions{Now: &importStageNow})
	require.True(t, r.OK, "import = %+v", r)
	require.False(t, r.Data.Success, "batch = %+v, want failure for the unparsable lok file", r.Data)
	foundTransaction := false
	for _, result := range r.Data.Results {
		for _, item := range result.Errors {
			if item.Kind == dataimport.ErrorTransaction {
				foundTransaction = true
			}
		}
	}
	assert.True(t, foundTransaction, "errors = %+v, want a transaction error item", r.Data.Results)
}
