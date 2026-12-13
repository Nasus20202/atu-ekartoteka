package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/store"
)

func TestStoreMethodsFailOnCancelledContext(t *testing.T) {
	db := dbtest.New(t).DB
	s := store.NewSettlements(db)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	now := time.Now()

	checks := map[string]func() error{
		"ListUtilityPeriods": func() error {
			_, err := s.ListUtilityPeriods(ctx, "u", "a", now)
			return err
		},
		"ListAnnualPeriods": func() error {
			_, err := s.ListAnnualPeriods(ctx, "u", "a", now)
			return err
		},
		"FindUtilitySettlement": func() error {
			_, err := s.FindUtilitySettlement(ctx, "u", "a", "id", now)
			return err
		},
		"FindAnnualSettlement": func() error {
			_, err := s.FindAnnualSettlement(ctx, "u", "a", "id", now)
			return err
		},
		"ListMeterReadings": func() error {
			_, err := s.ListMeterReadings(ctx, "u", "a", now, settlements.ReadingsQuery{})
			return err
		},
		"ListMeterOptions": func() error {
			_, err := s.ListMeterOptions(ctx, "u", "a", now)
			return err
		},
		"ListAdminUtilityPeriods": func() error {
			_, err := s.ListAdminUtilityPeriods(ctx, "a")
			return err
		},
		"ListAdminAnnualPeriods": func() error {
			_, err := s.ListAdminAnnualPeriods(ctx, "a")
			return err
		},
		"FindAdminUtilitySettlement": func() error {
			_, err := s.FindAdminUtilitySettlement(ctx, "a", "id")
			return err
		},
		"FindAdminAnnualSettlement": func() error {
			_, err := s.FindAdminAnnualSettlement(ctx, "a", "id")
			return err
		},
		"ListAdminMeterReadings": func() error {
			_, err := s.ListAdminMeterReadings(ctx, "a", settlements.ReadingsQuery{})
			return err
		},
		"ListAdminMeterOptions": func() error {
			_, err := s.ListAdminMeterOptions(ctx, "a")
			return err
		},
		"CandidatesByExternalID": func() error {
			_, err := s.CandidatesByExternalID(ctx, "EXT")
			return err
		},
		"CandidatesByAddress": func() error {
			_, err := s.CandidatesByAddress(ctx, settlements.ApartmentAddress{})
			return err
		},
		"ApartmentCharges": func() error {
			_, err := s.ApartmentCharges(ctx, "a", []string{"202501"})
			return err
		},
		"CommunityCharges": func() error {
			_, err := s.CommunityCharges(ctx, "h", 2025)
			return err
		},
		"OverlappingPeriods": func() error {
			_, err := s.OverlappingPeriods(ctx, settlements.DocumentUtility, settlements.ApartmentCandidate{},
				settlements.StoredPeriod{}, nil)
			return err
		},
		"StoredUtilityContent": func() error {
			_, err := s.StoredUtilityContent(ctx, "a", settlements.StoredPeriod{})
			return err
		},
		"StoredAnnualContent": func() error {
			_, err := s.StoredAnnualContent(ctx, "a", settlements.StoredPeriod{})
			return err
		},
		"CountReplaced": func() error {
			_, err := s.CountReplaced(ctx, []settlements.ReplacedPeriods{{Type: settlements.DocumentUtility}})
			return err
		},
		"MeterHistory": func() error {
			_, err := s.MeterHistory(ctx,
				[]settlements.MeterRow{{Device: "d", StartDate: "2025-01-01", EndDate: "2025-01-31"}},
				settlements.ApartmentCandidate{ExternalApartmentID: "a"},
				settlements.StoredPeriod{PeriodFrom: "2025-01-01", PeriodTo: "2025-12-31"}, nil)
			return err
		},
		"SaveFile": func() error {
			return s.SaveFile(ctx, store.FileRecords{}, now)
		},
		"ReplaceAll": func() error {
			_, _, err := s.ReplaceAll(ctx, nil, nil, now)
			return err
		},
	}
	for name, check := range checks {
		err := check()
		require.Error(t, err, "%s with cancelled context: want error", name)
	}
}
