package usecase

import (
	"context"
	"fmt"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/parse"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/dec"
	sharedpayments "github.com/nasus20202/atu-ekartoteka/internal/shared/payments"
)

type validPayment struct {
	entry       parse.PaymentEntry
	apartmentID string
}

// paymentRow is the stored row of a wplaty.txt entry.
func paymentRow(entry parse.PaymentEntry, apartmentID string) (payments.ImportedPayment, error) {
	year, err := int32Number(entry.Year)
	if err != nil {
		return payments.ImportedPayment{}, err
	}
	dateFrom, err := dateTime(entry.DateFrom)
	if err != nil {
		return payments.ImportedPayment{}, err
	}
	dateTo, err := dateTime(entry.DateTo)
	if err != nil {
		return payments.ImportedPayment{}, err
	}
	debt := storedDecimal(entry.OpeningDebt)
	surplus := storedDecimal(entry.OpeningSurplus)
	balance := storedDecimal(entry.OpeningBalance)
	closing := storedDecimal(entry.ClosingBalance)
	monthlyPayments, err := storedMonths(entry.MonthlyPayments)
	if err != nil {
		return payments.ImportedPayment{}, err
	}
	monthlyCharges, err := storedMonths(entry.MonthlyCharges)
	if err != nil {
		return payments.ImportedPayment{}, err
	}
	return payments.ImportedPayment{
		ApartmentID: apartmentID, Year: int(year), DateFrom: dateFrom, DateTo: dateTo,
		OpeningDebt: debt, OpeningSurplus: surplus, OpeningBalance: balance, LegacyClosingBalance: closing,
		MonthlyPayments: monthlyPayments, LegacyMonthlyCharges: monthlyCharges,
	}, nil
}

func monthsChanged(existing, row sharedpayments.Months) bool {
	for i := range sharedpayments.MonthsInYear {
		if !dec.EqualsStored(existing[i], row[i]) {
			return true
		}
	}
	return false
}

func paymentChanged(existing, row payments.ImportedPayment) bool {
	return !existing.DateFrom.Equal(row.DateFrom) || !existing.DateTo.Equal(row.DateTo) ||
		!dec.EqualsStored(existing.OpeningDebt, row.OpeningDebt) ||
		!dec.EqualsStored(existing.OpeningSurplus, row.OpeningSurplus) ||
		!dec.EqualsStored(existing.OpeningBalance, row.OpeningBalance) ||
		!dec.EqualsStored(existing.LegacyClosingBalance, row.LegacyClosingBalance) ||
		monthsChanged(existing.MonthlyPayments, row.MonthlyPayments) ||
		monthsChanged(existing.LegacyMonthlyCharges, row.LegacyMonthlyCharges)
}

func paymentKey(apartmentID string, year int) string {
	return fmt.Sprintf("%s|%d", apartmentID, year)
}

// importPayments upserts the wplaty.txt entries.
func (s *Service) importPayments(ctx context.Context, q database.Querier, apartmentMap map[string]string, entries []parse.PaymentEntry, result *dataimport.HOAImportResult) error {
	valid := []validPayment{}
	apartmentIDs := map[string]bool{}
	years := map[int32]bool{}
	for _, entry := range entries {
		apartmentID, ok := apartmentMap[dataimport.ApartmentKey(entry.ExternalID, entry.ApartmentCode)]
		if !ok {
			continue
		}
		valid = append(valid, validPayment{entry: entry, apartmentID: apartmentID})
		apartmentIDs[apartmentID] = true
		if year, err := int32Number(entry.Year); err == nil {
			years[year] = true
		}
	}
	result.Payments.Skipped = len(entries) - len(valid)
	if len(valid) == 0 {
		return nil
	}

	existing, err := s.Payments.ListImportPayments(ctx, q, keysOf(apartmentIDs), int32KeysOf(years))
	if err != nil {
		return err
	}
	existingByKey := make(map[string]payments.ImportedPayment, len(existing))
	for _, payment := range existing {
		existingByKey[paymentKey(payment.ApartmentID, payment.Year)] = payment
	}

	toCreate := []payments.ImportedPayment{}
	toUpdate := []payments.ImportedPayment{}
	for _, item := range valid {
		row, err := paymentRow(item.entry, item.apartmentID)
		if err != nil {
			return err
		}
		if current, ok := existingByKey[paymentKey(row.ApartmentID, row.Year)]; ok {
			if paymentChanged(current, row) {
				row.ID = current.ID
				toUpdate = append(toUpdate, row)
			}
		} else {
			toCreate = append(toCreate, row)
		}
	}
	if len(toCreate) > 0 {
		if err := s.Payments.CreateImportPayments(ctx, q, toCreate); err != nil {
			return err
		}
		result.Payments.Created = len(toCreate)
	}
	for _, row := range toUpdate {
		if err := s.Payments.UpdateImportPayment(ctx, q, row); err != nil {
			return err
		}
		result.Payments.Updated++
	}
	return nil
}
