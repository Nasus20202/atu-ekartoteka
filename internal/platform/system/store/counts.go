package store

import (
	"context"
	"fmt"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
)

// rowCounts maps each table label of the ekartoteka.db.size metric to its
// count query, as TABLE_COUNTS in database-metrics.ts did.
var rowCounts = map[string]func(*Queries, context.Context) (int64, error){
	"homeownersAssociation": (*Queries).CountHomeownersAssociationRows,
	"apartment":             (*Queries).CountApartmentRows,
	"charge":                (*Queries).CountChargeRows,
	"chargeNotification":    (*Queries).CountChargeNotificationRows,
	"payment":               (*Queries).CountPaymentRows,
	"utilitySettlement":     (*Queries).CountUtilitySettlementRows,
	"meterReading":          (*Queries).CountMeterReadingRows,
	"annualCostSettlement":  (*Queries).CountAnnualCostSettlementRows,
	"user":                  (*Queries).CountUserRows,
	"voting":                (*Queries).CountVotingRows,
	"votingBallot":          (*Queries).CountVotingBallotRows,
	"votingConfirmation":    (*Queries).CountVotingConfirmationRows,
}

var votingStatuses = []VotingStatus{VotingStatusDRAFT, VotingStatusACTIVE, VotingStatusCLOSED, VotingStatusARCHIVED}

// Counts reads the row and voting counts the database gauges report, on the
// read replicas.
type Counts struct {
	db *database.DB
}

// NewCounts creates the count queries of the database gauges.
func NewCounts(db *database.DB) *Counts {
	return &Counts{db: db}
}

// CountRows returns the number of rows of a tracked table, named by its
// metric label (`user` for "User").
func (c *Counts) CountRows(ctx context.Context, table string) (int64, error) {
	count, ok := rowCounts[table]
	if !ok {
		return 0, fmt.Errorf("unknown table %q", table)
	}
	return count(New(c.db.Reader(ctx)), ctx)
}

// CountVotingsByStatus returns the number of votings per status with one
// grouped query. Each status of the enum is present; one without votings
// counts 0.
func (c *Counts) CountVotingsByStatus(ctx context.Context) (map[string]int64, error) {
	rows, err := New(c.db.Reader(ctx)).CountVotingsByStatus(ctx)
	if err != nil {
		return nil, err
	}
	counts := map[string]int64{}
	for _, status := range votingStatuses {
		counts[string(status)] = 0
	}
	for _, row := range rows {
		counts[string(row.Status)] = row.Count
	}
	return counts, nil
}
