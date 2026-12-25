// Package dbcontainer provides the PostgreSQL server that tests create their
// throwaway databases on: the server named by TEST_DATABASE_URL when set,
// otherwise a Docker container started on first use and stopped by Close.
package dbcontainer

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

const (
	// urlEnv names an existing PostgreSQL server to test against instead of
	// starting a container.
	urlEnv = "TEST_DATABASE_URL"
	// startTimeout bounds pulling the image and starting the container.
	startTimeout = 2 * time.Minute
)

// renovate:datasource=docker depName=postgres
const image = "postgres:19.0-alpine@sha256:6b82e2d3451fb17269ec8993e3aaad8e02f8d729c8c207a0a3cb83a3e938b6b8"

var (
	once      sync.Once
	sharedURL string
	errShared error
	container *postgres.PostgresContainer
)

// URL returns the admin connection URL of the test PostgreSQL server,
// starting the shared container on first use when TEST_DATABASE_URL is unset.
func URL(ctx context.Context) (string, error) {
	if value := os.Getenv(urlEnv); value != "" {
		return value, nil
	}
	once.Do(func() { sharedURL, errShared = start(ctx) })
	return sharedURL, errShared
}

// Close stops the shared container if one was started. TestMain calls it
// after m.Run; the testcontainers reaper also removes the container when the
// test binary exits.
func Close(ctx context.Context) {
	if container == nil {
		return
	}
	_ = container.Terminate(ctx)
}

func start(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, startTimeout)
	defer cancel()
	ctr, err := postgres.Run(ctx, image, postgres.BasicWaitStrategies())
	if err != nil {
		return "", fmt.Errorf("start postgres container: %w", err)
	}
	url, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		_ = ctr.Terminate(ctx)
		return "", fmt.Errorf("postgres container connection string: %w", err)
	}
	container = ctr
	return url, nil
}
