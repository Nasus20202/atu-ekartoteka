package usecase

import (
	"context"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/parse"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
)

// startOfUTCDay is the start of the UTC day that now falls on.
func startOfUTCDay(now time.Time) time.Time {
	return time.Date(now.UTC().Year(), now.UTC().Month(), now.UTC().Day(), 0, 0, 0, 0, time.UTC)
}

// ownershipEnded reports an owner whose period ended on or before the import day.
func ownershipEnded(validTo *time.Time, now time.Time) bool {
	return validTo != nil && !validTo.After(startOfUTCDay(now))
}

func apartmentMapOf(list []apartments.Apartment) map[string]string {
	aptMap := make(map[string]string, len(list))
	for _, apt := range list {
		aptMap[dataimport.ApartmentKey(apt.ExternalOwnerID, apt.ExternalApartmentID)] = apt.ID
	}
	return aptMap
}

// apartmentRow is the stored row of a lok.txt entry.
func apartmentRow(entry parse.ApartmentEntry, hoaID string, now time.Time) apartments.Apartment {
	numerator := entry.ShareNumerator
	denominator := entry.ShareDenominator
	return apartments.Apartment{
		ExternalOwnerID: entry.ExternalOwnerID, ExternalApartmentID: entry.ExternalApartmentID,
		Owner: strPtr(entry.Owner), Email: strPtr(entry.Email), Address: strPtr(entry.Address),
		Building: strPtr(entry.Building), Number: entry.Number, PostalCode: strPtr(entry.PostalCode),
		City: strPtr(entry.City), ShareNumerator: &numerator, ShareDenominator: &denominator,
		ValidFrom: entry.ValidFrom, ValidTo: entry.ValidTo,
		IsActive: !ownershipEnded(entry.ValidTo, now), HomeownersAssociationID: hoaID,
	}
}

func strPtrChanged(existing *string, entry string) bool {
	if entry == "" {
		return existing != nil
	}
	return existing == nil || *existing != entry
}

func timePtrChanged(existing, entry *time.Time) bool {
	if existing == nil || entry == nil {
		return existing != entry
	}
	return !existing.Equal(*entry)
}

func floatPtrChanged(existing *float64, entry float64) bool {
	return existing == nil || *existing != entry
}

// apartmentChanged port hasApartmentChanged.
func apartmentChanged(existing apartments.Apartment, entry parse.ApartmentEntry, hoaID string, now time.Time) bool {
	return strPtrChanged(existing.Owner, entry.Owner) ||
		strPtrChanged(existing.Email, entry.Email) ||
		strPtrChanged(existing.Address, entry.Address) ||
		strPtrChanged(existing.Building, entry.Building) ||
		existing.Number != entry.Number ||
		strPtrChanged(existing.PostalCode, entry.PostalCode) ||
		strPtrChanged(existing.City, entry.City) ||
		floatPtrChanged(existing.ShareNumerator, entry.ShareNumerator) ||
		floatPtrChanged(existing.ShareDenominator, entry.ShareDenominator) ||
		timePtrChanged(existing.ValidFrom, entry.ValidFrom) ||
		timePtrChanged(existing.ValidTo, entry.ValidTo) ||
		existing.IsActive != !ownershipEnded(entry.ValidTo, now) ||
		existing.HomeownersAssociationID != hoaID
}

// importApartments upserts the lok.txt entries and deactivates the apartments
// missing from the file; it returns the legacy-key to id map of the HOA.
func (s *Service) importApartments(ctx context.Context, q database.Querier, hoaID string, entries []parse.ApartmentEntry, result *dataimport.HOAImportResult, now time.Time) (map[string]string, error) {
	existing, err := s.Apartments.ListImportApartments(ctx, q, hoaID)
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return apartmentMapOf(existing), nil
	}

	existingByKey := make(map[string]apartments.Apartment, len(existing))
	for _, apt := range existing {
		existingByKey[dataimport.ApartmentKey(apt.ExternalOwnerID, apt.ExternalApartmentID)] = apt
	}
	keysInFile := map[string]bool{}
	toCreate := []apartments.Apartment{}
	toUpdate := []apartments.Apartment{}
	for _, entry := range entries {
		key := dataimport.ApartmentKey(entry.ExternalOwnerID, entry.ExternalApartmentID)
		keysInFile[key] = true
		row := apartmentRow(entry, hoaID, now)
		if apt, ok := existingByKey[key]; ok {
			if apartmentChanged(apt, entry, hoaID, now) {
				row.ID = apt.ID
				toUpdate = append(toUpdate, row)
			}
		} else {
			toCreate = append(toCreate, row)
		}
	}

	if len(toCreate) > 0 {
		if err := s.Apartments.CreateImportApartments(ctx, q, toCreate); err != nil {
			return nil, err
		}
		result.Apartments.Created = len(toCreate)
	}
	for _, row := range toUpdate {
		if err := s.Apartments.UpdateImportApartment(ctx, q, row); err != nil {
			return nil, err
		}
		result.Apartments.Updated++
	}

	toDeactivate := []string{}
	for _, apt := range existing {
		key := dataimport.ApartmentKey(apt.ExternalOwnerID, apt.ExternalApartmentID)
		if apt.IsActive && !keysInFile[key] {
			toDeactivate = append(toDeactivate, apt.ID)
		}
	}
	deleted, err := s.Apartments.DeactivateImportApartments(ctx, q, toDeactivate)
	if err != nil {
		return nil, err
	}
	result.Apartments.Deleted = int(deleted)

	if len(toCreate) > 0 {
		fresh, err := s.Apartments.ListImportApartments(ctx, q, hoaID)
		if err != nil {
			return nil, err
		}
		return apartmentMapOf(fresh), nil
	}
	return apartmentMapOf(existing), nil
}
