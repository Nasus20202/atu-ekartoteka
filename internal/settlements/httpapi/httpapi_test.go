package httpapi

import (
	"net/url"
	"testing"
)

func TestReadSelection(t *testing.T) {
	values := url.Values{
		"view":         {"meters"},
		"period":       {"u1"},
		"year":         {"r1"},
		"meter":        {"CW 01"},
		"readingSort":  {"startValue"},
		"readingOrder": {"asc"},
	}
	selection := readSelection(values)
	if selection.UtilityID == nil || *selection.UtilityID != "u1" {
		t.Errorf("utility = %v, want u1", selection.UtilityID)
	}
	if selection.AnnualID == nil || *selection.AnnualID != "r1" {
		t.Errorf("annual = %v, want r1", selection.AnnualID)
	}
	if selection.Readings.Meter == nil || *selection.Readings.Meter != "CW 01" ||
		selection.Readings.Sort.Key != "startValue" || string(selection.Readings.Sort.Direction) != "asc" {
		t.Errorf("readings = %+v", selection.Readings)
	}
}

func TestReadSelectionAbsentAndRepeated(t *testing.T) {
	selection := readSelection(url.Values{"period": {""}, "year": {"r1", "r2"}})
	if selection.UtilityID != nil {
		t.Errorf("empty period = %v, want nil", selection.UtilityID)
	}
	if selection.AnnualID != nil {
		t.Errorf("repeated year = %v, want nil", selection.AnnualID)
	}
	if selection.Readings.Meter != nil || selection.Readings.Sort.Key != "endDate" ||
		string(selection.Readings.Sort.Direction) != "desc" {
		t.Errorf("readings = %+v, want the default query", selection.Readings)
	}

	selection = readSelection(url.Values{"readingSort": {"consumption"}, "readingOrder": {"up"}})
	if selection.Readings.Sort.Key != "endDate" {
		t.Errorf("unknown direction: readings = %+v, want default sort", selection.Readings)
	}
	if got := readParam(url.Values{"meter": {"CW 01"}}, "meter"); got == nil || *got != "CW 01" {
		t.Errorf("readParam meter = %v", got)
	}
}
