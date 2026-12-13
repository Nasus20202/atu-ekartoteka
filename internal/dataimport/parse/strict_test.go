package parse

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func chargeRow(lineNo, quantity string) string {
	return nalPrefix + lineNo + "#Opłata#" + quantity + "#szt#1#1"
}

func TestChargesRejectsUnreadableAmounts(t *testing.T) {
	t.Parallel()
	for _, amount := range []string{"NaN", "Infinity", "-Infinity", "0x10", "1_000", "1e2", "1 000", "12,34,5", "abc", "+5", ".5", "1."} {
		_, err := Charges(encode(t, chargeRow("1", amount)), discard)
		require.Error(t, err, "amount %q accepted", amount)
	}
}

func TestChargesRejectsUnreadableLineNumbers(t *testing.T) {
	t.Parallel()
	for _, lineNo := range []string{"0x10", "x", "", "1.5"} {
		_, err := Charges(encode(t, chargeRow(lineNo, "1")), discard)
		require.Error(t, err, "line number %q accepted", lineNo)
	}
}

func TestNotificationsRejectsUnreadableLineNumber(t *testing.T) {
	t.Parallel()
	_, err := NotificationFile(encode(t, "#\n#\nW1#APT#x#Opis#1#szt#1#1"))
	require.Error(t, err, "line number x accepted")
}

func TestPaymentsRejectsUnreadableYear(t *testing.T) {
	t.Parallel()
	row := "W1#APT#20x5#01/01/2025#31/01/2025#0#0#0#0" + strings.Repeat("#0", 25)
	_, err := Payments(encode(t, row))
	require.Error(t, err, "payment year 20x5 accepted")
}

func TestApartmentsRejectsUnreadableShares(t *testing.T) {
	t.Parallel()
	for _, share := range []string{"1e3", "7.5kg", "Infinity", "0x10", "NaN"} {
		row := "W1#Anna Nowak##EXT#ul. Testowa#1#1#00-001#Gdańsk#a@b.c###" + share + "#1000\n"
		_, err := Apartments(encode(t, row))
		require.Error(t, err, "share %q accepted", share)
	}
}
