// Package sorting holds the sort direction and keys list endpoints accept.
package sorting

// Direction is the order of a sorted list.
type Direction string

// Sort directions.
const (
	Asc  Direction = "asc"
	Desc Direction = "desc"
)

// IsDirection reports whether the value names a sort direction.
func IsDirection(value string) bool {
	return value == string(Asc) || value == string(Desc)
}

// State is a sorted column and its direction.
type State struct {
	Key       string
	Direction Direction
}

// Toggle starts a column ascending, or flips the active one.
func Toggle(current *State, key string) State {
	if current != nil && current.Key == key && current.Direction == Asc {
		return State{Key: key, Direction: Desc}
	}
	return State{Key: key, Direction: Asc}
}
