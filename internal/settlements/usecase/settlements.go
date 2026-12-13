package usecase

import (
	"context"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

// DefaultApartment returns the first apartment option of an approved caller,
// or a null apartmentId when they have none.
func (s *Service) DefaultApartment(ctx context.Context, userID string) sharedusecase.Result[settlements.DefaultApartmentDTO] {
	if approved, err := s.requireApproved(ctx, userID); err != nil {
		return failed[settlements.DefaultApartmentDTO](ctx, s, err)
	} else if !approved {
		return forbidden[settlements.DefaultApartmentDTO]()
	}
	options, err := s.Apartments.ListUserApartmentOptions(ctx, userID)
	if err != nil {
		return failed[settlements.DefaultApartmentDTO](ctx, s, err)
	}
	if len(options) == 0 {
		return sharedusecase.Ok(settlements.DefaultApartmentDTO{})
	}
	first := options[0].ID
	return sharedusecase.Ok(settlements.DefaultApartmentDTO{ApartmentID: &first})
}

// ApartmentSettlements returns the options of an approved caller, the one
// apartment they asked for and its settlements in the history window: the
// selected records, by default the newest of each kind. An apartment of
// someone else, and a selected record outside the scope, is not found.
func (s *Service) ApartmentSettlements(ctx context.Context, userID, apartmentID string, selection settlements.Selection, now time.Time) sharedusecase.Result[settlements.TenantSettlementsDTO] {
	if approved, err := s.requireApproved(ctx, userID); err != nil {
		return failed[settlements.TenantSettlementsDTO](ctx, s, err)
	} else if !approved {
		return forbidden[settlements.TenantSettlementsDTO]()
	}
	options, err := s.Apartments.ListUserApartmentOptions(ctx, userID)
	if err != nil {
		return failed[settlements.TenantSettlementsDTO](ctx, s, err)
	}
	var apartment *apartments.ApartmentOption
	for i := range options {
		if options[i].ID == apartmentID {
			apartment = &options[i]
			break
		}
	}
	if apartment == nil {
		return sharedusecase.NotFound[settlements.TenantSettlementsDTO](notFoundMessage)
	}
	from, err := s.historyFrom(ctx, now)
	if err != nil {
		return failed[settlements.TenantSettlementsDTO](ctx, s, err)
	}
	data, err := s.load(ctx, userID, apartment.ID, from, selection)
	if err != nil {
		return failed[settlements.TenantSettlementsDTO](ctx, s, err)
	}
	if data == nil {
		return sharedusecase.NotFound[settlements.TenantSettlementsDTO](notFoundMessage)
	}
	return sharedusecase.Ok(settlements.TenantSettlementsDTO{
		Apartments: apartments.ToOptionDtos(options),
		Apartment:  apartments.ToOptionDto(*apartment),
		Data:       *data,
	})
}

func selectedID(given *string, periods []settlements.PeriodDTO) *string {
	if given != nil {
		return given
	}
	if len(periods) == 0 {
		return nil
	}
	return &periods[0].ID
}

func (s *Service) load(ctx context.Context, userID, apartmentID string, from time.Time, selection settlements.Selection) (*settlements.ApartmentSettlementsDTO, error) {
	utilityPeriods, err := s.Settlements.ListUtilityPeriods(ctx, userID, apartmentID, from)
	if err != nil {
		return nil, err
	}
	annualPeriods, err := s.Settlements.ListAnnualPeriods(ctx, userID, apartmentID, from)
	if err != nil {
		return nil, err
	}
	storedReadings, err := s.Settlements.ListMeterReadings(ctx, userID, apartmentID, from, selection.Readings)
	if err != nil {
		return nil, err
	}
	readingMeters, err := s.Settlements.ListMeterOptions(ctx, userID, apartmentID, from)
	if err != nil {
		return nil, err
	}
	utilityID := selectedID(selection.UtilityID, utilityPeriods)
	annualID := selectedID(selection.AnnualID, annualPeriods)

	var utility *settlements.UtilitySettlementDTO
	if utilityID != nil {
		row, err := s.Settlements.FindUtilitySettlement(ctx, userID, apartmentID, *utilityID, from)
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
		row, err := s.Settlements.FindAnnualSettlement(ctx, userID, apartmentID, *annualID, from)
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
	data := settlements.ApartmentSettlementsDTO{
		UtilityPeriods: utilityPeriods,
		Utility:        utility,
		Readings:       readings,
		ReadingMeters:  readingMeters,
		ReadingsQuery:  selection.Readings,
		AnnualPeriods:  annualPeriods,
		Annual:         annual,
	}
	without := data.WithoutOrigin()
	return &without, nil
}
