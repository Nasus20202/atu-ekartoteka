package parse

import (
	"regexp"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

// Horizontal position of the recipient's name and mailing address
const (
	recipientFrom = 140
	recipientTo   = 160
	// The name, then one address line
	recipientRows = 2
)

// recipientHeader is the page header of one owner: issue date and recipient.
type recipientHeader struct {
	issuedOn  string
	recipient []string
}

func (h *recipientHeader) add(row Row) {
	if issued := issuedOnPattern.FindStringSubmatch(row.Text); issued != nil {
		h.issuedOn, _ = parsePrintedDate(issued[1])
		h.recipient = nil
	} else if row.X >= recipientFrom && row.X <= recipientTo {
		h.recipient = append(h.recipient, row.Text)
	}
}

type owner struct{ printedOwner, issuedOn string }

// read returns the owner name and issue date, or nil when the header cannot
// be read.
func (h *recipientHeader) read() *owner {
	if h.issuedOn == "" || len(h.recipient) != recipientRows {
		return nil
	}
	return &owner{printedOwner: h.recipient[0], issuedOn: h.issuedOn}
}

// startBlock starts the block of an apartment row, or returns nil when the
// row cannot be read.
func startBlock(apartmentLabel string, o *owner) *annualBlockBuilder {
	address := annualAddress.FindStringSubmatch(apartmentLabel)
	if address == nil {
		return nil
	}
	return &annualBlockBuilder{header: annualBlockHeader{
		address:        settlements.ApartmentAddress{Street: address[1], Building: address[2], Number: address[3]},
		apartmentLabel: apartmentLabel,
		printedOwner:   o.printedOwner,
		issuedOn:       o.issuedOn,
	}}
}

// Rows that carry values; outside a record they would be silently lost
var annualContentOutsideRecord = []*regexp.Regexp{
	annualTitle, annualCommunityAmount, annualItemResult, annualApartmentTotal, annualOwnerTotal,
}

// AnnualDocument is a read annual printout.
type AnnualDocument struct {
	Records     []settlements.ParsedAnnualRecord
	OwnerTotals []settlements.AnnualOwnerTotal
	Problems    []settlements.ParseProblem
}

// AnnualRows reads annual cost settlement rows. An owner's part starts at
// the apartment row below the recipient and ends at the owner total; it can
// hold several apartments and continue on following pages.
func AnnualRows(rows []Row) AnnualDocument {
	var records, apartmentTotals []settlements.ParsedAnnualRecord
	ownerTotals := []settlements.AnnualOwnerTotal{}
	problems := []settlements.ParseProblem{}
	header := &recipientHeader{}
	var block *annualBlockBuilder
	// Set from the first apartment row until the owner total
	var current *owner

	for _, row := range rows {
		if block != nil {
			if total := annualApartmentTotal.FindStringSubmatch(row.Text); total != nil {
				if record := block.finish(total[1], total[2], row.Page); record != nil {
					apartmentTotals = append(apartmentTotals, *record)
				} else {
					problems = append(problems, unrecognised(row, "Niepełne rozliczenie przed"))
				}
				block = nil
			} else if !block.add(row.Text, row.Page) {
				problems = append(problems, unrecognised(row, "Nierozpoznany wiersz"))
			}
			continue
		}

		if apartment := annualApartment.FindStringSubmatch(row.Text); apartment != nil {
			if current == nil {
				current = header.read()
			}
			if current != nil {
				block = startBlock(apartment[1], current)
			}
			if block == nil {
				problems = append(problems, unrecognised(row, "Nie można odczytać lokalu lub właściciela"))
			}
			continue
		}

		switch {
		case current != nil:
			total := annualOwnerTotal.FindStringSubmatch(row.Text)
			if total == nil {
				problems = append(problems, unrecognised(row, "Nierozpoznany wiersz"))
				continue
			}
			sum := decimal.Zero
			for _, r := range apartmentTotals {
				sum = sum.Add(r.TotalAmount)
			}
			ownerTotals = append(ownerTotals, settlements.AnnualOwnerTotal{
				Page:         row.Page,
				PrintedOwner: current.printedOwner,
				Total:        signedResult(total[1], total[2]),
				ApartmentSum: sum,
			})
			records = append(records, apartmentTotals...)
			apartmentTotals = nil
			current = nil
			header = &recipientHeader{}
		case matchesAny(row.Text, annualContentOutsideRecord):
			problems = append(problems, unrecognised(row, "Pozycja poza rozliczeniem"))
		default:
			header.add(row)
		}
	}

	if (block != nil || current != nil) && len(rows) > 0 {
		problems = append(problems, unrecognised(rows[len(rows)-1], "Brak sumy rozliczenia po"))
	}

	return AnnualDocument{
		Records:     AssembleAnnualRecords(append(records, apartmentTotals...)),
		OwnerTotals: ownerTotals,
		Problems:    problems,
	}
}
