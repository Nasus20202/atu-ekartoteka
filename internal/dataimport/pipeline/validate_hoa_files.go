package pipeline

import (
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/parse"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/validate"
)

// RunValidators runs the file checks on charge and payment entries, parsed
// from files or loaded from the database; nil means no entries of that kind.
// It adds warnings and blocking errors to the result and returns false when
// the entries must not be imported.
func RunValidators(charges []parse.ChargeEntry, payments []parse.PaymentEntry, result *dataimport.HOAImportResult) bool {
	if charges != nil {
		result.Warnings = append(result.Warnings, validate.NalCzynsz(charges)...)
	}
	if payments != nil {
		if errors := validate.Wplaty(payments); len(errors) > 0 {
			result.Errors = append(result.Errors, errors...)
			return false
		}
	}
	if charges != nil && payments != nil {
		result.Warnings = append(result.Warnings, validate.ChargesCrossFile(charges, payments)...)
	}
	return true
}

// ValidateHOAFiles adds warnings and blocking errors to the result and
// returns false when the import must stop before the transaction. Merged
// files must not repeat records, even when validation is skipped.
func ValidateHOAFiles(parsed ParsedHOAFiles, result *dataimport.HOAImportResult, options dataimport.ImportOptions) bool {
	if len(parsed.DuplicateErrors) > 0 {
		result.Errors = append(result.Errors, parsed.DuplicateErrors...)
		return false
	}
	if options.SkipValidation {
		return true
	}
	return RunValidators(parsed.ChargeEntries, parsed.Payments, result)
}
