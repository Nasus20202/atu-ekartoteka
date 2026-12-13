package store_test

import (
	"context"
	"testing"
	"time"

	hoastore "github.com/nasus20202/atu-ekartoteka/internal/hoa/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func TestImportHoaQueries(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	cleanup := func() {
		exec(`DELETE FROM "HomeownersAssociation" WHERE "externalId" LIKE 'import-hoa-%'`)
	}
	cleanup()
	t.Cleanup(cleanup)

	s := hoastore.NewHoas(db)
	aptDate := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	created, err := s.UpsertImportHoa(ctx, db.Writer(), "import-hoa-1", &aptDate, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if created.Name != "import-hoa-1" || created.ApartmentsDataDate == nil || !created.ApartmentsDataDate.Equal(aptDate) {
		t.Errorf("created = %+v, want name from external id and the apartments date", created)
	}

	chargesDate := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)
	updated, err := s.UpsertImportHoa(ctx, db.Writer(), "import-hoa-1", nil, &chargesDate, nil)
	if err != nil {
		t.Fatal(err)
	}
	if updated.ID != created.ID {
		t.Errorf("upsert created a second row: %q != %q", updated.ID, created.ID)
	}
	if updated.ApartmentsDataDate == nil || !updated.ApartmentsDataDate.Equal(aptDate) {
		t.Errorf("apartments date = %v, want kept when nil is passed", updated.ApartmentsDataDate)
	}
	if updated.ChargesDataDate == nil || !updated.ChargesDataDate.Equal(chargesDate) {
		t.Errorf("charges date = %v, want %v", updated.ChargesDataDate, chargesDate)
	}

	header, footer := "Naglowek", "Stopka"
	if err := s.SetImportHeaderFooter(ctx, db.Writer(), created.ID, &header, &footer); err != nil {
		t.Fatal(err)
	}
	all, err := s.ListAllHoas(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, row := range all {
		if row.ExternalID == "import-hoa-1" {
			found = true
			if row.Header == nil || *row.Header != "Naglowek" || row.Footer == nil || *row.Footer != "Stopka" {
				t.Errorf("header/footer = %v/%v, want Naglowek/Stopka", row.Header, row.Footer)
			}
		}
	}
	if !found {
		t.Errorf("ListAllHoas does not contain import-hoa-1: %+v", all)
	}
}
