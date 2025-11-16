package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"pullrequest/pkg/api"
	"pullrequest/pkg/service"
	"pullrequest/pkg/storage/postgres"
)

func main() {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	slog.SetDefault(slog.New(handler))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		connStr = "postgres://postgres:password@postgres:5432/pr_service?sslmode=disable"
	}

	db, err := postgres.New(connStr)
	if err != nil {
		slog.Error("could not create DB storage", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	svc := service.NewService(db, db, db)
	apiSrv := api.New(svc)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: apiSrv.Router(),
	}

	go func() {
		slog.Info("starting PR service", "address", srv.Addr)
		err = srv.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			slog.Error("http server failed", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down PR service")

	sdCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = srv.Shutdown(sdCtx)
	if err != nil {
		slog.Error("http server shutdown error", "err", err)
	}
}
