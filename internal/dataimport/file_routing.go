package dataimport

import (
	"fmt"
	"strings"
)

// FileField names the slot of ImportFileGroup a file goes to.
type FileField string

// The file slots.
const (
	FieldLok                FileField = "lokFiles"
	FieldCharges            FileField = "chargesFiles"
	FieldNotifications      FileField = "notificationsFiles"
	FieldPayments           FileField = "paymentsFiles"
	FieldApartmentsWmb      FileField = "apartmentsWmbFiles"
	FieldChargesWmb         FileField = "chargesWmbFiles"
	FieldNotificationsWmb   FileField = "notificationsWmbFiles"
	txtExtension                      = ".txt"
	wmbExtension                      = ".wmb"
	hoaPathSeparator                  = "/"
	minHOAFilePathParts               = 2
	invalidFileStructureMsg           = "Nieprawidłowa struktura pliku: %s. Oczekiwano {ID_WSPÓLNOTY}/lok.txt"
	unknownFileMsg                    = "Nieznany plik: "
)

type prefixField struct {
	prefix string
	field  FileField
}

// Exports may carry a suffix, e.g. wplaty_2026.txt or nal_czynsz_test.txt.
var txtFilePrefixes = []prefixField{
	{"nal_czynsz", FieldCharges},
	{"pow_czynsz", FieldNotifications},
	{"wplaty", FieldPayments},
	{"lok", FieldLok},
}

// Same prefixes as the .txt files, plus the legacy charges name nalicz_ost_wys.wmb.
var wmbFilePrefixes = []prefixField{
	{"nal_czynsz", FieldChargesWmb},
	{"nalicz", FieldChargesWmb},
	{"pow_czynsz", FieldNotificationsWmb},
	{"lok", FieldApartmentsWmb},
}

func fieldFor(fileName, extension string, prefixes []prefixField) (FileField, bool) {
	name := strings.ToLower(fileName)
	if !strings.HasSuffix(name, extension) {
		return "", false
	}
	for _, candidate := range prefixes {
		if strings.HasPrefix(name, candidate.prefix) {
			return candidate.field, true
		}
	}
	return "", false
}

// TxtFileField is the slot of a data file name, if it is one.
func TxtFileField(fileName string) (FileField, bool) {
	return fieldFor(fileName, txtExtension, txtFilePrefixes)
}

// WmbFileField is the slot of a WMB file name, if it is one.
func WmbFileField(fileName string) (FileField, bool) {
	return fieldFor(fileName, wmbExtension, wmbFilePrefixes)
}

// IsKnownFile reports a data file or any .wmb file.
func IsKnownFile(fileName string) bool {
	_, txt := TxtFileField(fileName)
	return txt || strings.HasSuffix(strings.ToLower(fileName), wmbExtension)
}

// Add appends a file to its slot.
func (g *ImportFileGroup) Add(field FileField, file File) {
	slots := map[FileField]*[]File{
		FieldLok: &g.LokFiles, FieldCharges: &g.ChargesFiles,
		FieldNotifications: &g.NotificationsFiles, FieldPayments: &g.PaymentsFiles,
		FieldApartmentsWmb: &g.ApartmentsWmbFiles, FieldChargesWmb: &g.ChargesWmbFiles,
		FieldNotificationsWmb: &g.NotificationsWmbFiles,
	}
	slot := slots[field]
	*slot = append(*slot, file)
}

// HOAFiles is the file group of one HOA folder.
type HOAFiles struct {
	HoaID string
	Group *ImportFileGroup
}

// GroupFilesByHOA sorts uploaded files into the folders of their HOAs, in the
// order the folders first appear (the order of the old Map). Files that cannot
// be placed become file errors.
func GroupFilesByHOA(files []File, errors *[]ImportError) []HOAFiles {
	groups := []HOAFiles{}
	index := map[string]int{}

	for _, file := range files {
		name := file.Name
		pathParts := strings.Split(name, hoaPathSeparator)
		if len(pathParts) < minHOAFilePathParts {
			*errors = append(*errors, fileError(name, fmt.Sprintf(invalidFileStructureMsg, name)))
			continue
		}
		fileName := pathParts[len(pathParts)-1]
		hoaID := pathParts[len(pathParts)-2]

		txtField, isTxt := TxtFileField(fileName)
		wmbField, isWmb := WmbFileField(fileName)
		if !isWmb && !isTxt && !IsKnownFile(fileName) {
			*errors = append(*errors, fileError(name, unknownFileMsg+fileName))
			continue
		}

		position, ok := index[hoaID]
		if !ok {
			position = len(groups)
			index[hoaID] = position
			groups = append(groups, HOAFiles{HoaID: hoaID, Group: &ImportFileGroup{}})
		}
		switch {
		case isWmb:
			groups[position].Group.Add(wmbField, file)
		case isTxt:
			groups[position].Group.Add(txtField, file)
		}
	}

	return groups
}

func fileError(file, message string) ImportError {
	return ImportError{Kind: ErrorFileError, File: &file, Message: message}
}
