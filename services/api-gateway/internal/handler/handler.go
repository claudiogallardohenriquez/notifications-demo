package handler

import (
	"context"
	"log/slog"
	"time"

	"github.com/example/notifications-demo/services/api-gateway/internal/auth"
	"github.com/example/notifications-demo/services/api-gateway/internal/gen"
	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

type Handler struct {
	logger *slog.Logger
}

func New(logger *slog.Logger) *Handler {
	return &Handler{logger: logger}
}

// CreateNotification is the contract-generated POST operation.
func (h *Handler) CreateNotification(ctx context.Context, request gen.CreateNotificationRequestObject) (gen.CreateNotificationResponseObject, error) {
	if request.Body == nil {
		return gen.CreateNotification400JSONResponse{BadRequestJSONResponse: gen.BadRequestJSONResponse{
			Code: "INVALID_REQUEST", Message: "El body de la solicitud es requerido",
		}}, nil
	}

	principal, ok := auth.PrincipalFromContext(ctx)
	if !ok || principal.Subject == "" {
		return gen.CreateNotification401JSONResponse{UnauthorizedJSONResponse: gen.UnauthorizedJSONResponse{
			Code: "UNAUTHORIZED", Message: "No se encontró el principal autenticado",
		}}, nil
	}

	input := request.Body
	notificationID, err := uuid.NewRandom()
	if err != nil {
		h.logger.Error("generate notification ID", "error", err)
		return gen.CreateNotification500JSONResponse{InternalErrorJSONResponse: gen.InternalErrorJSONResponse{
			Code: "INTERNAL_ERROR", Message: "No se pudo crear la notificación",
		}}, nil
	}

	notification := gen.Notification{
		Id:        openapi_types.UUID(notificationID),
		UserId:    input.UserId,
		Channel:   gen.NotificationChannel(input.Channel),
		Title:     input.Title,
		Body:      input.Body,
		Metadata:  input.Metadata,
		Status:    gen.PENDING,
		CreatedAt: time.Now().UTC(),
	}

	// Block 1 demo response: Block 2 will replace this with the PostgreSQL
	// transaction that stores both the notification and its outbox event.
	h.logger.Info("notification accepted", "notification_id", notification.Id.String(), "user_id", notification.UserId.String(), "channel", notification.Channel, "subject", principal.Subject)
	return gen.CreateNotification201JSONResponse(notification), nil
}

// GetNotification is scaffolded so the generated strict server has both operations.
func (h *Handler) GetNotification(_ context.Context, request gen.GetNotificationRequestObject) (gen.GetNotificationResponseObject, error) {
	h.logger.Info("notification lookup not implemented yet", "notification_id", request.Id.String())
	return gen.GetNotification404JSONResponse{NotFoundJSONResponse: gen.NotFoundJSONResponse{
		Code: "NOT_FOUND", Message: "La lectura se implementará en el Bloque 2",
	}}, nil
}
