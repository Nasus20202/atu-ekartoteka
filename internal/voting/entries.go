package voting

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
// and its last value. Anything but an object or an array has no entries.
func objectEntries(raw json.RawMessage) []entry {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	token, err := decoder.Token()
	if err != nil {
		return nil
	}
	var entries []entry
	switch token {
	case json.Delim('['):
		for index := 0; decoder.More(); index++ {
			var value any
			if decoder.Decode(&value) != nil {
				return nil
			}
			entries = append(entries, entry{strconv.Itoa(index), value})
		}
	case json.Delim('{'):
		for decoder.More() {
			keyToken, err := decoder.Token()
			key, isString := keyToken.(string)
			var value any
			if err != nil || !isString || decoder.Decode(&value) != nil {
				return nil
			}
			if position := slices.IndexFunc(entries, func(e entry) bool { return e.key == key }); position >= 0 {
				entries[position].value = value
			} else {
				entries = append(entries, entry{key, value})
			}
		}
	default:
		return nil
	}
	if _, err := decoder.Token(); err != nil && !errors.Is(err, io.EOF) {
		return nil
	}
	sort.SliceStable(entries, func(i, j int) bool {
		left, leftIndex := arrayIndex(entries[i].key)
		right, rightIndex := arrayIndex(entries[j].key)
		return leftIndex && (!rightIndex || left < right)
	})
	return entries
}

const maxArrayIndex = 1<<32 - 2

func arrayIndex(key string) (uint64, bool) {
	value, err := strconv.ParseUint(key, 10, 64)
	if err != nil || value > maxArrayIndex || strconv.FormatUint(value, 10) != key {
		return 0, false
	}
	return value, true
}
