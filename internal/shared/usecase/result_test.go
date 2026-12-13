package usecase

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResults(t *testing.T) {
	t.Parallel()
	r := Ok(5)
	require.True(t, r.OK, "Ok = %+v", r)
	require.Equal(t, 5, r.Data, "Ok = %+v", r)
	cases := []struct {
		got  Result[int]
		code Code
	}{
		{Invalid[int]("m"), CodeInvalid},
		{NotFound[int]("m"), CodeNotFound},
		{Failed[int]("m"), CodeFailed},
	}
	for _, c := range cases {
		assert.False(t, c.got.OK, "got %+v, want code %q", c.got, c.code)
		assert.Equal(t, c.code, c.got.Code, "got %+v, want code %q", c.got, c.code)
		assert.Equal(t, "m", c.got.Message, "got %+v, want code %q", c.got, c.code)
	}
	r2 := Failure[string](NotFound[int]("x"))
	assert.False(t, r2.OK, "Failure = %+v", r2)
	assert.Equal(t, CodeNotFound, r2.Code, "Failure = %+v", r2)
	assert.Equal(t, "x", r2.Message, "Failure = %+v", r2)
}
