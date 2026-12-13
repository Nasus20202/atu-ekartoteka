package swagger

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

func TestEffectiveErrorCodesAddsRouterAnswers(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		route  httpx.Route
		schema httpx.RouteSchema
		want   []string
	}{
		{
			name:   "public read keeps only its own codes and the panic recovery",
			route:  httpx.Route{Method: http.MethodGet, Policy: "Public"},
			schema: httpx.RouteSchema{ErrorCodes: []string{httpx.CodeNotFound}},
			want:   []string{httpx.CodeNotFound, httpx.CodeFailed},
		},
		{
			name:   "user mutation adds the access guard and the cross-origin check",
			route:  httpx.Route{Method: http.MethodPost, Policy: "User"},
			schema: httpx.RouteSchema{ErrorCodes: []string{httpx.CodeInvalid}},
			want:   []string{httpx.CodeInvalid, httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeFailed},
		},
		{
			name:   "admin read adds unauthenticated and forbidden",
			route:  httpx.Route{Method: http.MethodGet, Policy: "Admin"},
			schema: httpx.RouteSchema{},
			want:   []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeFailed},
		},
		{
			name:   "duplicate declared codes are listed once",
			route:  httpx.Route{Method: http.MethodGet, Policy: "User"},
			schema: httpx.RouteSchema{ErrorCodes: []string{httpx.CodeUnauthenticated}},
			want:   []string{httpx.CodeUnauthenticated, httpx.CodeFailed},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := effectiveErrorCodes(tc.route, tc.schema)
			assert.Equal(t, tc.want, got, "effectiveErrorCodes = %v, want %v", got, tc.want)
		})
	}
}

func TestEveryErrorCodeHasStatusesAndTheEnumIsRegistered(t *testing.T) {
	t.Parallel()
	for _, code := range httpx.ErrorCodes {
		_, ok := codeStatuses[code]
		assert.True(t, ok, "error code %q has no HTTP status", code)
	}
	assert.Equal(t, httpx.ErrorCodes, httpx.EnumTypes[reflect.TypeOf(errorCode(""))], "the errorCode enum must list every stable error code")
}

func TestRequestBodiesAddThePayloadTooLargeAnswer(t *testing.T) {
	t.Parallel()
	routes := []httpx.Route{{Method: http.MethodPost, Path: "/api/records/:id", Policy: "Public"}}
	schemas := map[string]httpx.RouteSchema{
		"POST /api/records/:id": {Params: recordPath{}, Request: recordBody{}},
	}
	doc := buildTestSpec(t, routes, schemas)
	responses := doc.Paths["/api/records/{id}"]["post"]["responses"].(map[string]any)
	_, ok := responses["413"]
	assert.True(t, ok, "a request body must document 413, got %v", keys(responses))
	_, ok = responses["500"]
	assert.True(t, ok, "every operation must document 500, got %v", keys(responses))
}
