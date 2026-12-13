package usecase

import (
	"context"
	"fmt"

	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/parse"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/dec"
)

type validCharge struct {
	entry       parse.ChargeEntry
	apartmentID string
}

// chargeRow is the stored row of a nal_czynsz.txt entry.
func chargeRow(entry parse.ChargeEntry, apartmentID string) (charges.Charge, error) {
	lineNo, err := int32Number(entry.LineNo)
	if err != nil {
		return charges.Charge{}, err
	}
	dateFrom, err := dateTime(entry.DateFrom)
	if err != nil {
		return charges.Charge{}, err
	}
	dateTo, err := dateTime(entry.DateTo)
	if err != nil {
		return charges.Charge{}, err
	}
	quantity := storedDecimal(entry.Quantity)
	unitPrice := storedDecimal(entry.UnitPrice)
	total := storedDecimal(entry.TotalAmount)
	return charges.Charge{
		ExternalLineNo: int(lineNo), ApartmentID: apartmentID,
		DateFrom: dateFrom, DateTo: dateTo, Period: entry.Period, Description: entry.Description,
		Quantity: quantity, Unit: entry.Unit, UnitPrice: unitPrice, TotalAmount: total,
	}, nil
}

func chargeChanged(existing, row charges.Charge) bool {
	return !existing.DateFrom.Equal(row.DateFrom) || !existing.DateTo.Equal(row.DateTo) ||
		existing.Description != row.Description || !dec.EqualsStored(existing.Quantity, row.Quantity) ||
		existing.Unit != row.Unit || !dec.EqualsStored(existing.UnitPrice, row.UnitPrice) ||
		!dec.EqualsStored(existing.TotalAmount, row.TotalAmount)
}

func chargeKey(apartmentID, period string, lineNo int) string {
	return fmt.Sprintf("%s|%s|%d", apartmentID, period, lineNo)
}

// importCharges upserts the nal_czynsz.txt entries, prunes the lines the file
// no longer contains for its apartment and period pairs, and reports each
// removal as a warning.
func (s *Service) importCharges(ctx context.Context, q database.Querier, apartmentMap map[string]string, entries []parse.ChargeEntry, result *dataimport.HOAImportResult) error {
	valid := []validCharge{}
	apartmentIDs := map[string]bool{}
	periods := map[string]bool{}
	lineNos := map[int32]bool{}
	for _, entry := range entries {
		apartmentID, ok := apartmentMap[dataimport.ApartmentKey(entry.ID, entry.ApartmentExternalID)]
		if !ok {
			continue
		}
		valid = append(valid, validCharge{entry: entry, apartmentID: apartmentID})
		apartmentIDs[apartmentID] = true
		periods[entry.Period] = true
		if lineNo, err := int32Number(entry.LineNo); err == nil {
			lineNos[lineNo] = true
		}
	}
	result.Charges.Skipped = len(entries) - len(valid)
	if len(valid) == 0 {
		return nil
	}

	existing, err := s.Charges.ListImportCharges(ctx, q, keysOf(apartmentIDs), keysOf(periods), int32KeysOf(lineNos))
	if err != nil {
		return err
	}
	existingByKey := make(map[string]charges.Charge, len(existing))
	for _, charge := range existing {
		existingByKey[chargeKey(charge.ApartmentID, charge.Period, charge.ExternalLineNo)] = charge
	}

	toCreate := []charges.Charge{}
	toUpdate := []charges.Charge{}
	for _, item := range valid {
		row, err := chargeRow(item.entry, item.apartmentID)
		if err != nil {
			return err
		}
		if current, ok := existingByKey[chargeKey(row.ApartmentID, row.Period, row.ExternalLineNo)]; ok {
			if chargeChanged(current, row) {
				row.ID = current.ID
				toUpdate = append(toUpdate, row)
			}
		} else {
			toCreate = append(toCreate, row)
		}
	}
	if len(toCreate) > 0 {
		if err := s.Charges.CreateImportCharges(ctx, q, toCreate); err != nil {
			return err
		}
		result.Charges.Created = len(toCreate)
	}
	for _, row := range toUpdate {
		if err := s.Charges.UpdateImportCharge(ctx, q, row); err != nil {
			return err
		}
		result.Charges.Updated++
	}
	return s.pruneStaleCharges(ctx, q, valid, result)
}

type chargePair struct {
	apartmentID         string
	apartmentExternalID string
	period              string
	lines               map[int]bool
}

func (s *Service) pruneStaleCharges(ctx context.Context, q database.Querier, valid []validCharge, result *dataimport.HOAImportResult) error {
	pairs := []*chargePair{}
	byKey := map[string]*chargePair{}
	for _, item := range valid {
		key := item.apartmentID + "|" + item.entry.Period
		pair := byKey[key]
		if pair == nil {
			pair = &chargePair{apartmentID: item.apartmentID, apartmentExternalID: item.entry.ApartmentExternalID, period: item.entry.Period, lines: map[int]bool{}}
			byKey[key] = pair
			pairs = append(pairs, pair)
		}
		pair.lines[item.entry.LineNo] = true
	}
	apartmentIDs := make([]string, len(pairs))
	periods := make([]string, len(pairs))
	for i, pair := range pairs {
		apartmentIDs[i] = pair.apartmentID
		periods[i] = pair.period
	}
	stored, err := s.Charges.ListChargesForPairs(ctx, q, apartmentIDs, periods)
	if err != nil {
		return err
	}
	stale := []charges.Charge{}
	for _, charge := range stored {
		pair := byKey[charge.ApartmentID+"|"+charge.Period]
		if pair != nil && !pair.lines[charge.ExternalLineNo] {
			stale = append(stale, charge)
		}
	}
	if len(stale) == 0 {
		return nil
	}
	ids := make([]string, len(stale))
	for i, charge := range stale {
		ids[i] = charge.ID
	}
	if _, err := s.Charges.DeleteChargesByIDs(ctx, q, ids); err != nil {
		return err
	}
	result.Charges.Deleted += len(stale)
	for _, charge := range stale {
		pair := byKey[charge.ApartmentID+"|"+charge.Period]
		period := charge.Period
		lineNo := charge.ExternalLineNo
		result.Warnings = append(result.Warnings, dataimport.ImportWarning{
			Kind:                dataimport.WarningChargesRemoved,
			ApartmentExternalID: pair.apartmentExternalID,
			Period:              &period,
			LineNo:              &lineNo,
			Message: fmt.Sprintf("Usunięto naliczenie „%s” (kwota %s): brak w nal_czynsz.txt",
				charge.Description, charge.TotalAmount.StringFixed(2)),
		})
	}
	return nil
}

func keysOf(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	return keys
}

func int32KeysOf(set map[int32]bool) []int32 {
	keys := make([]int32, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	return keys
}
