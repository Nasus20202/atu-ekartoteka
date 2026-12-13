package httpapi

import (
	"net/http"
	"reflect"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

type settlementUploadRequest struct {
	Files          []settlements.EncodedFile  `json:"files" validate:"required" description:"The printout files, each base64-encoded PDF content with its name." required:"true"`
	Confirmations  []settlements.Confirmation `json:"confirmations,omitempty" description:"Admin confirmations of preview findings that would otherwise block the import."`
	CleanImport    bool                       `json:"cleanImport,omitempty" description:"Remove stored settlements of the same kind and periods first." example:"true"`
	SkipValidation bool                       `json:"skipValidation,omitempty" description:"Report validation findings as warnings instead of refusing." example:"true"`
}

type settlementsQuery struct {
	UtilityPeriod *string `query:"period" json:"period,omitempty" description:"The utility settlement period (YYYYMM) to show." example:"202501"`
	AnnualYear    *string `query:"year" json:"year,omitempty" description:"The annual settlement year to show." example:"2025"`
	Meter         *string `query:"meter" json:"meter,omitempty" description:"The meter device to filter readings by." example:"Wodomierz główny"`
	ReadingSort   *string `query:"readingSort" json:"readingSort,omitempty" description:"Reading sort key." example:"Lipowa 5/1"`
	ReadingOrder  *string `query:"readingOrder" json:"readingOrder,omitempty" description:"Reading sort direction: asc or desc." example:"Lipowa 5/1"`
}

// Path parameter of the tenant settlement operations.
type apartmentPath struct {
	ApartmentID string `path:"apartmentId" description:"The apartment id; only the caller's own apartments answer." format:"cuid2" example:"cmiqi2top0006x0ko1234abcd"`
}

func registerSchemas(r *httpx.Router) {
	httpx.EnumTypes[reflect.TypeOf(settlements.DocumentType(""))] = []string{"utility", "annual"}
	httpx.EnumTypes[reflect.TypeOf(settlements.ConfirmationReason(""))] = []string{"owner-annotation", "replace"}
	httpx.EnumTypes[reflect.TypeOf(settlements.IssueKind(""))] = []string{"unreadable", "unknown-document", "unrecognised", "duplicate", "match", "inconsistent", "unstorable", "aborted", "rounding"}
	httpx.EnumTypes[reflect.TypeOf(settlements.Severity(""))] = []string{"error", "warning"}

	r.RegisterSchema(http.MethodGet, "/api/settlements/default-apartment", httpx.RouteSchema{
		OperationID: "getDefaultApartment", Summary: "Read the caller's default apartment",
		Description: "Requires a signed-in session. The apartment the settlement views open on, or null when the caller has none.",
		Response:    settlements.DefaultApartmentDTO{},
		ErrorCodes:  []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodGet, "/api/settlements/apartments/:apartmentId", httpx.RouteSchema{
		OperationID: "getApartmentSettlements", Summary: "Read one apartment's settlements",
		Description: "Requires a signed-in session. Utility and annual settlements of one of the caller's apartments with the selected period/year and meter readings; amounts are decimal strings in złoty, dates ISO. 404 when the apartment is not the caller's.",
		Response:    settlements.TenantSettlementsDTO{}, Query: settlementsQuery{},
		Params:     apartmentPath{},
		ErrorCodes: []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeNotFound, httpx.CodeFailed},
	})
}

func registerImportSchemas(r *httpx.Router) {
	r.RegisterSchema(http.MethodPost, "/api/admin/import/settlements/preview", httpx.RouteSchema{
		OperationID: "previewSettlementImport", Summary: "Preview a settlement printout import",
		Description: "Requires a signed-in administrator account. Parses the uploaded printouts (multipart or JSON with base64 files) and answers the records and findings without writing; matching is by apartment and owner annotations. Bodies over 200 MB get 413.",
		Request:     settlementUploadRequest{}, Response: settlements.PreviewResponse{},
		ErrorCodes: []string{httpx.CodeInvalid, httpx.CodeValidation, httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodPost, "/api/admin/import/settlements", httpx.RouteSchema{
		OperationID: "importSettlements", Summary: "Import settlement printouts",
		Description: "Requires a signed-in administrator account. Parses and writes the uploaded printouts; findings that block (unmatched owner, replaced periods) need explicit confirmations from a preview round. cleanImport removes stored settlements of the same kind and periods first. Bodies over 200 MB get 413.",
		Request:     settlementUploadRequest{}, Response: settlements.ImportResponse{},
		ErrorCodes: []string{httpx.CodeInvalid, httpx.CodeValidation, httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeFailed},
	})
}
