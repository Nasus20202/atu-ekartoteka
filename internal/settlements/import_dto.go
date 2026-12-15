package settlements

// EncodedFile is an uploaded file: gzipped content in base64.
type EncodedFile struct {
	_       struct{} `description:"One uploaded file sent as base64 (after gzip), with its name."`
	Name    string   `json:"name" description:"Display name of the record (association, account or meter); never empty in a complete record." example:"Jan Kowalski" required:"true"`
	Content string   `json:"content" example:"H4sIAAAAAAAAAwtJLUktLskvLSpOzcwpzUjMS8xPVVBI0QAA" required:"true" description:"The file content, base64-encoded."`
}

// Confirmation is an admin's confirmation of one record.
type Confirmation struct {
	_      struct{}           `description:"Admin confirmation of one preview finding, by key and reason."`
	Key    string             `json:"key" description:"Machine key of this entry: the field, period or sort key it refers to; never empty." example:"billing-period-202501" required:"true"`
	Reason ConfirmationReason `json:"reason" enum:"owner-annotation,replace" example:"owner-annotation" required:"true" description:"Why the document needs a confirmation before it is stored: owner-annotation or replace."`
}

// PreviewRecordDTO is one record of the preview.
type PreviewRecordDTO struct {
	_                   struct{}             `description:"One parsed settlement record of a preview, matched to an apartment and owner annotations."`
	Key                 string               `json:"key" description:"Machine key of this entry: the field, period or sort key it refers to; never empty." example:"billing-period-202501" required:"true"`
	ApartmentExternalID *string              `json:"apartmentExternalId" description:"External identifier of the apartment in the legacy export (the lok key); empty when the record is not matched to an apartment." example:"A-1042" required:"true"`
	ApartmentLabel      string               `json:"apartmentLabel" description:"Human-readable label of the apartment (its address), as printed or exported; never empty." example:"Lipowa 5/1" required:"true"`
	PrintedOwner        string               `json:"printedOwner" description:"Owner name printed on the settlement document; matched against apartment owners during import." example:"Jan Kowalski" required:"true"`
	MatchedOwner        *string              `json:"matchedOwner" description:"Owner annotation matched on the printout for this apartment; empty when the printout names no owner." example:"Jan Kowalski" required:"true"`
	PeriodFrom          string               `json:"periodFrom" example:"2025-01-01" required:"true" description:"First day of the record's period, as YYYY-MM-DD."`
	PeriodTo            string               `json:"periodTo" example:"2025-01-01" required:"true" description:"Last day of the record's period, as YYYY-MM-DD."`
	TotalAmount         string               `json:"totalAmount" description:"Total amount in PLN as a decimal string; positive is charged, except on payment summaries where positive means paid by the tenant." example:"1250.00" required:"true"`
	Status              RecordStatus         `json:"status" enum:"new,changed,unchanged,blocked" required:"true" description:"What the import does with the record: new, changed, unchanged or blocked." example:"new"`
	Confirmations       []ConfirmationReason `json:"confirmations" required:"true" description:"Confirmations the record needs before it can be stored; empty when none are needed."`
}

// PreviewFileDTO is one file of the preview.
type PreviewFileDTO struct {
	_            struct{}           `description:"Parsed preview of one uploaded printout file, with records and warnings."`
	FileName     string             `json:"fileName" description:"Name of the uploaded printout file, for example 'rozliczenie-2025.pdf'." example:"rozliczenie-2025.pdf" required:"true"`
	DocumentType *DocumentType      `json:"documentType" description:"Kind of settlement document: utility (media) or annual (yearly rozliczenie)." example:"utility" required:"true"`
	Errors       []Issue            `json:"errors" description:"Errors found while processing, in the order they occurred; empty when there were none." required:"true"`
	Warnings     []Issue            `json:"warnings" description:"Non-blocking findings for this file or document, in the order they occurred; empty when there were none." required:"true"`
	Records      []PreviewRecordDTO `json:"records" description:"Settlement records parsed from the document, in printout order; empty for an unreadable document." required:"true"`
}

