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

	"github.com/prometheus/client_golang/prometheus"

	"taskforge/internal/adapters/email"
	"taskforge/internal/adapters/mysql"
	redisadapter "taskforge/internal/adapters/redis"
	"taskforge/internal/config"
	"taskforge/internal/security"
	httpapi "taskforge/internal/transport/http"
	"taskforge/internal/usecase"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(os.Getenv("CONFIG_PATH"))
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := mysql.Open(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer db.Close()

	redisClient := redisadapter.NewClient(cfg.Redis)
	defer redisClient.Close()

	userRepo := mysql.NewUserRepository(db)
	teamRepo := mysql.NewTeamRepository(db)
	taskRepo := mysql.NewTaskRepository(db)
	reportRepo := mysql.NewReportRepository(db)
	taskCache := redisadapter.NewTaskCache(redisClient)
	breaker := email.NewCircuitBreaker(cfg.Email.CircuitFailures, cfg.Email.CircuitCooldown)
	emailSender := email.NewHTTPSender(cfg.Email.Endpoint, cfg.Email.Timeout, breaker)

	hasher := security.NewPasswordHasher(0)
	tokens := security.NewTokenManager(cfg.Auth.JWTSecret, cfg.Auth.TokenTTL)

	authService := usecase.NewAuthService(userRepo, hasher, tokens)
	teamService := usecase.NewTeamService(teamRepo, userRepo, emailSender)
	taskService := usecase.NewTaskService(taskRepo, teamRepo, taskCache)
	reportService := usecase.NewReportService(reportRepo)

	handler := httpapi.NewHandler(authService, teamService, taskService, reportService)
	router := httpapi.NewRouter(handler, tokens, httpapi.NewRateLimiter(cfg.RateLimit.RequestsPerMinute), prometheus.NewRegistry())

	server := &http.Server{
		Addr:              cfg.HTTP.Address,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("api listening", "address", cfg.HTTP.Address)
		errCh <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
