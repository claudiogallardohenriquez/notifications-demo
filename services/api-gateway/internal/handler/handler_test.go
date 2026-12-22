package handler

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/claudiogallardohenriquez/notifications-demo/services/api-gateway/internal/auth"
	"github.com/claudiogallardohenriquez/notifications-demo/services/api-gateway/internal/gen"
	"github.com/claudiogallardohenriquez/notifications-demo/services/api-gateway/internal/notification"
	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

func newTestHandler(repository *testRepository) *Handler {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler, err := New(repository, testQuota{}, logger)
	if err != nil {
		panic(err)
	}
	return handler
}

func TestCreateNotificationRejectsMissingBody(t *testing.T) {
	handler := newTestHandler(&testRepository{})
	response, err := handler.CreateNotification(context.Background(), gen.CreateNotificationRequestObject{})
	if err != nil {
		t.Fatalf("CreateNotification() error = %v", err)
	}
	if _, ok := response.(gen.CreateNotification400JSONResponse); !ok {
		t.Fatalf("response type = %T, want CreateNotification400JSONResponse", response)
	}
}

func TestCreateNotificationRequiresPrincipal(t *testing.T) {
	handler := newTestHandler(&testRepository{})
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
	repository := &testRepository{}
	handler := newTestHandler(repository)
	request := validCreateRequest()
	ctx := auth.ContextWithPrincipal(context.Background(), auth.Principal{Subject: request.Body.UserId.String()})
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
	if repository.created.ID != uuid.UUID(notification.Id) {
		t.Fatalf("repository received ID %s, response contains %s", repository.created.ID, notification.Id)
	}
}

func TestGetNotificationReturnsNotFound(t *testing.T) {
	handler := newTestHandler(&testRepository{getErr: notification.ErrNotFound})
	request := gen.GetNotificationRequestObject{Id: openapi_types.UUID(uuid.New())}
	ctx := auth.ContextWithPrincipal(context.Background(), auth.Principal{Subject: "user-123"})
	response, err := handler.GetNotification(ctx, request)
	if err != nil {
		t.Fatalf("GetNotification() error = %v", err)
	}
	if _, ok := response.(gen.GetNotification404JSONResponse); !ok {
		t.Fatalf("response type = %T, want GetNotification404JSONResponse", response)
	}
}

func TestGetNotificationRequiresPrincipal(t *testing.T) {
	handler := newTestHandler(&testRepository{})
	request := gen.GetNotificationRequestObject{Id: openapi_types.UUID(uuid.New())}
	response, err := handler.GetNotification(context.Background(), request)
	if err != nil {
		t.Fatalf("GetNotification() error = %v", err)
	}
	if _, ok := response.(gen.GetNotification401JSONResponse); !ok {
		t.Fatalf("response type = %T, want GetNotification401JSONResponse", response)
	}
}

func TestCreateNotificationMapsRepositoryFailureToInternalError(t *testing.T) {
	handler := newTestHandler(&testRepository{createErr: errors.New("database unavailable")})
	request := validCreateRequest()
	ctx := auth.ContextWithPrincipal(context.Background(), auth.Principal{Subject: request.Body.UserId.String()})
	response, err := handler.CreateNotification(ctx, request)
	if err != nil {
		t.Fatalf("CreateNotification() error = %v", err)
	}
	if _, ok := response.(gen.CreateNotification500JSONResponse); !ok {
		t.Fatalf("response type = %T, want CreateNotification500JSONResponse", response)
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

type testRepository struct {
	created   notification.Notification
	createErr error
	getValue  notification.Notification
	getErr    error
}

func (r *testRepository) CreateWithOutbox(_ context.Context, value notification.Notification) (notification.Notification, error) {
	r.created = value
	if r.createErr != nil {
		return notification.Notification{}, r.createErr
	}
	value.CreatedAt = time.Now().UTC()
	return value, nil
}

func (r *testRepository) GetByID(context.Context, uuid.UUID) (notification.Notification, error) {
	return r.getValue, r.getErr
}

type testQuota struct{}

func (testQuota) Check(context.Context, string, string) error { return nil }

func TestCreateNotificationRejectsAnotherRecipient(t *testing.T) {
	repository := &testRepository{}
	handler := newTestHandler(repository)
	ctx := auth.ContextWithPrincipal(context.Background(), auth.Principal{Subject: uuid.NewString()})
	response, err := handler.CreateNotification(ctx, validCreateRequest())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := response.(gen.CreateNotification403JSONResponse); !ok {
		t.Fatalf("response = %T, want 403", response)
	}
	if repository.created.ID != uuid.Nil {
		t.Fatal("unauthorized notification was saved")
	}
}

func TestGetNotificationHidesAnotherUsersNotification(t *testing.T) {
	handler := newTestHandler(&testRepository{getValue: notification.Notification{ID: uuid.New(), UserID: uuid.New()}})
	ctx := auth.ContextWithPrincipal(context.Background(), auth.Principal{Subject: uuid.NewString()})
	response, err := handler.GetNotification(ctx, gen.GetNotificationRequestObject{Id: openapi_types.UUID(uuid.New())})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := response.(gen.GetNotification404JSONResponse); !ok {
		t.Fatalf("response = %T, want 404", response)
	}
}

func TestGetNotificationAllowsOwner(t *testing.T) {
	owner := uuid.New()
	id := uuid.New()
	handler := newTestHandler(&testRepository{getValue: notification.Notification{ID: id, UserID: owner}})
	ctx := auth.ContextWithPrincipal(context.Background(), auth.Principal{Subject: owner.String()})
	response, err := handler.GetNotification(ctx, gen.GetNotificationRequestObject{Id: openapi_types.UUID(id)})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := response.(gen.GetNotification200JSONResponse); !ok {
		t.Fatalf("response = %T, want 200", response)
	}
}
