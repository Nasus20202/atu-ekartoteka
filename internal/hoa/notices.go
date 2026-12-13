package hoa

// NoticeDto is an association with the header and footer of its notices.
type NoticeDto struct {
	ID         string  `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	ExternalID string  `json:"externalId" description:"External identifier of the association in the legacy export; empty for associations created in this system." example:"TEST01" required:"true"`
	Name       string  `json:"name" description:"Display name of the record (association, account or meter); never empty in a complete record." example:"Jan Kowalski" required:"true"`
	Header     *string `json:"header" description:"Header notice text of the association shown on tenant views; null when the association sets no header." example:"Ważne: od stycznia zmieniają się stawki zaliczek" required:"true"`
	Footer     *string `json:"footer" description:"Footer notice text of the association shown on tenant views; null when the association sets no footer." example:"Dyżury administracji: poniedziałek 16:00-18:00" required:"true"`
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
	_    struct{} `description:"Rename request/result of an association: id and new display name."`
	ID   string   `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Name string   `json:"name" description:"Display name of the record (association, account or meter); never empty in a complete record." example:"Jan Kowalski" required:"true"`
}
