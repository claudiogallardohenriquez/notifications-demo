package handler

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/example/notifications-demo/services/api-gateway/internal/auth"
	"github.com/example/notifications-demo/services/api-gateway/internal/gen"
	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

func newTestHandler() *Handler {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(logger)
}

func TestCreateNotificationRejectsMissingBody(t *testing.T) {
	handler := newTestHandler()
	response, err := handler.CreateNotification(context.Background(), gen.CreateNotificationRequestObject{})
	if err != nil {
		t.Fatalf("CreateNotification() error = %v", err)
	}
	if _, ok := response.(gen.CreateNotification400JSONResponse); !ok {
		t.Fatalf("response type = %T, want CreateNotification400JSONResponse", response)
	}
}

func TestCreateNotificationRequiresPrincipal(t *testing.T) {
	handler := newTestHandler()
	request := validCreateRequest()
	response, err := handler.CreateNotification(context.Background(), request)
	if err != nil {
		t.Fatalf("CreateNotification() error = %v", err)
	}
	if _, ok := response.(gen.CreateNotification401JSONResponse); !ok {
		t.Fatalf("response type = %T, want CreateNotification401JSONResponse", response)
	}
}

func TestCreateNotificationBuildsPendingResponse(t *testing.T) {
	handler := newTestHandler()
	ctx := auth.ContextWithPrincipal(context.Background(), auth.Principal{Subject: "user-123"})
	request := validCreateRequest()
	response, err := handler.CreateNotification(ctx, request)
	if err != nil {
		t.Fatalf("CreateNotification() error = %v", err)
	}
	created, ok := response.(gen.CreateNotification201JSONResponse)
	if !ok {
		t.Fatalf("response type = %T, want CreateNotification201JSONResponse", response)
	}
	notification := gen.Notification(created)
	if notification.Id == (openapi_types.UUID{}) {
		t.Fatal("notification ID is empty")
	}
	if notification.Status != gen.PENDING {
		t.Fatalf("status = %q, want %q", notification.Status, gen.PENDING)
	}
	if notification.Title != "Test notification" || notification.UserId != request.Body.UserId {
		t.Fatalf("notification fields do not match request: %#v", notification)
	}
	if notification.CreatedAt.IsZero() || notification.CreatedAt.Location() != time.UTC {
		t.Fatalf("createdAt = %v, want a non-zero UTC timestamp", notification.CreatedAt)
	}
	if notification.Metadata == nil || (*notification.Metadata)["source"] != "unit-test" {
		t.Fatalf("metadata = %#v, want source unit-test", notification.Metadata)
	}
}

func TestGetNotificationReturnsNotFoundPlaceholder(t *testing.T) {
	handler := newTestHandler()
	request := gen.GetNotificationRequestObject{Id: openapi_types.UUID(uuid.New())}
	response, err := handler.GetNotification(context.Background(), request)
	if err != nil {
		t.Fatalf("GetNotification() error = %v", err)
	}
	if _, ok := response.(gen.GetNotification404JSONResponse); !ok {
		t.Fatalf("response type = %T, want GetNotification404JSONResponse", response)
	}
}

func validCreateRequest() gen.CreateNotificationRequestObject {
	metadata := map[string]interface{}{"source": "unit-test"}
	return gen.CreateNotificationRequestObject{
		Body: &gen.CreateNotificationJSONRequestBody{
			UserId:   openapi_types.UUID(uuid.New()),
			Channel:  gen.CreateNotificationRequestChannelEMAIL,
			Title:    "Test notification",
			Body:     "Notification test body",
			Metadata: &metadata,
		},
	}
}
