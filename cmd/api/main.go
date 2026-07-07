package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/godgroup/recipe-api/internal/auth"
	"github.com/godgroup/recipe-api/internal/config"
	deliveryhttp "github.com/godgroup/recipe-api/internal/delivery/http"
	"github.com/godgroup/recipe-api/internal/repository/mysql"
	"github.com/godgroup/recipe-api/internal/usecase"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, err := mysql.Open(ctx, cfg.DSN())
	if err != nil {
		return err
	}
	defer db.Close()

	if err := mysql.Migrate(cfg.DSN()); err != nil {
		return err
	}
	slog.Info("database migrated")

	// Wire dependencies inside-out: repositories → use cases → HTTP.
	tokens := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL)
	recipeUC := usecase.NewRecipeUsecase(mysql.NewRecipeRepository(db))
	authUC := usecase.NewAuthUsecase(mysql.NewAdminRepository(db), tokens)

	if err := authUC.BootstrapAdmin(ctx, cfg.AdminUsername, cfg.AdminPassword); err != nil {
		return err
	}

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           deliveryhttp.NewRouter(recipeUC, authUC, tokens),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("server listening", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		slog.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}
