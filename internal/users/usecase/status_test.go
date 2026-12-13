package usecase

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	t.Parallel()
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
		assert.False(t, result.OK, "%s: got %+v, want %q", tc.name, result, tc.want)
		assert.Equal(t, tc.want, result.Message, "%s: got %+v, want %q", tc.name, result, tc.want)
	}

	result := svc.UpdateStatus(ctx, StatusInput{UserID: rawJSON(`"ghost"`), Status: rawJSON(`"APPROVED"`)})
	assert.False(t, result.OK, "ghost: got %+v, want not-found %q", result, UserNotFoundMessage)
	assert.Equal(t, sharedusecase.CodeNotFound, result.Code, "ghost: got %+v, want not-found %q", result, UserNotFoundMessage)
	assert.Equal(t, UserNotFoundMessage, result.Message, "ghost: got %+v, want not-found %q", result, UserNotFoundMessage)
}

func TestUpdateStatusAvailabilityAndNotify(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	approve := StatusInput{UserID: rawJSON(`"u1"`), Status: rawJSON(`"APPROVED"`), ApartmentIDs: rawJSON(`["a1","a1","a2"]`)}

	apts := &fakeApartments{availability: apartments.Availability{Found: 2, OccupiedByOthers: 1}}
	svc, mail, _ := statusService(tenantUser("u1", users.StatusPending), apts)
	result := svc.UpdateStatus(ctx, approve)
	require.False(t, result.OK, "occupied: got %+v", result)
	require.Equal(t, ApartmentOccupiedMessage, result.Message, "occupied: got %+v", result)
	assert.Equal(t, 2, len(apts.availIDs), "ids must be deduped before the count, got %v", apts.availIDs)
	assert.Equal(t, 0, len(mail.approvedTo), "no email may be sent on refusal, got %v", mail.approvedTo)

	apts.availability = apartments.Availability{Found: 1, OccupiedByOthers: 0}
	result = svc.UpdateStatus(ctx, approve)
	require.False(t, result.OK, "missing apartment: got %+v", result)
	require.Equal(t, sharedusecase.CodeNotFound, result.Code, "missing apartment: got %+v", result)
	require.Equal(t, ApartmentsNotFoundMessage, result.Message, "missing apartment: got %+v", result)

	apts.availability = apartments.Availability{Found: 2, OccupiedByOthers: 0}
	result = svc.UpdateStatus(ctx, approve)
	require.True(t, result.OK, "approve: %+v", result)
	assert.NotNil(t, result.Data.User.Apartments, "user dto apartments = %+v", result.Data.User.Apartments)
	assert.Equal(t, 1, len(*result.Data.User.Apartments), "user dto apartments = %+v", result.Data.User.Apartments)
	assert.Equal(t, 1, len(mail.approvedTo), "approved mail = %v, want one to the tenant", mail.approvedTo)
	assert.Equal(t, "u1@example.com", mail.approvedTo[0], "approved mail = %v, want one to the tenant", mail.approvedTo)
}

func TestUpdateStatusNotifyRules(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// Re-approving an approved account sends no email.
	svc, mail, metrics := statusService(tenantUser("u1", users.StatusApproved), &fakeApartments{})
	result := svc.UpdateStatus(ctx, StatusInput{UserID: rawJSON(`"u1"`), Status: rawJSON(`"APPROVED"`)})
	require.True(t, result.OK, "re-approve: %+v mail=%v", result, mail.approvedTo)
	require.Equal(t, 0, len(mail.approvedTo), "re-approve: %+v mail=%v", result, mail.approvedTo)
	assert.Equal(t, 1, len(metrics.statuses), "metrics = %v, want the status change recorded", metrics.statuses)
	assert.Equal(t, "APPROVED", metrics.statuses[0], "metrics = %v, want the status change recorded", metrics.statuses)

	// Approving an admin sends no email either.
	adminUser := tenantUser("root", users.StatusPending)
	adminUser.Role = users.RoleAdmin
	adminUser.Email = "root@example.com"
	svc, mail, _ = statusService(adminUser, &fakeApartments{})
	result = svc.UpdateStatus(ctx, StatusInput{UserID: rawJSON(`"root"`), Status: rawJSON(`"APPROVED"`)})
	require.True(t, result.OK, "approve admin: %+v mail=%v", result, mail.approvedTo)
	require.Equal(t, 0, len(mail.approvedTo), "approve admin: %+v mail=%v", result, mail.approvedTo)

	// Rejecting sends no email.
	svc, mail, _ = statusService(tenantUser("u1", users.StatusPending), &fakeApartments{})
	result = svc.UpdateStatus(ctx, StatusInput{UserID: rawJSON(`"u1"`), Status: rawJSON(`"REJECTED"`)})
	require.True(t, result.OK, "reject: %+v mail=%v", result, mail.approvedTo)
	require.Equal(t, 0, len(mail.approvedTo), "reject: %+v mail=%v", result, mail.approvedTo)
}
