package settlementsparse_test

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/e2etool/settlementsparse"
)

func TestRunRejectsBadUsageAndMissingFiles(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	err := settlementsparse.Run(nil, &out)
	assert.NotNil(t, err, "no args must fail")
	err = settlementsparse.Run([]string{"a", "b"}, &out)
	assert.NotNil(t, err, "two args must fail")
	err = settlementsparse.Run([]string{"does-not-exist.pdf"}, &out)
	assert.NotNil(t, err, "missing file must fail")
}

func TestRunPrintsPagesAndRows(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	err := settlementsparse.Run([]string{"../../settlements/parse/testdata/printouts/utility-negative-total.pdf"}, &out)
	require.NoError(t, err)
	var decoded struct {
		Error      bool  `json:"error"`
		Pages      []any `json:"pages"`
		Rows       []any `json:"rows"`
		AnnualRows []any `json:"annualRows"`
	}
	err = json.Unmarshal(out.Bytes(), &decoded)
	require.NoError(t, err)
	require.False(t, decoded.Error, "decoded = %+v", decoded)
	require.Equal(t, 1, len(decoded.Pages), "decoded = %+v", decoded)
	assert.False(t, !strings.Contains(out.String(), "Nadpłata") && !strings.Contains(out.String(), "150"), "output lacks the printout total: %.200s", out.String())
}

func TestRunUnreadableFileReportsErrorFlag(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	path := t.TempDir() + "/garbage.pdf"
	err := os.WriteFile(path, []byte("not a pdf"), 0o600)
	require.NoError(t, err)
	err = settlementsparse.Run([]string{path}, &out)
	require.NoError(t, err)
	assert.True(t, strings.Contains(out.String(), `"error": true`), "garbage file must print error flag: %s", out.String())
}
