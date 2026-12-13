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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/config"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/session"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
)

func TestMainUsageAndRoutesCommands(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Main(context.Background(), []string{"frobnicate"}, &stdout, &stderr)
	assert.Equal(t, exitUsage, code, "unknown command code = %d, want %d", code, exitUsage)
	assert.True(t, strings.Contains(stderr.String(), "Usage:"), "usage missing: %q", stderr.String())
	stdout.Reset()
	stderr.Reset()
	code = Main(context.Background(), []string{"migrate", "sideways"}, &stdout, &stderr)
	assert.Equal(t, exitUsage, code, "unknown subcommand code = %d, want %d", code, exitUsage)
}

func TestPrintRoutesAndOpenAPIWithoutDatabase(t *testing.T) {
	ctx := context.Background()
	cfg := config.Config{} // buildRouter falls back to the placeholder URL.

	routes, err := Routes(ctx, cfg)
	require.NoError(t, err, "routes = %d %v", len(routes), err)
	require.NotEqual(t, 0, len(routes), "routes = %d %v", len(routes), err)
	for _, route := range routes {
		assert.True(t, strings.Contains(route.Path, "/"), "bad route path %q", route.Path)
	}

	var out bytes.Buffer
	err = PrintRoutes(ctx, cfg, &out)
	require.NoError(t, err)
	assert.True(t, strings.Contains(out.String(), "METHOD"), "routes table = %.200s", out.String())
	assert.True(t, strings.Contains(out.String(), "/api/auth/login"), "routes table = %.200s", out.String())

	out.Reset()
	err = PrintOpenAPI(ctx, cfg, &out)
	require.NoError(t, err)
	assert.True(t, strings.Contains(out.String(), `"openapi"`), "openapi = %.200s", out.String())
}

func TestMigrateAndStatusFailOnBadURL(t *testing.T) {
	cfg := config.Config{DatabaseURL: "postgresql://127.0.0.1:1/nope"}
	var out bytes.Buffer
	err := Migrate(context.Background(), cfg, &out)
	assert.NotNil(t, err, "unreachable database must fail migrate")
	err = MigrationStatus(context.Background(), cfg, &out)
	assert.NotNil(t, err, "unreachable database must fail status")
}

