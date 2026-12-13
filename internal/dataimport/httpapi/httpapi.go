// Package httpapi serves the legacy data import endpoints.
package httpapi

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/clock"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

const moduleImport = "api.admin.import"

// Transport-level messages (English; the SPA translates them).
const (
	noFilesMessage        = "No files were sent"
	unreadableMessage     = "Could not read the uploaded files"
	tooLargeMessage       = "The uploaded files are too large"
	importFailedMessage   = "Failed to import the data"
	validateFailedMessage = "Failed to validate the database"
)

// Deps are what the endpoints need.
type Deps struct {
	Service *usecase.Service
	Logger  func(module string) *zap.Logger
}

type handlers struct {
	Deps
}

func (h *handlers) logger() *zap.Logger {
	if h.Logger != nil {
		return h.Logger(moduleImport)
	}
	return zap.NewNop()
}

// Register adds the admin import endpoints.
func Register(r *httpx.Router, deps Deps) {
	h := &handlers{Deps: deps}
	r.Post(httpx.Admin, "/api/admin/import", h.importFiles)
	r.Post(httpx.Admin, "/api/admin/import/validate", h.validate)
	registerSchemas(r)
}

type validationResponse struct {
	_ struct{} `description:"Validation answer: findings without writing, with success flag and full-validation flag."`
	dataimport.BatchImportResult
	FullValidationSkipped bool `json:"fullValidationSkipped" description:"True when the full cross-checks of the stored data were skipped by request." example:"true" required:"true"`
}

func (h *handlers) importFiles(c *gin.Context) {
	identity, _ := httpx.Session(c.Request.Context())
	files, options, failed := readImportRequest(c)
	if failed {
		return
	}
	h.logger().Info("Import initiated", zap.Any("adminId", identity.UserID), zap.Int("fileCount", len(files)), zap.Any("cleanImport", options.CleanImport), zap.Any("skipValidation", options.SkipValidation))
	result := h.Service.Import(c.Request.Context(), files, options)
	if !result.OK {
		httpx.WriteError(c.Writer, http.StatusInternalServerError, importFailedMessage)
		return
	}
	h.logger().Info("Import completed", zap.Any("adminId", identity.UserID), zap.Int("hoaCount", len(result.Data.Results)))
	httpx.WriteJSON(c.Writer, http.StatusOK, result.Data)
}

func (h *handlers) validate(c *gin.Context) {
	identity, _ := httpx.Session(c.Request.Context())
	request, failed := readValidateRequest(c)
	if failed {
		return
	}
	var result sharedusecase.Result[usecase.DatabaseValidation]
	var batch dataimport.BatchImportResult
	skipped := false
	if request.files != nil {
		fileResult := h.Service.ValidateFiles(c.Request.Context(), request.files, request.options)
		if !fileResult.OK {
			httpx.WriteError(c.Writer, http.StatusInternalServerError, validateFailedMessage)
			return
		}
		batch = fileResult.Data
	} else {
		result = h.Service.ValidateDatabase(c.Request.Context(), request.skipFull)
		if !result.OK {
			httpx.WriteResult(c.Writer, sharedusecase.Failure[validationResponse](result))
			return
		}
		batch = result.Data.Result
		skipped = result.Data.FullValidationSkipped
	}
	h.logger().Info("Database validation completed", zap.Any("adminId", identity.UserID), zap.Int("hoaCount", len(batch.Results)), zap.Any("skipFullValidation", request.skipFull))
	httpx.WriteJSON(c.Writer, http.StatusOK, validationResponse{BatchImportResult: batch, FullValidationSkipped: skipped})
}

func nowOf(r *http.Request) *time.Time {
	now := clock.Now(r.Context())
	return &now
}
