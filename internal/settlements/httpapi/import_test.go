package httpapi

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/parse"
	st "github.com/nasus20202/atu-ekartoteka/internal/settlements/settlementtest"
	settlementsstore "github.com/nasus20202/atu-ekartoteka/internal/settlements/store"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/usecase"
)

type fakeAuthImport struct{}

func (fakeAuthImport) Authenticate(r *http.Request) (httpx.Identity, bool) {
	if user := r.Header.Get("X-Test-User"); user != "" {
		return httpx.Identity{UserID: user}, true
	}
	return httpx.Identity{}, false
}

type fakeAdminsImport struct{}

func (fakeAdminsImport) HasAdminAccess(_ context.Context, userID string) (bool, error) {
	return userID == "admin", nil
}

type fakeReaderImport struct{ pages []parse.Page }

func (f fakeReaderImport) ReadPages([]byte) ([]parse.Page, error) { return f.pages, nil }

type fakeImporterImport struct{}

func (fakeImporterImport) CandidatesByExternalID(context.Context, string) ([]settlements.ApartmentCandidate, error) {
	return []settlements.ApartmentCandidate{st.FixtureApartment()}, nil
}
func (fakeImporterImport) CandidatesByAddress(context.Context, settlements.ApartmentAddress) ([]settlements.ApartmentCandidate, error) {
	return []settlements.ApartmentCandidate{st.FixtureApartment()}, nil
}
func (fakeImporterImport) ApartmentCharges(context.Context, string, []string) ([]settlements.ChargeRow, error) {
	return st.UtilityPageCharges(), nil
}
func (fakeImporterImport) CommunityCharges(context.Context, string, int) ([]settlements.CommunityCharges, error) {
	return nil, nil
}
func (fakeImporterImport) OverlappingPeriods(context.Context, settlements.DocumentType, settlements.ApartmentCandidate, settlements.StoredPeriod, []settlements.ReplacedPeriods) ([]settlements.StoredPeriod, error) {
	return nil, nil
}
func (fakeImporterImport) MeterHistory(context.Context, []settlements.MeterRow, settlements.ApartmentCandidate, settlements.StoredPeriod, []settlements.ReplacedPeriods) ([]settlements.StoredReading, error) {
	return nil, nil
}
func (fakeImporterImport) StoredUtilityContent(context.Context, string, settlements.StoredPeriod) (*settlements.UtilityContent, error) {
	return nil, nil
}
func (fakeImporterImport) StoredAnnualContent(context.Context, string, settlements.StoredPeriod) (*settlements.AnnualContent, error) {
	return nil, nil
}
func (fakeImporterImport) CountReplaced(context.Context, []settlements.ReplacedPeriods) (int, error) {
	return 0, nil
}
func (fakeImporterImport) SaveFile(context.Context, settlementsstore.FileRecords, time.Time) error {
	return nil
}
func (fakeImporterImport) ReplaceAll(context.Context, []settlements.ReplacedPeriods, []settlementsstore.FileRecords, time.Time) (int, int, error) {
	return 0, 0, nil
}

func importRouter(t *testing.T) http.Handler {
	t.Helper()
	pages := []parse.Page{{Number: 1, Items: fixtureItems(st.UtilityPage(st.UtilityPageOptions{}))}}
	service := &usecase.Service{Importer: fakeImporterImport{}, Reader: fakeReaderImport{pages: pages}}
	router := httpx.NewRouter(fakeAuthImport{}, fakeAdminsImport{}, logging.New("test"))
	RegisterImport(router, ImportDeps{Service: service})
	return router
}

func fixtureItems(page st.FixturePage) []parse.Item {
	items := make([]parse.Item, len(page))
	for i, row := range page {
		x, height := row.X, row.Size
		if x == 0 {
			x = st.FixtureLeft
		}
		if height == 0 {
			height = 9
		}
		items[i] = parse.Item{X: x, Y: float64(i * 10), Width: float64(len(row.Text) * 5), Height: height, Text: row.Text}
	}
	return items
}

func encodeUpload(t *testing.T, name string, data []byte) settlements.EncodedFile {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return settlements.EncodedFile{Name: name, Content: base64.StdEncoding.EncodeToString(buf.Bytes())}
}

