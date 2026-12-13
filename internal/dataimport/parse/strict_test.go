package parse

import (
	"strings"
	"testing"
)

func chargeRow(lineNo, quantity string) string {
	return nalPrefix + lineNo + "#Opłata#" + quantity + "#szt#1#1"
}

func TestChargesRejectsUnreadableAmounts(t *testing.T) {
	for _, amount := range []string{"NaN", "Infinity", "-Infinity", "0x10", "1_000", "1e2", "1 000", "12,34,5", "abc", "+5", ".5", "1."} {
		_, err := Charges(encode(t, chargeRow("1", amount)), discard)
		if err == nil {
			t.Errorf("amount %q accepted", amount)
		}
	}
}

func TestChargesRejectsUnreadableLineNumbers(t *testing.T) {
	for _, lineNo := range []string{"0x10", "x", "", "1.5"} {
		_, err := Charges(encode(t, chargeRow(lineNo, "1")), discard)
		if err == nil {
			t.Errorf("line number %q accepted", lineNo)
		}
	}
}

func TestNotificationsRejectsUnreadableLineNumber(t *testing.T) {
	_, err := NotificationFile(encode(t, "#\n#\nW1#APT#x#Opis#1#szt#1#1"))
	if err == nil {
		t.Error("line number x accepted")
	}
}

func TestPaymentsRejectsUnreadableYear(t *testing.T) {
	row := "W1#APT#20x5#01/01/2025#31/01/2025#0#0#0#0" + strings.Repeat("#0", 25)
	if _, err := Payments(encode(t, row)); err == nil {
		t.Error("payment year 20x5 accepted")
	}
}

func TestApartmentsRejectsUnreadableShares(t *testing.T) {
	for _, share := range []string{"1e3", "7.5kg", "Infinity", "0x10", "NaN"} {
		row := "W1#Anna Nowak##EXT#ul. Testowa#1#1#00-001#Gdańsk#a@b.c###" + share + "#1000\n"
		if _, err := Apartments(encode(t, row)); err == nil {
			t.Errorf("share %q accepted", share)
		}
	}
}
