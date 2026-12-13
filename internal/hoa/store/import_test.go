package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	hoastore "github.com/nasus20202/atu-ekartoteka/internal/hoa/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func TestImportHoaQueries(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err)
	}
	cleanup := func() {
		exec(`DELETE FROM "HomeownersAssociation" WHERE "externalId" LIKE 'import-hoa-%'`)
	}
	cleanup()
	t.Cleanup(cleanup)

	s := hoastore.NewHoas(db)
	aptDate := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	created, err := s.UpsertImportHoa(ctx, db.Writer(), "import-hoa-1", &aptDate, nil, nil)
	require.NoError(t, err)
	assert.Equal(t, "import-hoa-1", created.Name, "created = %+v, want name from external id and the apartments date", created)
	assert.NotNil(t, created.ApartmentsDataDate, "created = %+v, want name from external id and the apartments date", created)
	assert.True(t, created.ApartmentsDataDate.Equal(aptDate), "created = %+v, want name from external id and the apartments date", created)

	chargesDate := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)
	updated, err := s.UpsertImportHoa(ctx, db.Writer(), "import-hoa-1", nil, &chargesDate, nil)
	require.NoError(t, err)
	assert.Equal(t, created.ID, updated.ID, "upsert created a second row: %q != %q", updated.ID, created.ID)
	assert.NotNil(t, updated.ApartmentsDataDate, "apartments date = %v, want kept when nil is passed", updated.ApartmentsDataDate)
	assert.True(t, updated.ApartmentsDataDate.Equal(aptDate), "apartments date = %v, want kept when nil is passed", updated.ApartmentsDataDate)
	assert.NotNil(t, updated.ChargesDataDate, "charges date = %v, want %v", updated.ChargesDataDate, chargesDate)
	assert.True(t, updated.ChargesDataDate.Equal(chargesDate), "charges date = %v, want %v", updated.ChargesDataDate, chargesDate)

	header, footer := "Naglowek", "Stopka"
	err = s.SetImportHeaderFooter(ctx, db.Writer(), created.ID, &header, &footer)
	require.NoError(t, err)
	all, err := s.ListAllHoas(ctx)
	require.NoError(t, err)
	found := false
	for _, row := range all {
		if row.ExternalID == "import-hoa-1" {
			found = true
			assert.NotNil(t, row.Header, "header/footer = %v/%v, want Naglowek/Stopka", row.Header, row.Footer)
			assert.Equal(t, "Naglowek", *row.Header, "header/footer = %v/%v, want Naglowek/Stopka", row.Header, row.Footer)
			assert.NotNil(t, row.Footer, "header/footer = %v/%v, want Naglowek/Stopka", row.Header, row.Footer)
			assert.Equal(t, "Stopka", *row.Footer, "header/footer = %v/%v, want Naglowek/Stopka", row.Header, row.Footer)
		}
	}
	assert.True(t, found, "ListAllHoas does not contain import-hoa-1: %+v", all)
}