func postImport(t *testing.T, handler http.Handler, path, user string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	if user != "" {
		req.Header.Set("X-Test-User", user)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestImportEndpoints(t *testing.T) {
	handler := importRouter(t)
	file := encodeUpload(t, "media.pdf", []byte("printed"))
	body, err := json.Marshal(map[string]any{"files": []settlements.EncodedFile{file}})
	if err != nil {
		t.Fatal(err)
	}

	rec := postImport(t, handler, "/api/admin/import/settlements/preview", "admin", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("preview status = %d body = %s", rec.Code, rec.Body.String())
	}
	var preview settlements.PreviewResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &preview); err != nil {
		t.Fatal(err)
	}
	if len(preview.Files) != 1 || len(preview.Files[0].Records) != 1 || len(preview.Files[0].Errors) != 0 {
		t.Fatalf("preview = %+v", preview)
	}
	if preview.Files[0].Records[0].Status != settlements.StatusNew {
		t.Errorf("record = %+v, want new", preview.Files[0].Records[0])
	}

	rec = postImport(t, handler, "/api/admin/import/settlements", "admin", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("import status = %d body = %s", rec.Code, rec.Body.String())
	}
	var imported settlements.ImportResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &imported); err != nil {
		t.Fatal(err)
	}
	if !imported.Success || len(imported.Files) != 1 || !imported.Files[0].Imported ||
		imported.Files[0].Stats != (settlements.ImportStats{Created: 1}) {
		t.Fatalf("imported = %+v", imported)
	}
}

func TestImportEndpointsReject(t *testing.T) {
	handler := importRouter(t)
	file := encodeUpload(t, "media.pdf", []byte("printed"))
	body, _ := json.Marshal(map[string]any{"files": []settlements.EncodedFile{file}})

	if rec := postImport(t, handler, "/api/admin/import/settlements/preview", "", body); rec.Code != http.StatusUnauthorized {
		t.Errorf("anonymous = %d, want 401", rec.Code)
	}
	if rec := postImport(t, handler, "/api/admin/import/settlements/preview", "tenant", body); rec.Code != http.StatusForbidden {
		t.Errorf("tenant = %d, want 403", rec.Code)
	}

	for name, bad := range map[string]string{
		"not json":    `{`,
		"no files":    `{}`,
		"empty files": `{"files":[]}`,
	} {
		rec := postImport(t, handler, "/api/admin/import/settlements/preview", "admin", []byte(bad))
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "No files were uploaded") {
			t.Errorf("%s: status = %d body = %s", name, rec.Code, rec.Body.String())
		}
	}

	badFile, _ := json.Marshal(map[string]any{"files": []settlements.EncodedFile{{Name: "a.pdf", Content: "eA=="}}})
	rec := postImport(t, handler, "/api/admin/import/settlements", "admin", badFile)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "The uploaded files could not be read") {
		t.Errorf("undecodable: status = %d body = %s", rec.Code, rec.Body.String())
	}

	req := httptest.NewRequest(http.MethodPost, "/api/admin/import/settlements/preview", bytes.NewReader(body))
	req.Header.Set("X-Test-User", "admin")
	req.ContentLength = maxSettlementBodyBytes + 1
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req)
	if rec2.Code != http.StatusRequestEntityTooLarge || !strings.Contains(rec2.Body.String(), "Uploaded files are too large") {
		t.Errorf("too large: status = %d body = %s", rec2.Code, rec2.Body.String())
	}
}

// testGinContext wraps a request and recorder in a gin context for a helper
// that answers through one.
func testGinContext(rec *httptest.ResponseRecorder, req *http.Request) *gin.Context {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	return c
}

type failingBodyReader struct{}

func (failingBodyReader) Read([]byte) (int, error) { return 0, errors.New("read boom") }

func TestReadUploadRequestGuards(t *testing.T) {
	// Content-Length over the cap is refused before reading.
	req := httptest.NewRequest(http.MethodPost, "/api/admin/settlements/import", strings.NewReader("{}"))
	req.ContentLength = maxSettlementBodyBytes + 1
	rec := httptest.NewRecorder()
	if _, _, ok := readUploadRequest(testGinContext(rec, req)); ok || rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("oversized: ok=%v code=%d, want 413 refusal", ok, rec.Code)
	}

	// A body that fails mid-read is a bad request, not a 413.
	req = httptest.NewRequest(http.MethodPost, "/api/admin/settlements/import", failingBodyReader{})
	req.ContentLength = 10
	rec = httptest.NewRecorder()
	if _, _, ok := readUploadRequest(testGinContext(rec, req)); ok || rec.Code != http.StatusBadRequest {
		t.Errorf("failing body: ok=%v code=%d, want 400 refusal", ok, rec.Code)
	}
}
