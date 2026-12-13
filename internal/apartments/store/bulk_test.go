package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func TestBulkAssignmentQueries(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO "User" (id, email, "updatedAt") VALUES ('u1', 'u1@example.com', now()), ('u2', 'u2@example.com', now())`)
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('h1', 'h1', 'HOA', now())`)
	apartment := `INSERT INTO "Apartment" (id, number, email, owner, "homeownersAssociationId", "userId", "isActive", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ($1, $1, $2, $3, 'h1', $4, true, $1, $1, now())`
	exec(apartment, "a1", "x@example.com", "X", nil)
	exec(apartment, "a2", "y@example.com", "Y", "u1")
	exec(apartment, "a3", nil, "Z", nil)
	exec(apartment, "a5", "w@example.com", "W", nil)

	s := store.NewApartments(db)
	availability, err := s.Availability(ctx, []string{"a1", "a2", "a3", "missing"}, "u2")
	if err != nil || availability.Found != 3 || availability.OccupiedByOthers != 1 {
		t.Errorf("availability = %+v err=%v, want found 3 occupied 1", availability, err)
	}
	own, err := s.Availability(ctx, []string{"a2"}, "u1")
	if err != nil || own.Found != 1 || own.OccupiedByOthers != 0 {
		t.Errorf("own availability = %+v err=%v, want found 1 occupied 0", own, err)
	}

	unassigned, err := s.ListUnassignedByIDs(ctx, []string{"a1", "a2", "a3", "a5"})
	if err != nil || len(unassigned) != 2 || unassigned[0].ID != "a1" || unassigned[1].ID != "a5" {
		t.Fatalf("unassigned = %+v err=%v, want a1 and a5", unassigned, err)
	}
	if unassigned[0].Email == nil || *unassigned[0].Email != "x@example.com" || unassigned[0].Owner == nil || *unassigned[0].Owner != "X" {
		t.Errorf("a1 = %+v", unassigned[0])
	}

	count, err := s.AssignUnassigned(ctx, "u2", []string{"a1", "a2", "a5"}, time.Now())
	if err != nil || count != 2 {
		t.Fatalf("assign count = %d err=%v, want 2 (a2 is taken)", count, err)
	}
	count, err = s.AssignUnassigned(ctx, "u2", []string{"a1", "a5"}, time.Now())
	if err != nil || count != 0 {
		t.Errorf("second assign = %d err=%v, want 0", count, err)
	}
}
