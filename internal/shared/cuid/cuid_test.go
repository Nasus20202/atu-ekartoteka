package cuid

import (
	"regexp"
	"testing"
)

func TestNew(t *testing.T) {
	shape := regexp.MustCompile(`^[a-z][0-9a-z]{23}$`)
	seen := map[string]bool{}
	for range 5000 {
		id := New()
		if !shape.MatchString(id) {
			t.Fatalf("unexpected shape %q", id)
		}
		if seen[id] {
			t.Fatalf("duplicate %q", id)
		}
		seen[id] = true
	}
}
