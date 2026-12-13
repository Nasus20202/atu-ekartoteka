package usecase

import (
	"context"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

func strPtr(value string) *string { return &value }

func unassigned(id, email, owner string) apartments.UnassignedApartment {
	return apartments.UnassignedApartment{ID: id, Email: strPtr(email), Owner: strPtr(owner)}
}

func TestBulkCreateGroupsSkipsAndMails(t *testing.T) {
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
	if !result.OK {
		t.Fatalf("bulk create: %+v", result)
	}
	if result.Data != (BulkCreateSummary{Created: 2, Skipped: 1}) {
		t.Errorf("summary = %+v, want 2 created 1 skipped", result.Data)
	}
	if len(fake.withApts) != 2 {
		t.Fatalf("created accounts = %d, want 2", len(fake.withApts))
	}
	first := fake.withApts[0]
	if first.Email != "anna@example.com" || first.Name == nil || *first.Name != "Anna K" ||
		first.Role != users.RoleTenant || first.Status != users.StatusApproved ||
		!first.EmailVerified || !first.MustChangePassword {
		t.Errorf("first account = %+v", first)
	}
	if len(fake.aptIDs[0]) != 2 || fake.aptIDs[0][0] != "a1" || fake.aptIDs[0][1] != "a2" {
		t.Errorf("first apartments = %v, want both Anna apartments deduped into one account", fake.aptIDs[0])
	}
	if len(mail.activationTo) != 2 {
		t.Fatalf("activation mails = %v, want 2", mail.activationTo)
	}
	for _, password := range mail.activationPw {
		if len(password) != tempPasswordLength {
			t.Errorf("temp password %q, want %d chars", password, tempPasswordLength)
		}
		for _, ch := range password {
			found := false
			for _, allowed := range tempPasswordChars {
				found = found || ch == allowed
			}
			if !found {
				t.Errorf("temp password %q holds %q outside the unambiguous set", password, ch)
			}
		}
	}
	if metrics.invites.Success != 2 || metrics.invites.Skipped != 1 {
		t.Errorf("invites metric = %+v", metrics.invites)
	}
}

func TestBulkCreateEmailFailureKeepsAccount(t *testing.T) {
	ctx := context.Background()
	fake := &fakeUsers{byEmail: map[string]*users.User{}}
	apts := &fakeApartments{unassigned: []apartments.UnassignedApartment{
		unassigned("a1", "anna@example.com", "Anna K"),
	}}
	svc := newService(fake, apts, &fakeMailer{activationErr: true}, &fakeMetrics{})

	result := svc.BulkCreate(ctx, []string{"a1"})
	if !result.OK || result.Data.Created != 1 || result.Data.EmailFailed != 1 || result.Data.Errors != 0 {
		t.Fatalf("summary = %+v, want the account created with one failed email", result)
	}
	if len(fake.withApts) != 1 {
		t.Errorf("the account must stay created, got %d", len(fake.withApts))
	}
}

func TestBulkCreateStoreFailure(t *testing.T) {
	ctx := context.Background()
	svc := newService(&fakeUsers{byEmail: map[string]*users.User{}},
		&fakeApartments{err: errFake}, &fakeMailer{}, &fakeMetrics{})
	result := svc.BulkCreate(ctx, []string{"a1"})
	if result.OK || result.Message != BulkCreateFailedMessage {
		t.Fatalf("got %+v, want failed %q", result, BulkCreateFailedMessage)
	}
}

func TestBulkAssign(t *testing.T) {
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
	if !result.OK {
		t.Fatalf("bulk assign: %+v", result)
	}
	if result.Data != (BulkAssignSummary{Assigned: 1, Skipped: 2}) {
		t.Errorf("summary = %+v, want 1 assigned, 2 skipped (taken + no user)", result.Data)
	}
	if apts.assignedTo != "old" {
		t.Errorf("assigned to %q, want the existing account", apts.assignedTo)
	}
	if metrics.assignments.Success != 1 || metrics.assignments.Skipped != 2 {
		t.Errorf("assignments metric = %+v", metrics.assignments)
	}
}
