package settlements

import (
	"regexp"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/sorting"
)

var utilityNames = map[string]string{
	"CW": "Ciepła woda",
	"ZW": "Zimna woda",
	"CO": "Ogrzewanie",
}

// annualNames are the short names of annual items, found by the basis their
// coefficient comes from. Go's regexp has no lookahead, so the coefficient
// "co" must be followed by the end of the text or a non-letter, written out as
// (?:$|\PL) instead of a negative lookahead.
var annualNames = []struct {
	pattern *regexp.Regexp
	name    string
}{
	{regexp.MustCompile(`^wyrównanie zalicz\pL* cw$`), "Ciepła woda"},
	{regexp.MustCompile(`^wyrównanie zalicz\pL* zw$`), "Zimna woda"},
	{regexp.MustCompile(`^wyrównanie zalicz\pL* co(?:$|\PL)`), "Ogrzewanie, opłata zmienna"},
	{regexp.MustCompile(`^co opłata stała$`), "Ogrzewanie, opłata stała"},
	{regexp.MustCompile(`^opłata za miejsce parkingowe$`), "Miejsce parkingowe"},
	{regexp.MustCompile(`^utrzymanie dźwigu$`), "Utrzymanie dźwigu"},
}

// UtilityName is the name of a utility code, or the code itself.
func UtilityName(code string) string {
	if name, ok := utilityNames[code]; ok {
		return name
	}
	return code
}

// AnnualItemName is the short name of an annual item, or its printed title.
func AnnualItemName(basis, title string) string {
	name := ComparableText(basis)
	for _, entry := range annualNames {
		if entry.pattern.MatchString(name) {
			return entry.name
		}
	}
	return title
}

const isoDay = "2006-01-02"

// IsoToDate is a calendar day as it is stored: midnight UTC.
func IsoToDate(date string) time.Time {
	t, _ := time.Parse(isoDay, date)
	return t
}

// DateToIso is the calendar day of a stored date.
func DateToIso(date time.Time) string { return date.UTC().Format(isoDay) }

// ReadingSortKeys are the columns the readings table can be ordered by.
var ReadingSortKeys = []string{
	"device", "serialNumber", "startDate", "startValue", "endDate", "endValue", "consumption",
}

// ReadingSort is the order of the readings table.
type ReadingSort struct {
	_         struct{}          `description:"Sort key and direction of meter readings."`
	Key       string            `json:"key" description:"Machine key of this entry: the field, period or sort key it refers to; never empty." example:"billing-period-202501" required:"true"`
	Direction sorting.Direction `json:"direction" example:"asc" required:"true" description:"Sort direction: asc or desc."`
}

// ReadingsQuery is how the table of readings is narrowed and ordered. Meter
// is the device of the only meter to list, or nil for every meter.
type ReadingsQuery struct {
	_     struct{}    `description:"Query of the meter-readings view: meter device and sort field/direction."`
	Meter *string     `json:"meter" example:"Wodomierz główny" required:"true" description:"The meter device the readings are filtered by; null for every meter."`
	Sort  ReadingSort `json:"sort" required:"true" description:"The sort key and direction of the readings; see ReadingSort."`
}

// DefaultReadingSort lists the newest readings first.
var DefaultReadingSort = ReadingSort{Key: "endDate", Direction: sorting.Desc}

// AllReadings lists every meter in the default order.
var AllReadings = ReadingsQuery{Sort: DefaultReadingSort}

// ToReadingsQuery reads untrusted values; anything unknown falls back to the
// default order. Nil means the parameter was not given.
func ToReadingsQuery(meter, key, direction *string) ReadingsQuery {
	query := ReadingsQuery{Meter: meter, Sort: DefaultReadingSort}
	if key == nil || direction == nil || !sorting.IsDirection(*direction) {
		return query
	}
	for _, known := range ReadingSortKeys {
		if *key == known {
			query.Sort = ReadingSort{Key: known, Direction: sorting.Direction(*direction)}
		}
	}
	return query
}
