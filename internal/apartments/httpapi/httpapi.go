// Package httpapi serves the admin apartment endpoints.
package httpapi

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/admin"
	"github.com/nasus20202/atu-ekartoteka/internal/apartments/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/clock"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

// Paths and parameters of the admin apartment endpoints.
const (
	detailPath        = "/api/admin/apartments/:hoaId/:apartmentId"
	hoaParam          = "hoaId"
	apartmentParam    = "apartmentId"
	modeParam         = "mode"
	assignableMode    = "assignable"
	paramUtility      = "period"
	paramAnnual       = "year"
	paramMeter        = "meter"
	paramReadingSort  = "readingSort"
	paramReadingOrder = "readingOrder"
	invalidMessage    = "Invalid request data"
)

// DefaultUnassignedLimit and MaxUnassignedLimit page the unassigned list.
const (
	DefaultUnassignedLimit = 10
	MaxUnassignedLimit     = 100
)

// Deps are what the endpoints need.
type Deps struct {
	Service *usecase.Service
}

type handlers struct {
	Deps
}

// Register adds the admin apartment endpoints.
func Register(r *httpx.Router, deps Deps) {
	h := &handlers{Deps: deps}
	r.Get(httpx.Admin, "/api/admin/apartments", h.list)
	r.Get(httpx.Admin, detailPath, h.detail)
	r.Patch(httpx.Admin, "/api/admin/apartments", h.setActive)
	r.Get(httpx.Admin, "/api/admin/unassigned-apartments", h.unassigned)
	registerSchemas(r)
}

func (h *handlers) list(c *gin.Context) {
	query := admin.ParseApartmentsQuery(c.Request.URL.Query())
	httpx.WriteResult(c.Writer, h.Service.List(c.Request.Context(), query))
}

func (h *handlers) detail(c *gin.Context) {
	// The association id is part of the address; the record is read by the
	// apartment id alone.
	httpx.WriteResult(c.Writer, h.Service.Detail(
		c.Request.Context(), c.Param(apartmentParam),
		readSelection(c.Request.URL.Query()), clock.Now(c.Request.Context()),
	))
}

type setActiveRequest struct {
	ApartmentID string `json:"apartmentId" description:"cuid2 identifier of the apartment this record belongs to; always the caller's own apartment on tenant endpoints." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	IsActive    *bool  `json:"isActive" description:"True when the apartment is active and visible to its tenant; inactive apartments are hidden from tenants." example:"true" required:"true"`
}

func (h *handlers) setActive(c *gin.Context) {
	var body setActiveRequest
	if !httpx.BindJSON(c, &body) {
		return
	}
	httpx.WriteResult(c.Writer, h.Service.SetActive(c.Request.Context(), body.ApartmentID, body.IsActive))
}

func (h *handlers) unassigned(c *gin.Context) {
	query := c.Request.URL.Query()
	page := positiveInt(query.Get("page"), 1)
	limit := min(positiveInt(query.Get("limit"), DefaultUnassignedLimit), MaxUnassignedLimit)
	httpx.WriteResult(c.Writer, h.Service.Unassigned(c.Request.Context(), query.Get(modeParam) == assignableMode, page, limit))
}

// positiveInt reads a leading positive integer the way parseInt did, or the
// fallback when there is none.
func positiveInt(text string, fallback int64) int64 {
	text = strings.TrimLeft(text, " \t\n\v\f\r")
	end := 0
	for end < len(text) && text[end] >= '0' && text[end] <= '9' {
		end++
	}
	if end == 0 {
		return fallback
	}
	parsed, err := strconv.ParseInt(text[:end], 10, 64)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

// readParam reads one non-empty value of a query parameter; a repeated
// parameter counts as not given.
func readParam(values url.Values, name string) *string {
	list := values[name]
	if len(list) != 1 || list[0] == "" {
		return nil
	}
	return &list[0]
}

// readSelection reads the selection of the settlement views from the query.
func readSelection(values url.Values) settlements.Selection {
	return settlements.Selection{
		UtilityID: readParam(values, paramUtility),
		AnnualID:  readParam(values, paramAnnual),
		Readings: settlements.ToReadingsQuery(
			readParam(values, paramMeter),
			readParam(values, paramReadingSort),
			readParam(values, paramReadingOrder),
		),
	}
}
