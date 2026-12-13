package validate

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
)

func source(apartment string, year int, opening any, januaryPayments ...any) BalancePaymentSource {
	s := BalancePaymentSource{ApartmentID: apartment, ApartmentLabel: apartment, OwnerID: "owner-" + apartment, Year: year, OpeningBalance: d(opening)}
	copy(s.MonthlyPayments[:], months(januaryPayments...))
	return s
}

type yearFlag struct {
	year     int
	mismatch bool
}

func flags(rows []dataimport.YearBalanceSummary) []yearFlag {
	result := []yearFlag{}
	for _, row := range rows {
		result = append(result, yearFlag{row.Year, row.ClosingMismatch})
	}
	return result
}

func TestBuildYearBalanceRows(t *testing.T) {
	t.Parallel()
	rows := BuildYearBalanceRows([]BalancePaymentSource{source("apt-1", 2025, 100), source("apt-2", 2025, 50)}, nil)
	assert.Equal(t, 1, len(rows), "sums: %+v", rows)
	assert.Equal(t, 2025, rows[0].Year, "sums: %+v", rows)
	assert.Equal(t, "150.00", rows[0].OpeningBalance, "sums: %+v", rows)
	assert.Equal(t, "150.00", rows[0].CalculatedClosing, "sums: %+v", rows)
	assert.False(t, rows[0].ClosingMismatch, "sums: %+v", rows)
	charges := MonthlyChargeSums{"apt-1": {"202501": d(100)}}
	rows = BuildYearBalanceRows([]BalancePaymentSource{source("apt-1", 2025, 0, 300)}, charges)
	assert.Equal(t, "0.00", rows[0].OpeningBalance, "derived: %+v", rows[0])
	assert.Equal(t, "200.00", rows[0].CalculatedClosing, "derived: %+v", rows[0])
	rows = BuildYearBalanceRows(nil, nil)
	assert.Equal(t, 0, len(rows), "empty: %+v", rows)

	cases := []struct {
		name     string
		payments []BalancePaymentSource
		want     []yearFlag
	}{
		{"differs", []BalancePaymentSource{source("apt-1", 2024, 100), source("apt-1", 2025, 150)}, []yearFlag{{2024, true}, {2025, false}}},
		{"matches", []BalancePaymentSource{source("apt-1", 2024, 100), source("apt-1", 2025, 100)}, []yearFlag{{2024, false}, {2025, false}}},
		{"at tolerance", []BalancePaymentSource{source("apt-1", 2024, 100), source("apt-1", 2025, 100.01)}, []yearFlag{{2024, false}, {2025, false}}},
		{"missing year", []BalancePaymentSource{source("apt-1", 2024, 100), source("apt-1", 2026, 250)}, []yearFlag{{2024, true}, {2026, false}}},
		{"extra apartment", []BalancePaymentSource{source("apt-1", 2025, 100), source("apt-1", 2026, 100), source("apt-2", 2026, 500)}, []yearFlag{{2025, false}, {2026, false}}},
		{"shared apartments differ", []BalancePaymentSource{source("apt-1", 2025, 100), source("apt-1", 2026, 150), source("apt-2", 2026, 500)}, []yearFlag{{2025, true}, {2026, false}}},
		{"last year never marked", []BalancePaymentSource{source("apt-1", 2025, 999)}, []yearFlag{{2025, false}}},
		{"unsorted input", []BalancePaymentSource{source("apt-1", 2025, 150), source("apt-1", 2024, 100)}, []yearFlag{{2024, true}, {2025, false}}},
	}
	for _, c := range cases {
		got := flags(BuildYearBalanceRows(c.payments, nil))
		assert.Equal(t, c.want, got, "%s: %+v", c.name, got)
	}
}

func TestBuildYearBalanceRecords(t *testing.T) {
	t.Parallel()
	rows := BuildYearBalanceRows([]BalancePaymentSource{source("apt-1", 2025, 100), source("apt-1", 2026, 250), source("apt-2", 2025, 50)}, nil)
	r := rows[0].Records
	assert.Equal(t, 2, len(r), "records: %+v", r)
	assert.Equal(t, "apt-1", r[0].ApartmentLabel, "records: %+v", r)
	assert.Equal(t, dataimport.RecordMismatch, r[0].Status, "records: %+v", r)
	assert.Equal(t, "-150.00", deref(r[0].Difference), "records: %+v", r)
	assert.Equal(t, "apt-2", r[1].ApartmentLabel, "records: %+v", r)
	assert.Equal(t, dataimport.RecordEnded, r[1].Status, "records: %+v", r)
	assert.Nil(t, r[1].NextOpening, "records: %+v", r)
	r = rows[1].Records
	assert.Equal(t, 1, len(r), "last: %+v", r)
	assert.Equal(t, dataimport.RecordLast, r[0].Status, "last: %+v", r)
	assert.False(t, r[0].IsNew, "last: %+v", r)

	rows = BuildYearBalanceRows([]BalancePaymentSource{source("apt-1", 2025, 100), source("apt-1", 2026, 100), source("apt-2", 2026, 1182.77)}, nil)
	assert.Equal(t, "0.00", rows[0].NewRecordsOpening, "new opening: %+v", rows)
	assert.Equal(t, "1182.77", rows[1].NewRecordsOpening, "new opening: %+v", rows)
	r2 := rows[1].Records[1]
	assert.Equal(t, "apt-2", r2.ApartmentLabel, "new record: %+v", r2)
	assert.True(t, r2.IsNew, "new record: %+v", r2)
	assert.Equal(t, dataimport.RecordLast, r2.Status, "new record: %+v", r2)
}
