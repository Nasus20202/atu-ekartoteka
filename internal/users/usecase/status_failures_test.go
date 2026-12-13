package usecase

import (
	"context"
	"errors"
	"testing"

	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

func TestUpdateStatusFailureStages(t *testing.T) {
	ctx := context.Background()
	approve := StatusInput{UserID: rawJSON(`"u1"`), Status: rawJSON(`"APPROVED"`), ApartmentIDs: rawJSON(`["a1"]`)}

	svc, _, _ := statusService(tenantUser("u1", users.StatusPending), &fakeApartments{})
	svc.Users.(*fakeUsers).err = errors.New("boom")
	if r := svc.UpdateStatus(ctx, StatusInput{UserID: rawJSON(`"u1"`), Status: rawJSON(`"APPROVED"`)}); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("find failure = %+v", r)
	}

	// Availability lookup fails.
	svc, _, _ = statusService(tenantUser("u1", users.StatusPending), &fakeApartments{err: errors.New("boom")})
	if r := svc.UpdateStatus(ctx, approve); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("availability = %+v", r)
	}

	// The status update itself fails.
	svc, _, _ = statusService(tenantUser("u1", users.StatusPending), &fakeApartments{})
	svc.Users.(*fakeUsers).updateErr = errors.New("boom")
	if r := svc.UpdateStatus(ctx, StatusInput{UserID: rawJSON(`"u1"`), Status: rawJSON(`"APPROVED"`)}); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("update store = %+v", r)
	}

	// The account vanished between the read and the update.
	svc, _, _ = statusService(tenantUser("u1", users.StatusPending), &fakeApartments{})
	svc.Users.(*fakeUsers).updateNil = true
	if r := svc.UpdateStatus(ctx, StatusInput{UserID: rawJSON(`"u1"`), Status: rawJSON(`"APPROVED"`)}); r.Code != sharedusecase.CodeNotFound {
		t.Errorf("vanished = %+v, want not-found", r)
	}

	// A failed approval email is logged but the approval stands.
	svc, mail, _ := statusService(tenantUser("u1", users.StatusPending), &fakeApartments{})
	mail.approvedFail = true
	if r := svc.UpdateStatus(ctx, StatusInput{UserID: rawJSON(`"u1"`), Status: rawJSON(`"APPROVED"`)}); !r.OK {
		t.Errorf("approval with failing mail = %+v, want ok", r)
	}
	if len(mail.approvedTo) != 1 {
		t.Errorf("mail attempts = %v", mail.approvedTo)
	}
}
