package config

import (
	"reflect"
	"testing"
	"time"
)

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestReadPoolConfig(t *testing.T) {
	defaults := PoolConfig{Max: 0, ConnectionTimeoutMS: DefaultPoolConnectionTimeoutMS}
	if got := ReadPoolConfig(env(nil)); !reflect.DeepEqual(got, defaults) {
		t.Errorf("defaults: %+v", got)
	}

	got := ReadPoolConfig(env(map[string]string{"DATABASE_POOL_MAX": "25", "DATABASE_POOL_CONNECTION_TIMEOUT_MS": "\t2000\n"}))
	if !reflect.DeepEqual(got, PoolConfig{Max: 25, ConnectionTimeoutMS: 2000}) {
		t.Errorf("from environment: %+v", got)
	}

	// An empty value is "not set": the default, without a warning.
	if got := ReadPoolConfig(env(map[string]string{"DATABASE_POOL_MAX": "  "})); !reflect.DeepEqual(got, defaults) {
		t.Errorf("blank value: %+v", got)
	}

	// Only plain positive decimal integers count. The old code used
	// JavaScript's Number(), so "1e1" meant 10 and "0x10" meant 16.
	invalid := []string{"0", "-3", "2.5", "ten", "10px", "1e1", "0x10", "5.0", "+3", "1_000", "99999999999999999999", "Infinity"}
	for _, value := range invalid {
		got := ReadPoolConfig(env(map[string]string{"DATABASE_POOL_MAX": value}))
		want := []IgnoredVariable{{Name: "DATABASE_POOL_MAX", Default: 0}}
		if got.Max != 0 || !reflect.DeepEqual(got.Ignored, want) {
			t.Errorf("invalid pool size %q: %+v", value, got)
		}
	}

	both := ReadPoolConfig(env(map[string]string{"DATABASE_POOL_MAX": "1e1", "DATABASE_POOL_CONNECTION_TIMEOUT_MS": "0x10"}))
	want := []IgnoredVariable{
		{Name: "DATABASE_POOL_MAX", Default: 0},
		{Name: "DATABASE_POOL_CONNECTION_TIMEOUT_MS", Default: DefaultPoolConnectionTimeoutMS},
	}
	if both.ConnectionTimeoutMS != DefaultPoolConnectionTimeoutMS || !reflect.DeepEqual(both.Ignored, want) {
		t.Errorf("both invalid: %+v", both)
	}
}

func TestFromEnvDefaults(t *testing.T) {
	cfg := FromEnv(env(nil))
	if cfg.ListenAddress() != "0.0.0.0:3000" || cfg.WebDir != "web/dist" {
		t.Errorf("listen defaults: %+v", cfg)
	}
	if cfg.ListenAddress() != "0.0.0.0:3000" || cfg.OTel.ServiceName != "atu-ekartoteka" || cfg.AppURL != "http://localhost:3000" {
		t.Errorf("defaults: %+v", cfg)
	}
	if cfg.AllowFixedNow || cfg.RunMigrationsOnStartup || cfg.TurnstileEnabled() || cfg.GoogleEnabled() || cfg.IsDevelopment() {
		t.Errorf("flags must default to off: %+v", cfg)
	}
	if len(cfg.DatabaseReplicaURLs) != 0 {
		t.Errorf("replicas: %v", cfg.DatabaseReplicaURLs)
	}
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
	}))
	if !reflect.DeepEqual(cfg.DatabaseReplicaURLs, []string{"postgresql://a", "postgresql://b"}) {
		t.Errorf("replicas: %v", cfg.DatabaseReplicaURLs)
	}
	if cfg.AuthSecret != "secret-value" {
		t.Errorf("AUTH_SECRET: %q", cfg.AuthSecret)
	}
	if !cfg.AllowFixedNow || cfg.RunMigrationsOnStartup {
		t.Errorf("flags are true only for the exact value: %+v", cfg)
	}
	if !cfg.TurnstileEnabled() || cfg.GoogleEnabled() || !cfg.IsDevelopment() || cfg.IsProduction() {
		t.Errorf("derived flags: %+v", cfg)
	}

	// The older NEXTAUTH_* names are not read.
	legacy := FromEnv(env(map[string]string{"NEXTAUTH_SECRET": "legacy", "NEXTAUTH_URL": "http://legacy", "APP_ENV": "production"}))
	if legacy.AuthSecret != "" || legacy.AuthURL != "" || !legacy.IsProduction() || legacy.IsDevelopment() {
		t.Errorf("legacy names: %+v", legacy)
	}
}

func TestLoadReadsProcessEnvironment(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgresql://localhost:5432/app")
	t.Setenv("DATABASE_REPLICA_URLS", "postgresql://localhost:5433/ro, postgresql://localhost:5434/ro2")
	t.Setenv("READER_STICKY_WINDOW", "bogus")
	t.Setenv("APP_ENV", "production")
	cfg := Load()
	if cfg.DatabaseURL != "postgresql://localhost:5432/app" {
		t.Errorf("url = %q", cfg.DatabaseURL)
	}
	if len(cfg.DatabaseReplicaURLs) != 2 {
		t.Errorf("replicas = %v", cfg.DatabaseReplicaURLs)
	}
	if cfg.ReaderStickyWindow != defaultStickyWindow {
		t.Errorf("sticky fallback = %v", cfg.ReaderStickyWindow)
	}
	if !cfg.IsProduction() {
		t.Error("APP_ENV=production must be production")
	}
}

func TestConnectionTimeoutAndDurationFallbacks(t *testing.T) {
	pool := PoolConfig{ConnectionTimeoutMS: 250}
	if got := pool.ConnectionTimeout(); got != 250*time.Millisecond {
		t.Errorf("timeout = %v", got)
	}
	cfg := FromEnv(env(map[string]string{"READER_STICKY_WINDOW": "9s", "DATABASE_MAX_REPLICA_LAG": "2m"}))
	if cfg.ReaderStickyWindow != 9*time.Second {
		t.Errorf("sticky = %v", cfg.ReaderStickyWindow)
	}
	if cfg.DatabaseMaxReplicaLag != 2*time.Minute {
		t.Errorf("max lag = %v", cfg.DatabaseMaxReplicaLag)
	}
	cfg = FromEnv(env(map[string]string{"DATABASE_MAX_REPLICA_LAG": "soon"}))
	if cfg.DatabaseMaxReplicaLag != 0 {
		t.Errorf("unreadable lag = %v, want zero fallback", cfg.DatabaseMaxReplicaLag)
	}
}
