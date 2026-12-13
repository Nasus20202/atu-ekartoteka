package validate

import (
	"encoding/json"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

// Request is a valid body of the settlement import and preview endpoints.
type Request struct {
	Files         []settlements.EncodedFile
	Confirmations []settlements.Confirmation
	Options       settlements.ImportOptions
}

var reasons = map[settlements.ConfirmationReason]bool{
	settlements.ConfirmOwnerAnnotation: true,
	settlements.ConfirmReplace:         true,
}

func object(raw json.RawMessage) (map[string]json.RawMessage, bool) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		return nil, false
	}
	return fields, true
}

func text(raw json.RawMessage) (string, bool) {
	var s string
	if raw == nil || json.Unmarshal(raw, &s) != nil {
		return "", false
	}
	return s, true
}

// flag reads an optional boolean; a missing field is false, null is invalid.
func flag(raw json.RawMessage) (value, ok bool) {
	if raw == nil {
		return false, true
	}
	return value, json.Unmarshal(raw, &value) == nil && string(raw) != "null"
}

func list(raw json.RawMessage) ([]json.RawMessage, bool) {
	var items []json.RawMessage
	if json.Unmarshal(raw, &items) != nil || items == nil {
		return nil, false
	}
	return items, true
}

// ReadRequest returns the request body, or false when it does not have the
// expected shape: a non-empty list of files with a name and content, optional
// confirmations with a known reason, and optional boolean options.
func ReadRequest(body []byte) (Request, bool) {
	fields, ok := object(body)
	if !ok {
		return Request{}, false
	}
	cleanImport, okClean := flag(fields["cleanImport"])
	skipValidation, okSkip := flag(fields["skipValidation"])
	files, okFiles := list(fields["files"])
	confirmations := []json.RawMessage{}
	okConfirmations := true
	if raw, given := fields["confirmations"]; given {
		confirmations, okConfirmations = list(raw)
	}
	if !okClean || !okSkip || !okFiles || len(files) == 0 || !okConfirmations {
		return Request{}, false
	}

	request := Request{
		Files:         make([]settlements.EncodedFile, 0, len(files)),
		Confirmations: make([]settlements.Confirmation, 0, len(confirmations)),
		Options:       settlements.ImportOptions{CleanImport: cleanImport, SkipValidation: skipValidation},
	}
	for _, raw := range files {
		file, ok := object(raw)
		name, okName := text(file["name"])
		content, okContent := text(file["content"])
		if !ok || !okName || name == "" || !okContent {
			return Request{}, false
		}
		request.Files = append(request.Files, settlements.EncodedFile{Name: name, Content: content})
	}
	for _, raw := range confirmations {
		c, ok := object(raw)
		key, okKey := text(c["key"])
		reason, okReason := text(c["reason"])
		if !ok || !okKey || !okReason || !reasons[settlements.ConfirmationReason(reason)] {
			return Request{}, false
		}
		request.Confirmations = append(request.Confirmations, settlements.Confirmation{Key: key, Reason: settlements.ConfirmationReason(reason)})
	}
	return request, true
}
