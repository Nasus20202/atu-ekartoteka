package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

func TestUpdateStatusFailureStages(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	approve := StatusInput{UserID: rawJSON(`"u1"`), Status: rawJSON(`"APPROVED"`), ApartmentIDs: rawJSON(`["a1"]`)}

	svc, _, _ := statusService(tenantUser("u1", users.StatusPending), &fakeApartments{})
	svc.Users.(*fakeUsers).err = errors.New("boom")
	r := svc.UpdateStatus(ctx, StatusInput{UserID: rawJSON(`"u1"`), Status: rawJSON(`"APPROVED"`)})
	assert.False(t, r.OK, "find failure = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "find failure = %+v", r)

	// Availability lookup fails.
	svc, _, _ = statusService(tenantUser("u1", users.StatusPending), &fakeApartments{err: errors.New("boom")})
	r = svc.UpdateStatus(ctx, approve)
	assert.False(t, r.OK, "availability = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "availability = %+v", r)

	// The status update itself fails.
	svc, _, _ = statusService(tenantUser("u1", users.StatusPending), &fakeApartments{})
	svc.Users.(*fakeUsers).updateErr = errors.New("boom")
	r = svc.UpdateStatus(ctx, StatusInput{UserID: rawJSON(`"u1"`), Status: rawJSON(`"APPROVED"`)})
	assert.False(t, r.OK, "update store = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "update store = %+v", r)

	// The account vanished between the read and the update.
	svc, _, _ = statusService(tenantUser("u1", users.StatusPending), &fakeApartments{})
	svc.Users.(*fakeUsers).updateNil = true
	r = svc.UpdateStatus(ctx, StatusInput{UserID: rawJSON(`"u1"`), Status: rawJSON(`"APPROVED"`)})
	assert.Equal(t, sharedusecase.CodeNotFound, r.Code, "vanished = %+v, want not-found", r)

	// A failed approval email is logged but the approval stands.
	svc, mail, _ := statusService(tenantUser("u1", users.StatusPending), &fakeApartments{})
	mail.approvedFail = true
	r = svc.UpdateStatus(ctx, StatusInput{UserID: rawJSON(`"u1"`), Status: rawJSON(`"APPROVED"`)})
	assert.True(t, r.OK, "approval with failing mail = %+v, want ok", r)
	assert.Equal(t, 1, len(mail.approvedTo), "mail attempts = %v", mail.approvedTo)
}
