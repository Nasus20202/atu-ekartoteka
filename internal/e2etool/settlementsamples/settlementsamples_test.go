package settlementsamples_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/e2etool/settlementsamples"
)

func TestRunUsageErrors(t *testing.T) {
	var out bytes.Buffer
	if err := settlementsamples.Run(nil, &out); err == nil {
		t.Error("no args must fail")
	}
	if err := settlementsamples.Run([]string{"abc"}, &out); err == nil {
		t.Error("non-numeric year must fail")
	}
	if err := settlementsamples.Run([]string{"2025", "extra"}, &out); err == nil {
		t.Error("extra args must fail")
	}
}

func TestRunPrintsSamples(t *testing.T) {
	var out bytes.Buffer
	if err := settlementsamples.Run([]string{"2025"}, &out); err != nil {
		t.Fatal(err)
	}
	body := out.String()
	if !strings.Contains(body, `"utility"`) || !strings.Contains(body, `"annual"`) {
		t.Errorf("output = %.200s", body)
	}
	samples, err := settlementsamples.Build(2025)
	if err != nil {
		t.Fatal(err)
	}
	if samples.Utility.Header.SourceFileName == "" || samples.Annual.Header.SourceFileName == "" {
		t.Errorf("samples = %+v", samples)
	}
}
