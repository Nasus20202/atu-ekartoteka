package store_test

import (
	"context"
	"testing"

	hoastore "github.com/nasus20202/atu-ekartoteka/internal/hoa/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func TestNoticesAndRename(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`DELETE FROM "HomeownersAssociation" WHERE id LIKE 'hoa-notice-%'`)
	t.Cleanup(func() {
		exec(`DELETE FROM "HomeownersAssociation" WHERE id LIKE 'hoa-notice-%'`)
	})
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, header, footer, "updatedAt") VALUES
		('hoa-notice-2', 'ext-2', 'Beta', NULL, 'Foot B', now()),
		('hoa-notice-1', 'ext-1', 'Alfa', 'Head A', 'Foot A', now())`)

	s := hoastore.NewHoas(db)
	notices, err := s.Notices(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var alfa, beta int
	for i, notice := range notices {
		switch notice.ID {
		case "hoa-notice-1":
			alfa = i
			if notice.Header == nil || *notice.Header != "Head A" {
				t.Errorf("alfa header = %+v", notice)
			}
		case "hoa-notice-2":
			beta = i
		}
	}
	if alfa == 0 && beta == 0 || alfa > beta {
		t.Errorf("notices out of name order: %+v", notices)
	}

	renamed, err := s.Rename(ctx, "hoa-notice-1", "Alfa Nowa")
	if err != nil || renamed == nil || renamed.Name != "Alfa Nowa" {
		t.Errorf("renamed = %+v err = %v", renamed, err)
	}
	missing, err := s.Rename(ctx, "hoa-notice-gone", "X")
	if err != nil || missing != nil {
		t.Errorf("missing = %+v err = %v, want nil, nil", missing, err)
	}
}
