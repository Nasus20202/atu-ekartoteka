package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	hoastore "github.com/nasus20202/atu-ekartoteka/internal/hoa/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"

	"github.com/stretchr/testify/assert"
)

func TestNoticesAndRename(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err)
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
	require.NoError(t, err)
	var alfa, beta int
	for i, notice := range notices {
		switch notice.ID {
		case "hoa-notice-1":
			alfa = i
			assert.NotNil(t, notice.Header, "alfa header = %+v", notice)
			assert.Equal(t, "Head A", *notice.Header, "alfa header = %+v", notice)
		case "hoa-notice-2":
			beta = i
		}
	}
	assert.False(t, (alfa == 0 && beta == 0) || alfa > beta, "notices out of name order: %+v", notices)

	renamed, err := s.Rename(ctx, "hoa-notice-1", "Alfa Nowa")
	require.NoError(t, err, "renamed = %+v err = %v", renamed, err)
	assert.NotNil(t, renamed, "renamed = %+v err = %v", renamed, err)
	assert.Equal(t, "Alfa Nowa", renamed.Name, "renamed = %+v err = %v", renamed, err)
	missing, err := s.Rename(ctx, "hoa-notice-gone", "X")
	require.NoError(t, err, "missing = %+v err = %v, want nil, nil", missing, err)
	assert.Nil(t, missing, "missing = %+v err = %v, want nil, nil", missing, err)
}
