package parse

import "regexp"

func row(parts ...string) *regexp.Regexp {
	pattern := "^"
	for _, part := range parts {
		pattern += part
	}
	return regexp.MustCompile(pattern + "$")
}

// Patterns match row text as ToRows produces it: every Unicode space is already
// a plain space, so \s and \S are enough.
var issuedOnPattern = regexp.MustCompile(`dn\.\s*` + datePattern)

// Rows of the utility template.
var (
	utilityOwner     = regexp.MustCompile(`^Klient:\s*(.*)$`)
	utilityApartment = regexp.MustCompile(`^Lokal:\s*(\S+)\s+Nazwa:.*$`)
	utilityService   = regexp.MustCompile(`^Usługa:\s*(.+)$`)
	utilityColumns   = regexp.MustCompile(`^Okres od Okres do Ilość Cena (.+)$`)
	utilityLine      = row(datePattern, " ", datePattern, " ", numberPattern, " ", numberPattern, " ", numberPattern)
	utilityMeterHead = regexp.MustCompile(`^URZĄDZENIE TYP DATA POCZ\. STAN POCZ\. DATA KOŃ\. STAN KOŃ\. ZUŻYCIE$`)
	// "CO 01 7000001 (CO mieszkania) 30/04/2022 100,000 ... 7,700 m3"
	// The unit starts with a letter and may be glued to the consumption when
	// the text layer merges them ("0,000m3"); a digit there means the
	// consumption borrowed its last digit and the unit is missing.
	utilityMeter = row(
		`(\S+ \d+) (\S+) \((.*)\) `,
		datePattern, " ", numberPattern, " ", datePattern, " ", numberPattern, " ", numberPattern,
		` ?(\p{L}\S*)`,
	)
	utilityPeriod  = regexp.MustCompile(`^` + datePattern + ` ` + datePattern + ` Zużycie\b.*Suma zaliczek.*$`)
	utilitySummary = row(`([^:]+): `, numberPattern, " - ", numberPattern, " = ", numberPattern, " ", numberPattern)
	utilityTotal   = row(resultLabel, ` \[lokal\]: ?`, numberPattern)
)

// The amount that ends each of the three annual result rows
const resultValue = `: ?` + numberPattern + ` ?zł\.$`

// Rows of the annual template.
var (
	annualApartment = regexp.MustCompile(`^Lokal:\s*(.+)$`)
	// "Lipowa 22 B / 15": street, building number with an optional letter, flat
	annualAddress         = regexp.MustCompile(`^(.+?) (\d+(?: ?\p{L})?) ?/ ?([\p{L}\d]+)$`)
	annualHeading         = regexp.MustCompile(`^Rozliczenie kwoty proporcjonalnie$`)
	annualTitle           = regexp.MustCompile(`^Tytułem:\s*(.+)$`)
	annualCommunityAmount = regexp.MustCompile(`^Kwota do rozliczenia:\* ?` + numberPattern + ` ?zł\.$`)
	annualPeriod          = regexp.MustCompile(`^Za okres od: ?` + datePattern + ` ?do: ?` + datePattern + `$`)
	// The two bases are printed alone, above and below the flat coefficient
	annualBasis            = regexp.MustCompile(`^` + numberPattern + `$`)
	annualCoefficient      = regexp.MustCompile(`^Współczynnik dla lokalu: ?` + numberPattern + `$`)
	annualBasisDescription = regexp.MustCompile(`^Współczynnik ustalony wg:\s*(.+)$`)
	annualItemResult       = regexp.MustCompile(`^` + resultLabel + ` \[naliczenie\]` + resultValue)
	annualApartmentTotal   = regexp.MustCompile(`^` + resultLabel + ` \[lokal\]` + resultValue)
	annualOwnerTotal       = regexp.MustCompile(`^` + resultLabel + ` \[Klient\]` + resultValue)
)

func matchesAny(text string, patterns []*regexp.Regexp) bool {
	for _, p := range patterns {
		if p.MatchString(text) {
			return true
		}
	}
	return false
}
