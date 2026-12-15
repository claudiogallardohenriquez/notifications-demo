# Bloque 2 — Persistencia híbrida PostgreSQL + Redis

## Recorrido esperado

```mermaid
flowchart LR
    C[Postman / cliente] -->|POST con JWT| H[HTTP Handler]
    H -->|CreateWithOutbox| TX[pgx.Tx]
    TX --> N[(notifications)]
    TX --> O[(outbox_events)]
    N -->|misma transacción| O
    TX -->|commit| R[201 desde PostgreSQL]

    C -->|GET con JWT| H2[HTTP Handler]
    H2 -->|GetByID| RC{Redis cache}
    RC -->|hit| RESP[200]
    RC -->|miss o error| PG[(PostgreSQL)]
    PG -->|registro| RESP
    PG -. mejor esfuerzo, TTL 5 min .-> RC
```

El POST no debe confirmar éxito hasta que la fila de notificación y el evento outbox estén confirmados en la misma transacción. Redis es una optimización de lectura; un fallo del caché debe degradar a PostgreSQL. La base de datos sigue siendo la fuente de verdad.

## Esquema e índices actuales

| Tabla / índice | Uso | Consideración de escala |
|---|---|---|
| `notifications(id)` PK | Lectura por ID | Índice único creado por PostgreSQL. |
| `notifications_user_created_v2_idx (user_id, created_at DESC, id DESC)` | Listado por usuario con orden estable y paginación keyset | `id` desempata timestamps iguales. No agregar otro B-tree equivalente sin medir. |
| `notifications_metadata_gin_idx (metadata)` | Filtros JSONB por metadata | Aumenta espacio y costo de cada escritura; conservar solo si hay consultas que lo usen. |
| `outbox_events_pending_v2_idx (created_at, id) WHERE published_at IS NULL` | Encontrar eventos pendientes en orden determinista | El índice parcial excluye eventos publicados; la consulta del forwarder debe coincidir con el predicado. |
| `processed_events(event_id)` PK | Idempotencia por ID de evento | Crece mientras se conserve el historial; el índice por `processed_at` apoya una política de retención. |

`infra/postgres/init.sql` crea el esquema para bases nuevas. `make db-migrate` aplica la migración repetible a volúmenes existentes, crea índices concurrentemente y protege el outbox frente a borrar accidentalmente una notificación con evento pendiente.

## Qué cambia con el crecimiento

Cada fila agrega espacio a la tabla y a sus índices. Más índices aceleran lecturas específicas, pero también aumentan I/O y tiempo de escritura, memoria de caché, trabajo de `VACUUM` y espacio requerido para mantenimiento. El GIN de metadata merece especial atención si no se filtra por metadata en el producto.

`outbox_events` y `processed_events` necesitan retención explícita: eliminar del outbox solo eventos publicados y antiguos; conservar `processed_events` al menos durante la ventana máxima de reentrega del broker para no romper idempotencia. La retención de notificaciones depende del producto y sus requisitos de datos. No se deben borrar filas pendientes para recuperar espacio.

El Redis local tiene límite de 128 MiB y `noeviction`: al llenarse, las escrituras de caché fallan en lugar de expulsar claves arbitrarias. El repositorio debe registrar el fallo y seguir respondiendo desde PostgreSQL. Si el mismo Redis también lleva streams de mensajes en el Bloque 3, `noeviction` evita que una política LRU borre eventos; al límite de memoria el publisher recibirá errores y necesitará backpressure/alertas.

Antes de particionar, medir volumen, tasa de escritura, duración de consultas y retención. Particionar por tiempo puede facilitar purgas por lotes, pero requiere rediseñar claves únicas/primarias y consultas; no es gratis ni se activa automáticamente al crecer.

Consultas útiles para observar capacidad e índices:

```sql
SELECT relname, n_live_tup, n_dead_tup, last_autovacuum
FROM pg_stat_user_tables
ORDER BY n_live_tup DESC;

SELECT relname, pg_size_pretty(pg_total_relation_size(relid)) AS total_size
FROM pg_catalog.pg_statio_user_tables
ORDER BY pg_total_relation_size(relid) DESC;

SELECT indexrelname, idx_scan, idx_tup_read, idx_tup_fetch
FROM pg_stat_user_indexes
ORDER BY idx_scan ASC;
```

Para validar un índice con datos representativos, usar `EXPLAIN (ANALYZE, BUFFERS)` sobre la consulta real. `ANALYZE` ejecuta la consulta; no usarlo a ciegas en producción.

## Implementación y responsabilidades

- [`internal/storage/postgres_repository.go`](../services/api-gateway/internal/storage/postgres_repository.go): `CreateWithOutbox` inserta notification + outbox en una transacción y `GetByID` implementa cache-aside con fallback a PostgreSQL.
- El handler depende de la interfaz `notification.Repository`; el adaptador PostgreSQL la implementa.
- `internal/notification/redis_cache.go` serializa JSON, aplica TTL y comprueba que el ID cacheado coincida con su clave.

## Validación local del bloque

1. Con PostgreSQL y Redis arriba, aplica el esquema/migración con `make db-migrate`.
2. Corre `cd services/api-gateway && go test ./... && go vet ./...`.
3. Arranca el API Gateway con `make api`, crea una notificación con Postman y consulta el ID guardado.
4. Con una notificación existente, ejecuta `docker compose -f infra/docker-compose.yml stop redis`; el GET debe seguir respondiendo `200` desde PostgreSQL y el log debe emitir un warning. Luego restaura Redis con `docker compose -f infra/docker-compose.yml start redis`.

Las pruebas Go y `go vet` pasaron. No se ejecutó `make db-migrate` ni el experimento de Redis: modifican tu base y el estado de tus servicios, que tú controlas.
