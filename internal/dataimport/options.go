package dataimport

import "time"

// ImportOptions are the switches of one import run.
type ImportOptions struct {
	CleanImport    bool
	SkipValidation bool
	// HOA ID to the number of charge removals the admin has seen and accepts
	ConfirmedChargeRemovals map[string]int
	// Import time, used to decide which owner periods have ended; nil when unset
	Now *time.Time
}

// File is one uploaded file: its path ("HOA/lok.txt") and its bytes.
type File struct {
	Name    string
	Content []byte
}

// ImportFileGroup holds the files of one HOA. A field is nil until a file of
// its kind arrives; several files of one kind are merged.
type ImportFileGroup struct {
	LokFiles           []File
	ChargesFiles       []File
	NotificationsFiles []File
	PaymentsFiles      []File
	// Per-data-type WMB snapshot date files; the newest date among them is used
	ApartmentsWmbFiles    []File
	ChargesWmbFiles       []File
	NotificationsWmbFiles []File
}

// HOAContext identifies an HOA row during an import.
type HOAContext struct {
	ID         string
	ExternalID string
}

// ApartmentMap maps "externalOwnerId#externalApartmentId" to the apartment id.
type ApartmentMap struct {
	Map                 map[string]string
	ApartmentKeysInFile map[string]struct{}
}

// ApartmentKey is the owner#apartment identity the importers use.
func ApartmentKey(ownerID, apartmentID string) string {
	return ownerID + "#" + apartmentID
}
