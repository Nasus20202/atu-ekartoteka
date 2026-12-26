package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err)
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
	require.NoError(t, err, "default list: total=%d err=%v", total, err)
	require.Equal(t, int64(4), total, "default list: total=%d err=%v", total, err)
	got := idsOf(list)
	assert.Equal(t, []string{"carol", "zed", "bob", "anna"}, got, "default order = %v, want createdAt desc", got)
	anna := list[3]
	assert.Len(t, anna.Apartments, 2, "anna apartments = %+v", anna.Apartments)
	assert.Equal(t, "a1", anna.Apartments[0].ID, "anna apartments = %+v", anna.Apartments)
	assert.NotNil(t, anna.Apartments[0].Address, "anna apartments = %+v", anna.Apartments)
	assert.Equal(t, "Lipowa", *anna.Apartments[0].Address, "anna apartments = %+v", anna.Apartments)
	assert.NotNil(t, list[0].Apartments, "carol apartments = %v, want an empty list", list[0].Apartments)
	assert.Empty(t, list[0].Apartments, "carol apartments = %v, want an empty list", list[0].Apartments)

	pending := users.StatusPending
	query := base
	query.Status = &pending
	list, total, err = s.ListAdminUsers(ctx, query)
	require.NoError(t, err, "pending: %v total=%d err=%v", idsOf(list), total, err)
	assert.Equal(t, int64(1), total, "pending: %v total=%d err=%v", idsOf(list), total, err)
	assert.Len(t, list, 1, "pending: %v total=%d err=%v", idsOf(list), total, err)
	assert.Equal(t, "bob", list[0].ID, "pending: %v total=%d err=%v", idsOf(list), total, err)

	query = base
	query.Role = users.RoleAdmin
	list, total, err = s.ListAdminUsers(ctx, query)
	require.NoError(t, err, "admins: %v total=%d err=%v", idsOf(list), total, err)
	assert.Equal(t, int64(1), total, "admins: %v total=%d err=%v", idsOf(list), total, err)
	assert.Len(t, list, 1, "admins: %v total=%d err=%v", idsOf(list), total, err)
	assert.Equal(t, "admin", list[0].ID, "admins: %v total=%d err=%v", idsOf(list), total, err)

	search := "lipowa"
	query = base
	query.Search = &search
	list, total, err = s.ListAdminUsers(ctx, query)
	require.NoError(t, err, "apartment search: %v total=%d err=%v, want anna by address", idsOf(list), total, err)
	assert.Equal(t, int64(1), total, "apartment search: %v total=%d err=%v, want anna by address", idsOf(list), total, err)
	assert.Len(t, list, 1, "apartment search: %v total=%d err=%v, want anna by address", idsOf(list), total, err)
	assert.Equal(t, "anna", list[0].ID, "apartment search: %v total=%d err=%v, want anna by address", idsOf(list), total, err)

	sortKey := admin.UserSortApartments
	query = base
	query.Sort = &sortKey
	query.Order = sorting.Desc
	list, _, err = s.ListAdminUsers(ctx, query)
	require.NoError(t, err, "apartments sort desc: %v err=%v, want anna (2) first", idsOf(list), err)
	assert.NotEmpty(t, list, "apartments sort desc: %v err=%v, want anna (2) first", idsOf(list), err)
	assert.Equal(t, "anna", list[0].ID, "apartments sort desc: %v err=%v, want anna (2) first", idsOf(list), err)

	nameKey := admin.UserSortName
	query = base
	query.Sort = &nameKey
	list, _, err = s.ListAdminUsers(ctx, query)
	require.NoError(t, err, "name sort asc: %v err=%v, want names ascending, null last", idsOf(list), err)
	assert.Equal(t, []string{"anna", "bob", "zed", "carol"}, idsOf(list), "name sort asc: %v err=%v, want names ascending, null last", idsOf(list), err)

	query = base
	query.Page, query.Limit = 2, 2
	list, total, err = s.ListAdminUsers(ctx, query)
	require.NoError(t, err, "page 2: %v total=%d err=%v", idsOf(list), total, err)
	assert.Equal(t, int64(4), total, "page 2: %v total=%d err=%v", idsOf(list), total, err)
	assert.Equal(t, []string{"bob", "anna"}, idsOf(list), "page 2: %v total=%d err=%v", idsOf(list), total, err)
}

