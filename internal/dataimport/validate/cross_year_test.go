package validate

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
)

func warsaw(t *testing.T) {
	t.Helper()
	location, err := time.LoadLocation("Europe/Warsaw")
	require.NoError(t, err)
	previous := time.Local
	time.Local = location
	t.Cleanup(func() { time.Local = previous })
}

var crossYearMap = map[string]string{"W001#APT001": "apt-1", "W001#APT002": "apt-2"}

func yearEntry(apartment string, opening any) YearEntry {
	return YearEntry{ExternalID: "W001", ApartmentCode: apartment, Year: 2024, OpeningBalance: d(opening)}
}

func TestCrossYearBalances(t *testing.T) {
	t.Parallel()
	warsaw(t)
	fullYearEnd := time.Date(2023, 12, 31, 0, 0, 0, 0, time.Local)
	partialYearEnd := time.Date(2023, 9, 30, 0, 0, 0, 0, time.Local)
	shiftedYearEnd := time.Date(2023, 12, 30, 22, 0, 0, 0, time.Local)
	stored := func(apartmentID string, closing any, dateTo time.Time) map[PaymentKey]StoredYearEnd {
		return map[PaymentKey]StoredYearEnd{{apartmentID, 2023}: {LegacyClosingBalance: d(closing), DateTo: dateTo}}
	}

	warnings := CrossYearBalances(crossYearMap, []YearEntry{yearEntry("APT001", 100)}, stored("apt-1", 50, fullYearEnd))
	want := []dataimport.ImportWarning{{
		Kind: dataimport.WarningOpeningBalanceFile, ApartmentExternalID: "APT001", Year: intPtr(2024), Difference: strPtr("50.0000"),
		Message: "Lokal APT001, rok 2024: saldo otwarcia 100 ≠ saldo zamknięcia roku 2023 z pliku 50. " + dataimport.ClosingBalanceIgnoredNote,
	}}
	assert.Equal(t, want, warnings, "mismatch: %+v", warnings)
	keys := PreviousYearKeys(crossYearMap, []YearEntry{yearEntry("APT001", 100), {ExternalID: "W9", ApartmentCode: "X", Year: 2024}})
	assert.Equal(t, []PaymentKey{{"apt-1", 2023}}, keys, "keys: %+v", keys)

	cases := []struct {
		name   string
		stored map[PaymentKey]StoredYearEnd
		want   int
	}{
		{"balances match", stored("apt-1", 100, fullYearEnd), 0},
		{"partial previous year", stored("apt-1", 50, partialYearEnd), 0},
		{"no previous year", nil, 0},
		{"time-zone-shifted year end", stored("apt-1", 50, shiftedYearEnd), 1},
	}
	for _, c := range cases {
		require.Len(t, CrossYearBalances(crossYearMap, []YearEntry{yearEntry("APT001", 100)}, c.stored), c.want, "%s: %+v", c.name, CrossYearBalances(crossYearMap, []YearEntry{yearEntry("APT001", 100)}, c.stored))
	}

	both := map[PaymentKey]StoredYearEnd{
		{"apt-1", 2023}: {d(50), fullYearEnd},
		{"apt-2", 2023}: {d(70), fullYearEnd},
	}
	warnings = CrossYearBalances(crossYearMap, []YearEntry{yearEntry("APT001", 100), yearEntry("APT002", 200)}, both)
	require.Len(t, warnings, 2, "%s: %+v", "every apartment", warnings)
	assert.Equal(t, "APT001", warnings[0].ApartmentExternalID, "order: %+v", warnings)
	assert.Equal(t, "APT002", warnings[1].ApartmentExternalID, "order: %+v", warnings)
}
