# API Gateway — Bloque 1

Este servicio es el borde HTTP del sistema. El contrato fuente está en `contracts/openapi/notifications.yaml`; el código Go del servidor se genera en `internal/gen/` y no se edita a mano.

## Recorrido de una petición

1. `cmd/api-gateway/main.go` carga configuración, crea el logger JSON y arranca `http.Server`.
2. `internal/httpserver/router.go` monta Chi, asigna o propaga `X-Trace-ID`, registra cada petición y expone `GET /healthz`.
3. Las rutas `/api/v1/notifications...` atraviesan `KeycloakAuthMiddleware` y luego el validador generado desde OpenAPI.
4. `gen.NewStrictHandler` decodifica el body/path a tipos Go generados y llama `internal/handler.Handler`.
5. Al recibir `SIGINT`/`SIGTERM`, el servidor deja de aceptar conexiones y permite hasta 10 segundos para cerrar las peticiones activas.

## Ejecutar

Desde la raíz del repositorio:

```sh
make openapi
make api
```

Valores por defecto: `PORT=8080`, `KEYCLOAK_URL=http://localhost:8081`, `KEYCLOAK_REALM=notifications-realm`, `KEYCLOAK_CLIENT_ID=notifications-cli`, `DATABASE_URL` local, `DATABASE_MAX_CONNS=8`, `REDIS_ADDR=localhost:6379` y `CACHE_TTL=5m`.

Puedes sobreescribirlos antes de `make api`, por ejemplo:

```sh
PORT=8080 KEYCLOAK_URL=http://localhost:8081 KEYCLOAK_REALM=notifications-realm KEYCLOAK_CLIENT_ID=notifications-cli make api
```

Comprueba el proceso con `curl -i http://localhost:8080/healthz`. Ese endpoint no requiere token. Las rutas de negocio verifican el JWT localmente con el JWKS cacheado por gocloak. PostgreSQL es obligatorio al iniciar; Redis es best-effort para que una caída de caché no impida servir lecturas desde PostgreSQL.

Antes de iniciar el API en el Bloque 2, aplica `make db-migrate`. `CreateWithOutbox` guarda notificación y outbox en una transacción; `GetByID` consulta Redis y degrada a PostgreSQL si el caché falla.

## Puntos de aprendizaje

- `internal/auth/middleware.go`: extracción de `Bearer`, verificación local de firma/JWKS, validación de claims y propagación del principal al context.
- `internal/notification/`: modelo, interfaces de repositorio y caché Redis.
- `internal/storage/postgres_repository.go`: adaptador PostgreSQL con los pasos guiados para transacción outbox y cache-aside.
- `internal/handler/handler.go`: traduce entre contrato HTTP y modelo de dominio; depende de una interfaz para facilitar pruebas.
- `internal/httpserver/router.go`: orden de middlewares, validación dinámica del contrato, trazabilidad y logging.
- `cmd/api-gateway/main.go`: timeout del servidor y apagado ordenado con `signal.NotifyContext` + `errgroup`.

La consulta de cuota gRPC y la publicación/consumo de eventos corresponden a los bloques posteriores. El outbox queda listo para que el forwarder del Bloque 3 publique los eventos.
