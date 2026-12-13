package app

import (
	"context"
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"
	"text/tabwriter"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/config"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/migrate"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/swagger"
)

const (
	usage = `Usage: ekartoteka <command>

Commands:
  serve     run the HTTP server (and the scheduled jobs)
  migrate   apply the pending database migrations
  migrate status
            list the migrations and whether each is applied
  routes    print every registered route with its access policy
  openapi   print the OpenAPI document of the registered routes
  healthcheck
            probe the readiness endpoint of a running server (exit 0/1)
  version   print the application version
`
	// routesDatabaseURL lets `routes` build the router without a database:
	// the pools connect lazily and the command never queries.
	routesDatabaseURL = "postgresql://localhost/unused"

	timeLayout = "2006-01-02 15:04:05"

	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

var commands = []string{"serve", "migrate", "migrate status", "routes", "openapi", "healthcheck", "version"}

// Main runs a command of the binary and returns its exit code.
func Main(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	command := strings.Join(args, " ")
	if !slices.Contains(commands, command) {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	cfg := config.Load()

	var err error
	switch command {
	case "serve":
		err = Serve(ctx, cfg)
	case "migrate":
		err = Migrate(ctx, cfg, stdout)
	case "migrate status":
		err = MigrationStatus(ctx, cfg, stdout)
	case "routes":
		err = PrintRoutes(ctx, cfg, stdout)
	case "openapi":
		// The spec is the only stdout output; logs go to stderr.
		defer logging.SetOutput(stderr)()
		err = PrintOpenAPI(ctx, cfg, stdout)
	case "healthcheck":
		err = Healthcheck(ctx, cfg)
	case "version":
		_, err = fmt.Fprintln(stdout, Version)
	default:
		fmt.Fprint(stderr, usage)
		return exitUsage
	}

	if err != nil {
		logging.New("main").Error("Command failed", zap.Any("command", command), zap.Error(err))
		fmt.Fprintf(stderr, "ekartoteka %s: %v\n", command, err)
		return exitError
	}
	return exitOK
}

// Migrate applies the pending migrations and reports what it did.
func Migrate(ctx context.Context, cfg config.Config, stdout io.Writer) error {
	result, err := migrate.Run(ctx, cfg.DatabaseURL, logging.New("migrate"))
	for _, name := range result.Applied {
		fmt.Fprintf(stdout, "Applied migration %s\n", name)
	}
	if err != nil {
		return err
	}

	fmt.Fprintf(stdout, "%d migrations embedded\n", result.Total)
	if len(result.Applied) == 0 {
		fmt.Fprintln(stdout, "No pending migrations to apply.")
		return nil
	}
	fmt.Fprintln(stdout, "All migrations have been successfully applied.")
	return nil
}

// MigrationStatus lists the embedded migrations and whether each is applied.
func MigrationStatus(ctx context.Context, cfg config.Config, stdout io.Writer) error {
	report, err := migrate.Status(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	table := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "MIGRATION\tAPPLIED AT (UTC)")
	for _, state := range report.Migrations {
		applied := "pending"
		if state.Applied {
			applied = state.AppliedAt.UTC().Format(timeLayout)
		}
		fmt.Fprintf(table, "%s\t%s\n", state.Name, applied)
	}
	if err := table.Flush(); err != nil {
		return err
	}
	return nil
}

// buildRouter wires the full router without serving it, for the routes
// listing and the OpenAPI document.
func buildRouter(ctx context.Context, cfg config.Config) (*httpx.Router, *database.DB, error) {
	if cfg.DatabaseURL == "" {
		cfg.DatabaseURL = routesDatabaseURL
	}
	db, err := openDatabase(ctx, cfg)
	if err != nil {
		return nil, nil, err
	}
	parts, err := buildParts(cfg, db, newShared())
	if err != nil {
		db.Close()
		return nil, nil, err
	}
	return NewRouter(cfg, db, parts, Telemetry{}), db, nil
}

// Routes lists every route of the server, sorted by path and method.
func Routes(ctx context.Context, cfg config.Config) ([]httpx.Route, error) {
	router, db, err := buildRouter(ctx, cfg)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	routes := router.Routes()
	sort.SliceStable(routes, func(i, j int) bool {
		if routes[i].Path != routes[j].Path {
			return routes[i].Path < routes[j].Path
		}
		return routes[i].Method < routes[j].Method
	})
	return routes, nil
}

// PrintRoutes writes the route listing as a table.
func PrintRoutes(ctx context.Context, cfg config.Config, stdout io.Writer) error {
	routes, err := Routes(ctx, cfg)
	if err != nil {
		return err
	}
	table := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "METHOD\tPATH\tPOLICY\tNOTES")
	for _, route := range routes {
		fmt.Fprintf(table, "%s\t%s\t%s\t%s\n", route.Method, route.Path, route.Policy, routeNotes(route))
	}
	return table.Flush()
}

// PrintOpenAPI writes the OpenAPI document built from the registered
// routes, the input the SPA client types are generated from.
func PrintOpenAPI(ctx context.Context, cfg config.Config, stdout io.Writer) error {
	router, db, err := buildRouter(ctx, cfg)
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = stdout.Write(swagger.BuildSpec(router.Routes(), router.Schemas(), Version))
	return err
}

func routeNotes(route httpx.Route) string {
	if route.Attempt != "" {
		return "logs: " + route.Attempt
	}
	return ""
}
