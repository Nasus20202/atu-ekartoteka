package voting

import "time"

// parseDate reads an ISO deadline as the browser sends it (toISOString and
// datetime-local values): RFC 3339 with a zone, a zone-less date-time read
// in local time, or a bare date (UTC). Anything else is invalid — locale
// formats would mean different instants on different machines.
func parseDate(text string) (time.Time, bool) {
	layouts := []struct {
		layout string
		local  bool
	}{
		{time.RFC3339Nano, false},
		{"2006-01-02T15:04Z07:00", false},
		{"2006-01-02T15:04:05.999999999", true},
		{"2006-01-02T15:04", true},
		{"2006-01-02", false},
		{"2006-01", false},
		{"2006", false},
	}
	if offsetHourTooLarge(text) {
		return time.Time{}, false
	}
	for _, candidate := range layouts {
		var parsed time.Time
		var err error
		if candidate.local {
			parsed, err = time.ParseInLocation(candidate.layout, text, time.Local)
		} else {
			parsed, err = time.Parse(candidate.layout, text)
		}
		if err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}

// offsetHourTooLarge rejects zone offsets of 24h or more, which RFC 3339
// forbids but the Go parser accepts.
func offsetHourTooLarge(text string) bool {
	for i := len(text) - 1; i >= 0; i-- {
		if text[i] == '+' || text[i] == '-' {
			if i+3 >= len(text) {
				return false
			}
			hours := text[i+1 : i+3]
			return len(hours) == 2 && hours[0] >= '0' && hours[0] <= '9' && hours[1] >= '0' && hours[1] <= '9' &&
				int(hours[0]-'0')*10+int(hours[1]-'0') > 23
		}
		if text[i] == 'T' || text[i] == 't' {
			return false
		}
	}
	return false
}
