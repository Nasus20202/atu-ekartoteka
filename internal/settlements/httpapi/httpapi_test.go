package httpapi

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReadSelection(t *testing.T) {
	t.Parallel()
	values := url.Values{
		"view":         {"meters"},
		"period":       {"u1"},
		"year":         {"r1"},
		"meter":        {"CW 01"},
		"readingSort":  {"startValue"},
		"readingOrder": {"asc"},
	}
	selection := readSelection(values)
	assert.NotNil(t, selection.UtilityID, "utility = %v, want u1", selection.UtilityID)
	assert.Equal(t, "u1", *selection.UtilityID, "utility = %v, want u1", selection.UtilityID)
	assert.NotNil(t, selection.AnnualID, "annual = %v, want r1", selection.AnnualID)
	assert.Equal(t, "r1", *selection.AnnualID, "annual = %v, want r1", selection.AnnualID)
	assert.NotNil(t, selection.Readings.Meter, "readings = %+v", selection.Readings)
	assert.Equal(t, "CW 01", *selection.Readings.Meter, "readings = %+v", selection.Readings)
	assert.Equal(t, "startValue", selection.Readings.Sort.Key, "readings = %+v", selection.Readings)
	assert.Equal(t, "asc", string(selection.Readings.Sort.Direction), "readings = %+v", selection.Readings)
}

func TestReadSelectionAbsentAndRepeated(t *testing.T) {
	t.Parallel()
	selection := readSelection(url.Values{"period": {""}, "year": {"r1", "r2"}})
	assert.Nil(t, selection.UtilityID, "empty period = %v, want nil", selection.UtilityID)
	assert.Nil(t, selection.AnnualID, "repeated year = %v, want nil", selection.AnnualID)
	assert.Nil(t, selection.Readings.Meter, "readings = %+v, want the default query", selection.Readings)
	assert.Equal(t, "endDate", selection.Readings.Sort.Key, "readings = %+v, want the default query", selection.Readings)
	assert.Equal(t, "desc", string(selection.Readings.Sort.Direction), "readings = %+v, want the default query", selection.Readings)

	selection = readSelection(url.Values{"readingSort": {"consumption"}, "readingOrder": {"up"}})
	assert.Equal(t, "endDate", selection.Readings.Sort.Key, "unknown direction: readings = %+v, want default sort", selection.Readings)
	got := readParam(url.Values{"meter": {"CW 01"}}, "meter")
	assert.NotNil(t, got, "readParam meter = %v", got)
	assert.Equal(t, "CW 01", *got, "readParam meter = %v", got)
}
