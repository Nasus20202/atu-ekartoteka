package httpapi

import (
	"net/http"
	"reflect"

	dataimport "github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

type uploadedFileBody struct {
	Path    string `json:"path,omitempty" description:"The HOA folder path of the file, for example TEST01/lok.txt." example:"TEST01/lok.txt"`
	Name    string `json:"name,omitempty" description:"The file name when path is not given." example:"lok.txt"`
	Content string `json:"content" validate:"required" description:"The file bytes, base64-encoded after gzip compression." example:"H4sIAAAAAAAAAwtJLUktLskvLSpOzcwpzUjMS8xPVVBI0QAA" required:"true"`
}

type importRequestBody struct {
	Files                   []uploadedFileBody `json:"files" validate:"required" description:"The uploaded legacy export files." required:"true"`
	CleanImport             bool               `json:"cleanImport,omitempty" description:"Remove stored charges the files no longer keep (asks for confirmation first)." example:"true"`
	SkipValidation          bool               `json:"skipValidation,omitempty" description:"Report validation findings as warnings and import anyway." example:"true"`
	ConfirmedChargeRemovals map[string]int     `json:"confirmedChargeRemovals,omitempty" description:"Per-HOA counts of charge removals the admin has seen and accepts." example:"{\"hoa_1\":2}"`
	SkipFullValidation      bool               `json:"skipFullValidation,omitempty" description:"Validate endpoint only: skip the full-database cross checks." example:"true"`
}

func registerSchemas(r *httpx.Router) {
	httpx.EnumTypes[reflect.TypeOf(dataimport.ImportErrorKind(""))] = []string{
		"duplicate-records", "balance-mismatch", "database", "transaction",
		"charge-removal-unconfirmed", "missing-files", "file-error",
	}
	httpx.EnumTypes[reflect.TypeOf(dataimport.ImportWarningKind(""))] = []string{
		"line-total", "charges-mismatch", "opening-balance-file",
		"opening-balance-calculated", "charges-removed", "skipped-records",
	}
	httpx.EnumTypes[reflect.TypeOf(dataimport.YearStatus(""))] = []string{"ok", "warning", "error"}

	r.RegisterSchema(http.MethodPost, "/api/admin/import", httpx.RouteSchema{
		OperationID: "importLegacyData", Summary: "Import the legacy HOA exports",
		Description: "Requires a signed-in administrator account. Imports lok, nal_czynsz, pow_czynsz and wplaty exports (JSON with base64-gzipped files, or multipart). Strict parsing: an unreadable amount, line number, year or share fails the HOA before anything is stored. When the files would remove stored charges, the result asks for confirmation (pendingChargeRemoval) unless confirmedChargeRemovals accepts the counts. Bodies over 200 MB get 413.",
		Request:     importRequestBody{}, Response: dataimport.BatchImportResult{},
		ErrorCodes: []string{httpx.CodeInvalid, httpx.CodeValidation, httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodPost, "/api/admin/import/validate", httpx.RouteSchema{
		OperationID: "validateLegacyData", Summary: "Validate imports or the stored data",
		Description: "Requires a signed-in administrator account. With files: the same checks as the import, without writing. Without files: validates what is already stored (skipFullValidation skips the full cross-checks); the answer carries fullValidationSkipped.",
		Request:     importRequestBody{}, Response: validationResponse{},
		ErrorCodes: []string{httpx.CodeInvalid, httpx.CodeValidation, httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeFailed},
	})
}
