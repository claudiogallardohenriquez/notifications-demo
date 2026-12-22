package audit

import (
	"context"
	"fmt"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Store struct{ Client *firestore.Client }

// RecordAuditTransaction records an event and updates its counter atomically.
func (s *Store) RecordAuditTransaction(ctx context.Context, eventID, notificationID, channel string) error {
	event := s.Client.Collection("audit_events").Doc(eventID)
	counter := s.Client.Collection("audit_counters").Doc("global")
	return s.Client.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		_, err := tx.Get(event)
		if err == nil {
			return nil
		}
		if status.Code(err) != codes.NotFound {
			return fmt.Errorf("read audit event: %w", err)
		}
		var count int64
		snapshot, err := tx.Get(counter)
		if err == nil {
			var data struct {
				Count int64 `firestore:"count"`
			}
			if err := snapshot.DataTo(&data); err != nil {
				return fmt.Errorf("read audit counter: %w", err)
			}
			count = data.Count
		} else if status.Code(err) != codes.NotFound {
			return fmt.Errorf("read audit counter: %w", err)
		}
		if err := tx.Create(event, map[string]any{
			"eventId": eventID, "notificationId": notificationID, "channel": channel,
			"createdAt": firestore.ServerTimestamp,
		}); err != nil {
			return err
		}
		return tx.Set(counter, map[string]any{"count": count + 1, "updatedAt": firestore.ServerTimestamp})
	})
}
