package httpapi

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apartmentsstore "github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	chargesstore "github.com/nasus20202/atu-ekartoteka/internal/charges/store"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/usecase"
	hoastore "github.com/nasus20202/atu-ekartoteka/internal/hoa/store"
	paymentsstore "github.com/nasus20202/atu-ekartoteka/internal/payments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
)

// contextFor builds the Gin context a handler runs under for one request.
func contextFor(rec *httptest.ResponseRecorder, req *http.Request) *gin.Context {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	return c
}

func gzip64(content string) string {
	var buf bytes.Buffer
	writer := gzip.NewWriter(&buf)
	_, _ = writer.Write([]byte(content))
	_ = writer.Close()
	return base64.StdEncoding.EncodeToString(buf.Bytes())
}

func lokBody() string {
	return "W1#Jan Kowalski##A1#ul. Testowa#1#1#00-001#Gdansk#mail@test.pl###50.5#1000\n"
}

func TestDecodeFilesStrict(t *testing.T) {
	files, err := decodeFiles([]uploadedFile{{Path: "HOA1/lok.txt", Content: gzip64(lokBody())}})
	require.NoError(t, err)
	assert.Equal(t, "HOA1/lok.txt", files[0].Name, "files = %+v, want the path as name and the raw content", files)
	assert.Equal(t, lokBody(), string(files[0].Content), "files = %+v, want the path as name and the raw content", files)
	_, err = decodeFiles([]uploadedFile{{Path: "HOA1/lok.txt", Content: "not!base64"}})
	assert.NotNil(t, err, "invalid base64 decoded without an error")
	_, err = decodeFiles([]uploadedFile{{Path: "HOA1/lok.txt", Content: base64.StdEncoding.EncodeToString([]byte("plain"))}})
	assert.NotNil(t, err, "non-gzip content decoded without an error")
}

