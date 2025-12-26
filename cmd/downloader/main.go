package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/barahona42/aitranscriber/cmd/downloader/controllers"
)

var (
	BuildVersion string = ""
)

func fatalerror(err error, format string, a ...any) {
	slog.
		With("error", err).
		With("info", fmt.Sprintf(format, a...)).
		Error("fatal error")
	os.Exit(1)
}

func initialieconfig(ctx context.Context) (*Configuration, error) {
	cfg := new(Configuration)
	if err := cfg.Initialize(ctx); err != nil {
		return nil, fmt.Errorf("initialize: %w", err)
	}
	return cfg, nil
}

func StartServer(ctx context.Context, cfg *Configuration) error {
	if err := controllers.Initialize(cfg.JobsDbFile, cfg.YtdlDir); err != nil {
		return fmt.Errorf("initialize: %w", err)
	}
	slog.With("addr", cfg.ServerAddress, "port", cfg.ServerPort).Info("starting server")
	mux := http.NewServeMux()
	mux.HandleFunc("/ytdl", controllers.Handler_ytdl)
	err := http.ListenAndServe(fmt.Sprintf("%s:%s", cfg.ServerAddress, cfg.ServerPort), mux)
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	return nil
}

func main() {
	slog.With("build_version", BuildVersion).Info("starting application")
	cfg, err := initialieconfig(context.Background())
	if err != nil {
		fatalerror(err, "initialize failure")
	}
	if err := StartServer(context.Background(), cfg); err != nil {
		fatalerror(err, "start server failure")
	}
}
