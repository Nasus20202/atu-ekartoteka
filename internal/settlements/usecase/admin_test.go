package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	settlementsstore "github.com/nasus20202/atu-ekartoteka/internal/settlements/store"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"

	"github.com/stretchr/testify/assert"
)

type fakeAdminStore struct {
	utilityPeriods []settlements.PeriodDTO
	annualPeriods  []settlements.PeriodDTO
	utility        *settlementsstore.UtilitySettlement
	annual         *settlementsstore.AnnualSettlement
	readings       []settlementsstore.MeterReading
	meters         []settlements.MeterOptionDTO
	err            error
	failAt         string
}

func (f *fakeAdminStore) fail(stage string) error {
	if f.err != nil && f.failAt == stage {
		return f.err
	}
	return nil
}

func (f *fakeAdminStore) ListAdminUtilityPeriods(context.Context, string) ([]settlements.PeriodDTO, error) {
	return f.utilityPeriods, f.fail("utilityPeriods")
}

func (f *fakeAdminStore) ListAdminAnnualPeriods(context.Context, string) ([]settlements.PeriodDTO, error) {
	return f.annualPeriods, f.fail("annualPeriods")
}

func (f *fakeAdminStore) FindAdminUtilitySettlement(context.Context, string, string) (*settlementsstore.UtilitySettlement, error) {
	return f.utility, f.fail("utility")
}

func (f *fakeAdminStore) FindAdminAnnualSettlement(context.Context, string, string) (*settlementsstore.AnnualSettlement, error) {
	return f.annual, f.fail("annual")
}

func (f *fakeAdminStore) ListAdminMeterReadings(context.Context, string, settlements.ReadingsQuery) ([]settlementsstore.MeterReading, error) {
	return f.readings, f.fail("readings")
}

func (f *fakeAdminStore) ListAdminMeterOptions(context.Context, string) ([]settlements.MeterOptionDTO, error) {
	return f.meters, f.fail("meters")
}

func adminService(store *fakeAdminStore) *Service {
	return &Service{AdminSettlementsStore: store}
}

func TestAdminApartmentSettlementsHappyPath(t *testing.T) {
	t.Parallel()
	period := settlements.PeriodDTO{ID: "us-1", PeriodFrom: "2025-01-01", PeriodTo: "2025-01-31"}
	store := &fakeAdminStore{
		utilityPeriods: []settlements.PeriodDTO{period},
		annualPeriods:  []settlements.PeriodDTO{{ID: "ac-1", PeriodFrom: "2025-01-01", PeriodTo: "2025-12-31"}},
		utility: &settlementsstore.UtilitySettlement{
			Settlement: settlements.StoredSettlement{
				ID: "us-1", PrintedOwner: "Kowalska Anna", TotalAmount: dec("49.96"),
				PeriodFrom: now, PeriodTo: now, IssuedOn: now, SourceFileName: "p.pdf",
			},
		},
		annual: &settlementsstore.AnnualSettlement{
			Settlement: settlements.StoredSettlement{ID: "ac-1", TotalAmount: dec("-32")},
		},
		readings: []settlementsstore.MeterReading{{
			Reading: settlements.StoredMeterReading{ID: "r1", Device: "CW licznik", Unit: "m3"},
			Codes:   []string{"CW"},
		}},
		meters: nil,
	}

	result := adminService(store).AdminApartmentSettlements(context.Background(), "apt-1", settlements.Selection{})
	require.True(t, result.OK, "result = %+v", result)
	assert.NotNil(t, result.Data.Utility, "utility = %+v", result.Data.Utility)
	assert.Equal(t, "us-1", result.Data.Utility.ID, "utility = %+v", result.Data.Utility)
	assert.NotNil(t, result.Data.Annual, "annual = %+v", result.Data.Annual)
	assert.Equal(t, "ac-1", result.Data.Annual.ID, "annual = %+v", result.Data.Annual)
	assert.Equal(t, 1, len(result.Data.Readings), "readings/meters = %+v", result.Data)
	assert.NotNil(t, result.Data.ReadingMeters, "readings/meters = %+v", result.Data)
}

func TestAdminApartmentSettlementsNotFoundAndErrors(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	boom := errors.New("boom")

	missingUtility := &fakeAdminStore{
		utilityPeriods: []settlements.PeriodDTO{{ID: "us-1"}},
	}
	result := adminService(missingUtility).AdminApartmentSettlements(ctx, "apt-1", settlements.Selection{})
	assert.False(t, result.OK, "missing utility = %+v", result)
	assert.Equal(t, sharedusecase.CodeNotFound, result.Code, "missing utility = %+v", result)

	missingAnnual := &fakeAdminStore{
		annualPeriods: []settlements.PeriodDTO{{ID: "ac-1"}},
	}
	result = adminService(missingAnnual).AdminApartmentSettlements(ctx, "apt-1", settlements.Selection{})
	assert.False(t, result.OK, "missing annual = %+v", result)
	assert.Equal(t, sharedusecase.CodeNotFound, result.Code, "missing annual = %+v", result)

	for _, stage := range []string{"utilityPeriods", "annualPeriods", "readings", "meters", "utility", "annual"} {
		store := &fakeAdminStore{
			utilityPeriods: []settlements.PeriodDTO{{ID: "us-1"}},
			annualPeriods:  []settlements.PeriodDTO{{ID: "ac-1"}},
			utility: &settlementsstore.UtilitySettlement{
				Settlement: settlements.StoredSettlement{ID: "us-1"},
			},
			annual: &settlementsstore.AnnualSettlement{
				Settlement: settlements.StoredSettlement{ID: "ac-1"},
			},
			err:    boom,
			failAt: stage,
		}
		result := adminService(store).AdminApartmentSettlements(ctx, "apt-1", settlements.Selection{})
		assert.False(t, result.OK, "stage %s = %+v, want failed", stage, result)
		assert.Equal(t, sharedusecase.CodeFailed, result.Code, "stage %s = %+v, want failed", stage, result)
	}
}
