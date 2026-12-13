// Package webshell serves the single-page application: the page shell with
// the head of the requested route, static files, and the page-request
// page-request decisions (guards, redirects, 404).
package webshell

import (
	_ "embed" // routes.json is the single source of route metadata
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed routes.json
var routesJSON []byte

// Guard names who may open a page.
type Guard string

// The page guards. Public is the default.
const (
	GuardPublic         Guard = "public"
	GuardRoot           Guard = "root"
	GuardUser           Guard = "user"
	GuardAdmin          Guard = "admin"
	GuardApprovedTenant Guard = "approvedTenant"
)

// PublicPage marks an indexable page and carries its description.
type PublicPage struct {
	Description string `json:"description"`
}

// Route is one entry of routes.json.
type Route struct {
	Pattern string      `json:"pattern"`
	Title   string      `json:"title,omitempty"`
	Public  *PublicPage `json:"public,omitempty"`
	Guard   Guard       `json:"guard,omitempty"`
	// Redirect is a fixed target for a caller the guard lets in, answered
	// with a 307. Callers the guard refuses are sent where the guard sends
	// them, so nobody is redirected twice.
	Redirect string `json:"redirect,omitempty"`
	// DefaultApartment makes the server send the caller to
	// "<pattern>/<their first apartment>" once the guard has passed; without
	// an apartment the page is served.
	DefaultApartment bool `json:"defaultApartment,omitempty"`

	segments []string
}

const paramPrefix = ":"

// Routes is the route table, in file order.
type Routes []Route

// LoadRoutes parses the embedded route table.
func LoadRoutes() Routes {
	routes, err := parseRoutes(routesJSON)
	if err != nil {
		panic(err)
	}
	return routes
}

func parseRoutes(data []byte) (Routes, error) {
	var routes Routes
	if err := json.Unmarshal(data, &routes); err != nil {
		return nil, fmt.Errorf("routes.json: %w", err)
	}
	for index := range routes {
		route := &routes[index]
		if !strings.HasPrefix(route.Pattern, "/") {
			return nil, fmt.Errorf("routes.json: pattern %q must start with /", route.Pattern)
		}
		if route.Guard == "" {
			route.Guard = GuardPublic
		}
		switch route.Guard {
		case GuardPublic, GuardRoot, GuardUser, GuardAdmin, GuardApprovedTenant:
		default:
			return nil, fmt.Errorf("routes.json: unknown guard %q on %s", route.Guard, route.Pattern)
		}
		route.segments = splitPath(route.Pattern)
	}
	return routes, nil
}

func splitPath(path string) []string {
	trimmed := strings.Trim(path, "/")
	if trimmed == "" {
		return []string{}
	}
	return strings.Split(trimmed, "/")
}

// Match finds the route of a path, or nil for the 404 page. A static segment
// wins over a parameter, as in React Router's ranking.
func (routes Routes) Match(path string) *Route {
	segments := splitPath(path)
	var best *Route
	bestStatic := -1
	for index := range routes {
		static, ok := routes[index].match(segments)
		if ok && static > bestStatic {
			best, bestStatic = &routes[index], static
		}
	}
	return best
}

func (r *Route) match(segments []string) (static int, ok bool) {
	if len(segments) != len(r.segments) {
		return 0, false
	}
	for index, want := range r.segments {
		switch {
		case strings.HasPrefix(want, paramPrefix):
			if segments[index] == "" {
				return 0, false
			}
		case want == segments[index]:
			static++
		default:
			return 0, false
		}
	}
	return static, true
}
