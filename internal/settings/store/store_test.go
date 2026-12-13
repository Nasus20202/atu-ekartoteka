package store_test

import (
	"context"
	"testing"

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
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	s := store.NewSettings(db)
	exec(`DELETE FROM "AppSettings"`)

	if years, err := s.TenantHistoryYearsBack(ctx); err != nil || years != settings.DefaultTenantHistoryYearsBack {
		t.Errorf("missing row: years = %d err = %v, want default", years, err)
	}
	exec(`INSERT INTO "AppSettings" (id, "tenantHistoryYearsBack", "updatedAt") VALUES (1, 5, now())`)
	if years, err := s.TenantHistoryYearsBack(ctx); err != nil || years != 5 {
		t.Errorf("stored: years = %d err = %v, want 5", years, err)
	}
}
