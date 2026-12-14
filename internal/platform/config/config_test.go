package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestReadPoolConfig(t *testing.T) {
	defaults := PoolConfig{Max: 0, ConnectionTimeoutMS: DefaultPoolConnectionTimeoutMS}
	got := ReadPoolConfig(env(nil))
	assert.Equal(t, defaults, got, "defaults: %+v", got)

	got = ReadPoolConfig(env(map[string]string{"DATABASE_POOL_MAX": "25", "DATABASE_POOL_CONNECTION_TIMEOUT_MS": "\t2000\n"}))
	assert.Equal(t, PoolConfig{Max: 25, ConnectionTimeoutMS: 2000}, got, "from environment: %+v", got)

	// An empty value is "not set": the default, without a warning.
	got = ReadPoolConfig(env(map[string]string{"DATABASE_POOL_MAX": "  "}))
	assert.Equal(t, defaults, got, "blank value: %+v", got)

	// Only plain positive decimal integers count. The old code used
	// JavaScript's Number(), so "1e1" meant 10 and "0x10" meant 16.
	invalid := []string{"0", "-3", "2.5", "ten", "10px", "1e1", "0x10", "5.0", "+3", "1_000", "99999999999999999999", "Infinity"}
	for _, value := range invalid {
		got := ReadPoolConfig(env(map[string]string{"DATABASE_POOL_MAX": value}))
		want := []IgnoredVariable{{Name: "DATABASE_POOL_MAX", Default: 0}}
		assert.Equal(t, 0, got.Max, "invalid pool size %q: %+v", value, got)
		assert.Equal(t, want, got.Ignored, "invalid pool size %q: %+v", value, got)
	}

	both := ReadPoolConfig(env(map[string]string{"DATABASE_POOL_MAX": "1e1", "DATABASE_POOL_CONNECTION_TIMEOUT_MS": "0x10"}))
	want := []IgnoredVariable{
		{Name: "DATABASE_POOL_MAX", Default: 0},
		{Name: "DATABASE_POOL_CONNECTION_TIMEOUT_MS", Default: DefaultPoolConnectionTimeoutMS},
	}
	assert.Equal(t, DefaultPoolConnectionTimeoutMS, both.ConnectionTimeoutMS, "both invalid: %+v", both)
	assert.Equal(t, want, both.Ignored, "both invalid: %+v", both)
}

func TestFromEnvDefaults(t *testing.T) {
	cfg := FromEnv(env(nil))
	assert.Equal(t, "0.0.0.0:3000", cfg.ListenAddress(), "listen defaults: %+v", cfg)
	assert.Equal(t, "web/dist", cfg.WebDir, "listen defaults: %+v", cfg)
	assert.Equal(t, "0.0.0.0:3000", cfg.ListenAddress(), "defaults: %+v", cfg)
	assert.Equal(t, "atu-ekartoteka", cfg.OTel.ServiceName, "defaults: %+v", cfg)
	assert.Equal(t, "http://localhost:3000", cfg.AppURL, "defaults: %+v", cfg)
	assert.False(t, cfg.AllowFixedNow, "flags must default to off: %+v", cfg)
	assert.False(t, cfg.RunMigrationsOnStartup, "flags must default to off: %+v", cfg)
	assert.False(t, cfg.TurnstileEnabled(), "flags must default to off: %+v", cfg)
	assert.False(t, cfg.GoogleEnabled(), "flags must default to off: %+v", cfg)
	assert.False(t, cfg.IsDevelopment(), "flags must default to off: %+v", cfg)
	assert.Empty(t, cfg.DatabaseReplicaURLs, "replicas: %v", cfg.DatabaseReplicaURLs)
}

