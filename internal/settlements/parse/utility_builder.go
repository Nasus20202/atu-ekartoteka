package parse

import (
	"strings"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

var columnKinds = map[string]settlements.LineKind{
	"Zaliczka":   settlements.LineAdvance,
	"Do zapłaty": settlements.LineConsumption,
}

type service struct {
	description string
	kind        settlements.LineKind
}

type span struct{ from, to string }

// utilityBuilder collects the rows of one record on one page, from the owner
// to the total.
type utilityBuilder struct {
	printedOwner        string
	issuedOn            string
	apartmentExternalID string
	period              *span
	service             *service
	lines               []settlements.UtilityLine
	summaries           []settlements.UtilitySummaryRow
	readings            []settlements.MeterRow
}

func newUtilityBuilder(printedOwner, issuedOn string) *utilityBuilder {
	return &utilityBuilder{
		printedOwner: printedOwner,
		issuedOn:     issuedOn,
		lines:        []settlements.UtilityLine{},
		summaries:    []settlements.UtilitySummaryRow{},
		readings:     []settlements.MeterRow{},
	}
}

func trimText(s string) string { return strings.TrimSpace(s) }

// add takes one row; false when it is not a recognised part of a record.
func (b *utilityBuilder) add(text string) bool {
	if found := utilityApartment.FindStringSubmatch(text); found != nil {
		if b.apartmentExternalID != "" {
			return false
		}
		b.apartmentExternalID = found[1]
	} else if found := utilityService.FindStringSubmatch(text); found != nil {
		b.service = &service{description: found[1]}
	} else if found := utilityColumns.FindStringSubmatch(text); found != nil {
		kind, known := columnKinds[found[1]]
		if b.service == nil || !known {
			return false
		}
		b.service.kind = kind
	} else if found := utilityLine.FindStringSubmatch(text); found != nil {
		return b.addLine(found[1:])
	} else if utilityMeterHead.MatchString(text) {
		b.service = nil
	} else if found := utilityMeter.FindStringSubmatch(text); found != nil {
		return b.addReading(found[1:])
	} else if found := utilityPeriod.FindStringSubmatch(text); found != nil {
		from, okFrom := parsePrintedDate(found[1])
		to, okTo := parsePrintedDate(found[2])
		if !okFrom || !okTo || b.period != nil {
			return false
		}
		b.period = &span{from, to}
		b.service = nil
	} else if found := utilitySummary.FindStringSubmatch(text); found != nil {
		b.summaries = append(b.summaries, settlements.UtilitySummaryRow{
			Code:            trimText(found[1]),
			Consumption:     parseNumber(found[2]),
			AdvanceQuantity: parseNumber(found[3]),
			Difference:      parseNumber(found[4]),
			Amount:          parseNumber(found[5]),
		})
	} else {
		return false
	}
	return true
}

// finish returns the record closed by its total row, or nil when parts are
// missing.
func (b *utilityBuilder) finish(label, value string, page int) *settlements.ParsedUtilityRecord {
	if b.apartmentExternalID == "" || b.period == nil || len(b.summaries) == 0 {
		return nil
	}
	total := signedResult(label, value)
	sum := decimal.Zero
	for _, s := range b.summaries {
		sum = sum.Add(s.Amount)
	}
	return &settlements.ParsedUtilityRecord{
		ApartmentExternalID: b.apartmentExternalID,
		PrintedOwner:        b.printedOwner,
		PeriodFrom:          b.period.from,
		PeriodTo:            b.period.to,
		IssuedOn:            b.issuedOn,
		TotalAmount:         total,
		Lines:               b.lines,
		Summaries:           b.summaries,
		Readings:            b.readings,
		PageTotals:          []settlements.UtilityPageTotal{{Page: page, Total: total, SummarySum: sum}},
	}
}

func (b *utilityBuilder) addLine(found []string) bool {
	dateFrom, okFrom := parsePrintedDate(found[0])
	dateTo, okTo := parsePrintedDate(found[1])
	if b.service == nil || b.service.description == "" || b.service.kind == "" || !okFrom || !okTo {
		return false
	}
	b.lines = append(b.lines, settlements.UtilityLine{
		Kind:        b.service.kind,
		Description: b.service.description,
		DateFrom:    dateFrom,
		DateTo:      dateTo,
		Quantity:    parseNumber(found[2]),
		UnitPrice:   parseNumber(found[3]),
		Amount:      parseNumber(found[4]),
	})
	return true
}

func (b *utilityBuilder) addReading(found []string) bool {
	startDate, okStart := parsePrintedDate(found[3])
	endDate, okEnd := parsePrintedDate(found[5])
	if !okStart || !okEnd {
		return false
	}
	b.service = nil
	b.readings = append(b.readings, settlements.MeterRow{
		Device:       found[0],
		SerialNumber: found[1],
		Label:        trimText(found[2]),
		Unit:         found[8],
		StartDate:    startDate,
		StartValue:   parseNumber(found[4]),
		EndDate:      endDate,
		EndValue:     parseNumber(found[6]),
		Consumption:  parseNumber(found[7]),
	})
	return true
}
