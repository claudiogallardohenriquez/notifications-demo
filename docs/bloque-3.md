# Bloque 3 · gRPC y eventos

## Recorrido

1. El gateway valida el JWT y llama a `CheckUserQuota` con un plazo máximo.
2. Si la cuota permite la solicitud, guarda la notificación y el evento en PostgreSQL en la misma transacción.
3. El forwarder publica el evento del outbox con su UUID y marca `published_at` después de publicar.
4. Watermill entrega el evento al worker. El worker registra la auditoría en Firestore y la marca de procesamiento en PostgreSQL.

La entrega puede repetirse si el proceso cae después de publicar o antes de confirmar. La auditoría debe usar el UUID del evento como clave y ser idempotente.

## Implementación

### 1. Cuota gRPC

[service.go](../services/preferences-grpc/internal/quota/service.go). Lee `x-trace-id` con `metadata.FromIncomingContext`, valida `Store.HasUser` y usa `Store.Reserve`. Devuelve `codes.NotFound` para un usuario desconocido y `codes.ResourceExhausted` cuando no quede cuota. La respuesta incluye `allowed`, `remaining` y `daily_limit`.

El gateway convierte esos códigos en HTTP 404 y 429. La cuota local se reserva al consultar y se reinicia por día UTC. Es un almacén en memoria para el ejercicio. Una implementación distribuida necesita persistencia y una estrategia para liberar o reconciliar reservas si falla el guardado.

### 2. Consumidor

[handler.go](../services/dispatch-worker/internal/dispatch/handler.go). Consulta `processed_events` por `msg.UUID`. Simula dos fallos para `FAIL_TRANSIENT` y devuelve error para `FAIL_POISON`. Tras la auditoría, registra el UUID como procesado. Protege el contador de intentos si hay concurrencia y libera sus entradas al terminar.

### 3. Auditoría

[firestore.go](../services/dispatch-worker/internal/audit/firestore.go). Usa `Client.RunTransaction` para leer primero el documento `audit_events/{eventID}` y el contador. Si el evento existe, termina sin incrementar. Si no existe, escribe la auditoría y actualiza el contador en la misma transacción. Esto protege frente a una caída antes de guardar `processed_events`.

## Arranque local

Con PostgreSQL, Redis, Keycloak y Firestore disponibles:

1. Ejecuta `make db-migrate`.
2. Ejecuta `make preferences` en una terminal.
3. Ejecuta `make api` en otra terminal.
4. Ejecuta `ENABLE_DISPATCH_WORKER=true make worker` en otra terminal. El worker requiere habilitación explícita con `ENABLE_DISPATCH_WORKER=true`.

El worker usa Redis Streams por defecto. Para Pub/Sub local, inicia también el emulador y usa `BROKER_DRIVER=pubsub ENABLE_DISPATCH_WORKER=true make worker`.

## Validación guiada

- Cuota: inicia preferencias con `DAILY_QUOTA=1 make preferences`. Envía dos POST con el mismo `userId`. El segundo debe devolver 429.
- Timeout: inicia preferencias con `QUOTA_DELAY=3s make preferences` y el API con `PREFERENCES_TIMEOUT=100ms make api`. El gateway devuelve 500 al no poder verificar la cuota y no guarda la notificación.
- Reintentos: crea una notificación con `FAIL_TRANSIENT` en el título. Debe procesarse en el tercer intento.
- Cola de errores: usa `FAIL_POISON` en el título. Watermill reintenta y publica el evento en `notification.dlq` al agotar los intentos.

El cliente gRPC usa transporte sin TLS para el entorno local. En un entorno remoto configura credenciales TLS. Verifica que el emulador de Firestore usado admita transacciones antes de dar por validada la auditoría.
