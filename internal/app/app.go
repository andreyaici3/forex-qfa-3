package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"
)

type App struct {
	Logger *slog.Logger
	Server *http.Server
}

func NewApp(
	logger *slog.Logger,
	handler http.Handler,
) *App {
	server := &http.Server{
		Addr:              ":8080",
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	return &App{
		Logger: logger,
		Server: server,
	}
}

func (a *App) Run(ctx context.Context) error {
	serverErr := make(chan error, 1)

	go func() {
		a.Logger.Info(
			"HTTP server started",
			"address", a.Server.Addr,
		)

		err := a.Server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
			return
		}

		serverErr <- nil
	}()

	select {
	case err := <-serverErr:
		if err != nil {
			return err
		}
	case <-ctx.Done():
		a.Logger.Info("shutting down HTTP server")

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := a.Server.Shutdown(shutdownCtx); err != nil {
			_ = a.Server.Close()
			return err
		}

		a.Logger.Info("HTTP server stopped")
	}

	return nil
}
