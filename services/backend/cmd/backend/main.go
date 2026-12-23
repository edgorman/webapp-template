package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	fs "cloud.google.com/go/firestore"

	"github.com/edgorman/webapp-template/services/backend/internal/logging"
	"github.com/edgorman/webapp-template/services/backend/internal/repository"
	"github.com/edgorman/webapp-template/services/backend/internal/repository/devauth"
	"github.com/edgorman/webapp-template/services/backend/internal/repository/firestore"
	"github.com/edgorman/webapp-template/services/backend/internal/repository/google"
	"github.com/edgorman/webapp-template/services/backend/internal/service"
)

var commit = "unknown"

func main() {
	slog.SetDefault(slog.New(logging.NewHandler(os.Stdout)))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()

	if err := run(ctx); err != nil {
		slog.Error("backend stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	environment := envOr("ENVIRONMENT", "development")
	port := envOr("PORT", "8080")
	// Set on promotion, because a release can ship an image built from the commit before its own.
	commit := envOr("COMMIT_SHA", commit)

	verifier, err := tokenVerifier(environment, os.Getenv("DEV_AUTH") == "true", os.Getenv("GOOGLE_CLIENT_ID"))
	if err != nil {
		return err
	}

	database := os.Getenv("FIRESTORE_DATABASE")
	if database == "" {
		return errors.New("FIRESTORE_DATABASE is unset; name the environment's database, e.g. stag")
	}
	client, err := fs.NewClientWithDatabase(ctx, fs.DetectProjectID, database)
	if err != nil {
		return fmt.Errorf("firestore client: %w", err)
	}
	defer client.Close()

	api := service.New(
		service.Config{Environment: environment, Commit: commit},
		firestore.NewRepositories(client),
		firestore.NewUserRepository(client),
		verifier,
	)

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           api.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		return err
	}
	slog.Info("backend listening", "port", port, "environment", environment, "commit", commit)
	return serve(ctx, server, listener, drainTimeout)
}

// Cloud Run kills the instance 10s after SIGTERM (docs/decisions/0003-backend.md).
const drainTimeout = 8 * time.Second

func serve(ctx context.Context, server *http.Server, listener net.Listener, drain time.Duration) error {
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	slog.Info("backend shutting down")
	drainCtx, cancel := context.WithTimeout(context.Background(), drain)
	defer cancel()
	if err := server.Shutdown(drainCtx); err != nil {
		return err
	}
	if err := <-failed; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func tokenVerifier(environment string, devAuth bool, googleClientID string) (repository.TokenVerifier, error) {
	if !devAuth {
		if googleClientID == "" {
			slog.Warn("GOOGLE_CLIENT_ID is unset, so no request can authenticate")
		}
		return google.NewTokenVerifier(googleClientID), nil
	}
	if environment != "local" {
		return nil, fmt.Errorf("DEV_AUTH is only allowed with ENVIRONMENT=local, not %q", environment)
	}
	slog.Warn("DEV_AUTH is set, so the development token signs anybody in", "token", devauth.Token)
	if googleClientID == "" {
		return devauth.TokenVerifier{}, nil
	}
	return devauth.TokenVerifier{Next: google.NewTokenVerifier(googleClientID)}, nil
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
