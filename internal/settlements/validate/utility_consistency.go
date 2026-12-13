package validate

import (
	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

// duplicates returns the entries whose key was seen before, in order.
func duplicates[T any](items []T, key func(T) string) []T {
	seen := map[string]bool{}
	var out []T
	for _, item := range items {
		id := key(item)
		if seen[id] {
			out = append(out, item)
		}
		seen[id] = true
	}
	return out
}

func q(value decimal.Decimal) string { return settlements.FormatQuantity(value) }

func summaryCodes(r *settlements.ParsedUtilityRecord) []string {
	codes := make([]string, len(r.Summaries))
	for i, s := range r.Summaries {
		codes[i] = s.Code
	}
	return codes
}

func distinct(values []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, v := range values {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func allGrouped(names []string, codes []string) bool {
	for _, name := range names {
		if _, ok := settlements.GroupByCode(name, codes); !ok {
			return false
		}
	}
	return true
}

func lineNames(r *settlements.ParsedUtilityRecord) []string {
	names := make([]string, len(r.Lines))
	for i, l := range r.Lines {
		names[i] = l.Description
	}
	return names
}

func quantityErrors(r *settlements.ParsedUtilityRecord) []string {
	codes := summaryCodes(r)
	// A line without a group could belong to any of them
	if !allGrouped(lineNames(r), codes) {
		return nil
	}
	var messages []string
	for _, code := range distinct(codes) {
		for _, check := range []struct {
			name string
			kind settlements.LineKind
			of   func(settlements.UtilitySummaryRow) decimal.Decimal
		}{
			{"zużycia", settlements.LineConsumption, func(s settlements.UtilitySummaryRow) decimal.Decimal { return s.Consumption }},
			{"zaliczek", settlements.LineAdvance, func(s settlements.UtilitySummaryRow) decimal.Decimal { return s.AdvanceQuantity }},
		} {
			lines, stated := decimal.Zero, decimal.Zero
			for _, l := range r.Lines {
				if l.Kind == check.kind && settlements.InGroup(l.Description, codes, code) {
					lines = lines.Add(l.Quantity)
				}
			}
			for _, s := range r.Summaries {
				if s.Code == code {
					stated = stated.Add(check.of(s))
				}
			}
			if !lines.Equal(stated) {
				messages = append(messages, code+": ilość "+check.name+" w pozycjach ("+q(lines)+") różni się od podsumowania ("+q(stated)+").")
			}
		}
	}
	return messages
}

// CheckUtilityConsistency reports contradictions within the file itself; any
// of them blocks the import.
func CheckUtilityConsistency(r *settlements.ParsedUtilityRecord, c IssueContext) []settlements.Issue {
	var messages []string
	for _, m := range r.Readings {
		if !m.EndValue.Sub(m.StartValue).Equal(m.Consumption) {
			messages = append(messages, "licznik "+m.SerialNumber+": zużycie "+q(m.Consumption)+" nie jest różnicą odczytów "+q(m.StartValue)+" i "+q(m.EndValue)+".")
		}
	}
	for _, m := range duplicates(r.Readings, func(m settlements.MeterRow) string {
		return settlements.JSONArray(settlements.JSONString(m.Device), settlements.JSONString(m.SerialNumber),
			settlements.JSONString(m.StartDate), settlements.JSONString(m.EndDate))
	}) {
		messages = append(messages, "licznik "+m.SerialNumber+": sprzeczne wiersze odczytów.")
	}
	for _, l := range duplicates(r.Lines, func(l settlements.UtilityLine) string {
		return settlements.JSONArray(settlements.JSONString(string(l.Kind)), settlements.JSONString(l.Description),
			settlements.JSONString(l.DateFrom), settlements.JSONString(l.DateTo),
			settlements.JSONString(settlements.FormatDecimal(l.Quantity)), settlements.JSONString(settlements.FormatDecimal(l.UnitPrice)),
			settlements.JSONString(settlements.FormatDecimal(l.Amount)))
	}) {
		messages = append(messages, "pozycja „"+l.Description+"” występuje dwa razy.")
	}
	for _, s := range r.Summaries {
		if !s.Consumption.Sub(s.AdvanceQuantity).Equal(s.Difference) {
			messages = append(messages, s.Code+": różnica "+q(s.Difference)+" nie jest zużyciem pomniejszonym o zaliczkę.")
		}
	}
	messages = append(messages, quantityErrors(r)...)

	values := []ColumnValue{{r.TotalAmount, ColumnAmount}}
	for _, l := range r.Lines {
		values = append(values, ColumnValue{l.Quantity, ColumnQuantity}, ColumnValue{l.UnitPrice, ColumnAmount}, ColumnValue{l.Amount, ColumnAmount})
	}
	for _, s := range r.Summaries {
		values = append(values, ColumnValue{s.Consumption, ColumnQuantity}, ColumnValue{s.AdvanceQuantity, ColumnQuantity},
			ColumnValue{s.Difference, ColumnQuantity}, ColumnValue{s.Amount, ColumnAmount})
	}
	for _, m := range r.Readings {
		values = append(values, ColumnValue{m.StartValue, ColumnReading}, ColumnValue{m.EndValue, ColumnReading}, ColumnValue{m.Consumption, ColumnReading})
	}

	issues := []settlements.Issue{}
	for _, m := range messages {
		issues = append(issues, ErrorIssue(c, settlements.IssueInconsistent, m))
	}
	for _, v := range UnstorableValues(values) {
		issues = append(issues, ErrorIssue(c, settlements.IssueUnstorable, "wartość "+q(v)+" ma więcej cyfr, niż można zapisać."))
	}
	return issues
}
