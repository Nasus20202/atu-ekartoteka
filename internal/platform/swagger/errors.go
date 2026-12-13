package swagger

import (
	"net/http"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

// codeStatuses maps each stable error code to the HTTP statuses its
// handlers answer with. Responses are derived from the operation's
// declared codes through this map, never from a default set.
var codeStatuses = map[string][]int{
	httpx.CodeInvalid:            {http.StatusBadRequest},
	httpx.CodeValidation:         {http.StatusBadRequest, http.StatusUnprocessableEntity},
	httpx.CodeInvalidCredentials: {http.StatusUnauthorized},
	httpx.CodeUnauthenticated:    {http.StatusUnauthorized},
	httpx.CodeForbidden:          {http.StatusForbidden},
	httpx.CodePasswordChange:     {http.StatusForbidden},
	httpx.CodeNotFound:           {http.StatusNotFound},
	httpx.CodeFailed:             {http.StatusInternalServerError},
}

var statusDescriptions = map[int]string{
	http.StatusBadRequest:            "Malformed or invalid request",
	http.StatusUnauthorized:          "Not signed in, or the credentials were refused",
	http.StatusForbidden:             "Signed in but not allowed (or a cross-origin mutation)",
	http.StatusNotFound:              "Not found, or not the caller's record",
	http.StatusRequestEntityTooLarge: "Request body too large",
	http.StatusUnprocessableEntity:   "Invalid request data",
	http.StatusInternalServerError:   "Internal server error",
}

// effectiveErrorCodes unions the handler-declared codes with the codes
// the router itself can answer with: the access guard (401/403), the
// cross-origin check on mutations (403 forbidden) and panic recovery
// (500 failed). Everything else comes from the operation's own list.
func effectiveErrorCodes(route httpx.Route, schema httpx.RouteSchema) []string {
	seen := map[string]bool{}
	var codes []string
	add := func(code string) {
		if !seen[code] {
			seen[code] = true
			codes = append(codes, code)
		}
	}
	for _, code := range schema.ErrorCodes {
		add(code)
	}
	if route.Policy == "User" || route.Policy == "Admin" {
		add(httpx.CodeUnauthenticated)
	}
	if route.Policy == "Admin" {
		add(httpx.CodeForbidden)
	}
	if route.Method != http.MethodGet && route.Method != http.MethodHead {
		add(httpx.CodeForbidden)
	}
	add(httpx.CodeFailed)
	return codes
}
