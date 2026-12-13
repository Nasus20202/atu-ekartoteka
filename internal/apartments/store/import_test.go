package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	apartmentsstore "github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func strp(value string) *string { return &value }

func TestImportApartmentQueries(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err)
	}
	cleanup := func() {
		exec(`DELETE FROM "Apartment" WHERE "externalApartmentId" LIKE 'import-apt-%'`)
		exec(`DELETE FROM "HomeownersAssociation" WHERE "externalId" = 'import-hoa-apt'`)
	}
	cleanup()
	t.Cleanup(cleanup)
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('import-hoa-apt-id', 'import-hoa-apt', 'HOA', now())`)
	exec(`INSERT INTO "User" (id, email, "updatedAt") VALUES ('import-user', 'import-user@example.com', now())
		ON CONFLICT (id) DO NOTHING`)
	t.Cleanup(func() { exec(`DELETE FROM "User" WHERE id = 'import-user'`) })

	s := apartmentsstore.NewApartments(db)
	row := apartments.Apartment{
		ExternalOwnerID: "W1", ExternalApartmentID: "import-apt-1", Owner: strp("Jan"),
		Number: "1", IsActive: true, HomeownersAssociationID: "import-hoa-apt-id",
	}
	err := s.CreateImportApartments(ctx, db.Writer(), []apartments.Apartment{row})
	require.NoError(t, err)
	// A duplicate insert is skipped (ON CONFLICT DO NOTHING), not an error.
	err = s.CreateImportApartments(ctx, db.Writer(), []apartments.Apartment{row})
	require.NoError(t, err)
	list, err := s.ListImportApartments(ctx, db.Writer(), "import-hoa-apt-id")
	require.NoError(t, err, "list = %+v err = %v, want one apartment", list, err)
	require.Equal(t, 1, len(list), "list = %+v err = %v, want one apartment", list, err)

	// The user assignment survives an import update.
	exec(`UPDATE "Apartment" SET "userId" = 'import-user' WHERE id = $1`, list[0].ID)
	updated := list[0]
	updated.Owner = strp("Jan Kowalski")
	err = s.UpdateImportApartment(ctx, db.Writer(), updated)
	require.NoError(t, err)
	list, err = s.ListImportApartments(ctx, db.Writer(), "import-hoa-apt-id")
	require.NoError(t, err, "list after update = %+v err = %v", list, err)
	require.Equal(t, 1, len(list), "list after update = %+v err = %v", list, err)
	assert.NotNil(t, list[0].Owner, "owner = %v, want Jan Kowalski", list[0].Owner)
	assert.Equal(t, "Jan Kowalski", *list[0].Owner, "owner = %v, want Jan Kowalski", list[0].Owner)
	assert.NotNil(t, list[0].UserID, "userId = %v, want preserved import-user", list[0].UserID)
	assert.Equal(t, "import-user", *list[0].UserID, "userId = %v, want preserved import-user", list[0].UserID)

	count, err := s.DeactivateImportApartments(ctx, db.Writer(), []string{list[0].ID})
	require.NoError(t, err, "deactivate = %d err = %v, want 1", count, err)
	require.Equal(t, int64(1), count, "deactivate = %d err = %v, want 1", count, err)
	count, err = s.DeactivateImportApartments(ctx, db.Writer(), []string{list[0].ID})
	assert.NoError(t, err, "second deactivate = %d err = %v, want 0", count, err)
	assert.Equal(t, int64(0), count, "second deactivate = %d err = %v, want 0", count, err)
}
