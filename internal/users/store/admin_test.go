package store_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/admin"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/sorting"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
	"github.com/nasus20202/atu-ekartoteka/internal/users/store"
)

func seedAdminUsers(t *testing.T) (*store.Users, func(string, ...any)) {
	t.Helper()
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('h1', 'h1', 'HOA', now())`)
	user := `INSERT INTO "User" (id, email, name, role, status, "createdAt", "updatedAt")
		VALUES ($1, $2, $3, $4, $5, $6, $6)`
	day := func(d int) time.Time { return time.Date(2026, 1, d, 10, 0, 0, 0, time.UTC) }
	exec(user, "admin", "admin@example.com", "Root", "ADMIN", "APPROVED", day(1))
	exec(user, "anna", "anna@example.com", "Anna", "TENANT", "APPROVED", day(2))
	exec(user, "bob", "bob@example.com", "Bob", "TENANT", "PENDING", day(3))
	exec(user, "zed", "zed@example.com", "Zed", "TENANT", "REJECTED", day(4))
	exec(user, "carol", "carol@example.com", nil, "TENANT", "APPROVED", day(5))
	apartment := `INSERT INTO "Apartment" (id, number, owner, address, email, "homeownersAssociationId", "userId", "isActive", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ($1, $2, $3, $4, $5, 'h1', $6, true, $1, $1, now())`
	exec(apartment, "a1", "1", "Anna K", "Lipowa", "anna@example.com", "anna")
	exec(apartment, "a2", "2", nil, "Lipowa", nil, "anna")
	exec(apartment, "a3", "7", nil, "Polna", "bob@example.com", "bob")
	exec(apartment, "a4", "9", nil, "Polna", "free@example.com", nil)
	return store.NewUsers(db), exec
}

func idsOf(list []users.DtoSource) []string {
	ids := make([]string, len(list))
	for i, user := range list {
		ids[i] = user.ID
	}
	return ids
}

func TestListAdminUsers(t *testing.T) {
	s, _ := seedAdminUsers(t)
	ctx := context.Background()
	base := admin.UsersQuery{Role: users.RoleTenant, Page: 1, Limit: 50, Order: sorting.Asc}

	list, total, err := s.ListAdminUsers(ctx, base)
	if err != nil || total != 4 {
		t.Fatalf("default list: total=%d err=%v", total, err)
	}
	if got := idsOf(list); !slices.Equal(got, []string{"carol", "zed", "bob", "anna"}) {
		t.Errorf("default order = %v, want createdAt desc", got)
	}
	anna := list[3]
	if len(anna.Apartments) != 2 || anna.Apartments[0].ID != "a1" || anna.Apartments[0].Address == nil || *anna.Apartments[0].Address != "Lipowa" {
		t.Errorf("anna apartments = %+v", anna.Apartments)
	}
	if list[0].Apartments == nil || len(list[0].Apartments) != 0 {
		t.Errorf("carol apartments = %v, want an empty list", list[0].Apartments)
	}

	pending := users.StatusPending
	query := base
	query.Status = &pending
	list, total, err = s.ListAdminUsers(ctx, query)
	if err != nil || total != 1 || len(list) != 1 || list[0].ID != "bob" {
		t.Errorf("pending: %v total=%d err=%v", idsOf(list), total, err)
	}

	query = base
	query.Role = users.RoleAdmin
	list, total, err = s.ListAdminUsers(ctx, query)
	if err != nil || total != 1 || len(list) != 1 || list[0].ID != "admin" {
		t.Errorf("admins: %v total=%d err=%v", idsOf(list), total, err)
	}

	search := "lipowa"
	query = base
	query.Search = &search
	list, total, err = s.ListAdminUsers(ctx, query)
	if err != nil || total != 1 || len(list) != 1 || list[0].ID != "anna" {
		t.Errorf("apartment search: %v total=%d err=%v, want anna by address", idsOf(list), total, err)
	}

	sortKey := admin.UserSortApartments
	query = base
	query.Sort = &sortKey
	query.Order = sorting.Desc
	list, _, err = s.ListAdminUsers(ctx, query)
	if err != nil || len(list) == 0 || list[0].ID != "anna" {
		t.Errorf("apartments sort desc: %v err=%v, want anna (2) first", idsOf(list), err)
	}

	nameKey := admin.UserSortName
	query = base
	query.Sort = &nameKey
	list, _, err = s.ListAdminUsers(ctx, query)
	if err != nil || !slices.Equal(idsOf(list), []string{"anna", "bob", "zed", "carol"}) {
		t.Errorf("name sort asc: %v err=%v, want names ascending, null last", idsOf(list), err)
	}

	query = base
	query.Page, query.Limit = 2, 2
	list, total, err = s.ListAdminUsers(ctx, query)
	if err != nil || total != 4 || !slices.Equal(idsOf(list), []string{"bob", "anna"}) {
		t.Errorf("page 2: %v total=%d err=%v", idsOf(list), total, err)
	}
}

func TestUpdateStatusAssignments(t *testing.T) {
	s, _ := seedAdminUsers(t)
	ctx := context.Background()
	later := now.Add(time.Hour)

	ids := []string{"a4"}
	updated, owned, err := s.UpdateStatus(ctx, "anna", users.StatusApproved, &ids, later)
	if err != nil || updated == nil || updated.Status != users.StatusApproved {
		t.Fatalf("set: updated=%+v err=%v", updated, err)
	}
	if len(owned) != 1 || owned[0].ID != "a4" {
		t.Fatalf("owned = %+v, want only a4 after the set", owned)
	}

	// Without apartment ids the assignments stay, even when rejecting.
	_, owned, err = s.UpdateStatus(ctx, "anna", users.StatusRejected, nil, later)
	if err != nil || len(owned) != 1 || owned[0].ID != "a4" {
		t.Fatalf("keep: owned=%+v err=%v", owned, err)
	}

	// An explicit empty list clears.
	empty := []string{}
	_, owned, err = s.UpdateStatus(ctx, "anna", users.StatusRejected, &empty, later)
	if err != nil || len(owned) != 0 {
		t.Fatalf("clear: owned=%+v err=%v", owned, err)
	}

	if gone, _, err := s.UpdateStatus(ctx, "ghost", users.StatusApproved, nil, later); gone != nil || err != nil {
		t.Errorf("ghost: %v %v, want nil user", gone, err)
	}
}

func TestCreateWithApartments(t *testing.T) {
	s, _ := seedAdminUsers(t)
	ctx := context.Background()

	created, err := s.CreateWithApartments(ctx, tenant("new@example.com"), []string{"a4"})
	if err != nil || created == nil {
		t.Fatalf("create: %v %v", created, err)
	}
	found, err := s.FindByID(ctx, created.ID)
	if err != nil || found == nil || found.Email != "new@example.com" {
		t.Fatalf("created lookup: %+v %v", found, err)
	}

	again, err := s.CreateWithApartments(ctx, tenant("new@example.com"), []string{"a1"})
	if again != nil || err != nil {
		t.Errorf("duplicate: %v %v, want nil user", again, err)
	}
}

func TestListAllUserEmailsAndGhostUpdate(t *testing.T) {
	s, _ := seedAdminUsers(t)
	ctx := context.Background()
	emails, err := s.ListAllUserEmails(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(emails) != 5 {
		t.Fatalf("emails = %v, want all five seeded accounts", emails)
	}
	for _, want := range []string{"admin@example.com", "anna@example.com", "zed@example.com"} {
		found := false
		for _, email := range emails {
			found = found || email == want
		}
		if !found {
			t.Errorf("emails %v missing %s", emails, want)
		}
	}

	// Updating a missing account reads as nil, not an error.
	updated, owned, err := s.UpdateStatus(ctx, "ghost", users.StatusApproved, nil, time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC))
	if err != nil || updated != nil || owned != nil {
		t.Errorf("ghost update = %+v %+v %v, want nil result", updated, owned, err)
	}
}
