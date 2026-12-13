package settlements

import (
	"math"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

// monthNames are the Polish month names used in period labels.
var monthNames = [...]string{
	"Styczeń", "Luty", "Marzec", "Kwiecień", "Maj", "Czerwiec",
	"Lipiec", "Sierpień", "Wrzesień", "Październik", "Listopad", "Grudzień",
}

const (
	periodLength  = 6
	yearLength    = 4
	nbsp          = "\u00a0"
	currencyUnit  = nbsp + "zł"
	minGroupDigit = 5
	groupSize     = 3
)

// FormatDay turns "2022-09-30" into "30.09.2022".
func FormatDay(date string) string {
	parts := strings.Split(date, "-")
	for i, j := 0, len(parts)-1; i < j; i, j = i+1, j-1 {
		parts[i], parts[j] = parts[j], parts[i]
	}
	return strings.Join(parts, ".")
}

// FormatSpan is "01.05.2022–30.09.2022".
func FormatSpan(from, to string) string {
	return FormatDay(from) + "–" + FormatDay(to)
}

// FormatPeriod turns "202205" into "Maj 2022", as formatPeriod did.
func FormatPeriod(period string) string {
	if len([]rune(period)) != periodLength {
		return period
	}
	month, err := strconv.Atoi(strings.TrimLeft(period[yearLength:], " "))
	name := "undefined"
	if err == nil && month >= 1 && month <= len(monthNames) {
		name = monthNames[month-1]
	}
	return name + " " + period[:yearLength]
}

// FormatQuantity is the exact value with a Polish decimal comma.
func FormatQuantity(value decimal.Decimal) string {
	return strings.Replace(FormatDecimal(value), ".", ",", 1)
}

// FormatCurrency is formatCurrency: Intl pl-PL PLN of the value rounded to
// two places and converted to float64.
func FormatCurrency(value decimal.Decimal) string {
	f, _ := strconv.ParseFloat(FixedString(value, 2), 64)
	return formatNumber(f, 2, 2) + currencyUnit
}

// formatNumber is Intl.NumberFormat('pl-PL') with the fraction digits given:
// the shortest form of the number rounded half away from zero, grouped by
// no-break spaces from five integer digits, and the sign of a negative value
// kept when it rounds to zero.
func formatNumber(f float64, minDigits, maxDigits int32) string {
	negative := math.Signbit(f)
	d := decimal.RequireFromString(strconv.FormatFloat(math.Abs(f), 'f', -1, 64)).Round(maxDigits)
	text := d.StringFixed(maxDigits)
	integer, fraction, _ := strings.Cut(text, ".")
	fraction = strings.TrimRight(fraction, "0")
	if missing := int(minDigits) - len(fraction); missing > 0 {
		fraction += strings.Repeat("0", missing)
	}
	if len(integer) >= minGroupDigit {
		var grouped []string
		for len(integer) > groupSize {
			grouped = append([]string{integer[len(integer)-groupSize:]}, grouped...)
			integer = integer[:len(integer)-groupSize]
		}
		integer = strings.Join(append([]string{integer}, grouped...), nbsp)
	}
	out := integer
	if fraction != "" {
		out += "," + fraction
	}
	if negative {
		out = "-" + out
	}
	return out
}
