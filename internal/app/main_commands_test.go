package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/config"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/session"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
)

func TestMainUsageAndRoutesCommands(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Main(context.Background(), []string{"frobnicate"}, &stdout, &stderr); code != exitUsage {
		t.Errorf("unknown command code = %d, want %d", code, exitUsage)
	}
	if !strings.Contains(stderr.String(), "Usage:") {
		t.Errorf("usage missing: %q", stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := Main(context.Background(), []string{"migrate", "sideways"}, &stdout, &stderr); code != exitUsage {
		t.Errorf("unknown subcommand code = %d, want %d", code, exitUsage)
	}
}

func TestPrintRoutesAndOpenAPIWithoutDatabase(t *testing.T) {
	ctx := context.Background()
	cfg := config.Config{} // buildRouter falls back to the placeholder URL.

	routes, err := Routes(ctx, cfg)
	if err != nil || len(routes) == 0 {
		t.Fatalf("routes = %d %v", len(routes), err)
	}
	for _, route := range routes {
		if !strings.Contains(route.Path, "/") {
			t.Errorf("bad route path %q", route.Path)
		}
	}

	var out bytes.Buffer
	if err := PrintRoutes(ctx, cfg, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "METHOD") || !strings.Contains(out.String(), "/api/auth/login") {
		t.Errorf("routes table = %.200s", out.String())
	}

	out.Reset()
	if err := PrintOpenAPI(ctx, cfg, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"openapi"`) {
		t.Errorf("openapi = %.200s", out.String())
	}
}

func TestMigrateAndStatusFailOnBadURL(t *testing.T) {
	cfg := config.Config{DatabaseURL: "postgresql://127.0.0.1:1/nope"}
	var out bytes.Buffer
	if err := Migrate(context.Background(), cfg, &out); err == nil {
		t.Error("unreachable database must fail migrate")
	}
	if err := MigrationStatus(context.Background(), cfg, &out); err == nil {
		t.Error("unreachable database must fail status")
	}
}

func TestHealthcheckAgainstStubServer(t *testing.T) {
	serve := func(status int) (port string, cleanup func()) {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != readinessPath {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.WriteHeader(status)
		})}
		go func() { _ = server.Serve(listener) }()
		_, port, _ = net.SplitHostPort(listener.Addr().String())
		return port, func() { _ = server.Close() }
	}

	port, cleanup := serve(http.StatusOK)
	cfg := config.Config{Port: port}
	if err := Healthcheck(context.Background(), cfg); err != nil {
		t.Errorf("ready server = %v", err)
	}
	cleanup()

	port, cleanup = serve(http.StatusServiceUnavailable)
	cfg.Port = port
	if err := Healthcheck(context.Background(), cfg); err == nil {
		t.Error("non-200 readiness must fail")
	} else if !strings.Contains(err.Error(), "503") {
		t.Errorf("error = %v", err)
	}
	cleanup()

	cfg.Port = "1"
	if err := Healthcheck(context.Background(), cfg); err == nil {
		t.Error("closed port must fail")
	}
}

func TestPageAccessAdapters(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	exec(`INSERT INTO "User" (id, email, role, status, "updatedAt") VALUES ('u1', 'u1@example.com', 'TENANT', 'APPROVED', now())`)
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('h1', 'h1', 'HOA', now())`)
	exec(`INSERT INTO "Apartment" (id, number, "homeownersAssociationId", "userId", "isActive", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ('a1', '1', 'h1', 'u1', true, 'a1', 'a1', now())`)

	access := pageAccess{users: userstore.NewUsers(db)}
	account, found, err := access.FindAccount(ctx, "u1")
	if err != nil || !found || account.Role != "TENANT" || account.Status != "APPROVED" {
		t.Errorf("account = %+v %v %v", account, found, err)
	}
	if _, found, err := access.FindAccount(ctx, "nobody"); err != nil || found {
		t.Errorf("missing account = %v %v", found, err)
	}
	id, found, err := access.DefaultApartmentID(ctx, "u1")
	if err != nil || !found || id != "a1" {
		t.Errorf("default apartment = %q %v %v", id, found, err)
	}
	if _, found, err := access.DefaultApartmentID(ctx, "nobody"); err != nil || found {
		t.Errorf("missing default = %v %v", found, err)
	}
}

func TestNewAuthServiceGoogleWiring(t *testing.T) {
	db := dbtest.New(t).DB
	sessions, err := session.New(session.Config{
		Secret: strings.Repeat("s", 32), PublicURL: "http://localhost:3000",
	})
	if err != nil {
		t.Fatal(err)
	}
	plain := newAuthService(config.Config{}, db, newShared(), sessions)
	if plain.Google != nil {
		t.Error("google must stay nil without configuration")
	}
	if plain.Now == nil || plain.Later == nil {
		t.Error("clock seams must be wired")
	}
	withGoogle := config.Config{}
	withGoogle.Google.ClientID = "client-id"
	withGoogle.Google.ClientSecret = "client-secret"
	service := newAuthService(withGoogle, db, newShared(), sessions)
	if service.Google == nil {
		t.Fatal("google must be wired when configured")
	}
	if !service.GoogleEnabled() {
		t.Error("service must report google enabled")
	}
	// The background-task seam runs the task off the caller's cancellation.
	done := make(chan string, 1)
	service.Later(context.Background(), func(ctx context.Context) { done <- fmt.Sprint(ctx.Err() == nil) })
	if got := <-done; got != "true" {
		t.Errorf("later task context = %s", got)
	}
	_ = io.Discard
}

func TestMainRoutesOpenAPIHealthcheckAndFailures(t *testing.T) {
	ctx := context.Background()

	t.Setenv("DATABASE_URL", "")
	t.Setenv("APP_ENV", "")
	var out, errOut bytes.Buffer
	if code := Main(ctx, []string{"routes"}, &out, &errOut); code != exitOK {
		t.Fatalf("routes: code %d stderr %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "/api/auth/login") {
		t.Errorf("routes output missing login: %.200s", out.String())
	}

	out.Reset()
	errOut.Reset()
	if code := Main(ctx, []string{"openapi"}, &out, &errOut); code != exitOK {
		t.Fatalf("openapi: code %d stderr %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), `"openapi"`) {
		t.Errorf("openapi output = %.200s", out.String())
	}

	t.Setenv("PORT", "1")
	out.Reset()
	errOut.Reset()
	if code := Main(ctx, []string{"healthcheck"}, &out, &errOut); code != exitError {
		t.Errorf("healthcheck on closed port: code %d, want %d", code, exitError)
	}

	t.Setenv("DATABASE_URL", "postgresql://127.0.0.1:1/nope")
	out.Reset()
	errOut.Reset()
	if code := Main(ctx, []string{"migrate"}, &out, &errOut); code != exitError {
		t.Errorf("migrate unreachable: code %d, want %d", code, exitError)
	}
	out.Reset()
	errOut.Reset()
	if code := Main(ctx, []string{"migrate", "status"}, &out, &errOut); code != exitError {
		t.Errorf("migrate status unreachable: code %d, want %d", code, exitError)
	}

	// Production refuses a weak secret before anything starts.
	t.Setenv("APP_ENV", "production")
	t.Setenv("AUTH_SECRET", "short")
	out.Reset()
	errOut.Reset()
	if code := Main(ctx, []string{"serve"}, &out, &errOut); code != exitError {
		t.Errorf("serve weak secret: code %d, want %d", code, exitError)
	}
}

func TestCrossOriginOf(t *testing.T) {
	provided := func(c *gin.Context) { c.Status(http.StatusTeapot) }
	if crossOriginOf(Parts{CrossOrigin: provided}) == nil {
		t.Error("provided cross-origin handler must be returned")
	}
	handler := crossOriginOf(Parts{})
	if handler == nil {
		t.Fatal("default cross-origin handler must exist")
	}
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "http://localhost:3000/api/auth/login", nil)
	c.Request.Header.Set("Origin", "https://evil.example.com")
	handler(c)
	if rec.Code != http.StatusForbidden {
		t.Errorf("foreign origin = %d, want 403", rec.Code)
	}
}

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

func TestMigrationStatusAndPrintOpenAPIFailingWriters(t *testing.T) {
	cfg := config.Config{DatabaseURL: dbtest.New(t).URL}
	if err := MigrationStatus(context.Background(), cfg, failingWriter{err: errors.New("disk full")}); err == nil {
		t.Error("a failing writer must fail the status table")
	}
	if err := PrintOpenAPI(context.Background(), config.Config{}, failingWriter{err: errors.New("disk full")}); err == nil {
		t.Error("a failing writer must fail the OpenAPI print")
	}
	if _, err := Routes(context.Background(), config.Config{DatabaseURL: "://bad url"}); err == nil {
		t.Error("an unparseable database URL must fail Routes")
	}
	if _, err := Routes(context.Background(), config.Config{
		AppEnv: config.EnvProduction, AuthSecret: strings.Repeat("s", 40), AuthURL: "://bad url",
	}); err == nil {
		t.Error("a bad public URL must fail router building")
	}
}
