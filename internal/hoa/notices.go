package hoa

// NoticeDto is an association with the header and footer of its notices.
type NoticeDto struct {
	ID         string  `json:"id"`
	ExternalID string  `json:"externalId"`
	Name       string  `json:"name"`
	Header     *string `json:"header"`
	Footer     *string `json:"footer"`
}

// ToNoticeDto maps an association to its notice DTO.
func ToNoticeDto(association HomeownersAssociation) NoticeDto {
	return NoticeDto{
		ID: association.ID, ExternalID: association.ExternalID, Name: association.Name,
		Header: association.Header, Footer: association.Footer,
	}
}

// RenameDto is the answer of a rename: the id and the new name.
type RenameDto struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
