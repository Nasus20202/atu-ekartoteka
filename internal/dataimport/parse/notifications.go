package parse

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

// NotificationEntry is one row of pow_czynsz.txt (ChargeNotificationEntry).
type NotificationEntry struct {
	ExternalID    string          `json:"externalId"`
	ApartmentCode string          `json:"apartmentCode"`
	LineNo        int             `json:"lineNo"`
	Description   string          `json:"description"`
	Quantity      decimal.Decimal `json:"quantity"`
	Unit          string          `json:"unit"`
	UnitPrice     decimal.Decimal `json:"unitPrice"`
	TotalAmount   decimal.Decimal `json:"totalAmount"`
}

// Notifications is a parsed pow_czynsz.txt: the HOA header and footer lines
// and the entries. Header and Footer are never nil.
type Notifications struct {
	Entries []NotificationEntry `json:"entries"`
	Header  []string            `json:"header"`
	Footer  []string            `json:"footer"`
}

const notificationFields = 8

// NotificationFile reads pow_czynsz.txt. Two standalone "#" lines separate
// the header (before the first), the footer (between them) and the entries.
// A row with an unreadable amount or line number fails the whole file;
// amounts fail with a *dataimport.DecimalError.
func NotificationFile(content []byte) (Notifications, error) {
	result := Notifications{Entries: []NotificationEntry{}, Header: []string{}, Footer: []string{}}
	separatorCount := 0

	for _, line := range SplitLines(Decode(content)) {
		trimmed := strings.TrimSpace(line)
		hasSeparator := strings.Contains(trimmed, fieldSeparator)
		switch {
		case trimmed == fieldSeparator:
			separatorCount++
			continue
		case separatorCount == 0:
			if trimmed != "" {
				result.Header = append(result.Header, trimmed)
			}
			continue
		case separatorCount == 1 && !hasSeparator:
			if trimmed != "" {
				result.Footer = append(result.Footer, trimmed)
			}
			continue
		case !hasSeparator:
			continue
		}

		parts := trimAll(strings.Split(trimmed, fieldSeparator))
		if len(parts) < notificationFields {
			continue
		}
		lineNo, err := strconv.Atoi(parts[2])
		if err != nil {
			return Notifications{}, fmt.Errorf("invalid notification line number %q in pow_czynsz.txt", parts[2])
		}
		quantity, err := DecimalValue(parts[4])
		if err != nil {
			return Notifications{}, err
		}
		unitPrice, err := DecimalValue(parts[6])
		if err != nil {
			return Notifications{}, err
		}
		totalAmount, err := DecimalValue(parts[7])
		if err != nil {
			return Notifications{}, err
		}
		result.Entries = append(result.Entries, NotificationEntry{
			ExternalID:    parts[0],
			ApartmentCode: parts[1],
			LineNo:        lineNo,
			Description:   parts[3],
			Quantity:      quantity,
			Unit:          parts[5],
			UnitPrice:     unitPrice,
			TotalAmount:   totalAmount,
		})
	}

	return result, nil
}
