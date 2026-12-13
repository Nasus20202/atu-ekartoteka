package settlements

// EncodedFile is an uploaded file: gzipped content in base64.
type EncodedFile struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

// Confirmation is an admin's confirmation of one record.
type Confirmation struct {
	Key    string             `json:"key"`
	Reason ConfirmationReason `json:"reason"`
}

// PreviewRecordDTO is one record of the preview.
type PreviewRecordDTO struct {
	Key                 string               `json:"key"`
	ApartmentExternalID *string              `json:"apartmentExternalId"`
	ApartmentLabel      string               `json:"apartmentLabel"`
	PrintedOwner        string               `json:"printedOwner"`
	MatchedOwner        *string              `json:"matchedOwner"`
	PeriodFrom          string               `json:"periodFrom"`
	PeriodTo            string               `json:"periodTo"`
	TotalAmount         string               `json:"totalAmount"`
	Status              RecordStatus         `json:"status"`
	Confirmations       []ConfirmationReason `json:"confirmations"`
}

// PreviewFileDTO is one file of the preview.
type PreviewFileDTO struct {
	FileName     string             `json:"fileName"`
	DocumentType *DocumentType      `json:"documentType"`
	Errors       []Issue            `json:"errors"`
	Warnings     []Issue            `json:"warnings"`
	Records      []PreviewRecordDTO `json:"records"`
}

// PreviewResponse is the body of the preview endpoint.
type PreviewResponse struct {
	Files []PreviewFileDTO `json:"files"`
	// Removals counts the stored settlements a clean import would remove; 0
	// otherwise.
	Removals int `json:"removals"`
}

// ImportStats count what an import wrote of one file.
type ImportStats struct {
	Created   int `json:"created"`
	Updated   int `json:"updated"`
	Unchanged int `json:"unchanged"`
}

// ImportFileDTO is one file of the import result.
type ImportFileDTO struct {
	FileName string      `json:"fileName"`
	Imported bool        `json:"imported"`
	Stats    ImportStats `json:"stats"`
	Errors   []Issue     `json:"errors"`
	Warnings []Issue     `json:"warnings"`
}

// ImportResponse is the body of the import endpoint.
type ImportResponse struct {
	Success bool            `json:"success"`
	Files   []ImportFileDTO `json:"files"`
	// Removed counts the stored settlements a clean import removed; 0
	// otherwise.
	Removed int `json:"removed"`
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
