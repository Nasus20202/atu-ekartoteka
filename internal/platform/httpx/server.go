package httpx

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"

	"go.uber.org/zap"
)

const (
	readHeaderTimeout = 10 * time.Second
	// idleTimeout keeps keep-alive connections open longer than the gateway
	// (Envoy Gateway's upstream connection idle timeout defaults to 1 hour).
	// If the server closed an idle connection first, the gateway could reuse
	// it and get a reset, which surfaces as a 503 to the client.
	idleTimeout     = 2 * time.Hour
	shutdownTimeout = 30 * time.Second
)

// Serve listens on the address until the context is canceled, then stops
// accepting connections and waits for requests in flight to finish.
func Serve(ctx context.Context, address string, handler http.Handler, logger *zap.Logger) error {
	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(ctx, "tcp", address)
	if err != nil {
		return err
	}
	return ServeListener(ctx, listener, handler, logger)
}

// ServeListener is Serve on an existing listener.
func ServeListener(ctx context.Context, listener net.Listener, handler http.Handler, logger *zap.Logger) error {
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		IdleTimeout:       idleTimeout,
		BaseContext:       func(net.Listener) context.Context { return context.WithoutCancel(ctx) },
	}

	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	logger.Info("Server listening", zap.Any("address", listener.Addr().String()))

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	logger.Info("Server shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		_ = server.Close()
		return err
	}
	if err := <-failed; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
