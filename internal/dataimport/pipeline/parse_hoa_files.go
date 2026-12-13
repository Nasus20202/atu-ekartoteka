package pipeline

import (
	"strconv"
	"time"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/parse"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
)

// NotificationData is the merged pow_czynsz files with the header and footer
// of the first file that has a header (nil when none has).
type NotificationData struct {
	Entries []parse.NotificationEntry
	Header  []string
	Footer  []string
}

// ParsedHOAFiles is one HOA's parsed and merged files. A nil ChargeEntries,
// Notifications or Payments means the HOA sent no file of that kind; an empty
// non-nil slice means empty files, which still run the checks.
type ParsedHOAFiles struct {
	Apartments      []parse.ApartmentEntry
	ChargeEntries   []parse.ChargeEntry
	Notifications   *NotificationData
	Payments        []parse.PaymentEntry
	DuplicateErrors []dataimport.ImportErrorItem
}

// ChargeKey identifies a nal_czynsz row across files.
func ChargeKey(e parse.ChargeEntry) string {
	return dataimport.ApartmentKey(e.ID, e.ApartmentExternalID) + "|" + e.Period + "|" + strconv.Itoa(e.LineNo)
}

// ApartmentFileKey is the owner#apartment identity of a lok row.
func ApartmentFileKey(e parse.ApartmentEntry) string {
	return dataimport.ApartmentKey(e.ExternalOwnerID, e.ExternalApartmentID)
}

// NotificationKey identifies a pow_czynsz row.
func NotificationKey(e parse.NotificationEntry) string {
	return dataimport.ApartmentKey(e.ExternalID, e.ApartmentCode) + "|" + strconv.Itoa(e.LineNo)
}

// PaymentKey identifies a wplaty row.
func PaymentKey(e parse.PaymentEntry) string {
	return dataimport.ApartmentKey(e.ExternalID, e.ApartmentCode) + "|" + strconv.Itoa(e.Year)
}

// ParseHOAFiles parses and merges one HOA's files and records the totals and
// WMB dates on the result. An unreadable amount, line number or share in any
// file fails the HOA with the parser's error, before anything is stored.
func ParseHOAFiles(group dataimport.ImportFileGroup, result *dataimport.HOAImportResult, logger *zap.Logger) (ParsedHOAFiles, error) {
	parsed := ParsedHOAFiles{DuplicateErrors: []dataimport.ImportErrorItem{}}

	lok, err := parseFiles(group.LokFiles, func(content []byte) ([]parse.ApartmentEntry, error) {
		entries, err := parse.Apartments(content)
		if err != nil {
			return nil, err
		}
		return parse.UniqueApartments(entries), nil
	})
	if err != nil {
		return ParsedHOAFiles{}, err
	}
	apartments := MergeParsedFiles(lok, ApartmentFileKey)
	parsed.DuplicateErrors = append(parsed.DuplicateErrors, apartments.Errors...)
	parsed.Apartments = apartments.Entries
	result.Apartments.Total = len(parsed.Apartments)

	if len(group.ChargesFiles) > 0 {
		files, err := parseFiles(group.ChargesFiles, func(content []byte) ([]parse.ChargeEntry, error) {
			return parse.Charges(content, logger)
		})
		if err != nil {
			return ParsedHOAFiles{}, err
		}
		charges := MergeParsedFiles(files, ChargeKey)
		parsed.DuplicateErrors = append(parsed.DuplicateErrors, charges.Errors...)
		parsed.ChargeEntries = charges.Entries
		result.Charges = &dataimport.EntityStats{Total: len(charges.Entries)}
	}

	if len(group.NotificationsFiles) > 0 {
		data, errors, err := parseNotificationFiles(group.NotificationsFiles)
		if err != nil {
			return ParsedHOAFiles{}, err
		}
		parsed.DuplicateErrors = append(parsed.DuplicateErrors, errors...)
		parsed.Notifications = data
		result.Notifications = &dataimport.EntityStats{Total: len(data.Entries)}
	}

	if len(group.PaymentsFiles) > 0 {
		files, err := parseFiles(group.PaymentsFiles, parse.Payments)
		if err != nil {
			return ParsedHOAFiles{}, err
		}
		payments := MergeParsedFiles(files, PaymentKey)
		parsed.DuplicateErrors = append(parsed.DuplicateErrors, payments.Errors...)
		parsed.Payments = payments.Entries
		result.Payments = &dataimport.EntityStats{Total: len(payments.Entries)}
	}

	result.ApartmentsDataDate = wmbDateFor(group.LokFiles, group.ApartmentsWmbFiles)
	result.ChargesDataDate = wmbDateFor(group.ChargesFiles, group.ChargesWmbFiles)
	result.NotificationsDataDate = wmbDateFor(group.NotificationsFiles, group.NotificationsWmbFiles)
	return parsed, nil
}

func parseNotificationFiles(files []dataimport.File) (*NotificationData, []dataimport.ImportErrorItem, error) {
	parsed := make([]ParsedFile[parse.NotificationEntry], 0, len(files))
	data := &NotificationData{}
	for _, file := range files {
		notifications, err := parse.NotificationFile(file.Content)
		if err != nil {
			return nil, nil, err
		}
		parsed = append(parsed, ParsedFile[parse.NotificationEntry]{FileName: BaseName(file.Name), Entries: notifications.Entries})
		// Every export repeats the same HOA header and footer; keep the first one
		if data.Header == nil && len(notifications.Header) > 0 {
			data.Header, data.Footer = notifications.Header, notifications.Footer
		}
	}
	merged := MergeParsedFiles(parsed, NotificationKey)
	data.Entries = merged.Entries
	return data, merged.Errors, nil
}

// wmbDateFor is the newest valid date of the WMB files of a data type. A WMB
// date only applies to the data it describes, so it is ignored without that
// data's .txt files.
func wmbDateFor(txtFiles, wmbFiles []dataimport.File) *isotime.Time {
	if len(txtFiles) == 0 {
		return nil
	}
	var newest *time.Time
	for _, file := range wmbFiles {
		if date := parse.WmbDate(file.Content); date != nil && (newest == nil || date.After(*newest)) {
			newest = date
		}
	}
	return isotime.Ptr(newest)
}
