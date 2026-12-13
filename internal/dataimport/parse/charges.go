package parse

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
)

// ChargeEntry is one row of nal_czynsz.txt (NalCzynszEntry). The validators
// also run over charges loaded from the database in this shape.
type ChargeEntry struct {
	ID                  string          `json:"id"`
	ApartmentExternalID string          `json:"apartmentExternalId"`
	DateFrom            *isotime.Time   `json:"dateFrom"`
	DateTo              *isotime.Time   `json:"dateTo"`
	Period              string          `json:"period"`
	LineNo              int             `json:"lineNo"`
	Description         string          `json:"description"`
	Quantity            decimal.Decimal `json:"quantity"`
	Unit                string          `json:"unit"`
	UnitPrice           decimal.Decimal `json:"unitPrice"`
	TotalAmount         decimal.Decimal `json:"totalAmount"`
}

const (
	chargeFields = 11
	// A repeated apartment, period and line number gets this offset per occurrence.
	syntheticLineNoOffset = 1_000_000
)

type chargeLineKey struct{ apartment, period, lineNo string }

// Charges reads nal_czynsz.txt. Rows with fewer than 11 fields are skipped;
// an unreadable amount or line number fails the whole file. A repeated
// apartment, period and line number is kept with a synthetic line number.
func Charges(content []byte, logger *zap.Logger) ([]ChargeEntry, error) {
	entries := []ChargeEntry{}
	seen := map[chargeLineKey]int{}

	for _, line := range nonBlankLines(Decode(content)) {
		fields := trimAll(strings.Split(line, fieldSeparator))
		if len(fields) < chargeFields {
			continue
		}
		lineNoText := fields[5]
		quantity, errQuantity := DecimalValue(fields[7])
		unitPrice, errPrice := DecimalValue(fields[9])
		totalAmount, errTotal := DecimalValue(fields[10])
		if err := firstError(errQuantity, errPrice, errTotal); err != nil {
			return nil, err
		}

		originalLineNo, err := strconv.Atoi(lineNoText)
		if err != nil {
			return nil, fmt.Errorf("invalid charge line number %q in nal_czynsz.txt", lineNoText)
		}
		id, apartment, period := fields[0], fields[1], fields[4]
		key := chargeLineKey{apartment, period, strconv.Itoa(originalLineNo)}
		seenCount := seen[key]
		seen[key] = seenCount + 1

		lineNo := originalLineNo
		if seenCount > 0 {
			lineNo = originalLineNo + syntheticLineNoOffset*seenCount
			logger.Info("Duplicate charge line detected, assigned synthetic line number",
				zap.String("id", id), zap.String("apartmentExternalId", apartment), zap.String("period", period),
				zap.Any("originalLineNo", originalLineNo), zap.Any("syntheticLineNo", lineNo), zap.Int("occurrence", seenCount+1))
		}

		entries = append(entries, ChargeEntry{
			ID:                  id,
			ApartmentExternalID: apartment,
			DateFrom:            Date(fields[2]),
			DateTo:              Date(fields[3]),
			Period:              period,
			LineNo:              lineNo,
			Description:         fields[6],
			Quantity:            quantity,
			Unit:                fields[8],
			UnitPrice:           unitPrice,
			TotalAmount:         totalAmount,
		})
	}

	return entries, nil
}

func firstError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}
