// Command ekartoteka is the application server.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/nasus20202/atu-ekartoteka/internal/app"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	code := app.Main(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}
