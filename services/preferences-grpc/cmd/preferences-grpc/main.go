package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	preferencesv1 "github.com/claudiogallardohenriquez/notifications-demo/services/preferences-grpc/gen/preferences/v1"
	"github.com/claudiogallardohenriquez/notifications-demo/services/preferences-grpc/internal/quota"
	"github.com/claudiogallardohenriquez/notifications-demo/services/preferences-grpc/internal/trace"
	"google.golang.org/grpc"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	limit := int64(100)
	if raw := os.Getenv("DAILY_QUOTA"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 32)
		if err != nil || n < 1 {
			logger.Error("invalid DAILY_QUOTA")
			os.Exit(1)
		}
		limit = n
	}
	addr := os.Getenv("GRPC_ADDR")
	if addr == "" {
		addr = ":50051"
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		logger.Error("listen", "error", err)
		os.Exit(1)
	}
	var users []string
	for _, user := range strings.Split(os.Getenv("QUOTA_USERS"), ",") {
		if user = strings.TrimSpace(user); user != "" {
			users = append(users, user)
		}
	}
	var delay time.Duration
	if raw := os.Getenv("QUOTA_DELAY"); raw != "" {
		delay, err = time.ParseDuration(raw)
		if err != nil || delay < 0 {
			logger.Error("invalid QUOTA_DELAY")
			os.Exit(1)
		}
	}
	server := grpc.NewServer(grpc.UnaryInterceptor(trace.UnaryServerInterceptor(logger)))
	preferencesv1.RegisterPreferencesServiceServer(server, &quota.Service{Store: quota.NewStore(int32(limit), users), Delay: delay, Logger: logger})
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		done := make(chan struct{})
		go func() { server.GracefulStop(); close(done) }()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			server.Stop()
		}
	}()
	logger.Info("preferences gRPC listening", "address", addr)
	if err := server.Serve(listener); err != nil {
		logger.Error("serve", "error", err)
		os.Exit(1)
	}
}
