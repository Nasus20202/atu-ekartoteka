package usecase

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

func TestValidateDatabaseFailureStages(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	db := &fakeDB{hoasErr: errImportBoom}
	r := newService(db).ValidateDatabase(ctx, false)
	assert.False(t, r.OK, "hoas failure = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "hoas failure = %+v", r)
	assert.Equal(t, failedValidationMessage, r.Message, "hoas failure = %+v", r)

	db = seedApartment(t)
	db.storedPaymentsErr = errImportBoom
	r = newService(db).ValidateDatabase(ctx, false)
	assert.False(t, r.OK, "stored payments failure = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "stored payments failure = %+v", r)

	db = seedApartment(t)
	db.paymentsList = append(db.paymentsList, seedStoredPayment())
	db.sumsErr = errImportBoom
	r = newService(db).ValidateDatabase(ctx, false)
	assert.False(t, r.OK, "year balances failure = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "year balances failure = %+v", r)

	// The skip-full path stops after the year balances: a charge-store
	// failure that the full validation would hit is never reached.
	db = seedApartment(t)
	db.paymentsList = append(db.paymentsList, seedStoredPayment())
	db.storedChargesErr = errImportBoom
	svc := newService(db)
	r = svc.ValidateDatabase(ctx, true)
	assert.True(t, r.OK, "skip-full must not read charges: %+v", r)
	r = svc.ValidateDatabase(ctx, false)
	assert.False(t, r.OK, "stored charges failure = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "stored charges failure = %+v", r)

	db = seedApartment(t)
	db.paymentsList = append(db.paymentsList, seedStoredPayment())
	db.apartmentsErr = errImportBoom
	r = newService(db).ValidateDatabase(ctx, false)
	assert.False(t, r.OK, "apartments failure = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "apartments failure = %+v", r)

	db = seedApartment(t)
	db.paymentsList = append(db.paymentsList, seedStoredPayment())
	db.prevErr = errImportBoom
	r = newService(db).ValidateDatabase(ctx, false)
	assert.False(t, r.OK, "drift failure = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "drift failure = %+v", r)
}
