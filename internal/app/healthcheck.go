package app

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/config"
)

// readinessPath is the endpoint the Docker and Compose healthchecks poll.
const readinessPath = "/api/health/readiness"

// Healthcheck reports whether the server on cfg.Port answers its readiness
// endpoint with 200. It exists so the distroless image (no shell, no wget)
// still has a working HEALTHCHECK.
func Healthcheck(ctx context.Context, cfg config.Config) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	url := "http://127.0.0.1:" + cfg.Port + readinessPath
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("readiness answered %s", resp.Status)
	}
	return nil
}
