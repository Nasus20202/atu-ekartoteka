package parse

import (
	"slices"
	"strings"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

// ordered keeps values by key and remembers the order in which the keys were
// first set. Output built from it is deterministic; ranging over a hash table
// gives keys in random order.
type ordered[T any] struct {
	keys   []string
	values map[string]T
}

func newOrdered[T any]() *ordered[T] { return &ordered[T]{values: map[string]T{}} }

func (o *ordered[T]) get(key string) (T, bool) {
	v, ok := o.values[key]
	return v, ok
}

func (o *ordered[T]) set(key string, value T) {
	if _, ok := o.values[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.values[key] = value
}

func (o *ordered[T]) list() []T {
	out := make([]T, 0, len(o.keys))
	for _, key := range o.keys {
		out = append(out, o.values[key])
	}
	return out
}

func later(a, b string) string {
	if strings.Compare(b, a) > 0 {
		return b
	}
	return a
}

func joined[T any](a, b []T) []T { return append(slices.Clip(a), b...) }

// Pages repeat the meter table; identical rows are one row, at the place of
// the first and with the values of the last.
func distinctReadings(readings []settlements.MeterRow) []settlements.MeterRow {
	rows := newOrdered[settlements.MeterRow]()
	for _, r := range readings {
		rows.set(settlements.JSONArray(
			settlements.JSONString(r.Device), settlements.JSONString(r.SerialNumber),
			settlements.JSONString(r.Label), settlements.JSONString(r.Unit),
			settlements.JSONString(r.StartDate), settlements.JSONString(settlements.FormatDecimal(r.StartValue)),
			settlements.JSONString(r.EndDate), settlements.JSONString(settlements.FormatDecimal(r.EndValue)),
			settlements.JSONString(settlements.FormatDecimal(r.Consumption)),
		), r)
	}
	return rows.list()
}

func keyOf(values ...string) string {
	quoted := make([]string, len(values))
	for i, v := range values {
		quoted[i] = settlements.JSONString(v)
	}
	return settlements.JSONArray(quoted...)
}

// AssembleUtilityRecords builds one record per apartment, owner and period
// from the page records.
func AssembleUtilityRecords(pageRecords []settlements.ParsedUtilityRecord) []settlements.ParsedUtilityRecord {
	records := newOrdered[settlements.ParsedUtilityRecord]()
	for _, part := range pageRecords {
		key := keyOf(part.ApartmentExternalID, part.PrintedOwner, part.PeriodFrom, part.PeriodTo)
		record, found := records.get(key)
		if !found {
			records.set(key, part)
			continue
		}
		record.IssuedOn = later(record.IssuedOn, part.IssuedOn)
		record.TotalAmount = record.TotalAmount.Add(part.TotalAmount)
		record.Lines = joined(record.Lines, part.Lines)
		record.Summaries = joined(record.Summaries, part.Summaries)
		record.Readings = joined(record.Readings, part.Readings)
		record.PageTotals = joined(record.PageTotals, part.PageTotals)
		records.set(key, record)
	}
	out := records.list()
	for i := range out {
		out[i].Readings = distinctReadings(out[i].Readings)
	}
	return out
}

// AssembleAnnualRecords builds one record per apartment, owner and period
// from the printed blocks.
func AssembleAnnualRecords(blocks []settlements.ParsedAnnualRecord) []settlements.ParsedAnnualRecord {
	records := newOrdered[settlements.ParsedAnnualRecord]()
	for _, block := range blocks {
		key := keyOf(block.ApartmentLabel, block.PrintedOwner, block.PeriodFrom, block.PeriodTo)
		record, found := records.get(key)
		if !found {
			records.set(key, block)
			continue
		}
		record.IssuedOn = later(record.IssuedOn, block.IssuedOn)
		record.TotalAmount = record.TotalAmount.Add(block.TotalAmount)
		record.Items = joined(record.Items, block.Items)
		record.ApartmentTotals = joined(record.ApartmentTotals, block.ApartmentTotals)
		records.set(key, record)
	}
	return records.list()
}
