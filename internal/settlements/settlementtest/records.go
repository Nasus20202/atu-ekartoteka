package settlementtest

import (
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/parse"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/dec"
)

// ParsedUtilityRecord is the record of one utility page, or nil when it does
// not parse.
func ParsedUtilityRecord(o UtilityPageOptions) *settlements.ParsedUtilityRecord {
	records := parse.UtilityRows(FixtureRows(UtilityPage(o))).Records
	if len(records) == 0 {
		return nil
	}
	return &records[0]
}

// ParsedAnnualRecord is the record of one annual page, or nil when it does
// not parse.
func ParsedAnnualRecord(o AnnualPageOptions) *settlements.ParsedAnnualRecord {
	records := parse.AnnualRows(FixtureRows(WithoutLegend(AnnualPage(o)))).Records
	if len(records) == 0 {
		return nil
	}
	return &records[0]
}

// ChargeRow is a stored charge from decimal strings.
func ChargeRow(period, description, quantity, unitPrice, totalAmount string) settlements.ChargeRow {
	return settlements.ChargeRow{
		Period:      period,
		Description: description,
		Quantity:    dec.MustParse(quantity),
		UnitPrice:   dec.MustParse(unitPrice),
		TotalAmount: dec.MustParse(totalAmount),
	}
}

// UtilityPageCharges are monthly charges that agree with the default utility
// page.
func UtilityPageCharges() []settlements.ChargeRow {
	charges := []settlements.ChargeRow{}
	for _, period := range []string{"202205", "202206", "202207", "202208", "202209"} {
		charges = append(charges, ChargeRow(period, "Zaliczka CW", "3", "32", "96"))
	}
	return append(charges, ChargeRow("202209", "Wyrównanie zaliczek CW", "-4.7", "32", "-150.4"))
}

// FixtureApartment is the apartment record of the default printouts.
func FixtureApartment() settlements.ApartmentCandidate {
	return settlements.ApartmentCandidate{
		ID:                      "apartment-1",
		ExternalApartmentID:     "TST01-TST01-00000-00001M",
		HomeownersAssociationID: "hoa-1",
		Owner:                   settlements.StringPtr("Kowalska Anna"),
		Address:                 settlements.StringPtr("ul. Lipowa"),
		Building:                settlements.StringPtr("5"),
		Number:                  "1",
	}
}
