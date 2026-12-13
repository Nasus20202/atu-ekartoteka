package swagger

import (
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

func TestEffectiveErrorCodesAddsRouterAnswers(t *testing.T) {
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
			if got := effectiveErrorCodes(tc.route, tc.schema); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("effectiveErrorCodes = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEveryErrorCodeHasStatusesAndTheEnumIsRegistered(t *testing.T) {
	for _, code := range httpx.ErrorCodes {
		if _, ok := codeStatuses[code]; !ok {
			t.Errorf("error code %q has no HTTP status", code)
		}
	}
	if !slices.Equal(httpx.EnumTypes[reflect.TypeOf(errorCode(""))], httpx.ErrorCodes) {
		t.Error("the errorCode enum must list every stable error code")
	}
}

func TestRequestBodiesAddThePayloadTooLargeAnswer(t *testing.T) {
	routes := []httpx.Route{{Method: http.MethodPost, Path: "/api/records/:id", Policy: "Public"}}
	schemas := map[string]httpx.RouteSchema{
		"POST /api/records/:id": {Params: recordPath{}, Request: recordBody{}},
	}
	doc := buildTestSpec(t, routes, schemas)
	responses := doc.Paths["/api/records/{id}"]["post"]["responses"].(map[string]any)
	if _, ok := responses["413"]; !ok {
		t.Errorf("a request body must document 413, got %v", keys(responses))
	}
	if _, ok := responses["500"]; !ok {
		t.Errorf("every operation must document 500, got %v", keys(responses))
	}
}
