.PHONY: help openapi proto api preferences worker db-migrate lint up down logs

export PATH := $(shell go env GOPATH)/bin:$(PATH)

help:
	@printf '%s\n' 'Targets:' '  openapi  Generate the strict Chi server from OpenAPI' '  proto    Generate Go gRPC stubs from Protobuf' '  api      Run the API Gateway locally' '  db-migrate Apply local PostgreSQL migrations' '  up       Start the local infrastructure' '  down     Stop the local infrastructure' '  logs     Follow infrastructure logs'

openapi:
	go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.4.1 --config contracts/openapi/cfg.yaml contracts/openapi/notifications.yaml

api:
	set -a; if [ -f infra/.env ]; then . ./infra/.env; fi; set +a; cd services/api-gateway && go run ./cmd/api-gateway

preferences:
	cd services/preferences-grpc && go run ./cmd/preferences-grpc

worker:
	set -a; if [ -f infra/.env ]; then . ./infra/.env; fi; set +a; cd services/dispatch-worker && FIRESTORE_EMULATOR_HOST=localhost:8085 PUBSUB_EMULATOR_HOST=localhost:8086 GOOGLE_CLOUD_PROJECT=notifications-local go run ./cmd/dispatch-worker

lint:
	@unformatted=$$(gofmt -l services); if [ -n "$$unformatted" ]; then printf 'Archivos sin gofmt:\n%s\n' "$$unformatted"; exit 1; fi
	@set -e; for module in services/api-gateway services/preferences-grpc services/dispatch-worker; do \
		printf 'go vet %s\n' "$$module"; (cd "$$module" && go vet ./...); \
	done

db-migrate:
	COMPOSE_PROJECT_NAME=notif-local docker compose -f infra/docker-compose.yml exec -T postgres \
		psql -U notif -d notifications -v ON_ERROR_STOP=1 \
		< infra/postgres/migrations/001_notifications_growth_safety.sql

proto:
	@command -v protoc >/dev/null || (echo 'protoc is required (https://protobuf.dev/installation/)' >&2; exit 1)
	@command -v protoc-gen-go >/dev/null || (echo 'Install protoc-gen-go with: go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.6' >&2; exit 1)
	@command -v protoc-gen-go-grpc >/dev/null || (echo 'Install protoc-gen-go-grpc with: go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1' >&2; exit 1)
	mkdir -p services/preferences-grpc/gen
	protoc -I contracts/proto \
		--go_out=services/preferences-grpc/gen \
		--go_opt=module=github.com/claudiogallardohenriquez/notifications-demo/services/preferences-grpc/gen \
		--go-grpc_out=services/preferences-grpc/gen \
		--go-grpc_opt=module=github.com/claudiogallardohenriquez/notifications-demo/services/preferences-grpc/gen \
		contracts/proto/preferences.proto

up:
	docker compose -f infra/docker-compose.yml up -d

down:
	docker compose -f infra/docker-compose.yml down

logs:
	docker compose -f infra/docker-compose.yml logs -f
