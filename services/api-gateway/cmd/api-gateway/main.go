package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/claudiogallardohenriquez/notifications-demo/services/api-gateway/internal/config"
	"github.com/claudiogallardohenriquez/notifications-demo/services/api-gateway/internal/handler"
	"github.com/claudiogallardohenriquez/notifications-demo/services/api-gateway/internal/httpserver"
	"github.com/claudiogallardohenriquez/notifications-demo/services/api-gateway/internal/notification"
	"github.com/claudiogallardohenriquez/notifications-demo/services/api-gateway/internal/preferences"
	"github.com/claudiogallardohenriquez/notifications-demo/services/api-gateway/internal/storage"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if err := run(logger); err != nil {
		logger.Error("API Gateway stopped with error", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	poolConfig, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return errors.New("parse DATABASE_URL: invalid PostgreSQL connection URL")
	}
	poolConfig.MaxConns = cfg.DatabaseMaxConns
	pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		return fmt.Errorf("create PostgreSQL pool: %w", err)
	}
	defer pool.Close()
	postgresCtx, cancelPostgres := context.WithTimeout(context.Background(), 5*time.Second)
	err = pool.Ping(postgresCtx)
	cancelPostgres()
	if err != nil {
		return fmt.Errorf("connect to PostgreSQL: %w", err)
	}

	redisClient := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr, Password: cfg.RedisPassword, DB: cfg.RedisDB,
		ContextTimeoutEnabled: true,
		DialerRetries:         1,
		MaxRetries:            -1,
		DialTimeout:           cfg.CacheTimeout,
		ReadTimeout:           cfg.CacheTimeout,
		WriteTimeout:          cfg.CacheTimeout,
		PoolSize:              10,
	})
	defer func() {
		if err := redisClient.Close(); err != nil {
			logger.Warn("close Redis client", "error", err)
		}
	}()
	redisCtx, cancelRedis := context.WithTimeout(context.Background(), 2*time.Second)
	if err := redisClient.Ping(redisCtx).Err(); err != nil {
		logger.Warn("Redis unavailable; cache operations will degrade to PostgreSQL", "error", err)
	}
	cancelRedis()

	cache, err := notification.NewRedisCache(redisClient)
	if err != nil {
		return fmt.Errorf("create Redis cache: %w", err)
	}
	repository, err := storage.NewPostgresRepository(pool, cache, cfg.CacheTTL, cfg.CacheTimeout, logger)
	if err != nil {
		return fmt.Errorf("create notification repository: %w", err)
	}
	preferencesConn, err := grpc.NewClient(cfg.PreferencesAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return fmt.Errorf("create preferences client: %w", err)
	}
	defer preferencesConn.Close()
	quota := preferences.NewClient(preferencesConn, cfg.PreferencesTimeout)
	apiHandler, err := handler.New(repository, quota, logger)
	if err != nil {
		return fmt.Errorf("create HTTP handler: %w", err)
	}
	api, err := httpserver.NewRouter(cfg, logger, apiHandler)
	if err != nil {
		return fmt.Errorf("build HTTP router: %w", err)
	}

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           api,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	rootCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	group, ctx := errgroup.WithContext(rootCtx)
	group.Go(func() error {
		logger.Info("API Gateway listening", "address", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	})
	group.Go(func() error {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		logger.Info("shutting down HTTP server")
		return server.Shutdown(shutdownCtx)
	})

	if err := group.Wait(); err != nil {
		return err
	}
	return nil
}
