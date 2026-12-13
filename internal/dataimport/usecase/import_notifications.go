package usecase

import (
	"context"
	"fmt"

	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/parse"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/pipeline"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/dec"
)

type validNotification struct {
	entry       parse.NotificationEntry
	apartmentID string
}

func notificationRow(entry parse.NotificationEntry, apartmentID string) (charges.Notification, error) {
	lineNo, err := int32Number(entry.LineNo)
	if err != nil {
		return charges.Notification{}, err
	}
	quantity := storedDecimal(entry.Quantity)
	unitPrice := storedDecimal(entry.UnitPrice)
	total := storedDecimal(entry.TotalAmount)
	return charges.Notification{
		LineNo: int(lineNo), ApartmentID: apartmentID, Description: entry.Description,
		Quantity: quantity, Unit: entry.Unit, UnitPrice: unitPrice, TotalAmount: total,
	}, nil
}

func notificationChanged(existing, row charges.Notification) bool {
	return existing.Description != row.Description || !dec.EqualsStored(existing.Quantity, row.Quantity) ||
		existing.Unit != row.Unit || !dec.EqualsStored(existing.UnitPrice, row.UnitPrice) ||
		!dec.EqualsStored(existing.TotalAmount, row.TotalAmount)
}

func notificationKey(apartmentID string, lineNo int) string {
	return fmt.Sprintf("%s|%d", apartmentID, lineNo)
}

// importNotifications stores the HOA header and footer and upserts the
// pow_czynsz.txt entries, deleting the lines the file no longer contains.
func (s *Service) importNotifications(ctx context.Context, q database.Querier, hoaID string, apartmentMap map[string]string, data *pipeline.NotificationData, result *dataimport.HOAImportResult) error {
	if err := s.Hoas.SetImportHeaderFooter(ctx, q, hoaID, joinLines(data.Header), joinLines(data.Footer)); err != nil {
		return err
	}

	valid := []validNotification{}
	for _, entry := range data.Entries {
		if apartmentID, ok := apartmentMap[dataimport.ApartmentKey(entry.ExternalID, entry.ApartmentCode)]; ok {
			valid = append(valid, validNotification{entry: entry, apartmentID: apartmentID})
		}
	}
	result.Notifications.Skipped = len(data.Entries) - len(valid)

	existing, err := s.Notifications.ListImportNotifications(ctx, q, hoaID)
	if err != nil {
		return err
	}
	inFile := map[string]bool{}
	for _, item := range valid {
		lineNo, err := int32Number(item.entry.LineNo)
		if err != nil {
			return err
		}
		inFile[notificationKey(item.apartmentID, int(lineNo))] = true
	}
	toDelete := []string{}
	for _, notification := range existing {
		if !inFile[notificationKey(notification.ApartmentID, notification.LineNo)] {
			toDelete = append(toDelete, notification.ID)
		}
	}
	if len(valid) == 0 {
		if len(toDelete) > 0 {
			if _, err := s.Notifications.DeleteNotificationsByIDs(ctx, q, toDelete); err != nil {
				return err
			}
			result.Notifications.Deleted = len(toDelete)
		}
		return nil
	}

	existingByKey := make(map[string]charges.Notification, len(existing))
	for _, notification := range existing {
		existingByKey[notificationKey(notification.ApartmentID, notification.LineNo)] = notification
	}
	toCreate := []charges.Notification{}
	toUpdate := []charges.Notification{}
	for _, item := range valid {
		row, err := notificationRow(item.entry, item.apartmentID)
		if err != nil {
			return err
		}
		if current, ok := existingByKey[notificationKey(row.ApartmentID, row.LineNo)]; ok {
			if notificationChanged(current, row) {
				row.ID = current.ID
				toUpdate = append(toUpdate, row)
			}
		} else {
			toCreate = append(toCreate, row)
		}
	}
	if len(toCreate) > 0 {
		if err := s.Notifications.CreateImportNotifications(ctx, q, toCreate); err != nil {
			return err
		}
		result.Notifications.Created = len(toCreate)
	}
	for _, row := range toUpdate {
		if err := s.Notifications.UpdateImportNotification(ctx, q, row); err != nil {
			return err
		}
		result.Notifications.Updated++
	}
	if len(toDelete) > 0 {
		if _, err := s.Notifications.DeleteNotificationsByIDs(ctx, q, toDelete); err != nil {
			return err
		}
		result.Notifications.Deleted = len(toDelete)
	}
	return nil
}
