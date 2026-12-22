package preferences

import (
	"context"
	"time"

	"github.com/claudiogallardohenriquez/notifications-demo/services/api-gateway/internal/trace"
	preferencesv1 "github.com/claudiogallardohenriquez/notifications-demo/services/preferences-grpc/gen/preferences/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type Checker interface {
	Check(ctx context.Context, userID, channel string) error
}

type Client struct {
	client  preferencesv1.PreferencesServiceClient
	timeout time.Duration
}

func NewClient(conn grpc.ClientConnInterface, timeout time.Duration) *Client {
	return &Client{client: preferencesv1.NewPreferencesServiceClient(conn), timeout: timeout}
}

func (c *Client) Check(ctx context.Context, userID, channel string) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	if id := trace.IDFromContext(ctx); id != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, "x-trace-id", id)
	}
	_, err := c.client.CheckUserQuota(ctx, &preferencesv1.CheckUserQuotaRequest{UserId: userID, Channel: channel})
	return err
}
