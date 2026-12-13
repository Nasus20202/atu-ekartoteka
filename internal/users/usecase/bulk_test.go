package usecase

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

func strPtr(value string) *string { return &value }

func unassigned(id, email, owner string) apartments.UnassignedApartment {
	return apartments.UnassignedApartment{ID: id, Email: strPtr(email), Owner: strPtr(owner)}
}

func TestBulkCreateGroupsSkipsAndMails(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	existing := &users.User{ID: "old", Email: "old@example.com"}
	fake := &fakeUsers{byEmail: map[string]*users.User{"old@example.com": existing}}
	apts := &fakeApartments{unassigned: []apartments.UnassignedApartment{
		unassigned("a1", "Anna@Example.com", "Anna K"),
		unassigned("a2", "anna@example.com", "Anna K"),
		unassigned("a3", "old@example.com", "Old O"),
		unassigned("a4", "bob@example.com", "Bob B"),
	}}
	mail := &fakeMailer{}
	metrics := &fakeMetrics{}
	svc := newService(fake, apts, mail, metrics)

	result := svc.BulkCreate(ctx, []string{"a1", "a2", "a3", "a4", "gone"})
	require.True(t, result.OK, "bulk create: %+v", result)
	assert.Equal(t, (BulkCreateSummary{Created: 2, Skipped: 1}), result.Data, "summary = %+v, want 2 created 1 skipped", result.Data)
	require.Equal(t, 2, len(fake.withApts), "created accounts = %d, want 2", len(fake.withApts))
	first := fake.withApts[0]
	assert.Equal(t, "anna@example.com", first.Email, "first account = %+v", first)
	assert.NotNil(t, first.Name, "first account = %+v", first)
	assert.Equal(t, "Anna K", *first.Name, "first account = %+v", first)
	assert.Equal(t, users.RoleTenant, first.Role, "first account = %+v", first)
	assert.Equal(t, users.StatusApproved, first.Status, "first account = %+v", first)
	assert.True(t, first.EmailVerified, "first account = %+v", first)
	assert.True(t, first.MustChangePassword, "first account = %+v", first)
	assert.Equal(t, 2, len(fake.aptIDs[0]), "first apartments = %v, want both Anna apartments deduped into one account", fake.aptIDs[0])
	assert.Equal(t, "a1", fake.aptIDs[0][0], "first apartments = %v, want both Anna apartments deduped into one account", fake.aptIDs[0])
	assert.Equal(t, "a2", fake.aptIDs[0][1], "first apartments = %v, want both Anna apartments deduped into one account", fake.aptIDs[0])
	require.Equal(t, 2, len(mail.activationTo), "activation mails = %v, want 2", mail.activationTo)
	for _, password := range mail.activationPw {
		assert.Equal(t, tempPasswordLength, len(password), "temp password %q, want %d chars", password, tempPasswordLength)
		for _, ch := range password {
			found := false
			for _, allowed := range tempPasswordChars {
				found = found || ch == allowed
			}
			assert.True(t, found, "temp password %q holds %q outside the unambiguous set", password, ch)
		}
	}
	assert.Equal(t, 2, metrics.invites.Success, "invites metric = %+v", metrics.invites)
	assert.Equal(t, 1, metrics.invites.Skipped, "invites metric = %+v", metrics.invites)
}

func TestBulkCreateEmailFailureKeepsAccount(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	fake := &fakeUsers{byEmail: map[string]*users.User{}}
	apts := &fakeApartments{unassigned: []apartments.UnassignedApartment{
		unassigned("a1", "anna@example.com", "Anna K"),
	}}
	svc := newService(fake, apts, &fakeMailer{activationErr: true}, &fakeMetrics{})

	result := svc.BulkCreate(ctx, []string{"a1"})
	require.True(t, result.OK, "summary = %+v, want the account created with one failed email", result)
	require.Equal(t, 1, result.Data.Created, "summary = %+v, want the account created with one failed email", result)
	require.Equal(t, 1, result.Data.EmailFailed, "summary = %+v, want the account created with one failed email", result)
	require.Equal(t, 0, result.Data.Errors, "summary = %+v, want the account created with one failed email", result)
	assert.Equal(t, 1, len(fake.withApts), "the account must stay created, got %d", len(fake.withApts))
}

func TestBulkCreateStoreFailure(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc := newService(&fakeUsers{byEmail: map[string]*users.User{}},
		&fakeApartments{err: errFake}, &fakeMailer{}, &fakeMetrics{})
	result := svc.BulkCreate(ctx, []string{"a1"})
	require.False(t, result.OK, "got %+v, want failed %q", result, BulkCreateFailedMessage)
	require.Equal(t, BulkCreateFailedMessage, result.Message, "got %+v, want failed %q", result, BulkCreateFailedMessage)
}

func TestBulkAssign(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	existing := &users.User{ID: "old", Email: "old@example.com"}
	fake := &fakeUsers{byEmail: map[string]*users.User{"old@example.com": existing}}
	apts := &fakeApartments{
		unassigned: []apartments.UnassignedApartment{
			unassigned("a1", "Old@Example.com", "Old O"),
			unassigned("a2", "old@example.com", "Old O"),
			unassigned("a3", "ghost@example.com", "Ghost G"),
		},
		assignCount: 1, // a2 was taken in the meantime
	}
	metrics := &fakeMetrics{}
	svc := newService(fake, apts, &fakeMailer{}, metrics)

	result := svc.BulkAssign(ctx, []string{"a1", "a2", "a3"})
	require.True(t, result.OK, "bulk assign: %+v", result)
	assert.Equal(t, (BulkAssignSummary{Assigned: 1, Skipped: 2}), result.Data, "summary = %+v, want 1 assigned, 2 skipped (taken + no user)", result.Data)
	assert.Equal(t, "old", apts.assignedTo, "assigned to %q, want the existing account", apts.assignedTo)
	assert.Equal(t, 1, metrics.assignments.Success, "assignments metric = %+v", metrics.assignments)
	assert.Equal(t, 2, metrics.assignments.Skipped, "assignments metric = %+v", metrics.assignments)
}
