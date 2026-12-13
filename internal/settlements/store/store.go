// Package store holds the SQL of the settlements.
package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

// Settlements runs the settlement queries. Every query is scoped to the
// caller's own apartment and to periods ending in the history window.
type Settlements struct {
	db *database.DB
}

// NewSettlements creates the settlement store.
func NewSettlements(db *database.DB) *Settlements {
	return &Settlements{db: db}
}

// UtilitySettlement is a stored utility settlement with its rows and the sums
// added up by the database.
type UtilitySettlement struct {
	Settlement settlements.StoredSettlement
	Lines      []settlements.StoredLine
	Readings   []settlements.StoredMeterReading
	CodeSums   []settlements.CodeSums
	KindSums   settlements.KindSums
}

// AnnualSettlement is a stored annual settlement with its items.
type AnnualSettlement struct {
	Settlement settlements.StoredSettlement
	Items      []settlements.StoredAnnualItem
}

// MeterReading is a stored reading with the summary codes of its settlement.
type MeterReading struct {
	Reading settlements.StoredMeterReading
	Codes   []string
}

type scope struct {
	userID      *string
	apartmentID string
	from        time.Time
}

func (s *Settlements) scopeOf(userID, apartmentID string, from time.Time) scope {
	return scope{userID: &userID, apartmentID: apartmentID, from: from}
}

// ListUtilityPeriods lists the utility periods in the scope, newest first.
func (s *Settlements) ListUtilityPeriods(ctx context.Context, userID, apartmentID string, from time.Time) ([]settlements.PeriodDTO, error) {
	sc := s.scopeOf(userID, apartmentID, from)
	rows, err := New(s.db.Reader(ctx)).ListUtilityPeriods(ctx, ListUtilityPeriodsParams{
		UserID: sc.userID, ApartmentID: sc.apartmentID, PeriodFrom: sc.from,
	})
	if err != nil {
		return nil, err
	}
	periods := make([]settlements.PeriodDTO, len(rows))
	for i, row := range rows {
		periods[i] = settlements.ToPeriodDTO(row.ID, row.PeriodFrom, row.PeriodTo)
	}
	return periods, nil
}

// ListAnnualPeriods lists the annual periods in the scope, newest first.
func (s *Settlements) ListAnnualPeriods(ctx context.Context, userID, apartmentID string, from time.Time) ([]settlements.PeriodDTO, error) {
	sc := s.scopeOf(userID, apartmentID, from)
	rows, err := New(s.db.Reader(ctx)).ListAnnualPeriods(ctx, ListAnnualPeriodsParams{
		UserID: sc.userID, ApartmentID: sc.apartmentID, PeriodFrom: sc.from,
	})
	if err != nil {
		return nil, err
	}
	periods := make([]settlements.PeriodDTO, len(rows))
	for i, row := range rows {
		periods[i] = settlements.ToPeriodDTO(row.ID, row.PeriodFrom, row.PeriodTo)
	}
	return periods, nil
}

// FindUtilitySettlement returns one utility settlement inside the scope with
// its lines, readings and database sums, or nil when it is not in the scope.
func (s *Settlements) FindUtilitySettlement(ctx context.Context, userID, apartmentID, id string, from time.Time) (*UtilitySettlement, error) {
	sc := s.scopeOf(userID, apartmentID, from)
	q := New(s.db.Reader(ctx))
	row, err := q.FindUtilitySettlement(ctx, FindUtilitySettlementParams{
		UserID: sc.userID, ApartmentID: sc.apartmentID, PeriodFrom: sc.from, ID: id,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	lines, err := q.ListUtilityLines(ctx, id)
	if err != nil {
		return nil, err
	}
	readings, err := q.ListUtilitySettlementReadings(ctx, id)
	if err != nil {
		return nil, err
	}
	kindRows, err := q.UtilityKindSums(ctx, id)
	if err != nil {
		return nil, err
	}
	codeRows, err := q.UtilityCodeSums(ctx, id)
	if err != nil {
		return nil, err
	}
	return &UtilitySettlement{
		Settlement: settlements.StoredSettlement{
			ID: row.ID, PeriodFrom: row.PeriodFrom, PeriodTo: row.PeriodTo, IssuedOn: row.IssuedOn,
			PrintedOwner: row.PrintedOwner, SourceFileName: row.SourceFileName, TotalAmount: row.TotalAmount,
		},
		Lines:    toLines(lines),
		Readings: toReadings(readings),
		CodeSums: toCodeSums(codeRows),
		KindSums: toKindSums(kindRows),
	}, nil
}

// FindAnnualSettlement returns one annual settlement inside the scope with its
// items, or nil when it is not in the scope.
func (s *Settlements) FindAnnualSettlement(ctx context.Context, userID, apartmentID, id string, from time.Time) (*AnnualSettlement, error) {
	sc := s.scopeOf(userID, apartmentID, from)
	q := New(s.db.Reader(ctx))
	row, err := q.FindAnnualSettlement(ctx, FindAnnualSettlementParams{
		UserID: sc.userID, ApartmentID: sc.apartmentID, PeriodFrom: sc.from, ID: id,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	items, err := q.ListAnnualItems(ctx, id)
	if err != nil {
		return nil, err
	}
	storedItems := make([]settlements.StoredAnnualItem, len(items))
	for i, item := range items {
		storedItems[i] = settlements.StoredAnnualItem{
			ID: item.ID, Title: item.Title, BasisDescription: item.BasisDescription,
			PeriodFrom: item.PeriodFrom, PeriodTo: item.PeriodTo,
			CommunityAmount: item.CommunityAmount, FlatBasis: item.FlatBasis,
			CommunityBasis: item.CommunityBasis, Coefficient: item.Coefficient, Amount: item.Amount,
		}
	}
	return &AnnualSettlement{
		Settlement: settlements.StoredSettlement{
			ID: row.ID, PeriodFrom: row.PeriodFrom, PeriodTo: row.PeriodTo, IssuedOn: row.IssuedOn,
			PrintedOwner: row.PrintedOwner, SourceFileName: row.SourceFileName, TotalAmount: row.TotalAmount,
		},
		Items: storedItems,
	}, nil
}
