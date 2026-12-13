package pipeline

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
)

// jsonLogger writes uppercase-level JSON lines to buf, like the slog JSON
// handler the assertions were written against.
func jsonLogger(buf *bytes.Buffer) *zap.Logger {
	config := zap.NewProductionEncoderConfig()
	config.EncodeLevel = zapcore.CapitalLevelEncoder
	return zap.New(zapcore.NewCore(zapcore.NewJSONEncoder(config), zapcore.AddSync(buf), zapcore.DebugLevel))
}

var discard = zap.NewNop()

func TestHoldBackChargeRemoval(t *testing.T) {
	result := hoa("HOA1")
	result.Warnings = []dataimport.ImportWarning{
		{Kind: dataimport.WarningChargesRemoved, ApartmentExternalID: "A", Message: "removed"},
		{Kind: dataimport.WarningLineTotal, ApartmentExternalID: "A", Message: "line"},
	}
	var logs bytes.Buffer
	HoldBackChargeRemoval(jsonLogger(&logs), "HOA1", result, dataimport.ChargeRemoval{Removed: 12, Kept: 3})

	out, _ := json.Marshal(result)
	want := `{"hoaId":"HOA1","apartments":{"created":0,"updated":0,"skipped":0,"deleted":0,"total":0},` +
		`"errors":[{"kind":"charge-removal-unconfirmed","message":"Usunięcie 12 naliczeń wymaga potwierdzenia"}],` +
		`"warnings":[{"kind":"line-total","apartmentExternalId":"A","message":"line"}],"pendingChargeRemoval":{"removed":12,"kept":3}}`
	if string(out) != want {
		t.Errorf("result: %s", out)
	}
	if !strings.Contains(logs.String(), `"msg":"Charge removal needs confirmation, HOA rolled back","hoaId":"HOA1","removedCharges":12`) {
		t.Errorf("log: %s", logs.String())
	}
}

func TestCheckChargeRemoval(t *testing.T) {
	large := dataimport.ChargeRemoval{Removed: 15, Kept: 0}
	err := CheckChargeRemoval(context.Background(), discard, "HOA1", large, dataimport.ImportOptions{})
	var unconfirmed *ChargeRemovalUnconfirmedError
	if !errors.As(err, &unconfirmed) || unconfirmed.Removal != large || err.Error() != "Charge removal of 15 needs confirmation" {
		t.Errorf("unconfirmed: %v", err)
	}

	var logs bytes.Buffer
	logger := jsonLogger(&logs)
	confirmed := dataimport.ImportOptions{ConfirmedChargeRemovals: map[string]int{"HOA1": 15}}
	if err := CheckChargeRemoval(context.Background(), logger, "HOA1", large, confirmed); err != nil {
		t.Errorf("confirmed: %v", err)
	}
	if !strings.Contains(logs.String(), `"level":"WARN"`) || !strings.Contains(logs.String(), `"msg":"Removed charges missing from the file"`) || !strings.Contains(logs.String(), `"hoaId":"HOA1","deletedCharges":15`) {
		t.Errorf("warn log: %s", logs.String())
	}
	logs.Reset()
	if err := CheckChargeRemoval(context.Background(), logger, "HOA2", dataimport.ChargeRemoval{Removed: 2, Kept: 50}, confirmed); err != nil {
		t.Errorf("small: %v", err)
	}
	if !strings.Contains(logs.String(), `"level":"INFO"`) {
		t.Errorf("info log: %s", logs.String())
	}
	logs.Reset()
	_ = CheckChargeRemoval(context.Background(), logger, "HOA2", dataimport.ChargeRemoval{Kept: 50}, confirmed)
	if logs.Len() != 0 {
		t.Errorf("nothing removed logged: %s", logs.String())
	}
}
