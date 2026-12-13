package pipeline_test

import (
	"testing"

	"go.uber.org/zap"
	"golang.org/x/text/encoding/charmap"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/pipeline"
)

func encodeISO8859_2(t *testing.T, text string) []byte {
	t.Helper()
	encoded, err := charmap.ISO8859_2.NewEncoder().Bytes([]byte(text))
	require.NoError(t, err)
	return encoded
}

const lokRow = "W1#Jan Kowalski##EXT001#ul. Testowa#1#1#00-001#Warszawa#jan@example.com###50.5#250\n"
const lokRow2 = "W2#Anna Nowak##EXT002#ul. Testowa#1#2#00-001#Warszawa#anna@example.com###25#250\n"
const nalRow = "W00162#hoa1-hoa1-00000-00001M#01/01/2025#31/01/2025#202501#1#Zarządzanie#1#szt#73#73,00\n"
const powFile = "#\nFooter line\n#\nW00162#hoa1-hoa1-00000-00001M#1#Koszta zarządu#1#szt.#245#245,00\n"
const wplatyRow = "W00162#hoa1-hoa1-00000-00001M#2025#01/01/2025#30/11/2025#0#20#0#0#318#620#318#0#318#0#318#0#318#638#318#0#318#0#318#636#318#636#318#0#318#0#0#0#-948,00\n"

func TestParseHOAFilesMergesAllKinds(t *testing.T) {
	t.Parallel()
	group := dataimport.ImportFileGroup{
		LokFiles: []dataimport.File{
			{Name: "TEST01/lok.txt", Content: encodeISO8859_2(t, lokRow+lokRow2)},
			{Name: "TEST01/lok-b.txt", Content: encodeISO8859_2(t, lokRow)},
		},
		ChargesFiles:       []dataimport.File{{Name: "TEST01/nal_czynsz.txt", Content: encodeISO8859_2(t, nalRow)}},
		NotificationsFiles: []dataimport.File{{Name: "TEST01/pow_czynsz.txt", Content: encodeISO8859_2(t, powFile)}},
		PaymentsFiles:      []dataimport.File{{Name: "TEST01/wplaty.txt", Content: encodeISO8859_2(t, wplatyRow)}},
		ApartmentsWmbFiles: []dataimport.File{{Name: "TEST01/lok.wmb", Content: []byte("20250615")}},
		ChargesWmbFiles:    []dataimport.File{{Name: "TEST01/nal.wmb", Content: []byte("20250131")}},
	}
	result := &dataimport.HOAImportResult{}
	parsed, err := pipeline.ParseHOAFiles(group, result, zap.NewNop())
	require.NoError(t, err)
	assert.Equal(t, 3, len(parsed.Apartments), "apartments = %d, want 3 rows kept with the duplicate reported", len(parsed.Apartments))
	assert.NotEqual(t, 0, len(parsed.DuplicateErrors), "duplicate lok row across files must be reported")
	assert.Equal(t, 1, len(parsed.ChargeEntries), "parsed = %+v", parsed)
	assert.NotNil(t, parsed.Notifications, "parsed = %+v", parsed)
	assert.Equal(t, 1, len(parsed.Notifications.Entries), "parsed = %+v", parsed)
	assert.Equal(t, 1, len(parsed.Payments), "parsed = %+v", parsed)
	assert.Equal(t, 3, result.Apartments.Total, "result totals = %+v", result)
	assert.NotNil(t, result.Charges, "result totals = %+v", result)
	assert.Equal(t, 1, result.Charges.Total, "result totals = %+v", result)
	assert.NotNil(t, result.Payments, "result totals = %+v", result)
	assert.Equal(t, 1, result.Payments.Total, "result totals = %+v", result)
	assert.NotNil(t, result.ApartmentsDataDate, "wmb dates missing: %+v", result)
	assert.NotNil(t, result.ChargesDataDate, "wmb dates missing: %+v", result)
	assert.False(t, parsed.Notifications.Header != nil && len(parsed.Notifications.Header) == 0, "header must be kept when present")
}

func TestParseHOAFilesEmptyGroup(t *testing.T) {
	t.Parallel()
	result := &dataimport.HOAImportResult{}
	parsed, err := pipeline.ParseHOAFiles(dataimport.ImportFileGroup{}, result, zap.NewNop())
	require.NoError(t, err)
	assert.Nil(t, parsed.ChargeEntries, "absent kinds must stay nil: %+v", parsed)
	assert.Nil(t, parsed.Notifications, "absent kinds must stay nil: %+v", parsed)
	assert.Nil(t, parsed.Payments, "absent kinds must stay nil: %+v", parsed)
	assert.Nil(t, result.Charges, "result = %+v", result)
	assert.Nil(t, result.ApartmentsDataDate, "result = %+v", result)
}

func TestParseHOAFilesRejectsUnreadableAmount(t *testing.T) {
	t.Parallel()
	group := dataimport.ImportFileGroup{
		LokFiles: []dataimport.File{{Name: "lok.txt", Content: encodeISO8859_2(t,
			"W1#Jan##EXT001#ul. Testowa#1#1#00-001#Warszawa#jan@example.com###notanumber#250\n")}},
	}
	_, err := pipeline.ParseHOAFiles(group, &dataimport.HOAImportResult{}, zap.NewNop())
	require.NotNil(t, err, "an unreadable share must fail the HOA")
}

func TestParseHOAFilesRejectsBadCharges(t *testing.T) {
	t.Parallel()
	group := dataimport.ImportFileGroup{
		LokFiles:      []dataimport.File{{Name: "lok.txt", Content: encodeISO8859_2(t, lokRow)}},
		ChargesFiles:  []dataimport.File{{Name: "nal.txt", Content: encodeISO8859_2(t, "W00162#hoa1-hoa1-00000-00001M#01/01/2025#31/01/2025#202501#1#Zarządzanie#abc#szt#73#73,00\n")}},
		PaymentsFiles: []dataimport.File{{Name: "wpl.txt", Content: encodeISO8859_2(t, wplatyRow)}},
	}
	_, err := pipeline.ParseHOAFiles(group, &dataimport.HOAImportResult{}, zap.NewNop())
	require.NotNil(t, err, "a malformed charges row must fail")
}
