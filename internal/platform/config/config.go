// Package config reads the typed environment of the server. Every variable
// keeps the names documented in .env.example. String variables are parsed
// with caarlos0/env from their `env` tags; the pool settings, the replica
// list, the durations and the boolean flags keep their exact historical
// semantics (plain positive integers with reported fallbacks, comma lists
// with trimming, silent duration fallbacks, and flags that are on only for
// the exact value "true"), so they are read manually after the parse.
package config

import (
	"os"
	"reflect"
	"strings"
	"time"

	caarlosenv "github.com/caarlos0/env/v11"
)

const (
	// listenHost is every interface. It is not read from HOSTNAME: shells and
	// container runtimes set that to the machine name.
	listenHost          = "0.0.0.0"
	defaultAppURL       = "http://localhost:3000"
	defaultServiceName  = "atu-ekartoteka"
	defaultStickyWindow = 5 * time.Second
	// defaultHTTPIdleTimeout suits a server exposed directly. Behind a gateway
	// whose upstream idle timeout is longer (Envoy Gateway defaults to 1h), set
	// HTTP_IDLE_TIMEOUT above that value.
	defaultHTTPIdleTimeout = 120 * time.Second

	// EnvDevelopment is the APP_ENV value of a local development server.
	EnvDevelopment = "development"
	// EnvProduction is the APP_ENV value of a deployment.
	EnvProduction = "production"
	flagTrue      = "true"
)

// Config is the environment of one server process.
type Config struct {
	DatabaseURL string `env:"DATABASE_URL"`
	// DatabaseReplicaURLs is read manually (comma list, trimmed).
	DatabaseReplicaURLs []string
	// TrustedProxies is read manually (comma list of addresses or CIDR
	// ranges): the proxies whose X-Forwarded-For names the client.
	TrustedProxies []string
	Pool           PoolConfig

	AuthSecret string `env:"AUTH_SECRET"`
	AuthURL    string `env:"AUTH_URL"`
	// TotpEncryptionKey is the base64-encoded 32-byte AES-256-GCM key for
	// encrypting TOTP secrets at rest. Required for the 2FA endpoints.
	TotpEncryptionKey string `env:"TOTP_ENCRYPTION_KEY"`
	AppURL            string `env:"APP_URL" envDefault:"http://localhost:3000"`
	AppEnv            string `env:"APP_ENV"`
	LogLevel          string `env:"LOG_LEVEL"`

	TrackingScript  string `env:"TRACKING_SCRIPT"`
	TrackingOrigins string `env:"TRACKING_ORIGINS"`

	Turnstile Turnstile
	Google    Google
	SMTP      SMTP
	Email     Email
	OTel      OTel

	// ReaderStickyWindow is how long a client reads from the writer after
	// a successful mutation (read-your-writes over lagging replicas).
	// Read manually (silent fallback on an unreadable value).
	ReaderStickyWindow time.Duration
	// DatabaseMaxReplicaLag skips replicas lagging further than this;
	// zero disables the check. Read manually like ReaderStickyWindow.
	DatabaseMaxReplicaLag time.Duration
	// HTTPIdleTimeout is how long an idle keep-alive connection stays open.
	// It must exceed the gateway's upstream idle timeout. Read manually.
	HTTPIdleTimeout time.Duration

	// The flags are on only for the exact value "true"; read manually.
	AllowFixedNow          bool
	RunMigrationsOnStartup bool

	Port   string `env:"PORT" envDefault:"3000"`
	WebDir string `env:"WEB_DIR" envDefault:"web/dist"`
}

// Turnstile holds the Cloudflare Turnstile keys.
type Turnstile struct {
	SiteKey   string `env:"TURNSTILE_SITE_KEY"`
	SecretKey string `env:"TURNSTILE_SECRET_KEY"`
	VerifyURL string `env:"TURNSTILE_VERIFY_URL"`
}

// Google holds the Google OAuth client.
type Google struct {
	ClientID     string `env:"GOOGLE_CLIENT_ID"`
	ClientSecret string `env:"GOOGLE_CLIENT_SECRET"`
	IssuerURL    string `env:"GOOGLE_ISSUER_URL"`
}

// SMTP holds the raw SMTP variables; the email package applies its defaults.
type SMTP struct {
	Host   string `env:"SMTP_HOST"`
	Port   string `env:"SMTP_PORT"`
	Secure string `env:"SMTP_SECURE"`
	User   string `env:"SMTP_USER"`
	Pass   string `env:"SMTP_PASS"`
}

// Email holds the sender of outgoing mail.
type Email struct {
	From     string `env:"EMAIL_FROM"`
	FromName string `env:"EMAIL_FROM_NAME"`
}