// PreviewResponse is the body of the preview endpoint.
type PreviewResponse struct {
	_     struct{}         `description:"Preview of a settlement import without writing: parsed records, findings and removals."`
	Files []PreviewFileDTO `json:"files" required:"true" description:"Preview of each uploaded file, in upload order."`
	// Removals counts the stored settlements a clean import would remove; 0
	// otherwise.
	Removals int `json:"removals" description:"Charge removals the import would perform, grouped per association and period; empty when nothing would be removed." example:"3" required:"true"`
}

// ImportStats count what an import wrote of one file.
type ImportStats struct {
	_         struct{} `description:"Per-file import counts: imported, created, updated, unchanged and removed records."`
	Created   int      `json:"created" description:"Number of records created by the import or action; a count, never negative." example:"3" required:"true"`
	Updated   int      `json:"updated" description:"Number of records updated by the import; a count, never negative." example:"3" required:"true"`
	Unchanged int      `json:"unchanged" description:"Number of records the import found unchanged; a count, never negative." example:"3" required:"true"`
}

// ImportFileDTO is one file of the import result.
type ImportFileDTO struct {
	_        struct{}    `description:"Import outcome of one uploaded printout file with its statistics and warnings."`
	FileName string      `json:"fileName" description:"Name of the uploaded printout file, for example 'rozliczenie-2025.pdf'." example:"rozliczenie-2025.pdf" required:"true"`
	Imported bool        `json:"imported" description:"Number of documents (or lines) imported from this file; a count, never negative." example:"true" required:"true"`
	Stats    ImportStats `json:"stats" description:"Import statistics of the file (counts of created, updated and unchanged records); see ImportStats." required:"true"`
	Errors   []Issue     `json:"errors" description:"Errors found while processing, in the order they occurred; empty when there were none." required:"true"`
	Warnings []Issue     `json:"warnings" description:"Non-blocking findings for this file or document, in the order they occurred; empty when there were none." required:"true"`
}

// ImportResponse is the body of the import endpoint.
type ImportResponse struct {
	_       struct{}        `description:"Result of a settlement import: per-file statistics, removals and findings."`
	Success bool            `json:"success" description:"True when the whole batch (or file) was processed without a blocking error." example:"true" required:"true"`
	Files   []ImportFileDTO `json:"files" required:"true" description:"Outcome of each uploaded file, in upload order."`
	// Removed counts the stored settlements a clean import removed; 0
	// otherwise.
	Removed int `json:"removed" description:"Number of stored records removed by the import; a count, never negative." example:"3" required:"true"`
}

// FileIssues splits the findings of a file and its records by severity,
// file findings first.
func FileIssues(file CheckedFile) (errors, warnings []Issue) {
	errors, warnings = []Issue{}, []Issue{}
	all := append([]Issue{}, file.Issues...)
	for _, r := range file.Records {
		all = append(all, r.Issues...)
	}
	for _, i := range all {
		switch i.Severity {
		case SeverityError:
			errors = append(errors, i)
		case SeverityWarning:
			warnings = append(warnings, i)
		}
	}
	return errors, warnings
}

// ToPreviewFile maps a checked file to the preview the browser shows.
func ToPreviewFile(file CheckedFile) PreviewFileDTO {
	errors, warnings := FileIssues(file)
	records := make([]PreviewRecordDTO, len(file.Records))
	for i, r := range file.Records {
		var external, owner *string
		if r.Apartment != nil {
			external, owner = StringPtr(r.Apartment.ExternalApartmentID), r.Apartment.Owner
		}
		h := r.Header()
		confirmations := r.Confirmations
		if confirmations == nil {
			confirmations = []ConfirmationReason{}
		}
		records[i] = PreviewRecordDTO{
			Key: r.Key, ApartmentExternalID: external, ApartmentLabel: r.ApartmentLabel,
			PrintedOwner: h.PrintedOwner, MatchedOwner: owner, PeriodFrom: h.PeriodFrom, PeriodTo: h.PeriodTo,
			TotalAmount: FixedString(r.TotalAmount(), 2), Status: r.Status, Confirmations: confirmations,
		}
	}
	return PreviewFileDTO{FileName: file.FileName, DocumentType: file.DocumentType, Errors: errors, Warnings: warnings, Records: records}
}
