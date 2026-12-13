package usecase

import (
	"context"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	settlementsstore "github.com/nasus20202/atu-ekartoteka/internal/settlements/store"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

// AdminSettlements is the settlement store read without a user scope and
// without a history window.
type AdminSettlements interface {
	ListAdminUtilityPeriods(ctx context.Context, apartmentID string) ([]settlements.PeriodDTO, error)
	ListAdminAnnualPeriods(ctx context.Context, apartmentID string) ([]settlements.PeriodDTO, error)
	FindAdminUtilitySettlement(ctx context.Context, apartmentID, id string) (*settlementsstore.UtilitySettlement, error)
	FindAdminAnnualSettlement(ctx context.Context, apartmentID, id string) (*settlementsstore.AnnualSettlement, error)
	ListAdminMeterReadings(ctx context.Context, apartmentID string, query settlements.ReadingsQuery) ([]settlementsstore.MeterReading, error)
	ListAdminMeterOptions(ctx context.Context, apartmentID string) ([]settlements.MeterOptionDTO, error)
}

// AdminApartmentSettlements returns every settlement of one apartment
// record, for callers that already required admin access. A selected record
// outside the apartment is not found.
func (s *Service) AdminApartmentSettlements(ctx context.Context, apartmentID string, selection settlements.Selection) sharedusecase.Result[settlements.ApartmentSettlementsDTO] {
	data, err := s.loadAdmin(ctx, apartmentID, selection)
	if err != nil {
		return failed[settlements.ApartmentSettlementsDTO](ctx, s, err)
	}
	if data == nil {
		return sharedusecase.NotFound[settlements.ApartmentSettlementsDTO](notFoundMessage)
	}
	return sharedusecase.Ok(*data)
}

func (s *Service) loadAdmin(ctx context.Context, apartmentID string, selection settlements.Selection) (*settlements.ApartmentSettlementsDTO, error) {
	store := s.AdminSettlementsStore
	utilityPeriods, err := store.ListAdminUtilityPeriods(ctx, apartmentID)
	if err != nil {
		return nil, err
	}
	annualPeriods, err := store.ListAdminAnnualPeriods(ctx, apartmentID)
	if err != nil {
		return nil, err
	}
	storedReadings, err := store.ListAdminMeterReadings(ctx, apartmentID, selection.Readings)
	if err != nil {
		return nil, err
	}
	readingMeters, err := store.ListAdminMeterOptions(ctx, apartmentID)
	if err != nil {
		return nil, err
	}
	utilityID := selectedID(selection.UtilityID, utilityPeriods)
	annualID := selectedID(selection.AnnualID, annualPeriods)

	var utility *settlements.UtilitySettlementDTO
	if utilityID != nil {
		row, err := store.FindAdminUtilitySettlement(ctx, apartmentID, *utilityID)
		if err != nil {
			return nil, err
		}
		if row == nil {
			return nil, nil
		}
		dto := settlements.ToUtilityDTO(row.Settlement, row.Lines, row.Readings, row.CodeSums, row.KindSums)
		utility = &dto
	}
	var annual *settlements.AnnualSettlementDTO
	if annualID != nil {
		row, err := store.FindAdminAnnualSettlement(ctx, apartmentID, *annualID)
		if err != nil {
			return nil, err
		}
		if row == nil {
			return nil, nil
		}
		dto := settlements.ToAnnualDTO(row.Settlement, row.Items)
		annual = &dto
	}
	readings := make([]settlements.MeterReadingDTO, len(storedReadings))
	for i, entry := range storedReadings {
		readings[i] = settlements.ToReadingDTO(entry.Reading, entry.Codes)
	}
	if readingMeters == nil {
		readingMeters = []settlements.MeterOptionDTO{}
	}
	return &settlements.ApartmentSettlementsDTO{
		UtilityPeriods: utilityPeriods,
		Utility:        utility,
		Readings:       readings,
		ReadingMeters:  readingMeters,
		ReadingsQuery:  selection.Readings,
		AnnualPeriods:  annualPeriods,
		Annual:         annual,
	}, nil
}