// OTel holds the OpenTelemetry variables.
type OTel struct {
	ExporterEndpoint     string `env:"OTEL_EXPORTER_ENDPOINT"`
	Protocol             string `env:"OTEL_EXPORTER_OTLP_PROTOCOL"`
	ServiceName          string `env:"OTEL_SERVICE_NAME" envDefault:"atu-ekartoteka"`
	MetricExportInterval string `env:"OTEL_METRIC_EXPORT_INTERVAL"`
	ResourceAttributes   string `env:"OTEL_RESOURCE_ATTRIBUTES"`
	K8sNamespace         string `env:"K8S_NAMESPACE"`
	K8sPodName           string `env:"K8S_POD_NAME"`
}

// Load reads the configuration from the process environment.
func Load() Config {
	return FromEnv(os.Getenv)
}

// FromEnv reads the configuration through a lookup function.
func FromEnv(get func(string) string) Config {
	var cfg Config
	// caarlos0/env parses the tagged string fields (with their defaults)
	// from the environment snapshot the lookup provides. It cannot fail
	// on strings; a failure leaves the zero value and the manual reads
	// below still apply.
	_ = caarlosenv.ParseWithOptions(&cfg, caarlosenv.Options{Environment: taggedEnvironment(get, reflect.TypeOf(Config{}))})
	cfg.DatabaseReplicaURLs = splitList(get("DATABASE_REPLICA_URLS"))
	cfg.TrustedProxies = splitList(get("TRUSTED_PROXIES"))
	cfg.Pool = ReadPoolConfig(get)
	cfg.ReaderStickyWindow = durationOr(get("READER_STICKY_WINDOW"), defaultStickyWindow)
	cfg.DatabaseMaxReplicaLag = durationOr(get("DATABASE_MAX_REPLICA_LAG"), 0)
	// Zero would disable the idle timeout entirely, so only positive values apply.
	cfg.HTTPIdleTimeout = durationOr(get("HTTP_IDLE_TIMEOUT"), defaultHTTPIdleTimeout)
	if cfg.HTTPIdleTimeout <= 0 {
		cfg.HTTPIdleTimeout = defaultHTTPIdleTimeout
	}
	cfg.AllowFixedNow = get("E2E_ALLOW_FIXED_NOW") == flagTrue
	cfg.RunMigrationsOnStartup = get("RUN_MIGRATIONS_ON_STARTUP") == flagTrue
	return cfg
}

// taggedEnvironment collects the values of every `env`-tagged string
// field of t (including nested structs) through get, for caarlos0/env.
func taggedEnvironment(get func(string) string, t reflect.Type) map[string]string {
	out := map[string]string{}
	var walk func(t reflect.Type)
	walk = func(t reflect.Type) {
		if t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
		if t.Kind() != reflect.Struct {
			return
		}
		for i := range t.NumField() {
			field := t.Field(i)
			if name := field.Tag.Get("env"); name != "" {
				if value := get(name); value != "" {
					out[name] = value
				}
				continue
			}
			ft := field.Type
			if ft.Kind() == reflect.Pointer {
				ft = ft.Elem()
			}
			if ft.Kind() == reflect.Struct && ft.PkgPath() != "" && !isTimeType(ft) {
				walk(ft)
			}
		}
	}
	walk(t)
	return out
}

func isTimeType(t reflect.Type) bool {
	return t.Name() == "Time" && t.PkgPath() == "time"
}

// IsDevelopment reports APP_ENV=development.
func (c Config) IsDevelopment() bool {
	return c.AppEnv == EnvDevelopment
}

// IsProduction reports APP_ENV=production.
func (c Config) IsProduction() bool {
	return c.AppEnv == EnvProduction
}

// ListenAddress is the address the HTTP server binds.
func (c Config) ListenAddress() string {
	return listenHost + ":" + c.Port
}

// TurnstileEnabled reports that both Turnstile keys are set.
func (c Config) TurnstileEnabled() bool {
	return c.Turnstile.SiteKey != "" && c.Turnstile.SecretKey != ""
}

// GoogleEnabled reports that the Google client is configured.
func (c Config) GoogleEnabled() bool {
	return c.Google.ClientID != "" && c.Google.ClientSecret != ""
}

// durationOr parses a Go duration ("5s"); an unset or unreadable value
// gives the fallback.
func durationOr(value string, fallback time.Duration) time.Duration {
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func splitList(value string) []string {
	items := []string{}
	for item := range strings.SplitSeq(value, ",") {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			items = append(items, trimmed)
		}
	}
	return items
}
