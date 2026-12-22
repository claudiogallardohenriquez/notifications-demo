package dispatch

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/claudiogallardohenriquez/notifications-demo/services/dispatch-worker/internal/audit"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	Pool   *pgxpool.Pool
	Audit  *audit.Store
	Logger *slog.Logger
}

type Notification struct {
	ID      string `json:"id"`
	UserID  string `json:"userId"`
	Channel string `json:"channel"`
	Title   string `json:"title"`
}

func (h *Handler) HandleNotificationCreated(msg *message.Message) error {
	var value Notification
	if err := json.Unmarshal(msg.Payload, &value); err != nil {
		return err
	}
	if msg.UUID == "" || value.ID == "" {
		return errors.New("event ID and notification ID are required")
	}
	var processed bool
	if err := h.Pool.QueryRow(msg.Context(),
		"SELECT EXISTS (SELECT 1 FROM processed_events WHERE event_id = $1)",
		msg.UUID,
	).Scan(&processed); err != nil {
		return fmt.Errorf("check processed event: %w", err)
	}
	if processed {
		return nil
	}
	if strings.Contains(value.Title, "FAIL_POISON") {
		h.Logger.Warn("simulated poison event", "event_id", msg.UUID)
		return errors.New("simulated poison event")
	}
	if strings.Contains(value.Title, "FAIL_TRANSIENT") {
		attempt, _ := strconv.Atoi(msg.Metadata.Get("dispatch_attempt"))
		attempt++
		if msg.Metadata == nil {
			msg.Metadata = make(message.Metadata)
		}
		msg.Metadata.Set("dispatch_attempt", strconv.Itoa(attempt))
		if attempt <= 2 {
			h.Logger.Warn("simulated transient failure", "event_id", msg.UUID, "attempt", attempt)
			return errors.New("simulated transient failure")
		}
	}
	if err := h.Audit.RecordAuditTransaction(msg.Context(), msg.UUID, value.ID, value.Channel); err != nil {
		return fmt.Errorf("record audit: %w", err)
	}
	if _, err := h.Pool.Exec(msg.Context(),
		"INSERT INTO processed_events (event_id) VALUES ($1) ON CONFLICT DO NOTHING", msg.UUID,
	); err != nil {
		return fmt.Errorf("mark event processed: %w", err)
	}
	h.Logger.Info("notification event processed", "event_id", msg.UUID, "notification_id", value.ID)
	return nil
}
