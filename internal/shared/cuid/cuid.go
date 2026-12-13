// Package cuid generates the collision-resistant ids the application stores
// as text primary keys. It delegates to the cuid2 library (nrednav/cuid2,
// the Go implementation of the paralleldrive cuid2 spec): 24-character
// ids, first a letter, the rest base36, from crypto/rand entropy.
package cuid

import "github.com/nrednav/cuid2"

// New returns a new cuid2.
func New() string {
	return cuid2.Generate()
}
