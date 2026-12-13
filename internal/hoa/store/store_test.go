package store_test

import (
	"context"
	"testing"

	hoastore "github.com/nasus20202/atu-ekartoteka/internal/hoa/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

func TestListHoas(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	s := hoastore.NewHoas(db)
	exec(`DELETE FROM "Apartment" WHERE "externalApartmentId" LIKE 'hoa-test-%'`)
	exec(`DELETE FROM "HomeownersAssociation" WHERE "externalId" LIKE 'hoa-test-%'`)
	t.Cleanup(func() {
		exec(`DELETE FROM "Apartment" WHERE "externalApartmentId" LIKE 'hoa-test-%'`)
		exec(`DELETE FROM "HomeownersAssociation" WHERE "externalId" LIKE 'hoa-test-%'`)
	})
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES
		('hoa-test-1', 'EXT-B', 'Beta Wspólnota', now()),
		('hoa-test-2', 'ext-a', 'Alfa Wspólnota', now())`)
	exec(`INSERT INTO "Apartment" (id, number, "homeownersAssociationId", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ('hoa-test-apt-1', '1', 'hoa-test-1', 'hoa-test-apt', 'hoa-test-own', now())`)

	all, err := s.List(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	var betaCount int
	var names []string
	for _, item := range all {
		if item.ExternalID == "EXT-B" {
			betaCount = item.ApartmentCount
		}
		if item.ExternalID == "ext-a" || item.ExternalID == "EXT-B" {
			names = append(names, item.Name)
		}
	}
	if len(names) != 2 || names[0] != "Alfa Wspólnota" || names[1] != "Beta Wspólnota" {
		t.Errorf("all = %v, want both ordered by name", names)
	}
	if betaCount != 1 {
		t.Errorf("active apartment count = %d, want 1", betaCount)
	}

	matching, err := s.List(ctx, "ext-a")
	if err != nil {
		t.Fatal(err)
	}
	if len(matching) != 1 || matching[0].ID != "hoa-test-2" {
		t.Errorf("search by external id = %v, want only hoa-test-2", matching)
	}
}
