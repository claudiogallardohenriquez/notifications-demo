package trace

import (
	"context"
	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func UnaryServerInterceptor(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		md, _ := metadata.FromIncomingContext(ctx)
		var id string
		if values := md.Get("x-trace-id"); len(values) > 0 {
			id = values[0]
		}
		logger.Info("gRPC request", "method", info.FullMethod, "trace_id", id)
		return handler(ctx, req)
	}
}
