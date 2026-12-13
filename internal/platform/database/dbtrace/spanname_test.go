package dbtrace

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSpanNameUsesTheSqlcQueryName(t *testing.T) {
	cases := map[string]string{
		"-- name: GetAccountByID :one\nSELECT * FROM accounts WHERE id = $1":    "SELECT GetAccountByID",
		"-- name: ConsumeVerification :execrows\nUPDATE tokens SET used = true": "UPDATE ConsumeVerification",
		"select 1":                               "SELECT",
		"-- a comment\nINSERT INTO t VALUES (1)": "INSERT",
	}
	for stmt, want := range cases {
		assert.Equal(t, want, spanName(context.Background(), stmt), stmt)
	}
}
