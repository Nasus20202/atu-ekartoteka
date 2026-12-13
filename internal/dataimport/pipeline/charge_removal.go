package pipeline

import (
	"context"
	"fmt"
	"slices"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/parse"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/validate"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/plural"
)

// ChargeRemovalUnconfirmedError is returned inside the HOA transaction so
// that its deletions are rolled back.
type ChargeRemovalUnconfirmedError struct {
	Removal dataimport.ChargeRemoval
}

func (e *ChargeRemovalUnconfirmedError) Error() string {
	return fmt.Sprintf("Charge removal of %d needs confirmation", e.Removal.Removed)
}

// RemovalOf is the removal the charge import made: the deleted charges and
// the ones the file kept.
func RemovalOf(charges dataimport.EntityStats) dataimport.ChargeRemoval {
	return dataimport.ChargeRemoval{Removed: charges.Deleted, Kept: charges.Total - charges.Skipped}
}

// CheckChargeRemoval returns a *ChargeRemovalUnconfirmedError when the removal
// needs a confirmation the admin has not given for this HOA, and otherwise
// logs the removed charges (a warning when the removal is large).
func CheckChargeRemoval(ctx context.Context, logger *zap.Logger, hoaID string, removal dataimport.ChargeRemoval, options dataimport.ImportOptions) error {
	if dataimport.NeedsChargeRemovalConfirmation(removal, options.ConfirmedChargeRemovals[hoaID]) {
		return &ChargeRemovalUnconfirmedError{Removal: removal}
	}
	if removal.Removed == 0 {
		return nil
	}
	fields := []zap.Field{zap.String("hoaId", hoaID), zap.Int("deletedCharges", removal.Removed)}
	if dataimport.NeedsChargeRemovalConfirmation(removal, 0) {
		logging.FromContext(ctx, logger).Warn("Removed charges missing from the file", fields...)
	} else {
		logging.FromContext(ctx, logger).Info("Removed charges missing from the file", fields...)
	}
	return nil
}

// HoldBackChargeRemoval resets the result of an HOA whose transaction was
// rolled back for an unconfirmed removal: nothing was saved, so it shows no
// counts, only what is waiting.
func HoldBackChargeRemoval(logger *zap.Logger, hoaID string, result *dataimport.HOAImportResult, removal dataimport.ChargeRemoval) {
	logger.Warn("Charge removal needs confirmation, HOA rolled back", zap.String("hoaId", hoaID), zap.Int("removedCharges", removal.Removed))
	result.Apartments = dataimport.CreateEmptyStats()
	result.Charges, result.Notifications, result.Payments = nil, nil, nil
	// The removals were rolled back, so they are not reported as done
	result.Warnings = slices.DeleteFunc(result.Warnings, func(w dataimport.ImportWarning) bool {
		return w.Kind == dataimport.WarningChargesRemoved
	})
	result.PendingChargeRemoval = &removal
	result.Errors = append(result.Errors, dataimport.ImportErrorItem{
		Kind:    dataimport.ErrorChargeRemovalUnconfirmed,
		Message: "Usunięcie " + plural.FormatCount(removal.Removed, plural.Charge) + " wymaga potwierdzenia",
	})
}

// SkippedSources lists the owner and apartment of every parsed row, for the
// skipped record warnings at the end of the HOA transaction.
func SkippedSources(parsed ParsedHOAFiles) validate.SkippedRecordSources {
	sources := validate.SkippedRecordSources{}
	for _, e := range parsed.ChargeEntries {
		sources.Charges = append(sources.Charges, validate.RecordRef{OwnerID: e.ID, ApartmentID: e.ApartmentExternalID})
	}
	if parsed.Notifications != nil {
		for _, e := range parsed.Notifications.Entries {
			sources.Notifications = append(sources.Notifications, validate.RecordRef{OwnerID: e.ExternalID, ApartmentID: e.ApartmentCode})
		}
	}
	for _, e := range parsed.Payments {
		sources.Payments = append(sources.Payments, validate.RecordRef{OwnerID: e.ExternalID, ApartmentID: e.ApartmentCode})
	}
	return sources
}

// YearEntries is the part of payment entries the year checks read.
func YearEntries(payments []parse.PaymentEntry) []validate.YearEntry {
	entries := make([]validate.YearEntry, len(payments))
	for i, p := range payments {
		entries[i] = validate.YearEntry{ExternalID: p.ExternalID, ApartmentCode: p.ApartmentCode, Year: p.Year, OpeningBalance: p.OpeningBalance}
	}
	return entries
}
