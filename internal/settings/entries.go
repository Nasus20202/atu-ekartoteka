package settings

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strconv"
)

type entry struct {
	key   string
	value any
}

// objectEntries decodes a JSON object into its entries in document order, so
// the first invalid entry decides the message of an update. Anything but an
// object is not valid.
func objectEntries(raw json.RawMessage) ([]entry, bool) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
		return nil, false
	}
	var entries []entry
	for decoder.More() {
		keyToken, err := decoder.Token()
		key, isString := keyToken.(string)
		var value any
		if err != nil || !isString || decoder.Decode(&value) != nil {
			return nil, false
		}
		if number, isNumber := value.(json.Number); isNumber {
			// An out-of-range literal such as 1e400 decodes to +Inf, which
			// the value checks then refuse.
			value, _ = strconv.ParseFloat(number.String(), 64)
		}
		entries = append(entries, entry{key, value})
	}
	if _, err := decoder.Token(); err != nil {
		return nil, false
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, false
	}
	return entries, true
}
