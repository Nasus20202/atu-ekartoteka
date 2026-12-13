package voting

import (
	"math"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

const (
	percent                   = 100
	sharePercentDigits  int32 = 2
	apartmentShareDigit int32 = 4
	half                      = 0.5
	// shareEpsilon absorbs floating point error when the shares add up to exactly half.
	shareEpsilon = 1e-9
	// shareSumTolerance: the imported udziały are rounded, so a sum a hair off 1 still counts as 1.
	shareSumTolerance = 1e-4
	emptyShare        = "—"
)

// roundHalfUp rounds halves towards positive infinity.
func roundHalfUp(x float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return x
	}
	floor := math.Floor(x)
	if x-floor >= half {
		return floor + 1
	}
	return floor
}

// ChoicePercent is the whole-number share of count in total; zero when nobody voted.
func ChoicePercent(count, total int) int {
	if total == 0 {
		return 0
	}
	return int(roundHalfUp(float64(count) / float64(total) * percent))
}

// SharePercent is the percent of total taken by share, to two decimals; zero without a total.
func SharePercent(share, total float64) float64 {
	if total <= 0 {
		return 0
	}
	const factor = 100.0
	ratio := float64(share / total)
	return roundHalfUp(float64(float64(ratio*percent)*factor)) / factor
}

// IsMajority implements art. 23 ust. 2 of the Polish act on apartment ownership: a resolution needs
// a majority of the shares, so strictly more than half. Exactly half fails.
func IsMajority(forShare, totalShare float64) bool {
	return totalShare > 0 && float64(forShare-float64(totalShare*half)) > shareEpsilon
}

// CanStillPass reports whether FOR can still win: every apartment that has not voted could yet
// vote FOR, while votes are final, so those that voted otherwise are lost.
func CanStillPass(againstShare, abstainShare, totalShare float64) bool {
	return IsMajority(totalShare-againstShare-abstainShare, totalShare)
}

// SharesAddUp reports whether the udziały of the association add up to the whole, up to rounding.
func SharesAddUp(totalShare float64) bool {
	return math.Abs(totalShare-1) <= shareSumTolerance
}

// formatNumber is Intl.NumberFormat('pl-PL', {maximumFractionDigits: digits}).format.
func formatNumber(value float64, digits int32) string {
	switch {
	case math.IsNaN(value):
		return "NaN"
	case math.IsInf(value, 1):
		return "∞"
	case math.IsInf(value, -1):
		return "-∞"
	}
	negative := value < 0 || math.Signbit(value)
	exact := decimal.RequireFromString(strconv.FormatFloat(math.Abs(value), 'f', -1, 64))
	text := exact.Round(digits).String()
	integer, fraction, _ := strings.Cut(text, ".")
	if len(integer) >= 5 {
		integer = groupThousands(integer)
	}
	if fraction != "" {
		integer += "," + fraction
	}
	if negative {
		return "-" + integer
	}
	return integer
}

func groupThousands(digits string) string {
	var builder strings.Builder
	lead := len(digits) % 3
	if lead > 0 {
		builder.WriteString(digits[:lead])
	}
	for index := lead; index < len(digits); index += 3 {
		if builder.Len() > 0 {
			builder.WriteString("\u00a0")
		}
		builder.WriteString(digits[index : index+3])
	}
	return builder.String()
}

// FormatPercent is "12,34%" for a percent such as the one SharePercent returns.
func FormatPercent(value float64) string {
	return formatNumber(value, sharePercentDigits) + "%"
}

// FormatApartmentShare is the udział of one apartment (a ratio of the whole) as a percent; "—" without one.
func FormatApartmentShare(ratio *float64) string {
	if ratio == nil {
		return emptyShare
	}
	return formatNumber(float64(*ratio*percent), apartmentShareDigit) + "%"
}

// Verdict is the outcome of one question.
type Verdict string

// Question verdicts.
const (
	VerdictPassed   Verdict = "PASSED"
	VerdictRejected Verdict = "REJECTED"
	VerdictOpen     Verdict = "OPEN"
)

// QuestionVerdict says whether a question is carried. Once the voting is over it is carried or not.
// While it runs, votes are final, so a question that has a majority is carried
// and one that cannot reach it any more is not; the rest is still open.
func QuestionVerdict(passed, canStillPass, decided bool) Verdict {
	switch {
	case passed:
		return VerdictPassed
	case decided || !canStillPass:
		return VerdictRejected
	default:
		return VerdictOpen
	}
}
