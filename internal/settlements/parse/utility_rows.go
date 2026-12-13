package parse

import (
	"regexp"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

// Rows that carry values; outside a record they would be silently lost
var utilityContentOutsideRecord = []*regexp.Regexp{
	utilityApartment, utilityService, utilityLine, utilityMeter, utilitySummary, utilityTotal,
}

// UtilityDocument is a read utility printout.
type UtilityDocument struct {
	Records  []settlements.ParsedUtilityRecord
	Problems []settlements.ParseProblem
}

// UtilityRows reads utility settlement rows. A record starts at the
// owner and ends at the apartment total; the community header and the footer
// notes around it differ between communities and are ignored.
func UtilityRows(rows []Row) UtilityDocument {
	var parts []settlements.ParsedUtilityRecord
	problems := []settlements.ParseProblem{}
	issuedOn, hasIssuedOn := "", false
	var builder *utilityBuilder

	for _, row := range rows {
		owner := utilityOwner.FindStringSubmatch(row.Text)

		if builder != nil {
			if total := utilityTotal.FindStringSubmatch(row.Text); total != nil {
				if record := builder.finish(total[1], total[2], row.Page); record != nil {
					parts = append(parts, *record)
				} else {
					problems = append(problems, unrecognised(row, "Niepełne rozliczenie przed"))
				}
				builder = nil
				issuedOn, hasIssuedOn = "", false
			} else if owner != nil || !builder.add(row.Text) {
				problems = append(problems, unrecognised(row, "Nierozpoznany wiersz"))
			}
			continue
		}

		if issued := issuedOnPattern.FindStringSubmatch(row.Text); issued != nil {
			issuedOn, hasIssuedOn = parsePrintedDate(issued[1])
		} else if owner != nil {
			if owner[1] == "" || !hasIssuedOn {
				problems = append(problems, unrecognised(row, "Brak właściciela lub daty wystawienia"))
			}
			builder = newUtilityBuilder(owner[1], issuedOn)
		} else if matchesAny(row.Text, utilityContentOutsideRecord) {
			problems = append(problems, unrecognised(row, "Pozycja poza rozliczeniem"))
		}
	}

	if builder != nil && len(rows) > 0 {
		problems = append(problems, unrecognised(rows[len(rows)-1], "Brak sumy rozliczenia po"))
	}

	return UtilityDocument{Records: AssembleUtilityRecords(parts), Problems: problems}
}
