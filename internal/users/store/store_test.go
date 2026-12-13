package store_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
	"github.com/nasus20202/atu-ekartoteka/internal/users/store"

	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

var now = time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)

func tenant(email string) store.NewAccount {
	hash := "hash"
	return store.NewAccount{
		Email: email, PasswordHash: &hash, Role: users.RoleTenant, Status: users.StatusPending,
		AuthMethod: users.AuthCredentials, Now: now,
	}
}

func TestCreateAndFind(t *testing.T) {
	s := store.NewUsers(dbtest.New(t).DB)
	ctx := context.Background()

	created, err := s.Create(ctx, tenant("a@example.com"))
	require.NoError(t, err, "create: %v %v", created, err)
	require.NotNil(t, created, "create: %v %v", created, err)
	assert.NotNil(t, created.AuthMethod, "created = %+v", created)
	assert.Equal(t, users.AuthCredentials, *created.AuthMethod, "created = %+v", created)
	assert.False(t, created.EmailVerified, "created = %+v", created)
	assert.True(t, created.CreatedAt.Equal(now), "createdAt = %v", created.CreatedAt)
	byEmail, _ := s.FindByEmail(ctx, "a@example.com")
	byID, _ := s.FindByID(ctx, created.ID)
	assert.NotNil(t, byEmail, "lookups: %+v %+v", byEmail, byID)
	assert.NotNil(t, byID, "lookups: %+v %+v", byEmail, byID)
	assert.Equal(t, created.ID, byEmail.ID, "lookups: %+v %+v", byEmail, byID)
	assert.Equal(t, "a@example.com", byID.Email, "lookups: %+v %+v", byEmail, byID)
	missing, err := s.FindByID(ctx, "nope")
	assert.Nil(t, missing, "missing: %+v %v", missing, err)
	assert.NoError(t, err, "missing: %+v %v", missing, err)

	// The same address again is a lost race, not an error.
	again, err := s.Create(ctx, tenant("a@example.com"))
	assert.Nil(t, again, "duplicate: %+v %v", again, err)
	assert.NoError(t, err, "duplicate: %+v %v", again, err)
}

func TestCreateFirstAdminOnlyOnce(t *testing.T) {
	s := store.NewUsers(dbtest.New(t).DB)
	ctx := context.Background()

	const attempts = 6
	var wg sync.WaitGroup
	results := make(chan *users.User, attempts)
	for i := range attempts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			account := tenant(string(rune('a'+i)) + "@example.com")
			account.Role, account.Status, account.EmailVerified = users.RoleAdmin, users.StatusApproved, true
			user, err := s.CreateFirstAdmin(ctx, account)
			assert.NoError(t, err, "attempt %d: %v", i, err)
			results <- user
		}()
	}
	wg.Wait()
	close(results)
	created := 0
	for user := range results {
		if user != nil {
			created++
		}
	}
	assert.Equal(t, 1, created, "%d admins created, want 1", created)
}

func TestSessionFieldsAndProfile(t *testing.T) {
	s := store.NewUsers(dbtest.New(t).DB)
	ctx := context.Background()
	account := tenant("p@example.com")
	account.MustChangePassword = true
	user, _ := s.Create(ctx, account)

	fields, err := s.FindSessionFields(ctx, user.ID)
	require.NoError(t, err, "fields = %+v %v", fields, err)
	require.NotNil(t, fields, "fields = %+v %v", fields, err)
	require.True(t, fields.MustChangePassword, "fields = %+v %v", fields, err)
	require.Equal(t, users.RoleTenant, fields.Role, "fields = %+v %v", fields, err)
	gone, err := s.FindSessionFields(ctx, "nope")
	assert.Nil(t, gone, "deleted account: %+v %v", gone, err)
	assert.NoError(t, err, "deleted account: %+v %v", gone, err)

	name := "Anna"
	later := now.Add(time.Hour)
	updated, _ := s.UpdateProfile(ctx, user.ID, store.ProfileChange{SetName: true, Name: &name, Now: later})
	assert.NotNil(t, updated.Name, "name only: %+v", updated)
	assert.Equal(t, "Anna", *updated.Name, "name only: %+v", updated)
	assert.True(t, updated.MustChangePassword, "name only: %+v", updated)
	assert.Equal(t, "hash", *updated.Password, "name only: %+v", updated)
	hash := "new"
	updated, _ = s.UpdateProfile(ctx, user.ID, store.ProfileChange{PasswordHash: &hash, Now: later})
	assert.Equal(t, "new", *updated.Password, "password: %+v", updated)
	assert.False(t, updated.MustChangePassword, "password: %+v", updated)
	assert.Equal(t, "Anna", *updated.Name, "password: %+v", updated)
	assert.True(t, updated.UpdatedAt.Equal(later), "password: %+v", updated)
	updated, _ = s.UpdateProfile(ctx, user.ID, store.ProfileChange{SetName: true, Now: later})
	assert.Nil(t, updated.Name, "cleared name: %v", updated.Name)
}

func TestDefaultApartmentAndAdmins(t *testing.T) {
	db := dbtest.New(t).DB
	s := store.NewUsers(db)
	ctx := context.Background()
	user, _ := s.Create(ctx, tenant("t@example.com"))
	admin := tenant("admin@example.com")
	admin.Role = users.RoleAdmin
	_, _ = s.Create(ctx, admin)

	_, found, err := s.DefaultApartmentID(ctx, user.ID)
	require.False(t, found, "no apartments: %v %v", found, err)
	require.NoError(t, err, "no apartments: %v %v", found, err)
	exec := func(sql string, args ...any) {
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err)
	}
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('h', 'h', 'H', now())`)
	insert := `INSERT INTO "Apartment" (id, address, number, "homeownersAssociationId", "userId", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ($1, $2, $3, 'h', $4, $1, $1, now())`
	exec(insert, "a3", "Lipowa", "10", user.ID)
	exec(insert, "a2", "Lipowa", "2", user.ID)
	exec(insert, "a1", "Lipowa", "2", nil)
	id, found, _ := s.DefaultApartmentID(ctx, user.ID)
	assert.True(t, found, "default = %q %v (numeric collation puts 2 before 10)", id, found)
	assert.Equal(t, "a2", id, "default = %q %v (numeric collation puts 2 before 10)", id, found)

	admins, err := s.FindAdminEmails(ctx)
	assert.NoError(t, err, "admins = %+v %v", admins, err)
	assert.Equal(t, 1, len(admins), "admins = %+v %v", admins, err)
	assert.Equal(t, "admin@example.com", admins[0].Email, "admins = %+v %v", admins, err)
}
