package labels

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func ptr(value string) *string { return &value }

func TestFormatApartment(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   Apartment
		want string
	}{
		{Apartment{ptr("Testowa"), ptr("12"), "3"}, "Testowa 12/3"},
		{Apartment{ptr("Testowa"), nil, "3"}, "Testowa /3"},
		{Apartment{nil, ptr("12"), "3"}, "12/3"},
	}
	for _, c := range cases {
		got := FormatApartment(c.in)
		assert.Equal(t, c.want, got, "got %q, want %q", got, c.want)
	}
}

func TestFormatOwnedApartment(t *testing.T) {
	t.Parallel()
	apartment := Apartment{ptr("Lipowa"), ptr("1"), "2"}
	cases := []struct {
		owner *string
		want  string
	}{
		{ptr("Anna"), "Lipowa 1/2 – Anna"},
		{nil, "Lipowa 1/2"},
		{ptr(""), "Lipowa 1/2"},
	}
	for _, c := range cases {
		got := FormatOwnedApartment(apartment, c.owner)
		assert.Equal(t, c.want, got, "got %q, want %q", got, c.want)
	}
}
