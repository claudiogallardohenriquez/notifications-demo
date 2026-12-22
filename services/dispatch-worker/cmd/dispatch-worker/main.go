package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cloud.google.com/go/firestore"
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/message/router/middleware"
	"github.com/claudiogallardohenriquez/notifications-demo/services/dispatch-worker/internal/audit"
	"github.com/claudiogallardohenriquez/notifications-demo/services/dispatch-worker/internal/broker"
	"github.com/claudiogallardohenriquez/notifications-demo/services/dispatch-worker/internal/dispatch"
	"github.com/claudiogallardohenriquez/notifications-demo/services/dispatch-worker/internal/outbox"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if os.Getenv("ENABLE_DISPATCH_WORKER") != "true" {
		logger.Info("worker disabled until exercise functions are implemented", "enable", "ENABLE_DISPATCH_WORKER=true")
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, logger); err != nil {
		logger.Error("dispatch worker stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, logger *slog.Logger) error {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		logger.Error("DATABASE_URL is required")
		return os.ErrInvalid
	}
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	err = pool.Ping(pingCtx)
	cancel()
	if err != nil {
		return err
	}

	factory := broker.FromEnv()
	pub, err := factory.Publisher()
	if err != nil {
		return err
	}
	defer pub.Close()
	sub, err := factory.Subscriber()
	if err != nil {
		return err
	}
	defer sub.Close()

	project := os.Getenv("GOOGLE_CLOUD_PROJECT")
	if project == "" {
		project = "notifications-local"
	}
	fs, err := firestore.NewClient(ctx, project)
	if err != nil {
		return err
	}
	defer fs.Close()

	router, err := message.NewRouter(message.RouterConfig{}, watermill.NopLogger{})
	if err != nil {
		return err
	}
	poison, err := middleware.PoisonQueue(pub, "notification.dlq")
	if err != nil {
		return err
	}
	retry := middleware.Retry{
		MaxRetries: 3, InitialInterval: 100 * time.Millisecond, MaxInterval: time.Second,
		Multiplier: 2, RandomizationFactor: 0.1, Logger: watermill.NopLogger{},
	}
	router.AddMiddleware(poison, retry.Middleware)
	handler := &dispatch.Handler{Pool: pool, Audit: &audit.Store{Client: fs}, Logger: logger}
	router.AddConsumerHandler("dispatch_notification", "notification.created", sub, handler.HandleNotificationCreated)

	runCtx, stop := context.WithCancel(ctx)
	defer stop()
	group, groupCtx := errgroup.WithContext(runCtx)
	forwarder := &outbox.Forwarder{Pool: pool, Publisher: pub, Logger: logger}
	group.Go(func() error { forwarder.Run(groupCtx); return nil })
	group.Go(func() error { defer stop(); return router.Run(groupCtx) })
	logger.Info("dispatch worker started", "broker", factory.Driver)
	return group.Wait()
}
