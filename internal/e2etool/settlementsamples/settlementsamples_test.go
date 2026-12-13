package settlementsamples_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/e2etool/settlementsamples"

	"github.com/stretchr/testify/assert"
)

func TestRunUsageErrors(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	err := settlementsamples.Run(nil, &out)
	assert.NotNil(t, err, "no args must fail")
	err = settlementsamples.Run([]string{"abc"}, &out)
	assert.NotNil(t, err, "non-numeric year must fail")
	err = settlementsamples.Run([]string{"2025", "extra"}, &out)
	assert.NotNil(t, err, "extra args must fail")
}

func TestRunPrintsSamples(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	err := settlementsamples.Run([]string{"2025"}, &out)
	require.NoError(t, err)
	body := out.String()
	assert.True(t, strings.Contains(body, `"utility"`), "output = %.200s", body)
	assert.True(t, strings.Contains(body, `"annual"`), "output = %.200s", body)
	samples, err := settlementsamples.Build(2025)
	require.NoError(t, err)
	assert.NotEqual(t, "", samples.Utility.Header.SourceFileName, "samples = %+v", samples)
	assert.NotEqual(t, "", samples.Annual.Header.SourceFileName, "samples = %+v", samples)
}
