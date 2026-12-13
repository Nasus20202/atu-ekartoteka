package settlementsparse_test

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/e2etool/settlementsparse"
)

func TestRunRejectsBadUsageAndMissingFiles(t *testing.T) {
	var out bytes.Buffer
	if err := settlementsparse.Run(nil, &out); err == nil {
		t.Error("no args must fail")
	}
	if err := settlementsparse.Run([]string{"a", "b"}, &out); err == nil {
		t.Error("two args must fail")
	}
	if err := settlementsparse.Run([]string{"does-not-exist.pdf"}, &out); err == nil {
		t.Error("missing file must fail")
	}
}

func TestRunPrintsPagesAndRows(t *testing.T) {
	var out bytes.Buffer
	err := settlementsparse.Run([]string{"../../settlements/parse/testdata/printouts/utility-negative-total.pdf"}, &out)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Error      bool  `json:"error"`
		Pages      []any `json:"pages"`
		Rows       []any `json:"rows"`
		AnnualRows []any `json:"annualRows"`
	}
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Error || len(decoded.Pages) != 1 {
		t.Fatalf("decoded = %+v", decoded)
	}
	if !strings.Contains(out.String(), "Nadpłata") && !strings.Contains(out.String(), "150") {
		t.Errorf("output lacks the printout total: %.200s", out.String())
	}
}

func TestRunUnreadableFileReportsErrorFlag(t *testing.T) {
	var out bytes.Buffer
	path := t.TempDir() + "/garbage.pdf"
	if err := os.WriteFile(path, []byte("not a pdf"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := settlementsparse.Run([]string{path}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"error": true`) {
		t.Errorf("garbage file must print error flag: %s", out.String())
	}
}
