package store_test

import (
	"context"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func TestUnassignedListingsAndMissingNotices(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO "User" (id, email, "updatedAt") VALUES ('u1', 'taken@example.com', now())`)
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('h1', 'h1', 'HOA One', now()), ('h2', 'h2', 'HOA Two', now())`)
	apartment := `INSERT INTO "Apartment" (id, number, email, "homeownersAssociationId", "userId", "isActive", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ($1, $1, $2, $3, $4, true, $1, $1, now())`
	exec(apartment, "free-taken", "taken@example.com", "h1", nil)
	exec(apartment, "free-new", "new@example.com", "h1", nil)
	exec(apartment, "free-h2", "other@example.com", "h2", nil)
	exec(apartment, "assigned", "taken@example.com", "h1", "u1")

	s := store.NewApartments(db)

	// Assignable mode: unassigned apartments whose email has an account.
	rows, err := s.ListUnassignedApartments(ctx, []string{"h1"}, []string{"taken@example.com"}, true)
	if err != nil || len(rows) != 1 || rows[0].ID != "free-taken" {
		t.Fatalf("assignable = %+v err=%v", rows, err)
	}
	// Creatable mode: unassigned apartments whose email has no account.
	rows, err = s.ListUnassignedApartments(ctx, []string{"h1"}, []string{"taken@example.com"}, false)
	if err != nil || len(rows) != 1 || rows[0].ID != "free-new" {
		t.Fatalf("creatable = %+v err=%v", rows, err)
	}
	// Nil slices are treated as empty, not as a SQL error.
	if rows, err := s.ListUnassignedApartments(ctx, nil, nil, true); err != nil || len(rows) != 0 {
		t.Errorf("nil lists = %+v %v", rows, err)
	}

	ids, total, err := s.HoaIDsWithUnassigned(ctx, []string{"taken@example.com"}, true, 1, 0)
	if err != nil || total != 1 || len(ids) != 1 || ids[0] != "h1" {
		t.Errorf("hoa ids assignable = %v total=%d err=%v", ids, total, err)
	}
	ids, total, err = s.HoaIDsWithUnassigned(ctx, nil, false, 1, 1)
	if err != nil || total != 2 || len(ids) != 1 {
		t.Errorf("hoa ids page 2 = %v total=%d err=%v, want the second HOA", ids, total, err)
	}

	keys, err := s.AssignedAddressKeysOf(ctx, []string{"h1"})
	if err != nil || len(keys) != 1 || keys[0].HoaID != "h1" {
		t.Errorf("address keys = %+v err=%v", keys, err)
	}
	if keys, err := s.AssignedAddressKeysOf(ctx, nil); err != nil || len(keys) != 0 {
		t.Errorf("nil hoa keys = %+v %v", keys, err)
	}

	// Missing records read as nil, not errors.
	notice, err := s.FindHoaNotice(ctx, "missing")
	if err != nil || notice != nil {
		t.Errorf("missing notice = %+v %v", notice, err)
	}
	found, err := s.FindAdminApartment(ctx, "missing")
	if err != nil || found != nil {
		t.Errorf("missing apartment = %+v %v", found, err)
	}
}
