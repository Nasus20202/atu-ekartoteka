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
	shutdownTimeout   = 30 * time.Second
)

// Serve listens on the address until the context is canceled, then stops
// accepting connections and waits for requests in flight to finish.
// idleTimeout is how long an idle keep-alive connection stays open; it must
// be longer than the gateway's upstream idle timeout, or the gateway can reuse
// a connection this server has just closed and the client gets a 503.
func Serve(ctx context.Context, address string, handler http.Handler, logger *zap.Logger, idleTimeout time.Duration) error {
	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(ctx, "tcp", address)
	if err != nil {
		return err
	}
	return ServeListener(ctx, listener, handler, logger, idleTimeout)
}

// ServeListener is Serve on an existing listener.
func ServeListener(ctx context.Context, listener net.Listener, handler http.Handler, logger *zap.Logger, idleTimeout time.Duration) error {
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
