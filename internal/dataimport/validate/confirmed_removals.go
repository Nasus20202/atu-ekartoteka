package validate

import (
	"bytes"
	"encoding/json"
	"math"
)

// ConfirmedChargeRemovals reads the request's confirmations (the raw JSON of
// confirmedChargeRemovals, nil when missing), keeping only positive whole
// numbers. Anything other than an object gives no confirmations. Counts above
// the int range are capped, which keeps every comparison with a removal count.
func ConfirmedChargeRemovals(raw json.RawMessage) map[string]int {
	confirmed := map[string]int{}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return confirmed
	}
	var values map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &values); err != nil {
		return confirmed
	}
	for hoaID, value := range values {
		var number float64
		if len(value) == 0 || value[0] == '"' || json.Unmarshal(value, &number) != nil {
			continue
		}
		if number <= 0 || number != math.Trunc(number) || math.IsInf(number, 0) {
			continue
		}
		if number >= math.MaxInt {
			confirmed[hoaID] = math.MaxInt
			continue
		}
		confirmed[hoaID] = int(number)
	}
	return confirmed
}
