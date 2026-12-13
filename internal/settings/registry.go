package settings

import "encoding/json"

// Values is a partial update of the settings: only the set fields change.
type Values struct {
	TenantHistoryYearsBack *int
	// HasPrivacyPolicy tells a policy set to nil (unpublished) from a policy left alone.
	HasPrivacyPolicy bool
	PrivacyPolicy    *string
}

// Defaults are the values of a fresh installation.
type Defaults struct {
	TenantHistoryYearsBack int
	PrivacyPolicy          *string
}

// All is every setting as stored, with the defaults of a fresh installation.
type All struct {
	TenantHistoryYearsBack int
	PrivacyPolicy          *string
}

// UpdateResult is a validated partial update, or a failure with an optional message.
type UpdateResult struct {
	Values  Values
	OK      bool
	Message string
}

// ParseUpdate validates a partial update given as the JSON the browser sent:
// not empty, known keys, valid values. The first invalid entry decides the message.
func ParseUpdate(body json.RawMessage) UpdateResult {
	entries, isObject := objectEntries(body)
	if !isObject || len(entries) == 0 {
		return UpdateResult{}
	}
	var values Values
	for _, entry := range entries {
		switch entry.key {
		case KeyTenantHistoryYearsBack:
			parsed := ParseYearsBack(entry.value)
			if !parsed.OK {
				return UpdateResult{Message: parsed.Message}
			}
			values.TenantHistoryYearsBack = &parsed.Value
		case KeyPrivacyPolicy:
			parsed := ParsePrivacyPolicy(entry.value)
			if !parsed.OK {
				return UpdateResult{Message: parsed.Message}
			}
			values.HasPrivacyPolicy, values.PrivacyPolicy = true, parsed.Value
		default:
			return UpdateResult{}
		}
	}
	return UpdateResult{Values: values, OK: true}
}
