package config

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// The pool size is pgxpool's default (max(4, CPU count)) unless
// DATABASE_POOL_MAX or pool_max_conns in the URL sets it. The timeout makes
// requests fail fast instead of queueing until the proxy or browser gives up.
const (
	DefaultPoolConnectionTimeoutMS = 5000

	poolMaxVariable     = "DATABASE_POOL_MAX"
	poolTimeoutVariable = "DATABASE_POOL_CONNECTION_TIMEOUT_MS"
)

// PoolConfig sizes each connection pool (the primary and every replica).
type PoolConfig struct {
	Max                 int
	ConnectionTimeoutMS int
	// Ignored lists the variables whose value was set but is not a positive
	// integer, so the default is used. The server warns about each at start-up.
	Ignored []IgnoredVariable
}

// IgnoredVariable is a variable whose value could not be used.
type IgnoredVariable struct {
	Name    string
	Default int
}

// ConnectionTimeout is the wait for a free or new connection.
func (p PoolConfig) ConnectionTimeout() time.Duration {
	return time.Duration(p.ConnectionTimeoutMS) * time.Millisecond
}

// ReadPoolConfig reads the pool variables. A value must be a plain positive
// decimal integer (surrounding white space is tolerated); a missing value
// uses the default silently, any other value uses it and is reported.
func ReadPoolConfig(get func(string) string) PoolConfig {
	var pool PoolConfig
	read := func(name string, fallback int) int {
		value, state := readPositiveInteger(get(name))
		if state == valueInvalid {
			pool.Ignored = append(pool.Ignored, IgnoredVariable{Name: name, Default: fallback})
		}
		if state != valueValid {
			return fallback
		}
		return value
	}
	pool.Max = read(poolMaxVariable, 0) // 0 keeps pgxpool's own size
	pool.ConnectionTimeoutMS = read(poolTimeoutVariable, DefaultPoolConnectionTimeoutMS)
	return pool
}

type valueState int

const (
	valueMissing valueState = iota
	valueValid
	valueInvalid
)

var decimalInteger = regexp.MustCompile(`^[0-9]+$`)

func readPositiveInteger(raw string) (int, valueState) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0, valueMissing
	}
	if !decimalInteger.MatchString(trimmed) {
		return 0, valueInvalid
	}
	parsed, err := strconv.Atoi(trimmed)
	if err != nil || parsed <= 0 {
		return 0, valueInvalid
	}
	return parsed, valueValid
}
