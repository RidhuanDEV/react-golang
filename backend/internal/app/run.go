package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

// Run serves HTTP and runs the job workers until SIGTERM/SIGINT, then shuts
// down without cutting requests during a deploy:
//  1. readiness answers 503 and responses carry "Connection: close";
//  2. wait ShutdownDrain so the load balancer takes this instance out;
//  3. stop accepting connections and let requests in flight finish
//     (up to ShutdownTimeout);
//  4. stop the workers (the job in progress finishes), then close Redis and
//     the database pool.
//
// A second signal exits at once.
func (a *App) Run(ctx context.Context) error {
	signalCtx, stopSignals := signal.NotifyContext(ctx, syscall.SIGTERM, syscall.SIGINT)
	defer stopSignals()

	if err := a.Queue.Start(ctx); err != nil {
		return fmt.Errorf("start job workers: %w", err)
	}

	server := &http.Server{
		Addr:              net.JoinHostPort("", strconv.Itoa(a.Config.Port)),
		Handler:           a.Handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		// Must outlive the load balancer's idle timeout (60s on most), or it
		// reuses a connection the server just closed and the client gets a 502.
		IdleTimeout: 65 * time.Second,
	}
	serveErr := make(chan error, 1)
	go func() {
		a.Logger.Info("listening", "port", a.Config.Port, "docs", a.Config.DocsEnabled)
		serveErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		return fmt.Errorf("http server: %w", err)
	case <-signalCtx.Done():
	}
	stopSignals() // from here a second SIGTERM/SIGINT kills the process

	// Last resort if something below hangs.
	hardStop := time.AfterFunc(a.Config.ShutdownDrain+a.Config.ShutdownTimeout+15*time.Second, func() {
		a.Logger.Error("shutdown timed out, exiting")
		os.Exit(1)
	})
	defer hardStop.Stop()

	a.Logger.Info("shutdown signal received, draining", "drain", a.Config.ShutdownDrain.String())
	a.Lifecycle.BeginDraining()
	time.Sleep(a.Config.ShutdownDrain)

	shutdownCtx, cancel := context.WithTimeout(context.Background(), a.Config.ShutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		a.Logger.Warn("requests still running after the shutdown timeout were cut off", "error", err)
		_ = server.Close()
	}

	workersCtx, cancelWorkers := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelWorkers()
	if err := a.Queue.Stop(workersCtx); err != nil && !errors.Is(err, context.Canceled) {
		a.Logger.Warn("job workers did not stop cleanly", "error", err)
	}
	if a.Redis != nil {
		_ = a.Redis.Close()
	}
	a.Pool.Close()
	a.Logger.Info("shutdown complete")
	return nil
}
