package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/settings"
	"github.com/nasus20202/atu-ekartoteka/internal/settings/store"
)

func intPtr(value int) *int { return &value }

func strPtr(value string) *string { return &value }

func TestAllUpdateAndPrivacy(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	if _, err := db.Writer().Exec(ctx, `DELETE FROM "AppSettings"`); err != nil {
		t.Fatal(err)
	}
	s := store.NewSettings(db)
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)

	all, err := s.All(ctx)
	if err != nil || all.TenantHistoryYearsBack != settings.DefaultTenantHistoryYearsBack || all.PrivacyPolicy != nil {
		t.Fatalf("defaults: %+v err=%v", all, err)
	}
	if policy, err := s.PrivacyPolicy(ctx); err != nil || policy != nil {
		t.Fatalf("privacy default: %v err=%v, want nil", policy, err)
	}

	if _, err := s.Update(ctx, settings.Values{TenantHistoryYearsBack: intPtr(5)}, now); err != nil {
		t.Fatal(err)
	}
	all, _ = s.All(ctx)
	if all.TenantHistoryYearsBack != 5 || all.PrivacyPolicy != nil {
		t.Fatalf("after years: %+v, want 5 and no policy", all)
	}

	if _, err := s.Update(ctx, settings.Values{HasPrivacyPolicy: true, PrivacyPolicy: strPtr("Tekst")}, now); err != nil {
		t.Fatal(err)
	}
	all, _ = s.All(ctx)
	if all.TenantHistoryYearsBack != 5 || all.PrivacyPolicy == nil || *all.PrivacyPolicy != "Tekst" {
		t.Fatalf("after policy: %+v, want years kept and policy stored", all)
	}
	if policy, _ := s.PrivacyPolicy(ctx); policy == nil || *policy != "Tekst" {
		t.Fatalf("privacy column: %v", policy)
	}
	// The history window still reads its own column only.
	if years, err := s.TenantHistoryYearsBack(ctx); err != nil || years != 5 {
		t.Errorf("years back = %d err=%v, want 5", years, err)
	}

	// Clearing the policy unpublishes it; the years stay.
	if _, err := s.Update(ctx, settings.Values{HasPrivacyPolicy: true}, now); err != nil {
		t.Fatal(err)
	}
	all, _ = s.All(ctx)
	if all.TenantHistoryYearsBack != 5 || all.PrivacyPolicy != nil {
		t.Fatalf("after unpublish: %+v", all)
	}

	// Writing the same values again is a no-op success.
	values, err := s.Update(ctx, settings.Values{TenantHistoryYearsBack: intPtr(5)}, now)
	if err != nil || values.TenantHistoryYearsBack == nil || *values.TenantHistoryYearsBack != 5 {
		t.Errorf("no-op update: %+v err=%v", values, err)
	}
}
