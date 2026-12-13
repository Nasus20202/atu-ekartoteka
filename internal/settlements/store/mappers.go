// Package store holds the SQL of the settlements.
package store

import (
	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

func toLines(rows []ListUtilityLinesRow) []settlements.StoredLine {
	lines := make([]settlements.StoredLine, len(rows))
	for i, row := range rows {
		lines[i] = settlements.StoredLine{
			ID: row.ID, Kind: settlements.LineKind(string(row.Kind)), Description: row.Description,
			DateFrom: row.DateFrom, DateTo: row.DateTo,
			Quantity: row.Quantity, UnitPrice: row.UnitPrice, Amount: row.Amount,
		}
	}
	return lines
}

func toReadings(rows []ListUtilitySettlementReadingsRow) []settlements.StoredMeterReading {
	readings := make([]settlements.StoredMeterReading, len(rows))
	for i, row := range rows {
		readings[i] = settlements.StoredMeterReading{
			ID: row.ID, Device: row.Device, SerialNumber: row.SerialNumber, Label: row.Label,
			Unit: row.Unit, StartDate: row.StartDate, StartValue: row.StartValue,
			EndDate: row.EndDate, EndValue: row.EndValue, Consumption: row.Consumption,
		}
	}
	return readings
}

func toCodeSums(rows []UtilityCodeSumsRow) []settlements.CodeSums {
	sums := make([]settlements.CodeSums, len(rows))
	for i, row := range rows {
		sums[i] = settlements.CodeSums{
			Code: row.Code, Consumption: row.Consumption, AdvanceQuantity: row.AdvanceQuantity,
			Difference: row.Difference, Amount: row.Amount,
		}
	}
	return sums
}

func toKindSums(rows []UtilityKindSumsRow) settlements.KindSums {
	var sums settlements.KindSums
	for _, row := range rows {
		switch settlements.LineKind(string(row.Kind)) {
		case settlements.LineAdvance:
			sums.AdvanceAmount = row.Amount
		case settlements.LineConsumption:
			sums.ConsumptionAmount = row.Amount
		}
	}
	if sums.AdvanceAmount.IsZero() {
		sums.AdvanceAmount = decimal.Zero
	}
	if sums.ConsumptionAmount.IsZero() {
		sums.ConsumptionAmount = decimal.Zero
	}
	return sums
}
