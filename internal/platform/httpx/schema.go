package httpx

import "reflect"

// RouteSchema describes one operation for the OpenAPI spec: its typed
// bodies and parameters (reflected from the Go types) and its human
// documentation. Request/Response/Query are example values; a nil Request
// means the operation takes no body. SuccessStatus defaults to 200.
type RouteSchema struct {
	Request  any
	Response any
	Query    any

	// OperationID is the stable camelCase name the generated client uses.
	OperationID string
	// Summary is one short human sentence about the operation.
	Summary string
	// Description explains behaviour, access, scoping and side effects.
	Description string
	// SuccessStatus is the 2xx status of a successful answer (204 and
	// redirects carry no body schema).
	SuccessStatus int
	// PathParams documents path parameters by name.
	PathParams map[string]ParamDoc
	// ErrorCodes lists the error codes this operation can produce.
	ErrorCodes []string
}

// ParamDoc documents one path or query parameter.
type ParamDoc struct {
	Description string
	Format      string
	Example     string
	Minimum     *float64
	Maximum     *float64
}

type schemaKey struct {
	method string
	path   string
}

// RegisterSchema records the typed bodies of an operation; call it next to
// the route registration. It panics on a duplicate registration.
func (rt *Router) RegisterSchema(method, path string, schema RouteSchema) {
	key := schemaKey{method, path}
	if rt.schemas == nil {
		rt.schemas = map[schemaKey]RouteSchema{}
	}
	if _, dup := rt.schemas[key]; dup {
		panic("httpx: duplicate schema for " + method + " " + path)
	}
	rt.schemas[key] = schema
}

// Schemas returns the registered operation schemas by "METHOD /path".
func (rt *Router) Schemas() map[string]RouteSchema {
	out := make(map[string]RouteSchema, len(rt.schemas))
	for key, schema := range rt.schemas {
		out[key.method+" "+key.path] = schema
	}
	return out
}

// EnumTypes maps named string types to their allowed values, for the
// OpenAPI enum schemas. Domains register their enums next to their routes.
var EnumTypes = map[reflect.Type][]string{}
