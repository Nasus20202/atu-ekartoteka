package settings

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"sort"
	"strconv"
)

type entry struct {
	key   string
	value any
}

// objectEntries is Object.entries(JSON.parse(raw)): array-index keys first in numeric
// order, then the others in insertion order; a repeated key keeps its first position
// and its last value. Anything but an object is not valid.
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
			// JSON.parse turns 1e400 into Infinity rather than failing.
			value, _ = strconv.ParseFloat(number.String(), 64)
		}
		if position := slices.IndexFunc(entries, func(e entry) bool { return e.key == key }); position >= 0 {
			entries[position].value = value
		} else {
			entries = append(entries, entry{key, value})
		}
	}
	if _, err := decoder.Token(); err != nil {
		return nil, false
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, false
	}
	sort.SliceStable(entries, func(i, j int) bool {
		left, leftIndex := arrayIndex(entries[i].key)
		right, rightIndex := arrayIndex(entries[j].key)
		return leftIndex && (!rightIndex || left < right)
	})
	return entries, true
}

const maxArrayIndex = 1<<32 - 2

func arrayIndex(key string) (uint64, bool) {
	value, err := strconv.ParseUint(key, 10, 64)
	if err != nil || value > maxArrayIndex || strconv.FormatUint(value, 10) != key {
		return 0, false
	}
	return value, true
}
