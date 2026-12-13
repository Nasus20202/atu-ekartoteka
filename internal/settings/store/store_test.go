package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/settings"
	"github.com/nasus20202/atu-ekartoteka/internal/settings/store"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

func TestTenantHistoryYearsBack(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err)
	}
	s := store.NewSettings(db)
	exec(`DELETE FROM "AppSettings"`)

	years, err := s.TenantHistoryYearsBack(ctx)
	require.NoError(t, err, "missing row: years = %d err = %v, want default", years, err)
	assert.Equal(t, settings.DefaultTenantHistoryYearsBack, years, "missing row: years = %d err = %v, want default", years, err)
	exec(`INSERT INTO "AppSettings" (id, "tenantHistoryYearsBack", "updatedAt") VALUES (1, 5, now())`)
	years, err = s.TenantHistoryYearsBack(ctx)
	require.NoError(t, err, "stored: years = %d err = %v, want 5", years, err)
	assert.Equal(t, 5, years, "stored: years = %d err = %v, want 5", years, err)
}
