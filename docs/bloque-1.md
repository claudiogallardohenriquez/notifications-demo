# Bloque 1 — API Gateway

## Diagrama del recorrido HTTP

```mermaid
flowchart LR
    C[Cliente / Postman] --> H[Chi: API Gateway :8080]
    H --> T[Trace ID: propaga X-Trace-ID o genera uno]
    T --> L[Logger JSON slog]
    L --> R{Ruta}
    R -->|GET /healthz| Z[200 OK: health check]
    R -->|POST/GET /api/v1/notifications| A[KeycloakAuthMiddleware]
    A -->|Token inválido o ausente| X[401 Unauthorized]
    A -->|JWT válido| V[Validador OpenAPI]
    V --> S[oapi-codegen Strict Handler]
    S --> B[Handler de negocio]
    B -->|POST: respuesta temporal| P[201 con Notification en memoria]
    B -->|GET: placeholder| N[404 hasta Bloque 2]

    OS[SIGINT / SIGTERM] --> G[signal.NotifyContext + errgroup]
    G --> SH[http.Server.Shutdown: hasta 10 s]
```

## Qué representa

- **Chi** selecciona la ruta usando los paths que genera `oapi-codegen` desde `contracts/openapi/notifications.yaml`.
- **Trace ID y slog** cubren tanto `/healthz` como las rutas de negocio. El identificador queda en `X-Trace-ID` y en el log JSON de la petición.
- **Autenticación** corre solo para la API de notificaciones y antes de la validación del contrato. gocloak valida la firma con el JWKS cacheado y el middleware comprueba las claims del access token.
- **Validador OpenAPI** revisa formato JSON, campos requeridos, enum de canal y UUID. El Strict Handler convierte el body validado a los tipos Go generados.
- **Handler** construye una respuesta `201` temporal para POST. No guarda datos ni publica eventos; persistencia/outbox y lectura se implementan en el Bloque 2.
- **Graceful shutdown** deja de aceptar solicitudes nuevas y espera hasta 10 segundos por las activas al recibir SIGINT/SIGTERM.

## Estado de ejecución

`GET /healthz` fue comprobado con `200 OK`. El POST construye una respuesta temporal `201`; la autenticación JWT/JWKS ya está implementada en middleware, y la persistencia real aún corresponde al Bloque 2.
