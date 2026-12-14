package httpapi

import (
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/clock"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/parse"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/validate"
)

// Far above any batch of printouts; stops a mistaken or runaway upload
// before the body is read.
const maxSettlementBodyBytes = 200 * 1024 * 1024

// Messages of the import transport faults (English; the SPA translates them).
const (
	tooLargeMessage   = "Uploaded files are too large"
	noFilesMessage    = "No files were uploaded"
	unreadableMessage = "The uploaded files could not be read"
)

// ImportDeps are what the settlement import endpoints need.
type ImportDeps struct {
	Service *usecase.Service
}

type importHandlers struct {
	Service *usecase.Service
}

// RegisterImport adds the settlement PDF import endpoints.
func RegisterImport(r *httpx.Router, deps ImportDeps) {
	h := &importHandlers{Service: deps.Service}
	r.Post(httpx.Admin.Attempt("Unauthorized settlement import attempt"), "/api/admin/import/settlements", h.importSettlements)
	r.Post(httpx.Admin.Attempt("Unauthorized settlement preview attempt"), "/api/admin/import/settlements/preview", httpx.ReadOnly, h.previewSettlements)
	registerImportSchemas(r)
}

// readUploadRequest reads the uploads, confirmations and options of a
// request, or writes the response that rejects them.
func readUploadRequest(c *gin.Context) ([]settlements.Upload, validate.Request, bool) {
	r := c.Request
	if r.ContentLength > maxSettlementBodyBytes {
		httpx.WriteError(c, http.StatusRequestEntityTooLarge, tooLargeMessage)
		return nil, validate.Request{}, false
	}
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, r.Body, maxSettlementBodyBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			httpx.WriteError(c, http.StatusRequestEntityTooLarge, tooLargeMessage)
		} else {
			httpx.WriteError(c, http.StatusBadRequest, noFilesMessage)
		}
		return nil, validate.Request{}, false
	}
	request, ok := validate.ReadRequest(body)
	if !ok {
		httpx.WriteError(c, http.StatusBadRequest, noFilesMessage)
		return nil, validate.Request{}, false
	}
	uploads := make([]settlements.Upload, 0, len(request.Files))
	for _, file := range request.Files {
		upload, err := parse.DecodeUpload(file.Name, file.Content)
		if err != nil {
			httpx.WriteError(c, http.StatusBadRequest, unreadableMessage)
			return nil, validate.Request{}, false
		}
		uploads = append(uploads, upload)
	}
	return uploads, request, true
}

func (h *importHandlers) previewSettlements(c *gin.Context) {
	uploads, request, ok := readUploadRequest(c)
	if !ok {
		return
	}
	httpx.WriteResult(c, h.Service.PreviewSettlements(c.Request.Context(), uploads, request.Options))
}

func (h *importHandlers) importSettlements(c *gin.Context) {
	uploads, request, ok := readUploadRequest(c)
	if !ok {
		return
	}
	httpx.WriteResult(c, h.Service.ImportSettlements(
		c.Request.Context(), uploads, request.Confirmations, request.Options, clock.Now(c.Request.Context()),
	))
}
