package requestmemo

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOnceLoadsOncePerRequest(t *testing.T) {
	t.Parallel()
	ctx := With(context.Background())
	loads := 0
	load := func() (string, error) {
		loads++
		return "row", nil
	}
	first, err := Once(ctx, "account", load)
	require.NoError(t, err)
	second, err := Once(ctx, "account", load)
	require.NoError(t, err)
	assert.Equal(t, "row", first, "first read")
	assert.Equal(t, "row", second, "second read")
	assert.Equal(t, 1, loads, "loads within one request")
}

func TestOnceReadsAgainInANewRequest(t *testing.T) {
	t.Parallel()
	loads := 0
	load := func() (int, error) {
		loads++
		return loads, nil
	}
	_, err := Once(With(context.Background()), "account", load)
	require.NoError(t, err)
	again, err := Once(With(context.Background()), "account", load)
	require.NoError(t, err)
	assert.Equal(t, 2, again, "the second request reads the database again")
}

func TestOnceLoadsEveryTimeWithoutARequest(t *testing.T) {
	t.Parallel()
	loads := 0
	load := func() (int, error) {
		loads++
		return loads, nil
	}
	_, err := Once(context.Background(), "account", load)
	require.NoError(t, err)
	_, err = Once(context.Background(), "account", load)
	require.NoError(t, err)
	assert.Equal(t, 2, loads, "no memo outside a request")
}

func TestOnceDoesNotKeepFailures(t *testing.T) {
	t.Parallel()
	ctx := With(context.Background())
	failure := errors.New("database down")
	_, err := Once(ctx, "account", func() (string, error) { return "", failure })
	require.ErrorIs(t, err, failure)
	value, err := Once(ctx, "account", func() (string, error) { return "row", nil })
	require.NoError(t, err)
	assert.Equal(t, "row", value, "a failed read is retried within the request")
}
