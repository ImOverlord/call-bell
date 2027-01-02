package main

import (
	"context"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/rs/zerolog/log"
)

// shutdownTimeout limits how long a shutdown waits for the current requests.
// It is longer than the timeout of a notification request, so that even a call
// to a slow provider is answered, and shorter than the 10 seconds after which
// Docker kills the container.
const shutdownTimeout = 9 * time.Second

// serve runs the server until it fails or the process receives SIGINT or
// SIGTERM. On a signal, it stops accepting requests, waits up to
// shutdownTimeout for the current ones and returns nil. A second signal stops
// the process immediately.
func serve(server echo.StartConfig, handler http.Handler) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	context.AfterFunc(ctx, stop)

	server.GracefulTimeout = shutdownTimeout
	server.OnShutdownError = func(err error) {
		log.Error().Err(err).Msg("Some requests were still running at shutdown")
	}
	return server.Start(ctx, handler)
}
