package isotime

import (
	"encoding/json"
	"testing"
	"time"
)

func TestFormat(t *testing.T) {
	warsaw := time.FixedZone("CET", 3600)
	cases := []struct {
		in   time.Time
		want string
	}{
		{time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC), "2025-01-02T03:04:05.000Z"},
		{time.Date(2025, 1, 2, 4, 4, 5, 123456789, warsaw), "2025-01-02T03:04:05.123Z"},
	}
	for _, c := range cases {
		if got := Format(c.in); got != c.want {
			t.Errorf("Format = %q, want %q", got, c.want)
		}
	}
}

func TestJSON(t *testing.T) {
	type payload struct {
		At   Time  `json:"at"`
		Done *Time `json:"done"`
	}
	when := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	out, err := json.Marshal(payload{At: Time(when), Done: Ptr(nil)})
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != `{"at":"2025-01-02T03:04:05.000Z","done":null}` {
		t.Fatalf("got %s", out)
	}
	var back payload
	if err := json.Unmarshal(out, &back); err != nil || !time.Time(back.At).Equal(when) {
		t.Fatalf("round trip: %v %v", back, err)
	}
}

func TestPtr(t *testing.T) {
	if Ptr(nil) != nil {
		t.Error("nil must stay nil")
	}
	when := time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC)
	got := Ptr(&when)
	if got == nil || !time.Time(*got).Equal(when) {
		t.Errorf("ptr = %v", got)
	}
}

func TestUnmarshalJSONRejectsNonStrings(t *testing.T) {
	var when Time
	if err := json.Unmarshal([]byte(`42`), &when); err == nil {
		t.Error("a numeric time must be rejected")
	}
	if err := json.Unmarshal([]byte(`"not-a-date"`), &when); err == nil {
		t.Error("a malformed time must be rejected")
	}
	if err := json.Unmarshal([]byte(`"2025-01-15T10:30:00Z"`), &when); err != nil {
		t.Errorf("valid time = %v", err)
	}
}
