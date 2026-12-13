package usecase

import (
	"context"

	"github.com/shopspring/decimal"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/parse"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/pipeline"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/validate"
	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

// DatabaseValidation is the outcome of the on-demand database validation.
type DatabaseValidation struct {
	Result                dataimport.BatchImportResult
	FullValidationSkipped bool
}

const failedValidationMessage = "Failed to validate the database"

// ValidateDatabase runs the import checks against the stored data of every
// HOA without modifying anything. With skipFull only the year balances load.
// The run is counted by the database validation metrics.
func (s *Service) ValidateDatabase(ctx context.Context, skipFull bool) sharedusecase.Result[DatabaseValidation] {
	validation, err := measured(ctx, s, telemetry.ImportTypeDatabaseValidation,
		func(ctx context.Context) (DatabaseValidation, error) {
			return s.runValidation(ctx, skipFull)
		},
		func(validation DatabaseValidation) telemetry.ImportRunSummary {
			return toTelemetrySummary(pipeline.DatabaseValidationSummary(validation.Result))
		})
	if err != nil {
		return sharedusecase.Failed[DatabaseValidation](failedValidationMessage)
	}
	return sharedusecase.Ok(validation)
}

func (s *Service) runValidation(ctx context.Context, skipFull bool) (DatabaseValidation, error) {
	hoas, err := s.Hoas.ListAllHoas(ctx)
	if err != nil {
		logging.FromContext(ctx, s.logger()).Error("Database validation failed", zap.Error(err))
		return DatabaseValidation{}, err
	}
	type outcome struct {
		result *dataimport.HOAImportResult
		err    error
	}
	outcomes := dataimport.MapWithConcurrency(hoas, dataimport.ImportHOAConcurrency,
		func(hoaRow hoa.HomeownersAssociation, _ int) outcome {
			result, err := s.validateStoredHoa(ctx, hoaRow, skipFull)
			return outcome{result: result, err: err}
		})
	results := make([]*dataimport.HOAImportResult, len(outcomes))
	for i, item := range outcomes {
		if item.err != nil {
			logging.FromContext(ctx, s.logger()).Error("Database validation failed", zap.Error(item.err))
			return DatabaseValidation{}, item.err
		}
		results[i] = item.result
	}
	success := true
	for _, result := range results {
		if len(result.Errors) > 0 {
			success = false
		}
	}
	batch := dataimport.BatchImportResult{Success: success, Results: results, Errors: []dataimport.ImportError{}}
	return DatabaseValidation{Result: batch, FullValidationSkipped: skipFull}, nil
}

func (s *Service) validateStoredHoa(ctx context.Context, hoaRow hoa.HomeownersAssociation, skipFull bool) (*dataimport.HOAImportResult, error) {
	result := dataimport.NewHOAImportResult(hoaRow.ExternalID)
	result.HoaName = &hoaRow.Name

	storedPayments, err := s.Payments.ListStoredPaymentsByHoa(ctx, hoaRow.ID)
	if err != nil {
		return nil, err
	}
	yearBalances, err := s.yearBalances(ctx, storedPayments)
	if err != nil {
		return nil, err
	}

	if skipFull {
		result.YearBalances = validate.WithYearStatus(yearBalances, []dataimport.ImportErrorItem{}, []dataimport.ImportWarning{})
		return result, nil
	}

	storedCharges, err := s.Charges.ListStoredChargesByHoa(ctx, hoaRow.ID)
	if err != nil {
		return nil, err
	}
	existing, err := s.Apartments.ListImportApartments(ctx, s.Reads, hoaRow.ID)
	if err != nil {
		return nil, err
	}
	apartmentMap := apartmentMapOf(existing)
	chargeEntries := storedChargeEntries(storedCharges)
	paymentEntries := storedPaymentEntries(storedPayments)

	pipeline.RunValidators(chargeEntries, paymentEntries, result)

	stored := make(map[validate.PaymentKey]validate.StoredYearEnd, len(storedPayments))
	for _, row := range storedPayments {
		stored[validate.PaymentKey{ApartmentID: row.ApartmentID, Year: row.Year}] = validate.StoredYearEnd{
			LegacyClosingBalance: row.LegacyClosingBalance, DateTo: row.DateTo,
		}
	}
	yearEntries := pipeline.YearEntries(paymentEntries)
	result.Warnings = append(result.Warnings,
		validate.CrossYearBalances(apartmentMap, yearEntries, stored)...)

	drift, err := s.driftWarnings(ctx, s.Reads, apartmentMap, paymentEntries)
	if err != nil {
		return nil, err
	}
	result.Warnings = append(result.Warnings, drift...)
	result.YearBalances = validate.WithYearStatus(yearBalances, result.Errors, result.Warnings)
	return result, nil
}

// yearBalances builds the year balance overview of one HOA from its stored
// payments and the charge sums of their apartments.
func (s *Service) yearBalances(ctx context.Context, stored []payments.StoredPayment) ([]dataimport.YearBalanceSummary, error) {
	sources := make([]validate.BalancePaymentSource, len(stored))
	apartmentIDs := map[string]bool{}
	for i, row := range stored {
		sources[i] = validate.BalancePaymentSource{
			ApartmentID: row.ApartmentID, ApartmentLabel: row.ExternalApartmentID, OwnerID: row.ExternalOwnerID,
			Year: row.Year, OpeningBalance: row.OpeningBalance,
			MonthlyPayments: monthsArray(row.MonthlyPayments),
		}
		apartmentIDs[row.ApartmentID] = true
	}
	sums, err := s.Charges.MonthlyChargeSums(ctx, keysOf(apartmentIDs), "", nil)
	if err != nil {
		return nil, err
	}
	legacySums := validate.MonthlyChargeSums{}
	for apartmentID, byPeriod := range sums {
		converted := map[string]decimal.Decimal{}
		for period, total := range byPeriod {
			converted[period] = total
		}
		legacySums[apartmentID] = converted
	}
	return validate.BuildYearBalanceRows(sources, legacySums), nil
}

func storedChargeEntries(stored []charges.StoredCharge) []parse.ChargeEntry {
	entries := make([]parse.ChargeEntry, len(stored))
	for i, charge := range stored {
		entries[i] = parse.ChargeEntry{
			ID: charge.ExternalOwnerID, ApartmentExternalID: charge.ExternalApartmentID,
			DateFrom: isotime.Ptr(&charge.DateFrom), DateTo: isotime.Ptr(&charge.DateTo),
			Period: charge.Period, LineNo: charge.ExternalLineNo,
			Description: charge.Description, Quantity: charge.Quantity, Unit: charge.Unit,
			UnitPrice: charge.UnitPrice, TotalAmount: charge.TotalAmount,
		}
	}
	return entries
}

func storedPaymentEntries(stored []payments.StoredPayment) []parse.PaymentEntry {
	entries := make([]parse.PaymentEntry, len(stored))
	for i, row := range stored {
		monthlyCharges := make([]decimal.Decimal, len(row.LegacyMonthlyCharges))
		copy(monthlyCharges, row.LegacyMonthlyCharges[:])
		monthlyPayments := make([]decimal.Decimal, len(row.MonthlyPayments))
		copy(monthlyPayments, row.MonthlyPayments[:])
		entries[i] = parse.PaymentEntry{
			ExternalID: row.ExternalOwnerID, ApartmentCode: row.ExternalApartmentID,
			Year:     row.Year,
			DateFrom: isotime.Ptr(&row.DateFrom), DateTo: isotime.Ptr(&row.DateTo),
			OpeningDebt: row.OpeningDebt, OpeningSurplus: row.OpeningSurplus,
			OpeningBalance: row.OpeningBalance,
			TotalCharges:   dataimport.SumDecimals(monthlyCharges),
			MonthlyCharges: monthlyCharges, MonthlyPayments: monthlyPayments,
			ClosingBalance: row.LegacyClosingBalance,
		}
	}
	return entries
}
