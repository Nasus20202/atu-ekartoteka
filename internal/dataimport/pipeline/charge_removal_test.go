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

	"github.com/stretchr/testify/assert"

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
	t.Parallel()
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
	assert.Equal(t, want, string(out), "result: %s", out)
	assert.True(t, strings.Contains(logs.String(), `"msg":"Charge removal needs confirmation, HOA rolled back","hoaId":"HOA1","removedCharges":12`), "log: %s", logs.String())
}

func TestCheckChargeRemoval(t *testing.T) {
	t.Parallel()
	large := dataimport.ChargeRemoval{Removed: 15, Kept: 0}
	err := CheckChargeRemoval(context.Background(), discard, "HOA1", large, dataimport.ImportOptions{})
	var unconfirmed *ChargeRemovalUnconfirmedError
	assert.True(t, errors.As(err, &unconfirmed), "unconfirmed: %v", err)
	assert.Equal(t, large, unconfirmed.Removal, "unconfirmed: %v", err)
	assert.Equal(t, "Charge removal of 15 needs confirmation", err.Error(), "unconfirmed: %v", err)

	var logs bytes.Buffer
	logger := jsonLogger(&logs)
	confirmed := dataimport.ImportOptions{ConfirmedChargeRemovals: map[string]int{"HOA1": 15}}
	err = CheckChargeRemoval(context.Background(), logger, "HOA1", large, confirmed)
	assert.NoError(t, err, "confirmed: %v", err)
	assert.True(t, strings.Contains(logs.String(), `"level":"WARN"`), "warn log: %s", logs.String())
	assert.True(t, strings.Contains(logs.String(), `"msg":"Removed charges missing from the file"`), "warn log: %s", logs.String())
	assert.True(t, strings.Contains(logs.String(), `"hoaId":"HOA1","deletedCharges":15`), "warn log: %s", logs.String())
	logs.Reset()
	err = CheckChargeRemoval(context.Background(), logger, "HOA2", dataimport.ChargeRemoval{Removed: 2, Kept: 50}, confirmed)
	assert.NoError(t, err, "small: %v", err)
	assert.True(t, strings.Contains(logs.String(), `"level":"INFO"`), "info log: %s", logs.String())
	logs.Reset()
	_ = CheckChargeRemoval(context.Background(), logger, "HOA2", dataimport.ChargeRemoval{Kept: 50}, confirmed)
	assert.Equal(t, 0, logs.Len(), "nothing removed logged: %s", logs.String())
}
