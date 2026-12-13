package hoa

import (
	"encoding/json"
	"slices"
)

// OrderStorageKey is the browser storage key of the display order.
const OrderStorageKey = "atu:hoa-order"

// ParseOrder reads a stored order, ignoring anything that is not a list of ids.
func ParseOrder(raw string) []string {
	if raw == "" {
		return []string{}
	}
	var parsed any
	if json.Unmarshal([]byte(raw), &parsed) != nil {
		return []string{}
	}
	items, isList := parsed.([]any)
	if !isList {
		return []string{}
	}
	ids := []string{}
	for _, item := range items {
		if id, isString := item.(string); isString {
			ids = append(ids, id)
		}
	}
	return ids
}

// SortByOrder sorts items by their position in order. Items missing from order
// (for example an association imported later) keep their relative order at the
// end, and ids in order without an item are ignored. A repeated id counts at its
// last position. The input is not changed.
func SortByOrder[T any](items []T, order []string, id func(T) string) []T {
	position := make(map[string]int, len(order))
	for index, orderedID := range order {
		position[orderedID] = index
	}
	known, unknown := []T{}, []T{}
	for _, item := range items {
		if _, listed := position[id(item)]; listed {
			known = append(known, item)
		} else {
			unknown = append(unknown, item)
		}
	}
	slices.SortStableFunc(known, func(a, b T) int { return position[id(a)] - position[id(b)] })
	return append(known, unknown...)
}

// MoveID returns a copy of ids with the element at from moved to to.
func MoveID(ids []string, from, to int) []string {
	next := slices.Clone(ids)
	if next == nil {
		next = []string{}
	}
	if from == to || from < 0 || to < 0 || from >= len(ids) || to >= len(ids) {
		return next
	}
	moved := next[from]
	next = slices.Delete(next, from, from+1)
	return slices.Insert(next, to, moved)
}
