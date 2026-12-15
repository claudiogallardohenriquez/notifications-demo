package handler

import (
	"context"
	"errors"
	"log/slog"

	"github.com/claudiogallardohenriquez/notifications-demo/services/api-gateway/internal/auth"
	"github.com/claudiogallardohenriquez/notifications-demo/services/api-gateway/internal/gen"
	"github.com/claudiogallardohenriquez/notifications-demo/services/api-gateway/internal/notification"
	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

type Handler struct {
	repository notification.Repository
	logger     *slog.Logger
}

func New(repository notification.Repository, logger *slog.Logger) (*Handler, error) {
	if repository == nil {
		return nil, errors.New("notification repository is required")
	}
	if logger == nil {
		return nil, errors.New("logger is required")
	}
	return &Handler{repository: repository, logger: logger}, nil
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

	metadata := map[string]interface{}{}
	if input.Metadata != nil {
		metadata = *input.Metadata
	}
	created, err := h.repository.CreateWithOutbox(ctx, notification.Notification{
		ID: notificationID, UserID: uuid.UUID(input.UserId), Channel: string(input.Channel),
		Title: input.Title, Body: input.Body, Metadata: metadata, Status: string(gen.PENDING),
	})
	if err != nil {
		h.logger.Error("create notification with outbox", "error", err, "subject", principal.Subject)
		return gen.CreateNotification500JSONResponse{InternalErrorJSONResponse: gen.InternalErrorJSONResponse{
			Code: "INTERNAL_ERROR", Message: "No se pudo crear la notificación",
		}}, nil
	}

	h.logger.Info("notification accepted", "notification_id", created.ID, "user_id", created.UserID, "channel", created.Channel, "subject", principal.Subject)
	return gen.CreateNotification201JSONResponse(toContract(created)), nil
}

func (h *Handler) GetNotification(ctx context.Context, request gen.GetNotificationRequestObject) (gen.GetNotificationResponseObject, error) {
	principal, ok := auth.PrincipalFromContext(ctx)
	if !ok || principal.Subject == "" {
		return gen.GetNotification401JSONResponse{UnauthorizedJSONResponse: gen.UnauthorizedJSONResponse{
			Code: "UNAUTHORIZED", Message: "No se encontró el principal autenticado",
		}}, nil
	}

	value, err := h.repository.GetByID(ctx, uuid.UUID(request.Id))
	if errors.Is(err, notification.ErrNotFound) {
		return gen.GetNotification404JSONResponse{NotFoundJSONResponse: gen.NotFoundJSONResponse{
			Code: "NOT_FOUND", Message: "La notificación no existe",
		}}, nil
	}
	if err != nil {
		h.logger.Error("get notification", "error", err, "notification_id", request.Id, "subject", principal.Subject)
		return gen.GetNotification500JSONResponse{InternalErrorJSONResponse: gen.InternalErrorJSONResponse{
			Code: "INTERNAL_ERROR", Message: "No se pudo consultar la notificación",
		}}, nil
	}
	return gen.GetNotification200JSONResponse(toContract(value)), nil
}

func toContract(value notification.Notification) gen.Notification {
	metadata := value.Metadata
	if metadata == nil {
		metadata = map[string]interface{}{}
	}
	return gen.Notification{
		Id: openapi_types.UUID(value.ID), UserId: openapi_types.UUID(value.UserID),
		Channel: gen.NotificationChannel(value.Channel), Title: value.Title, Body: value.Body,
		Metadata: &metadata, Status: gen.NotificationStatus(value.Status), CreatedAt: value.CreatedAt.UTC(),
	}
}
