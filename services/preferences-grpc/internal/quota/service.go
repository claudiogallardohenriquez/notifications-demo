package quota

import (
	"context"
	"log/slog"
	"time"

	preferencesv1 "github.com/claudiogallardohenriquez/notifications-demo/services/preferences-grpc/gen/preferences/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type Service struct {
	preferencesv1.UnimplementedPreferencesServiceServer
	Store  *Store
	Delay  time.Duration
	Logger *slog.Logger
}

func (s *Service) CheckUserQuota(ctx context.Context, request *preferencesv1.CheckUserQuotaRequest) (*preferencesv1.CheckUserQuotaResponse, error) {
	if request.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user ID is required")
	}

	md, ok := metadata.FromIncomingContext(ctx)
	if ok {
		traceIDs := md.Get("x-trace-id")
		if len(traceIDs) > 0 {
			traceID := traceIDs[0]
			s.Logger.InfoContext(ctx, "CheckUserQuota called",
				"user_id", request.GetUserId(),
				"trace_id", traceID,
			)
		}
	}

	if s.Delay > 0 {
		timer := time.NewTimer(s.Delay)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return nil, status.FromContextError(ctx.Err()).Err()
		case <-timer.C:
		}
	}
	if !s.Store.HasUser(request.GetUserId()) {
		return nil, status.Error(codes.NotFound, "user not found")
	}
	if err := ctx.Err(); err != nil {
		return nil, status.FromContextError(err).Err()
	}
	remaining, limit, allowed := s.Store.Reserve(request.GetUserId(), time.Now())
	if !allowed {
		return nil, status.Error(codes.ResourceExhausted, "daily quota exceeded")
	}
	return &preferencesv1.CheckUserQuotaResponse{
		Allowed:    true,
		Remaining:  remaining,
		DailyLimit: limit,
	}, nil
}