func TestFromEnvValues(t *testing.T) {
	cfg := FromEnv(env(map[string]string{
		"DATABASE_REPLICA_URLS":     " postgresql://a , ,postgresql://b,",
		"AUTH_SECRET":               "secret-value",
		"E2E_ALLOW_FIXED_NOW":       "true",
		"RUN_MIGRATIONS_ON_STARTUP": "TRUE",
		"TURNSTILE_SITE_KEY":        "site",
		"TURNSTILE_SECRET_KEY":      "secret",
		"GOOGLE_CLIENT_ID":          "id",
		"APP_ENV":                   "development",
		"TRUSTED_PROXIES":           "10.0.0.0/8, 192.0.2.1",
	}))
	assert.Equal(t, []string{"10.0.0.0/8", "192.0.2.1"}, cfg.TrustedProxies)
	assert.Equal(t, []string{"postgresql://a", "postgresql://b"}, cfg.DatabaseReplicaURLs, "replicas: %v", cfg.DatabaseReplicaURLs)
	assert.Equal(t, "secret-value", cfg.AuthSecret, "AUTH_SECRET: %q", cfg.AuthSecret)
	assert.True(t, cfg.AllowFixedNow, "flags are true only for the exact value: %+v", cfg)
	assert.False(t, cfg.RunMigrationsOnStartup, "flags are true only for the exact value: %+v", cfg)
	assert.True(t, cfg.TurnstileEnabled(), "derived flags: %+v", cfg)
	assert.False(t, cfg.GoogleEnabled(), "derived flags: %+v", cfg)
	assert.True(t, cfg.IsDevelopment(), "derived flags: %+v", cfg)
	assert.False(t, cfg.IsProduction(), "derived flags: %+v", cfg)

	// The older NEXTAUTH_* names are not read.
	legacy := FromEnv(env(map[string]string{"NEXTAUTH_SECRET": "legacy", "NEXTAUTH_URL": "http://legacy", "APP_ENV": "production"}))
	assert.Empty(t, legacy.AuthSecret, "legacy names: %+v", legacy)
	assert.Empty(t, legacy.AuthURL, "legacy names: %+v", legacy)
	assert.True(t, legacy.IsProduction(), "legacy names: %+v", legacy)
	assert.False(t, legacy.IsDevelopment(), "legacy names: %+v", legacy)
}

func TestLoadReadsProcessEnvironment(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgresql://localhost:5432/app")
	t.Setenv("DATABASE_REPLICA_URLS", "postgresql://localhost:5433/ro, postgresql://localhost:5434/ro2")
	t.Setenv("READER_STICKY_WINDOW", "bogus")
	t.Setenv("APP_ENV", "production")
	cfg := Load()
	assert.Equal(t, "postgresql://localhost:5432/app", cfg.DatabaseURL, "url = %q", cfg.DatabaseURL)
	assert.Len(t, cfg.DatabaseReplicaURLs, 2, "replicas = %v", cfg.DatabaseReplicaURLs)
	assert.Equal(t, defaultStickyWindow, cfg.ReaderStickyWindow, "sticky fallback = %v", cfg.ReaderStickyWindow)
	assert.True(t, cfg.IsProduction(), "APP_ENV=production must be production")
}

func TestConnectionTimeoutAndDurationFallbacks(t *testing.T) {
	pool := PoolConfig{ConnectionTimeoutMS: 250}
	got := pool.ConnectionTimeout()
	assert.Equal(t, 250*time.Millisecond, got, "timeout = %v", got)
	cfg := FromEnv(env(map[string]string{"READER_STICKY_WINDOW": "9s", "DATABASE_MAX_REPLICA_LAG": "2m"}))
	assert.Equal(t, 9*time.Second, cfg.ReaderStickyWindow, "sticky = %v", cfg.ReaderStickyWindow)
	assert.Equal(t, 2*time.Minute, cfg.DatabaseMaxReplicaLag, "max lag = %v", cfg.DatabaseMaxReplicaLag)
	cfg = FromEnv(env(map[string]string{"DATABASE_MAX_REPLICA_LAG": "soon"}))
	assert.EqualValues(t, 0, cfg.DatabaseMaxReplicaLag, "unreadable lag = %v, want zero fallback", cfg.DatabaseMaxReplicaLag)
}

func TestHTTPIdleTimeout(t *testing.T) {
	assert.Equal(t, defaultHTTPIdleTimeout, FromEnv(env(nil)).HTTPIdleTimeout, "unset keeps the direct-exposure default")
	assert.Equal(t, 2*time.Hour, FromEnv(env(map[string]string{"HTTP_IDLE_TIMEOUT": "2h"})).HTTPIdleTimeout, "a gateway deployment sets it above the gateway idle timeout")
	assert.Equal(t, defaultHTTPIdleTimeout, FromEnv(env(map[string]string{"HTTP_IDLE_TIMEOUT": "0s"})).HTTPIdleTimeout, "zero would disable the idle timeout, so it falls back")
	assert.Equal(t, defaultHTTPIdleTimeout, FromEnv(env(map[string]string{"HTTP_IDLE_TIMEOUT": "-1m"})).HTTPIdleTimeout, "negative falls back")
	assert.Equal(t, defaultHTTPIdleTimeout, FromEnv(env(map[string]string{"HTTP_IDLE_TIMEOUT": "soon"})).HTTPIdleTimeout, "unreadable falls back")
}