func TestImportHandlerNoFiles(t *testing.T) {
	h := &handlers{Deps: Deps{Service: &usecase.Service{}}}
	req := httptest.NewRequest(http.MethodPost, "/api/admin/import", strings.NewReader(`{"files":[]}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.importFiles(contextFor(rec, req))
	assert.Equal(t, http.StatusBadRequest, rec.Code, "status = %d body = %s, want 400 no-files", rec.Code, rec.Body.String())
	assert.True(t, strings.Contains(rec.Body.String(), `"message":"No files were sent"`), "status = %d body = %s, want 400 no-files", rec.Code, rec.Body.String())
}

func TestImportHandlerUnreadable(t *testing.T) {
	h := &handlers{Deps: Deps{Service: &usecase.Service{}}}
	body := `{"files":[{"path":"HOA1/lok.txt","name":"lok.txt","content":"!!!"}]}`
	req := httptest.NewRequest(http.MethodPost, "/api/admin/import", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.importFiles(contextFor(rec, req))
	assert.Equal(t, http.StatusBadRequest, rec.Code, "status = %d body = %s, want 400 unreadable", rec.Code, rec.Body.String())
	assert.True(t, strings.Contains(rec.Body.String(), "Could not read the uploaded files"), "status = %d body = %s, want 400 unreadable", rec.Code, rec.Body.String())
}

func TestImportHandlerMultipartNoFiles(t *testing.T) {
	h := &handlers{Deps: Deps{Service: &usecase.Service{}}}
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	_ = writer.Close()
	req := httptest.NewRequest(http.MethodPost, "/api/admin/import", &buf)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rec := httptest.NewRecorder()
	h.importFiles(contextFor(rec, req))
	assert.Equal(t, http.StatusBadRequest, rec.Code, "status = %d body = %s, want 400 no-files", rec.Code, rec.Body.String())
	assert.True(t, strings.Contains(rec.Body.String(), `"message":"No files were sent"`), "status = %d body = %s, want 400 no-files", rec.Code, rec.Body.String())
}

func TestValidateHandlerWithFiles(t *testing.T) {
	h := &handlers{Deps: Deps{Service: &usecase.Service{}}}
	body, err := json.Marshal(map[string]any{
		"files": []map[string]any{
			{"path": "HOA1/lok.txt", "name": "lok.txt", "content": gzip64(lokBody())},
		},
	})
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/api/admin/import/validate", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.validate(contextFor(rec, req))
	require.Equal(t, http.StatusOK, rec.Code, "status = %d body = %s, want 200", rec.Code, rec.Body.String())
	var decoded struct {
		Success               bool             `json:"success"`
		FullValidationSkipped bool             `json:"fullValidationSkipped"`
		Results               []map[string]any `json:"results"`
	}
	err = json.Unmarshal(rec.Body.Bytes(), &decoded)
	require.NoError(t, err)
	assert.True(t, decoded.Success, "body = %s, want success with one result and not skipped", rec.Body.String())
	assert.False(t, decoded.FullValidationSkipped, "body = %s, want success with one result and not skipped", rec.Body.String())
	assert.Equal(t, 1, len(decoded.Results), "body = %s, want success with one result and not skipped", rec.Body.String())
	assert.True(t, strings.Contains(rec.Body.String(), `"fullValidationSkipped":false`), "body = %s, want fullValidationSkipped present", rec.Body.String())
}

func setupImportHandlers(t *testing.T) *handlers {
	t.Helper()
	db := dbtest.New(t).DB
	charges := chargesstore.NewCharges(db)
	service := &usecase.Service{
		Runner:        db,
		Reads:         db.Writer(),
		Hoas:          hoastore.NewHoas(db),
		Apartments:    apartmentsstore.NewApartments(db),
		Charges:       charges,
		Notifications: charges,
		Payments:      paymentsstore.NewPayments(db),
		Logger:        logging.New,
	}
	return &handlers{Deps: Deps{Service: service, Logger: logging.New}}
}

func TestImportHandlerJSONHappyPath(t *testing.T) {
	h := setupImportHandlers(t)
	body, err := json.Marshal(map[string]any{
		"files": []map[string]any{
			{"path": "HOA1/lok.txt", "name": "lok.txt", "content": gzip64(lokBody())},
		},
	})
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/api/admin/import", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.importFiles(contextFor(rec, req))
	require.Equal(t, http.StatusOK, rec.Code, "import: status %d body %s", rec.Code, rec.Body.String())
	assert.True(t, strings.Contains(rec.Body.String(), `"success":true`), "import body = %s, want success", rec.Body.String())
}

func TestImportHandlerMultipartHappyPath(t *testing.T) {
	h := setupImportHandlers(t)
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("files", "HOA1/lok.txt")
	require.NoError(t, err)
	_, err = part.Write([]byte(lokBody()))
	require.NoError(t, err)
	err = writer.Close()
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/api/admin/import", &buf)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rec := httptest.NewRecorder()
	h.importFiles(contextFor(rec, req))
	require.Equal(t, http.StatusOK, rec.Code, "multipart import: status %d body %s", rec.Code, rec.Body.String())
}

func TestValidateHandlerStoredDatabasePaths(t *testing.T) {
	h := setupImportHandlers(t)
	for _, tc := range []struct {
		body    string
		skipped string
	}{
		{`{}`, `"fullValidationSkipped":false`},
		{`{"skipFullValidation":true}`, `"fullValidationSkipped":true`},
		{`{"skipValidation":true}`, `"fullValidationSkipped":false`},
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/admin/import/validate", strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.validate(contextFor(rec, req))
		require.Equal(t, http.StatusOK, rec.Code, "validate %s: status %d body %s", tc.body, rec.Code, rec.Body.String())
		assert.True(t, strings.Contains(rec.Body.String(), tc.skipped), "validate %s: body %s lacks %s", tc.body, rec.Body.String(), tc.skipped)
	}
}

func TestValidateHandlerMultipartWithFiles(t *testing.T) {
	h := setupImportHandlers(t)
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("files", "HOA1/lok.txt")
	require.NoError(t, err)
	_, err = part.Write([]byte(lokBody()))
	require.NoError(t, err)
	err = writer.Close()
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/api/admin/import/validate", &buf)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rec := httptest.NewRecorder()
	h.validate(contextFor(rec, req))
	require.Equal(t, http.StatusOK, rec.Code, "multipart validate: status %d body %s", rec.Code, rec.Body.String())
}

func TestValidateHandlerMalformedJSON(t *testing.T) {
	h := &handlers{Deps: Deps{Service: &usecase.Service{}}}
	req := httptest.NewRequest(http.MethodPost, "/api/admin/import/validate", strings.NewReader(`{"files":[`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.validate(contextFor(rec, req))
	assert.Equal(t, http.StatusBadRequest, rec.Code, "malformed validate: status %d, want 400", rec.Code)
}

type importAdminAuth struct{}

func (importAdminAuth) Authenticate(_ *http.Request) (httpx.Identity, bool) {
	return httpx.Identity{UserID: "admin-1"}, true
}

type importAdminChecker struct{}

func (importAdminChecker) HasAdminAccess(context.Context, string) (bool, error) { return true, nil }

func TestRegisterThroughRouter(t *testing.T) {
	h := setupImportHandlers(t)
	gin.SetMode(gin.TestMode)
	router := httpx.NewRouter(importAdminAuth{}, importAdminChecker{}, zap.NewNop())
	Register(router, Deps{Service: h.Service, Logger: h.Logger})

	body, err := json.Marshal(map[string]any{
		"files": []map[string]any{
			{"path": "HOA1/lok.txt", "name": "lok.txt", "content": gzip64(lokBody())},
		},
	})
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/api/admin/import", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code, "routed import: %d %s", rec.Code, rec.Body.String())
}

func TestWriteBodyErrorShapes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	writeBodyError(ctx, &http.MaxBytesError{Limit: 10})
	assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code, "max-bytes status = %d, want 413", rec.Code)
	rec = httptest.NewRecorder()
	ctx, _ = gin.CreateTestContext(rec)
	writeBodyError(ctx, errors.New("boom"))
	assert.Equal(t, http.StatusBadRequest, rec.Code, "generic status = %d, want 400", rec.Code)
}

func TestImportHandlerMalformedTransports(t *testing.T) {
	h := &handlers{Deps: Deps{Service: &usecase.Service{}}}

	// Malformed JSON: the binding helper has already answered.
	req := httptest.NewRequest(http.MethodPost, "/api/admin/import", strings.NewReader(`{"files":[`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.importFiles(contextFor(rec, req))
	assert.NotEqual(t, http.StatusOK, rec.Code, "malformed JSON import must not succeed")

	// Multipart content type without a boundary cannot be read.
	req = httptest.NewRequest(http.MethodPost, "/api/admin/import", strings.NewReader("garbage"))
	req.Header.Set("Content-Type", "multipart/form-data")
	rec = httptest.NewRecorder()
	h.importFiles(contextFor(rec, req))
	assert.Equal(t, http.StatusBadRequest, rec.Code, "boundary-less multipart: %d %s, want 400", rec.Code, rec.Body.String())

	// Validate with a boundary-less multipart body fails the same way.
	req = httptest.NewRequest(http.MethodPost, "/api/admin/import/validate", strings.NewReader("garbage"))
	req.Header.Set("Content-Type", "multipart/form-data")
	rec = httptest.NewRecorder()
	h.validate(contextFor(rec, req))
	assert.Equal(t, http.StatusBadRequest, rec.Code, "boundary-less validate: %d %s, want 400", rec.Code, rec.Body.String())
}

func TestMultipartImportWithExtraField(t *testing.T) {
	h := setupImportHandlers(t)
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	err := writer.WriteField("note", "dodatkowe pole")
	require.NoError(t, err)
	part, err := writer.CreateFormFile("files", "HOA1/lok.txt")
	require.NoError(t, err)
	_, err = part.Write([]byte(lokBody()))
	require.NoError(t, err)
	err = writer.Close()
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/api/admin/import", &buf)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rec := httptest.NewRecorder()
	h.importFiles(contextFor(rec, req))
	require.Equal(t, http.StatusOK, rec.Code, "multipart with extra field: %d %s", rec.Code, rec.Body.String())
}

func TestDecodeFilesCorruptGzip(t *testing.T) {
	// Valid base64 that is not gzip.
	notGzip := base64.StdEncoding.EncodeToString([]byte("plain bytes, not gzip"))
	_, err := decodeFiles([]uploadedFile{{Path: "HOA1/lok.txt", Content: notGzip}})
	assert.NotNil(t, err, "non-gzip content must fail")
	// Gzip bytes truncated mid-stream fail while reading.
	var buf bytes.Buffer
	writer := gzip.NewWriter(&buf)
	_, _ = writer.Write([]byte(lokBody()))
	_ = writer.Close()
	truncated := base64.StdEncoding.EncodeToString(buf.Bytes()[:len(buf.Bytes())-6])
	_, err = decodeFiles([]uploadedFile{{Path: "HOA1/lok.txt", Content: truncated}})
	assert.NotNil(t, err, "truncated gzip must fail")
}

func TestMultipartTruncatedAndValidateTextFieldOnly(t *testing.T) {
	h := setupImportHandlers(t)

	// A multipart body cut mid-part is unreadable.
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("files", "HOA1/lok.txt")
	require.NoError(t, err)
	_, _ = part.Write([]byte(lokBody()))
	_ = writer.Close()
	body := buf.Bytes()[:len(buf.Bytes())-12]
	req := httptest.NewRequest(http.MethodPost, "/api/admin/import", bytes.NewReader(body))
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rec := httptest.NewRecorder()
	h.importFiles(contextFor(rec, req))
	assert.Equal(t, http.StatusBadRequest, rec.Code, "truncated multipart import: %d %s, want 400", rec.Code, rec.Body.String())

	// Validate with only a text field falls back to the stored validation.
	var buf2 bytes.Buffer
	writer2 := multipart.NewWriter(&buf2)
	err = writer2.WriteField("note", "bez plików")
	require.NoError(t, err)
	err = writer2.Close()
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, "/api/admin/import/validate", &buf2)
	req.Header.Set("Content-Type", writer2.FormDataContentType())
	rec = httptest.NewRecorder()
	h.validate(contextFor(rec, req))
	require.Equal(t, http.StatusOK, rec.Code, "text-only multipart validate: %d %s", rec.Code, rec.Body.String())
}

func TestImportAndValidateHandlersOnCancelledContext(t *testing.T) {
	h := setupImportHandlers(t)
	cancelled := func(req *http.Request) (*gin.Context, *httptest.ResponseRecorder) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		rec := httptest.NewRecorder()
		return contextFor(rec, req.WithContext(ctx)), rec
	}

	// The batch import reports the dead database per HOA instead of
	// failing the request: the answer is a 200 with success=false.
	body, err := json.Marshal(map[string]any{
		"files": []map[string]any{
			{"path": "HOA1/lok.txt", "name": "lok.txt", "content": gzip64(lokBody())},
		},
	})
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/api/admin/import", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	c, rec := cancelled(req)
	h.importFiles(c)
	assert.Equal(t, http.StatusOK, rec.Code, "import cancelled: %d %s, want 200 with success=false", rec.Code, rec.Body.String())
	assert.True(t, strings.Contains(rec.Body.String(), `"success":false`), "import cancelled: %d %s, want 200 with success=false", rec.Code, rec.Body.String())

	// Stored validation has no per-HOA batch to hide in: a dead database
	// fails the request.
	req = httptest.NewRequest(http.MethodPost, "/api/admin/import/validate", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	c, rec = cancelled(req)
	h.validate(c)
	assert.Equal(t, http.StatusInternalServerError, rec.Code, "validate stored cancelled: %d %s, want 500", rec.Code, rec.Body.String())
}