func TestUpdateStatusAssignments(t *testing.T) {
	s, _ := seedAdminUsers(t)
	ctx := context.Background()
	later := now.Add(time.Hour)

	ids := []string{"a4"}
	updated, owned, err := s.UpdateStatus(ctx, "anna", users.StatusApproved, &ids, later)
	require.NoError(t, err, "set: updated=%+v err=%v", updated, err)
	require.NotNil(t, updated, "set: updated=%+v err=%v", updated, err)
	require.Equal(t, users.StatusApproved, updated.Status, "set: updated=%+v err=%v", updated, err)
	require.Len(t, owned, 1, "owned = %+v, want only a4 after the set", owned)
	require.Equal(t, "a4", owned[0].ID, "owned = %+v, want only a4 after the set", owned)

	// Without apartment ids the assignments stay, even when rejecting.
	_, owned, err = s.UpdateStatus(ctx, "anna", users.StatusRejected, nil, later)
	require.NoError(t, err, "keep: owned=%+v err=%v", owned, err)
	require.Len(t, owned, 1, "keep: owned=%+v err=%v", owned, err)
	require.Equal(t, "a4", owned[0].ID, "keep: owned=%+v err=%v", owned, err)

	// An explicit empty list clears.
	empty := []string{}
	_, owned, err = s.UpdateStatus(ctx, "anna", users.StatusRejected, &empty, later)
	require.NoError(t, err, "clear: owned=%+v err=%v", owned, err)
	require.Empty(t, owned, "clear: owned=%+v err=%v", owned, err)

	gone, _, err := s.UpdateStatus(ctx, "ghost", users.StatusApproved, nil, later)
	assert.Nil(t, gone, "ghost: %v %v, want nil user", gone, err)
	require.NoError(t, err, "ghost: %v %v, want nil user", gone, err)
}

func TestCreateWithApartments(t *testing.T) {
	s, _ := seedAdminUsers(t)
	ctx := context.Background()

	created, err := s.CreateWithApartments(ctx, tenant("new@example.com"), []string{"a4"})
	require.NoError(t, err, "create: %v %v", created, err)
	require.NotNil(t, created, "create: %v %v", created, err)
	found, err := s.FindByID(ctx, created.ID)
	require.NoError(t, err, "created lookup: %+v %v", found, err)
	require.NotNil(t, found, "created lookup: %+v %v", found, err)
	require.Equal(t, "new@example.com", found.Email, "created lookup: %+v %v", found, err)

	again, err := s.CreateWithApartments(ctx, tenant("new@example.com"), []string{"a1"})
	assert.Nil(t, again, "duplicate: %v %v, want nil user", again, err)
	require.NoError(t, err, "duplicate: %v %v, want nil user", again, err)
}

func TestListAllUserEmailsAndGhostUpdate(t *testing.T) {
	s, _ := seedAdminUsers(t)
	ctx := context.Background()
	emails, err := s.ListAllUserEmails(ctx)
	require.NoError(t, err)
	require.Len(t, emails, 5, "emails = %v, want all five seeded accounts", emails)
	for _, want := range []string{"admin@example.com", "anna@example.com", "zed@example.com"} {
		found := false
		for _, email := range emails {
			found = found || email == want
		}
		assert.True(t, found, "emails %v missing %s", emails, want)
	}

	// Updating a missing account reads as nil, not an error.
	updated, owned, err := s.UpdateStatus(ctx, "ghost", users.StatusApproved, nil, time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err, "ghost update = %+v %+v %v, want nil result", updated, owned, err)
	assert.Nil(t, updated, "ghost update = %+v %+v %v, want nil result", updated, owned, err)
	assert.Nil(t, owned, "ghost update = %+v %+v %v, want nil result", updated, owned, err)
}

func TestListAdminUsersEmailNaturalOrder(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err)
	}
	user := `INSERT INTO "User" (id, email, name, role, status, "createdAt", "updatedAt")
		VALUES ($1, $2, $3, 'TENANT', 'APPROVED', now(), now())`
	exec(user, "u10", "user10@example.com", "Ten")
	exec(user, "u2", "user2@example.com", "Two")
	exec(user, "u1", "user1@example.com", "One")

	s := store.NewUsers(db)
	emailKey := admin.UserSortEmail
	query := admin.UsersQuery{
		Role:  users.RoleTenant,
		Page:  1,
		Limit: 50,
		Sort:  &emailKey,
		Order: sorting.Asc,
	}
	list, _, err := s.ListAdminUsers(ctx, query)
	require.NoError(t, err, "email sort asc: %v err=%v", idsOf(list), err)
	assert.Equal(t, []string{"u1", "u2", "u10"}, idsOf(list), "email sort asc: %v, want the numbers in the addresses in their natural order", idsOf(list))

	query.Order = sorting.Desc
	list, _, err = s.ListAdminUsers(ctx, query)
	require.NoError(t, err, "email sort desc: %v err=%v", idsOf(list), err)
	assert.Equal(t, []string{"u10", "u2", "u1"}, idsOf(list), "email sort desc: %v, want the natural order reversed", idsOf(list))
}
