package usecase

import (
	"context"
	"strings"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/pipeline"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/validate"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
)

// importHOA writes one HOA's parsed data inside the transaction q, in the
// order of the old importHoaInTransaction.
func (s *Service) importHOA(ctx context.Context, q database.Querier, hoaID string, parsed pipeline.ParsedHOAFiles, result *dataimport.HOAImportResult, options dataimport.ImportOptions) error {
	hoaRow, err := s.Hoas.UpsertImportHoa(ctx, q, hoaID,
		timePtr(result.ApartmentsDataDate), timePtr(result.ChargesDataDate), timePtr(result.NotificationsDataDate))
	if err != nil {
		return err
	}

	if options.CleanImport {
		if _, err := s.Charges.DeleteHoaCharges(ctx, q, hoaRow.ID); err != nil {
			return err
		}
		if _, err := s.Notifications.DeleteHoaNotifications(ctx, q, hoaRow.ID); err != nil {
			return err
		}
		if _, err := s.Payments.DeleteHoaPayments(ctx, q, hoaRow.ID); err != nil {
			return err
		}
	}

	now := time.Now()
	if options.Now != nil {
		now = *options.Now
	}
	apartmentMap, err := s.importApartments(ctx, q, hoaRow.ID, parsed.Apartments, result, now)
	if err != nil {
		return err
	}

	if parsed.ChargeEntries != nil && result.Charges != nil {
		if err := s.importCharges(ctx, q, apartmentMap, parsed.ChargeEntries, result); err != nil {
			return err
		}
		if err := pipeline.CheckChargeRemoval(ctx, s.logger(), hoaID, pipeline.RemovalOf(*result.Charges), options); err != nil {
			return err
		}
	}

	if parsed.Notifications != nil && result.Notifications != nil {
		if err := s.importNotifications(ctx, q, hoaRow.ID, apartmentMap, parsed.Notifications, result); err != nil {
			return err
		}
	}

	if parsed.Payments != nil && result.Payments != nil {
		crossYear, err := s.crossYearWarnings(ctx, q, apartmentMap, parsed.Payments)
		if err != nil {
			return err
		}
		result.Warnings = append(result.Warnings, crossYear...)
		if !options.SkipValidation {
			drift, err := s.driftWarnings(ctx, q, apartmentMap, parsed.Payments)
			if err != nil {
				return err
			}
			result.Warnings = append(result.Warnings, drift...)
		}
		if err := s.importPayments(ctx, q, apartmentMap, parsed.Payments, result); err != nil {
			return err
		}
	}

	result.Warnings = append(result.Warnings,
		validate.SkippedRecordWarnings(apartmentMap, pipeline.SkippedSources(parsed))...)
	return nil
}

// joinLines is the header or footer of pow_czynsz.txt as one text (or nil).
func joinLines(lines []string) *string {
	if len(lines) == 0 {
		return nil
	}
	joined := strings.Join(lines, "\n")
	return &joined
}
