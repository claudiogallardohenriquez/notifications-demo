# notifications-demo

Monorepo de aprendizaje incremental para el sistema distribuido de notificaciones. Incluye infraestructura local, contratos y el API Gateway del Bloque 1. La persistencia, publicación de eventos y workers pertenecen a bloques posteriores.

## Requisitos locales

- Docker Desktop con Docker Compose v2
- Go 1.23 o superior
- `protoc` y los plugins de Go para `make proto`
- `curl`

Para generar los stubs Protobuf en macOS con Homebrew, instala las herramientas una vez:

```sh
brew install protobuf
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.6
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
```

## Bloque 0

```sh
docker compose -f infra/docker-compose.yml up -d
./scripts/get-token.sh
make openapi
make proto
```

Keycloak queda disponible en `http://localhost:8081`, Firestore en `localhost:8085` y Pub/Sub en `localhost:8086`. PostgreSQL y Redis usan los puertos estándar `5432` y `6379`.

Para los SDK locales de GCP, usa `GOOGLE_CLOUD_PROJECT=notifications-local`, `FIRESTORE_EMULATOR_HOST=localhost:8085` y `PUBSUB_EMULATOR_HOST=localhost:8086`.

Credenciales de desarrollo del realm importado: usuario `demo`, contraseña `demo-password`; cliente público `notifications-cli`. Son solo para el entorno local.

Para detener los contenedores: `docker compose -f infra/docker-compose.yml down`. Para borrar también los datos locales: agrega `-v`.

## Validación del gate

1. Levanta el stack local y confirma `docker compose -f infra/docker-compose.yml ps`.
2. Arranca el Gateway por separado con `make api` y verifica `curl -i http://localhost:8080/healthz`.
3. Importa la colección de Postman y ejecuta primero la solicitud de token, luego la creación de la notificación.
4. Ejecuta `make openapi` y `make proto` después de modificar sus contratos fuente.

## Demo visual y Postman

- Diagrama, mapa de alcance y guía de análisis senior: [`docs/bloque-0.md`](docs/bloque-0.md).
- Demo importable para Postman Desktop: [`postman/README.md`](postman/README.md). Prueba Keycloak, Firestore Emulator y el POST del API Gateway.

## Contratos

- OpenAPI: `contracts/openapi/notifications.yaml`; configuración de `oapi-codegen`: `contracts/openapi/cfg.yaml`.
- Protobuf: `contracts/proto/preferences.proto`.
- Esquema relacional local: `infra/postgres/init.sql`.
