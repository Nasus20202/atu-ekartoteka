package settlementsamples_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/e2etool/settlementsamples"

	"github.com/stretchr/testify/assert"
)

func TestRunUsageErrors(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	err := settlementsamples.Run(nil, &out)
	require.Error(t, err, "no args must fail")
	err = settlementsamples.Run([]string{"abc"}, &out)
	require.Error(t, err, "non-numeric year must fail")
	err = settlementsamples.Run([]string{"2025", "extra"}, &out)
	require.Error(t, err, "extra args must fail")
}

func TestRunPrintsSamples(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	err := settlementsamples.Run([]string{"2025"}, &out)
	require.NoError(t, err)
	body := out.String()
	assert.Contains(t, body, `"utility"`, "output = %.200s", body)
	assert.Contains(t, body, `"annual"`, "output = %.200s", body)
	samples, err := settlementsamples.Build(2025)
	require.NoError(t, err)
	assert.NotEmpty(t, samples.Utility.Header.SourceFileName, "samples = %+v", samples)
	assert.NotEmpty(t, samples.Annual.Header.SourceFileName, "samples = %+v", samples)
}
