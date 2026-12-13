package parse

import "testing"

func paymentParts() []string {
	parts := make([]string, 34)
	for i := range parts {
		parts[i] = "0"
	}
	parts[0], parts[1], parts[2] = "W1", "A1", "2025"
	parts[3], parts[4] = "01/01/2025", "31/12/2025"
	return parts
}

func TestParsePaymentPartsFailures(t *testing.T) {
	if entry, keep, err := parsePaymentParts(paymentParts()); err != nil || !keep || entry.Year != 2025 {
		t.Fatalf("valid = %+v %v %v", entry, keep, err)
	}
	cases := map[string]func([]string){
		"year":    func(p []string) { p[2] = "rok" },
		"debt":    func(p []string) { p[5] = "x" },
		"surplus": func(p []string) { p[6] = "x" },
		"charge":  func(p []string) { p[firstChargeIndex] = "x" },
		"payment": func(p []string) { p[firstPaymentIndex] = "x" },
		"closing": func(p []string) { p[closingBalanceIndex] = "x" },
	}
	for name, poison := range cases {
		parts := paymentParts()
		poison(parts)
		if _, keep, err := parsePaymentParts(parts); err == nil || keep {
			t.Errorf("%s: keep=%v err=%v, want failure", name, keep, err)
		}
	}
}
