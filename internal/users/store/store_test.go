package store_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
	"github.com/nasus20202/atu-ekartoteka/internal/users/store"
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
	if err != nil || created == nil {
		t.Fatalf("create: %v %v", created, err)
	}
	if created.AuthMethod == nil || *created.AuthMethod != users.AuthCredentials || created.EmailVerified {
		t.Errorf("created = %+v", created)
	}
	if !created.CreatedAt.Equal(now) {
		t.Errorf("createdAt = %v", created.CreatedAt)
	}
	byEmail, _ := s.FindByEmail(ctx, "a@example.com")
	byID, _ := s.FindByID(ctx, created.ID)
	if byEmail == nil || byID == nil || byEmail.ID != created.ID || byID.Email != "a@example.com" {
		t.Errorf("lookups: %+v %+v", byEmail, byID)
	}
	if missing, err := s.FindByID(ctx, "nope"); missing != nil || err != nil {
		t.Errorf("missing: %+v %v", missing, err)
	}

	// The same address again is a lost race, not an error.
	if again, err := s.Create(ctx, tenant("a@example.com")); again != nil || err != nil {
		t.Errorf("duplicate: %+v %v", again, err)
	}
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
			if err != nil {
				t.Errorf("attempt %d: %v", i, err)
			}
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
	if created != 1 {
		t.Errorf("%d admins created, want 1", created)
	}
}

func TestSessionFieldsAndProfile(t *testing.T) {
	s := store.NewUsers(dbtest.New(t).DB)
	ctx := context.Background()
	account := tenant("p@example.com")
	account.MustChangePassword = true
	user, _ := s.Create(ctx, account)

	fields, err := s.FindSessionFields(ctx, user.ID)
	if err != nil || fields == nil || !fields.MustChangePassword || fields.Role != users.RoleTenant {
		t.Fatalf("fields = %+v %v", fields, err)
	}
	if gone, err := s.FindSessionFields(ctx, "nope"); gone != nil || err != nil {
		t.Errorf("deleted account: %+v %v", gone, err)
	}

	name := "Anna"
	later := now.Add(time.Hour)
	updated, _ := s.UpdateProfile(ctx, user.ID, store.ProfileChange{SetName: true, Name: &name, Now: later})
	if updated.Name == nil || *updated.Name != "Anna" || !updated.MustChangePassword || *updated.Password != "hash" {
		t.Errorf("name only: %+v", updated)
	}
	hash := "new"
	updated, _ = s.UpdateProfile(ctx, user.ID, store.ProfileChange{PasswordHash: &hash, Now: later})
	if *updated.Password != "new" || updated.MustChangePassword || *updated.Name != "Anna" || !updated.UpdatedAt.Equal(later) {
		t.Errorf("password: %+v", updated)
	}
	updated, _ = s.UpdateProfile(ctx, user.ID, store.ProfileChange{SetName: true, Now: later})
	if updated.Name != nil {
		t.Errorf("cleared name: %v", *updated.Name)
	}
}

func TestDefaultApartmentAndAdmins(t *testing.T) {
	db := dbtest.New(t).DB
	s := store.NewUsers(db)
	ctx := context.Background()
	user, _ := s.Create(ctx, tenant("t@example.com"))
	admin := tenant("admin@example.com")
	admin.Role = users.RoleAdmin
	_, _ = s.Create(ctx, admin)

	if _, found, err := s.DefaultApartmentID(ctx, user.ID); found || err != nil {
		t.Fatalf("no apartments: %v %v", found, err)
	}
	exec := func(sql string, args ...any) {
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('h', 'h', 'H', now())`)
	insert := `INSERT INTO "Apartment" (id, address, number, "homeownersAssociationId", "userId", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ($1, $2, $3, 'h', $4, $1, $1, now())`
	exec(insert, "a3", "Lipowa", "10", user.ID)
	exec(insert, "a2", "Lipowa", "2", user.ID)
	exec(insert, "a1", "Lipowa", "2", nil)
	if id, found, _ := s.DefaultApartmentID(ctx, user.ID); !found || id != "a2" {
		t.Errorf("default = %q %v (numeric collation puts 2 before 10)", id, found)
	}

	admins, err := s.FindAdminEmails(ctx)
	if err != nil || len(admins) != 1 || admins[0].Email != "admin@example.com" {
		t.Errorf("admins = %+v %v", admins, err)
	}
}
