package validate

import (
	"testing"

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

func equalFlags(a, b []yearFlag) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestBuildYearBalanceRows(t *testing.T) {
	rows := BuildYearBalanceRows([]BalancePaymentSource{source("apt-1", 2025, 100), source("apt-2", 2025, 50)}, nil)
	if len(rows) != 1 || rows[0].Year != 2025 || rows[0].OpeningBalance != "150.00" || rows[0].CalculatedClosing != "150.00" || rows[0].ClosingMismatch {
		t.Errorf("sums: %+v", rows)
	}
	charges := MonthlyChargeSums{"apt-1": {"202501": d(100)}}
	rows = BuildYearBalanceRows([]BalancePaymentSource{source("apt-1", 2025, 0, 300)}, charges)
	if rows[0].OpeningBalance != "0.00" || rows[0].CalculatedClosing != "200.00" {
		t.Errorf("derived: %+v", rows[0])
	}
	if rows := BuildYearBalanceRows(nil, nil); len(rows) != 0 {
		t.Errorf("empty: %+v", rows)
	}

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
		if got := flags(BuildYearBalanceRows(c.payments, nil)); !equalFlags(got, c.want) {
			t.Errorf("%s: %+v", c.name, got)
		}
	}
}

func TestBuildYearBalanceRecords(t *testing.T) {
	rows := BuildYearBalanceRows([]BalancePaymentSource{source("apt-1", 2025, 100), source("apt-1", 2026, 250), source("apt-2", 2025, 50)}, nil)
	r := rows[0].Records
	if len(r) != 2 || r[0].ApartmentLabel != "apt-1" || r[0].Status != dataimport.RecordMismatch || deref(r[0].Difference) != "-150.00" ||
		r[1].ApartmentLabel != "apt-2" || r[1].Status != dataimport.RecordEnded || r[1].NextOpening != nil {
		t.Errorf("records: %+v", r)
	}
	if r := rows[1].Records; len(r) != 1 || r[0].Status != dataimport.RecordLast || r[0].IsNew {
		t.Errorf("last: %+v", r)
	}

	rows = BuildYearBalanceRows([]BalancePaymentSource{source("apt-1", 2025, 100), source("apt-1", 2026, 100), source("apt-2", 2026, 1182.77)}, nil)
	if rows[0].NewRecordsOpening != "0.00" || rows[1].NewRecordsOpening != "1182.77" {
		t.Errorf("new opening: %+v", rows)
	}
	if r := rows[1].Records[1]; r.ApartmentLabel != "apt-2" || !r.IsNew || r.Status != dataimport.RecordLast {
		t.Errorf("new record: %+v", r)
	}
}
