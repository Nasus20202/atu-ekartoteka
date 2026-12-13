package usecase

import (
	"context"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

func tenantUser(id string, status users.Status) *users.User {
	return &users.User{ID: id, Email: id + "@example.com", Role: users.RoleTenant, Status: status}
}

func statusService(user *users.User, apts *fakeApartments) (*Service, *fakeMailer, *fakeMetrics) {
	fake := &fakeUsers{
		byID:    map[string]*users.User{user.ID: user},
		updated: user,
		owned:   []apartments.Apartment{{ID: "a1", Number: "1"}},
	}
	mail := &fakeMailer{}
	metrics := &fakeMetrics{}
	return newService(fake, apts, mail, metrics), mail, metrics
}

func TestUpdateStatusValidation(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := statusService(tenantUser("u1", users.StatusPending), &fakeApartments{})

	cases := []struct {
		name string
		in   StatusInput
		want string
	}{
		{"no user", StatusInput{Status: rawJSON(`"APPROVED"`)}, MissingFieldsMessage},
		{"user not a string", StatusInput{UserID: rawJSON(`3`), Status: rawJSON(`"APPROVED"`)}, MissingFieldsMessage},
		{"no status", StatusInput{UserID: rawJSON(`"u1"`)}, MissingFieldsMessage},
		{"empty status", StatusInput{UserID: rawJSON(`"u1"`), Status: rawJSON(`""`)}, MissingFieldsMessage},
		{"ids not a list", StatusInput{UserID: rawJSON(`"u1"`), Status: rawJSON(`"APPROVED"`), ApartmentIDs: rawJSON(`"a1"`)}, InvalidApartmentList},
		{"ids with a number", StatusInput{UserID: rawJSON(`"u1"`), Status: rawJSON(`"APPROVED"`), ApartmentIDs: rawJSON(`["a1",2]`)}, InvalidApartmentList},
		{"ids null", StatusInput{UserID: rawJSON(`"u1"`), Status: rawJSON(`"APPROVED"`), ApartmentIDs: rawJSON(`null`)}, InvalidApartmentList},
		{"bad status", StatusInput{UserID: rawJSON(`"u1"`), Status: rawJSON(`"MAYBE"`)}, InvalidStatusMessage},
		{"status not a string", StatusInput{UserID: rawJSON(`"u1"`), Status: rawJSON(`3`)}, InvalidStatusMessage},
	}
	for _, tc := range cases {
		result := svc.UpdateStatus(ctx, tc.in)
		if result.OK || result.Message != tc.want {
			t.Errorf("%s: got %+v, want %q", tc.name, result, tc.want)
		}
	}

	result := svc.UpdateStatus(ctx, StatusInput{UserID: rawJSON(`"ghost"`), Status: rawJSON(`"APPROVED"`)})
	if result.OK || result.Code != sharedusecase.CodeNotFound || result.Message != UserNotFoundMessage {
		t.Errorf("ghost: got %+v, want not-found %q", result, UserNotFoundMessage)
	}
}

func TestUpdateStatusAvailabilityAndNotify(t *testing.T) {
	ctx := context.Background()
	approve := StatusInput{UserID: rawJSON(`"u1"`), Status: rawJSON(`"APPROVED"`), ApartmentIDs: rawJSON(`["a1","a1","a2"]`)}

	apts := &fakeApartments{availability: apartments.Availability{Found: 2, OccupiedByOthers: 1}}
	svc, mail, _ := statusService(tenantUser("u1", users.StatusPending), apts)
	result := svc.UpdateStatus(ctx, approve)
	if result.OK || result.Message != ApartmentOccupiedMessage {
		t.Fatalf("occupied: got %+v", result)
	}
	if len(apts.availIDs) != 2 {
		t.Errorf("ids must be deduped before the count, got %v", apts.availIDs)
	}
	if len(mail.approvedTo) != 0 {
		t.Errorf("no email may be sent on refusal, got %v", mail.approvedTo)
	}

	apts.availability = apartments.Availability{Found: 1, OccupiedByOthers: 0}
	result = svc.UpdateStatus(ctx, approve)
	if result.OK || result.Code != sharedusecase.CodeNotFound || result.Message != ApartmentsNotFoundMessage {
		t.Fatalf("missing apartment: got %+v", result)
	}

	apts.availability = apartments.Availability{Found: 2, OccupiedByOthers: 0}
	result = svc.UpdateStatus(ctx, approve)
	if !result.OK {
		t.Fatalf("approve: %+v", result)
	}
	if result.Data.User.Apartments == nil || len(*result.Data.User.Apartments) != 1 {
		t.Errorf("user dto apartments = %+v", result.Data.User.Apartments)
	}
	if len(mail.approvedTo) != 1 || mail.approvedTo[0] != "u1@example.com" {
		t.Errorf("approved mail = %v, want one to the tenant", mail.approvedTo)
	}
}

func TestUpdateStatusNotifyRules(t *testing.T) {
	ctx := context.Background()

	// Re-approving an approved account sends no email.
	svc, mail, metrics := statusService(tenantUser("u1", users.StatusApproved), &fakeApartments{})
	result := svc.UpdateStatus(ctx, StatusInput{UserID: rawJSON(`"u1"`), Status: rawJSON(`"APPROVED"`)})
	if !result.OK || len(mail.approvedTo) != 0 {
		t.Fatalf("re-approve: %+v mail=%v", result, mail.approvedTo)
	}
	if len(metrics.statuses) != 1 || metrics.statuses[0] != "APPROVED" {
		t.Errorf("metrics = %v, want the status change recorded", metrics.statuses)
	}

	// Approving an admin sends no email either.
	adminUser := tenantUser("root", users.StatusPending)
	adminUser.Role = users.RoleAdmin
	adminUser.Email = "root@example.com"
	svc, mail, _ = statusService(adminUser, &fakeApartments{})
	result = svc.UpdateStatus(ctx, StatusInput{UserID: rawJSON(`"root"`), Status: rawJSON(`"APPROVED"`)})
	if !result.OK || len(mail.approvedTo) != 0 {
		t.Fatalf("approve admin: %+v mail=%v", result, mail.approvedTo)
	}

	// Rejecting sends no email.
	svc, mail, _ = statusService(tenantUser("u1", users.StatusPending), &fakeApartments{})
	result = svc.UpdateStatus(ctx, StatusInput{UserID: rawJSON(`"u1"`), Status: rawJSON(`"REJECTED"`)})
	if !result.OK || len(mail.approvedTo) != 0 {
		t.Fatalf("reject: %+v mail=%v", result, mail.approvedTo)
	}
}
