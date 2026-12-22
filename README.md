# notifications-demo

Monorepo de aprendizaje incremental para el sistema distribuido de notificaciones. Incluye infraestructura local, contratos, API Gateway y persistencia híbrida PostgreSQL/Redis del Bloque 2.

## Requisitos locales

- Docker Desktop con Docker Compose v2
- Go 1.27 o superior
- `protoc` y los plugins de Go para `make proto`
- `curl`

Para generar los stubs Protobuf en macOS con Homebrew, instala las herramientas una vez:

```sh
brew install protobuf
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.6
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
```

## Infraestructura local

```sh
docker compose -f infra/docker-compose.yml up -d
make openapi
make proto
make db-migrate
```

Keycloak queda disponible en `http://localhost:8081`, Firestore en `localhost:8085` y Pub/Sub en `localhost:8086`. PostgreSQL y Redis usan los puertos estándar `5432` y `6379`.

Para los SDK locales de GCP, usa `GOOGLE_CLOUD_PROJECT=notifications-local`, `FIRESTORE_EMULATOR_HOST=localhost:8085` y `PUBSUB_EMULATOR_HOST=localhost:8086`.

Credenciales de desarrollo del realm importado: usuario `demo`, contraseña `demo-password`; cliente público `notifications-cli`. Son solo para el entorno local.

Para detener los contenedores: `docker compose -f infra/docker-compose.yml down`. Para borrar también los datos locales: agrega `-v`.

Los puertos publicados por Compose están limitados a `127.0.0.1`. Las contraseñas del Compose y del realm son fixtures de desarrollo local.

## Ejecutar el API Gateway

1. Levanta el stack local y confirma `docker compose -f infra/docker-compose.yml ps`.
2. Aplica la migración con `make db-migrate`.
3. Arranca el Gateway por separado con `make api` y verifica `curl -i http://localhost:8080/healthz`.
4. Importa Postman y prueba token, creación, lectura y el experimento de detener Redis.

## Demo visual y Postman

- Diagrama, mapa de alcance y guía de análisis senior: [`docs/bloque-0.md`](docs/bloque-0.md).
- Demo importable para Postman Desktop: [`postman/README.md`](postman/README.md). Prueba Keycloak, Firestore Emulator y el POST del API Gateway.

## Contratos

- OpenAPI: `contracts/openapi/notifications.yaml`; configuración de `oapi-codegen`: `contracts/openapi/cfg.yaml`.
- Protobuf: `contracts/proto/preferences.proto`.
- Esquema relacional local: `infra/postgres/init.sql`.

## Bloque 2 — Persistencia híbrida

La configuración del API Gateway usa `DATABASE_URL`, `DATABASE_MAX_CONNS`, `REDIS_ADDR`, `REDIS_PASSWORD`, `REDIS_DB` y `CACHE_TTL`. Aplica la migración local antes de probar la API:

```sh
make db-migrate
```

Revisión del esquema, propósito de cada índice y guía para crecimiento de tablas: [`docs/bloque-2.md`](docs/bloque-2.md).

## Análisis estático

Ejecuta `make lint` para comprobar el formato de Go y ejecutar `go vet` en los tres módulos del backend. El frontend se mantiene en su propio repositorio.
