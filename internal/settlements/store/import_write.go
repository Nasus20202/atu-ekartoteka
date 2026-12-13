package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/cuid"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
)

// FileRecords is the checked records of one file to write, with its name.
type FileRecords struct {
	FileName string
	Records  []settlements.CheckedRecord
}

var errNoApartment = errors.New("settlement record has no apartment")
var errNotStored = errors.New("settlement to replace is no longer stored")

func day(iso string) time.Time { return settlements.IsoToDate(iso) }

func at(t isotime.Time) time.Time { return time.Time(t) }

// SaveFile writes the records of one file in one transaction: all of them or
// none. A changed record replaces the stored one, so a record stored in the
// meantime makes the file fail instead of being replaced without a
// confirmation.
func (s *Settlements) SaveFile(ctx context.Context, file FileRecords, now time.Time) error {
	return s.db.InTx(ctx, func(ctx context.Context, tx database.Querier) error {
		q := New(tx)
		for i := range file.Records {
			if err := saveRecord(ctx, tx, q, &file.Records[i], file.FileName, now); err != nil {
				return err
			}
		}
		return nil
	})
}

// ReplaceAll removes the stored settlements of the given periods and writes
// the records of all files, in one transaction. It returns how many were
// removed of each kind.
func (s *Settlements) ReplaceAll(ctx context.Context, scopes []settlements.ReplacedPeriods, files []FileRecords, now time.Time) (int, int, error) {
	removedUtility, removedAnnual := 0, 0
	err := s.db.InTx(ctx, func(ctx context.Context, tx database.Querier) error {
		q := New(tx)
		for _, scope := range scopes {
			froms, tos := []time.Time{}, []time.Time{}
			for _, p := range scope.Periods {
				froms = append(froms, day(p.PeriodFrom))
				tos = append(tos, day(p.PeriodTo))
			}
			var count int64
			var err error
			if scope.Type == settlements.DocumentUtility {
				count, err = q.DeleteUtilityReplaced(ctx, DeleteUtilityReplacedParams{HoaID: scope.HomeownersAssociationID, Froms: froms, Tos: tos})
			} else {
				count, err = q.DeleteAnnualReplaced(ctx, DeleteAnnualReplacedParams{HoaID: scope.HomeownersAssociationID, Froms: froms, Tos: tos})
			}
			if err != nil {
				return err
			}
			if scope.Type == settlements.DocumentUtility {
				removedUtility += int(count)
			} else {
				removedAnnual += int(count)
			}
		}
		for _, file := range files {
			for i := range file.Records {
				if err := saveRecord(ctx, tx, q, &file.Records[i], file.FileName, now); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return 0, 0, err
	}
	return removedUtility, removedAnnual, nil
}

func saveRecord(ctx context.Context, tx database.Querier, q *Queries, record *settlements.CheckedRecord, fileName string, now time.Time) error {
	if record.Apartment == nil {
		return errNoApartment
	}
	if record.Utility != nil {
		return saveUtility(ctx, tx, q, record, fileName, now)
	}
	return saveAnnual(ctx, tx, q, record, fileName, now)
}

func saveUtility(ctx context.Context, tx database.Querier, q *Queries, record *settlements.CheckedRecord, fileName string, now time.Time) error {
	apartmentID := record.Apartment.ID
	data := settlements.UtilityDataOf(record.Utility, fileName)
	header := data.Header
	id := cuid.New()
	if record.Status == settlements.StatusChanged {
		storedID, err := q.UpdateUtilitySettlement(ctx, UpdateUtilitySettlementParams{
			IssuedOn: at(header.IssuedOn), PrintedOwner: header.PrintedOwner, SourceFileName: header.SourceFileName,
			TotalAmount: header.TotalAmount, UpdatedAt: now,
			ApartmentID: apartmentID, PeriodFrom: at(header.PeriodFrom), PeriodTo: at(header.PeriodTo),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return errNotStored
		}
		if err != nil {
			return err
		}
		id = storedID
		for _, del := range []func(context.Context, string) error{q.DeleteUtilitySummaries, q.DeleteUtilityLines, q.DeleteMeterReadings} {
			if err := del(ctx, id); err != nil {
				return err
			}
		}
	} else if err := q.InsertUtilitySettlement(ctx, InsertUtilitySettlementParams{
		ID: id, ApartmentID: apartmentID, PeriodFrom: at(header.PeriodFrom), PeriodTo: at(header.PeriodTo),
		IssuedOn: at(header.IssuedOn), PrintedOwner: header.PrintedOwner, SourceFileName: header.SourceFileName,
		TotalAmount: header.TotalAmount, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		return err
	}
	summaries := make([][]any, len(data.Summaries))
	for i, summary := range data.Summaries {
		summaries[i] = []any{
			cuid.New(), int32(summary.LineNo), id, summary.Code, //nolint:gosec // G115: line numbers within a document fit int32
			summary.Consumption, summary.AdvanceQuantity, summary.Difference, summary.Amount,
		}
	}
	if err := database.ExecBatched(ctx, tx, insertUtilitySummary, summaries); err != nil {
		return err
	}
	lines := make([][]any, len(data.Lines))
	for i, line := range data.Lines {
		lines[i] = []any{
			cuid.New(), int32(line.LineNo), id, //nolint:gosec // G115: line numbers within a document fit int32
			UtilitySettlementLineKind(string(line.Kind)), line.Description,
			at(line.DateFrom), at(line.DateTo), line.Quantity, line.UnitPrice, line.Amount,
		}
	}
	if err := database.ExecBatched(ctx, tx, insertUtilityLine, lines); err != nil {
		return err
	}
	readings := make([][]any, len(data.Readings))
	for i, reading := range data.Readings {
		readings[i] = []any{
			cuid.New(), int32(reading.LineNo), id, //nolint:gosec // G115: line numbers within a document fit int32
			reading.Device, reading.SerialNumber, reading.Label, reading.Unit,
			at(reading.StartDate), reading.StartValue, at(reading.EndDate), reading.EndValue, reading.Consumption,
		}
	}
	return database.ExecBatched(ctx, tx, insertMeterReading, readings)
}

func saveAnnual(ctx context.Context, tx database.Querier, q *Queries, record *settlements.CheckedRecord, fileName string, now time.Time) error {
	apartmentID := record.Apartment.ID
	data := settlements.AnnualDataOf(record.Annual, fileName)
	header := data.Header
	id := cuid.New()
	if record.Status == settlements.StatusChanged {
		storedID, err := q.UpdateAnnualSettlement(ctx, UpdateAnnualSettlementParams{
			IssuedOn: at(header.IssuedOn), PrintedOwner: header.PrintedOwner, SourceFileName: header.SourceFileName,
			TotalAmount: header.TotalAmount, UpdatedAt: now,
			ApartmentID: apartmentID, PeriodFrom: at(header.PeriodFrom), PeriodTo: at(header.PeriodTo),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return errNotStored
		}
		if err != nil {
			return err
		}
		id = storedID
		if err := q.DeleteAnnualItems(ctx, id); err != nil {
			return err
		}
	} else if err := q.InsertAnnualSettlement(ctx, InsertAnnualSettlementParams{
		ID: id, ApartmentID: apartmentID, PeriodFrom: at(header.PeriodFrom), PeriodTo: at(header.PeriodTo),
		IssuedOn: at(header.IssuedOn), PrintedOwner: header.PrintedOwner, SourceFileName: header.SourceFileName,
		TotalAmount: header.TotalAmount, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		return err
	}
	items := make([][]any, len(data.Items))
	for i, item := range data.Items {
		items[i] = []any{
			cuid.New(), int32(item.LineNo), id, //nolint:gosec // G115: line numbers within a document fit int32
			item.Title, item.BasisDescription, at(item.PeriodFrom), at(item.PeriodTo),
			item.CommunityAmount, item.FlatBasis, item.CommunityBasis, item.Coefficient, item.Amount,
		}
	}
	return database.ExecBatched(ctx, tx, insertAnnualItem, items)
}
