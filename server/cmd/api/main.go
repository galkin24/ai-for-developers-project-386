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

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/app"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/catalog"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/clock"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/owner"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	grpcPort := envOr("GRPC_PORT", "9090")
	httpPort := envOr("HTTP_PORT", "8080")

	clk, err := clock.FromEnv(os.Getenv("APP_NOW"))
	if err != nil {
		return err
	}

	catalogStore, err := catalog.SeedStore()
	if err != nil {
		return fmt.Errorf("seed catalog: %w", err)
	}
	ownerService, err := owner.NewService(owner.Seed)
	if err != nil {
		return fmt.Errorf("seed owner: %w", err)
	}

	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		return fmt.Errorf("listen grpc: %w", err)
	}

	grpcServer := app.NewGRPCServer(catalogStore, ownerService, clk)

	conn, err := grpc.NewClient(
		net.JoinHostPort("127.0.0.1", grpcPort),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return fmt.Errorf("dial grpc: %w", err)
	}
	defer func() { _ = conn.Close() }()

	handler, err := app.NewGateway(ctx, conn)
	if err != nil {
		return err
	}

	httpServer := &http.Server{
		Addr:              ":" + httpPort,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 2)
	go func() { errCh <- grpcServer.Serve(lis) }()
	go func() {
		err := httpServer.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		errCh <- err
	}()

	slog.Info("server started", "http", httpPort, "grpc", grpcPort, "now", clk.Now().Format(time.RFC3339))

	select {
	case <-ctx.Done():
	case err := <-errCh:
		if err != nil {
			return err
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_ = httpServer.Shutdown(shutdownCtx)
	grpcServer.GracefulStop()

	return nil
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