func TestHealthcheckAgainstStubServer(t *testing.T) {
	serve := func(status int) (port string, cleanup func()) {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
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
	err := Healthcheck(context.Background(), cfg)
	assert.NoError(t, err, "ready server = %v", err)
	cleanup()

	port, cleanup = serve(http.StatusServiceUnavailable)
	cfg.Port = port
	err = Healthcheck(context.Background(), cfg)
	require.Error(t, err, "non-200 readiness must fail")
	assert.Contains(t, err.Error(), "503", "error = %v", err)
	cleanup()

	cfg.Port = "1"
	err = Healthcheck(context.Background(), cfg)
	assert.NotNil(t, err, "closed port must fail")
}

func TestPageAccessAdapters(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err, "seed: %v", err)
	}
	exec(`INSERT INTO "User" (id, email, role, status, "updatedAt") VALUES ('u1', 'u1@example.com', 'TENANT', 'APPROVED', now())`)
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('h1', 'h1', 'HOA', now())`)
	exec(`INSERT INTO "Apartment" (id, number, "homeownersAssociationId", "userId", "isActive", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ('a1', '1', 'h1', 'u1', true, 'a1', 'a1', now())`)

	access := pageAccess{users: userstore.NewUsers(db)}
	account, found, err := access.FindAccount(ctx, "u1")
	assert.NoError(t, err, "account = %+v %v %v", account, found, err)
	assert.True(t, found, "account = %+v %v %v", account, found, err)
	assert.Equal(t, "TENANT", account.Role, "account = %+v %v %v", account, found, err)
	assert.Equal(t, "APPROVED", account.Status, "account = %+v %v %v", account, found, err)
	_, found, err = access.FindAccount(ctx, "nobody")
	assert.NoError(t, err, "missing account = %v %v", found, err)
	assert.False(t, found, "missing account = %v %v", found, err)
	id, found, err := access.DefaultApartmentID(ctx, "u1")
	assert.NoError(t, err, "default apartment = %q %v %v", id, found, err)
	assert.True(t, found, "default apartment = %q %v %v", id, found, err)
	assert.Equal(t, "a1", id, "default apartment = %q %v %v", id, found, err)
	_, found, err = access.DefaultApartmentID(ctx, "nobody")
	assert.NoError(t, err, "missing default = %v %v", found, err)
	assert.False(t, found, "missing default = %v %v", found, err)
}

func TestNewAuthServiceGoogleWiring(t *testing.T) {
	db := dbtest.New(t).DB
	sessions, err := session.New(session.Config{
		Secret: strings.Repeat("s", 32), PublicURL: "http://localhost:3000",
	})
	require.NoError(t, err)
	plain := newAuthService(config.Config{}, db, newShared(), sessions)
	assert.Nil(t, plain.Google, "google must stay nil without configuration")
	assert.NotNil(t, plain.Now, "clock seams must be wired")
	assert.NotNil(t, plain.Later, "clock seams must be wired")
	withGoogle := config.Config{}
	withGoogle.Google.ClientID = "client-id"
	withGoogle.Google.ClientSecret = "client-secret"
	service := newAuthService(withGoogle, db, newShared(), sessions)
	require.NotNil(t, service.Google, "google must be wired when configured")
	assert.True(t, service.GoogleEnabled(), "service must report google enabled")
	// The background-task seam runs the task off the caller's cancellation.
	done := make(chan string, 1)
	service.Later(context.Background(), func(ctx context.Context) { done <- fmt.Sprint(ctx.Err() == nil) })
	got := <-done
	assert.Equal(t, "true", got, "later task context = %s", got)
	_ = io.Discard
}

func TestMainRoutesOpenAPIHealthcheckAndFailures(t *testing.T) {
	ctx := context.Background()

	t.Setenv("DATABASE_URL", "")
	t.Setenv("APP_ENV", "")
	var out, errOut bytes.Buffer
	code := Main(ctx, []string{"routes"}, &out, &errOut)
	require.Equal(t, exitOK, code, "routes: code %d stderr %s", code, errOut.String())
	assert.True(t, strings.Contains(out.String(), "/api/auth/login"), "routes output missing login: %.200s", out.String())

	out.Reset()
	errOut.Reset()
	code = Main(ctx, []string{"openapi"}, &out, &errOut)
	require.Equal(t, exitOK, code, "openapi: code %d stderr %s", code, errOut.String())
	assert.True(t, strings.Contains(out.String(), `"openapi"`), "openapi output = %.200s", out.String())

	t.Setenv("PORT", "1")
	out.Reset()
	errOut.Reset()
	code = Main(ctx, []string{"healthcheck"}, &out, &errOut)
	assert.Equal(t, exitError, code, "healthcheck on closed port: code %d, want %d", code, exitError)

	t.Setenv("DATABASE_URL", "postgresql://127.0.0.1:1/nope")
	out.Reset()
	errOut.Reset()
	code = Main(ctx, []string{"migrate"}, &out, &errOut)
	assert.Equal(t, exitError, code, "migrate unreachable: code %d, want %d", code, exitError)
	out.Reset()
	errOut.Reset()
	code = Main(ctx, []string{"migrate", "status"}, &out, &errOut)
	assert.Equal(t, exitError, code, "migrate status unreachable: code %d, want %d", code, exitError)

	// Production refuses a weak secret before anything starts.
	t.Setenv("APP_ENV", "production")
	t.Setenv("AUTH_SECRET", "short")
	out.Reset()
	errOut.Reset()
	code = Main(ctx, []string{"serve"}, &out, &errOut)
	assert.Equal(t, exitError, code, "serve weak secret: code %d, want %d", code, exitError)
}

func TestCrossOriginOf(t *testing.T) {
	provided := func(c *gin.Context) { c.Status(http.StatusTeapot) }
	assert.NotNil(t, crossOriginOf(Parts{CrossOrigin: provided}), "provided cross-origin handler must be returned")
	handler := crossOriginOf(Parts{})
	require.NotNil(t, handler, "default cross-origin handler must exist")
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "http://localhost:3000/api/auth/login", nil)
	c.Request.Header.Set("Origin", "https://evil.example.com")
	handler(c)
	assert.Equal(t, http.StatusForbidden, rec.Code, "foreign origin = %d, want 403", rec.Code)
}

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

func TestMigrationStatusAndPrintOpenAPIFailingWriters(t *testing.T) {
	cfg := config.Config{DatabaseURL: dbtest.New(t).URL}
	err := MigrationStatus(context.Background(), cfg, failingWriter{err: errors.New("disk full")})
	assert.NotNil(t, err, "a failing writer must fail the status table")
	err = PrintOpenAPI(context.Background(), config.Config{}, failingWriter{err: errors.New("disk full")})
	assert.NotNil(t, err, "a failing writer must fail the OpenAPI print")
	_, err = Routes(context.Background(), config.Config{DatabaseURL: "://bad url"})
	assert.NotNil(t, err, "an unparseable database URL must fail Routes")
	_, err = Routes(context.Background(), config.Config{
		AppEnv: config.EnvProduction, AuthSecret: strings.Repeat("s", 40), AuthURL: "://bad url",
	})
	assert.NotNil(t, err, "a bad public URL must fail router building")
}
