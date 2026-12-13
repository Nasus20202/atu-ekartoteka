package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/settings"
	"github.com/nasus20202/atu-ekartoteka/internal/settings/store"
)

func intPtr(value int) *int { return &value }

func strPtr(value string) *string { return &value }

func TestAllUpdateAndPrivacy(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	_, err := db.Writer().Exec(ctx, `DELETE FROM "AppSettings"`)
	require.NoError(t, err)
	s := store.NewSettings(db)
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)

	all, err := s.All(ctx)
	require.NoError(t, err, "defaults: %+v err=%v", all, err)
	require.Equal(t, settings.DefaultTenantHistoryYearsBack, all.TenantHistoryYearsBack, "defaults: %+v err=%v", all, err)
	require.Nil(t, all.PrivacyPolicy, "defaults: %+v err=%v", all, err)
	policy, err := s.PrivacyPolicy(ctx)
	require.NoError(t, err, "privacy default: %v err=%v, want nil", policy, err)
	require.Nil(t, policy, "privacy default: %v err=%v, want nil", policy, err)

	_, err = s.Update(ctx, settings.Values{TenantHistoryYearsBack: intPtr(5)}, now)
	require.NoError(t, err)
	all, _ = s.All(ctx)
	require.Equal(t, 5, all.TenantHistoryYearsBack, "after years: %+v, want 5 and no policy", all)
	require.Nil(t, all.PrivacyPolicy, "after years: %+v, want 5 and no policy", all)

	_, err = s.Update(ctx, settings.Values{HasPrivacyPolicy: true, PrivacyPolicy: strPtr("Tekst")}, now)
	require.NoError(t, err)
	all, _ = s.All(ctx)
	require.Equal(t, 5, all.TenantHistoryYearsBack, "after policy: %+v, want years kept and policy stored", all)
	require.NotNil(t, all.PrivacyPolicy, "after policy: %+v, want years kept and policy stored", all)
	require.Equal(t, "Tekst", *all.PrivacyPolicy, "after policy: %+v, want years kept and policy stored", all)
	policy, _ = s.PrivacyPolicy(ctx)
	require.NotNil(t, policy, "privacy column: %v", policy)
	require.Equal(t, "Tekst", *policy, "privacy column: %v", policy)
	// The history window still reads its own column only.
	years, err := s.TenantHistoryYearsBack(ctx)
	require.NoError(t, err, "years back = %d err=%v, want 5", years, err)
	assert.Equal(t, 5, years, "years back = %d err=%v, want 5", years, err)

	// Clearing the policy unpublishes it; the years stay.
	_, err = s.Update(ctx, settings.Values{HasPrivacyPolicy: true}, now)
	require.NoError(t, err)
	all, _ = s.All(ctx)
	require.Equal(t, 5, all.TenantHistoryYearsBack, "after unpublish: %+v", all)
	require.Nil(t, all.PrivacyPolicy, "after unpublish: %+v", all)

	// Writing the same values again is a no-op success.
	values, err := s.Update(ctx, settings.Values{TenantHistoryYearsBack: intPtr(5)}, now)
	require.NoError(t, err, "no-op update: %+v err=%v", values, err)
	assert.NotNil(t, values.TenantHistoryYearsBack, "no-op update: %+v err=%v", values, err)
	assert.Equal(t, 5, *values.TenantHistoryYearsBack, "no-op update: %+v err=%v", values, err)
}
