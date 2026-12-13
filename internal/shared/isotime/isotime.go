// Package isotime writes timestamps as ISO 8601 UTC with milliseconds.
package isotime

import (
	"encoding/json"
	"time"
)

// Layout is the JSON form of every timestamp: UTC with milliseconds.
const Layout = "2006-01-02T15:04:05.000Z"

// Format returns the timestamp in Layout.
func Format(t time.Time) string {
	return t.UTC().Format(Layout)
}

// Time is a time.Time that marshals to Layout.
type Time time.Time

// MarshalJSON implements json.Marshaler.
func (t Time) MarshalJSON() ([]byte, error) {
	return json.Marshal(Format(time.Time(t)))
}

// UnmarshalJSON implements json.Unmarshaler for any RFC 3339 timestamp.
func (t *Time) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	parsed, err := time.Parse(time.RFC3339Nano, text)
	if err != nil {
		return err
	}
	*t = Time(parsed)
	return nil
}

// Ptr converts a nullable timestamp.
func Ptr(t *time.Time) *Time {
	if t == nil {
		return nil
	}
	converted := Time(*t)
	return &converted
}
