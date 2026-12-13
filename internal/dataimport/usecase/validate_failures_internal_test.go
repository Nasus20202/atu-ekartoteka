package usecase

import (
	"context"
	"testing"

	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

func TestValidateDatabaseFailureStages(t *testing.T) {
	ctx := context.Background()

	db := &fakeDB{hoasErr: errImportBoom}
	if r := newService(db).ValidateDatabase(ctx, false); r.OK || r.Code != sharedusecase.CodeFailed || r.Message != failedValidationMessage {
		t.Errorf("hoas failure = %+v", r)
	}

	db = seedApartment(t)
	db.storedPaymentsErr = errImportBoom
	if r := newService(db).ValidateDatabase(ctx, false); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("stored payments failure = %+v", r)
	}

	db = seedApartment(t)
	db.paymentsList = append(db.paymentsList, seedStoredPayment())
	db.sumsErr = errImportBoom
	if r := newService(db).ValidateDatabase(ctx, false); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("year balances failure = %+v", r)
	}

	// The skip-full path stops after the year balances: a charge-store
	// failure that the full validation would hit is never reached.
	db = seedApartment(t)
	db.paymentsList = append(db.paymentsList, seedStoredPayment())
	db.storedChargesErr = errImportBoom
	svc := newService(db)
	if r := svc.ValidateDatabase(ctx, true); !r.OK {
		t.Errorf("skip-full must not read charges: %+v", r)
	}
	if r := svc.ValidateDatabase(ctx, false); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("stored charges failure = %+v", r)
	}

	db = seedApartment(t)
	db.paymentsList = append(db.paymentsList, seedStoredPayment())
	db.apartmentsErr = errImportBoom
	if r := newService(db).ValidateDatabase(ctx, false); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("apartments failure = %+v", r)
	}

	db = seedApartment(t)
	db.paymentsList = append(db.paymentsList, seedStoredPayment())
	db.prevErr = errImportBoom
	if r := newService(db).ValidateDatabase(ctx, false); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("drift failure = %+v", r)
	}
}
