package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"go-web-app-template/internal/config"
	"go-web-app-template/internal/server"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		slog.Error("fatal error", "error", err)
		os.Exit(1)
	}
}

// Run the webserver
func run(args []string) error {
	// Parse config path flag
	fs := flag.NewFlagSet("server", flag.ContinueOnError)
	configPath := fs.String("config", "configs/config.json", "path to the JSON config file")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("parsing flags: %w", err)
	}
	// Load config
	cfg, err := config.Load(*configPath)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	// Check for logging to file
	writeLogs, err := strconv.ParseBool(cfg.Get("logging.writeLogs", "true"))
	if err != nil {
		return fmt.Errorf("invalid logging.writeLogs value: %w", err)
	}

	// Write logs if true
	var writer io.Writer = os.Stdout
	if writeLogs {
		logFilePath := cfg.Get("logging.logFilePath", "/var/log/webapp/webapp.log")

		logFile, err := os.OpenFile(
			logFilePath,
			os.O_CREATE|os.O_WRONLY|os.O_APPEND,
			0o644,
		)
		if err != nil {
			panic(err)
		}
		defer logFile.Close()

		writer = logFile
	}

	// Set logger level
	logLevel := strings.ToLower(cfg.Get("logging.log_level", "info"))
	logLeveller := new(slog.LevelVar)
	switch logLevel {
	case "debug":
		logLeveller.Set(slog.LevelDebug)
	case "info":
		logLeveller.Set(slog.LevelInfo)
	case "warn":
		logLeveller.Set(slog.LevelWarn)
	case "error":
		logLeveller.Set(slog.LevelError)
	}

	// Create Logger
	logger := slog.New(slog.NewJSONHandler(writer, &slog.HandlerOptions{
		Level: logLeveller,
	}))

	// Create server obj
	srv := server.New(cfg.Get("server.host", "0.0.0.0")+":"+cfg.Get("server.port", "443"), logger)

	// Run server
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Start()
	}()

	// Handle interrupt
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Check for errors/shutdown
	select {
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("server exited unexpectedly: %w", err)
		}
		return nil
	case <-ctx.Done():
		logger.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutting down server: %w", err)
	}

	return nil
}
