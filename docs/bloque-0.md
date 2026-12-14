# Bloque 0 — arquitectura, demo y revisión senior

## Diagrama de lo que existe hoy

```mermaid
flowchart LR
  subgraph LOCAL[Infraestructura local — Docker Compose]
    PG[(PostgreSQL 17<br/>notifications + outbox_events + processed_events)]
    REDIS[(Redis 7)]
    KC[Keycloak<br/>notifications-realm]
    FS[Firestore Emulator<br/>REST/gRPC :8085]
    PS[Pub/Sub Emulator<br/>gRPC :8086]
  end

  subgraph CONTRACTS[Contratos y generación — tiempo de build]
    OAS[notifications.yaml<br/>Contrato HTTP]
    OGEN[oapi-codegen]
    CHI[Go types + Chi strict-server<br/>notifications.gen.go]
    PROTO[preferences.proto<br/>Contrato gRPC]
    PGEN[protoc + plugins Go]
    GSTUB[preferences.pb.go<br/>preferences_grpc.pb.go]
    OAS --> OGEN --> CHI
    PROTO --> PGEN --> GSTUB
  end

  PM[Postman Desktop]
  PM -->|1. password grant<br/>POST token| KC
  PM -->|2. POST / GET / DELETE<br/>documento smoke| FS

  GW[API Gateway Go<br/>Aún no implementado]
  PREF[Preferences gRPC<br/>Aún no implementado]
  WORKER[Dispatch Worker<br/>Aún no implementado]

  CHI -. base generada para .-> GW
  GSTUB -. stubs para .-> PREF
  GW -. futuro: REST y cuota .-> PREF
  GW -. futuro: outbox .-> PG
  GW -. futuro: cache .-> REDIS
  WORKER -. futuro: consumo de eventos .-> PS
  WORKER -. futuro: auditoría .-> FS

  classDef active fill:#e7f7ed,stroke:#27834a,color:#102a18;
  classDef generated fill:#e8f1ff,stroke:#3973c6,color:#10233d;
  classDef later fill:#fff4dc,stroke:#bc8422,color:#35270b;
  class PG,REDIS,KC,FS,PS,PM active;
  class OAS,OGEN,CHI,PROTO,PGEN,GSTUB generated;
  class GW,PREF,WORKER later;
```

**Cómo leerlo:** las flechas continuas de Postman representan solicitudes que se probaron. Los contratos generan código, pero generar tipos y handlers no inicia por sí solo un servidor. Las flechas punteadas describen integraciones de bloques futuros; todavía no hay código de negocio conectándolas.

## Pruebas que ya se ejecutaron

| Componente | Prueba | Resultado |
|---|---|---|
| Compose | `docker compose -f infra/docker-compose.yml config --quiet` | Configuración válida; cinco contenedores en ejecución |
| PostgreSQL | Consultar `information_schema` e índices | Tres tablas y el índice GIN de `metadata` presentes |
| Redis | `redis-cli ping` | `PONG` |
| Keycloak | `scripts/get-token.sh` | JWT obtenido; el valor no se imprime |
| Firestore | Crear, leer y borrar un documento REST | Las tres operaciones respondieron correctamente |
| Pub/Sub | Logs de arranque y conexión TCP a `:8086` | Emulador iniciado y puerto abierto; aún falta probar publish/subscribe |
| OpenAPI | `make openapi`; además, YAML malformado como experimento | Generación correcta con contrato restaurado; el YAML inválido falla al parsear |
| Protobuf | `make proto` | Generó los stubs del servicio de preferencias |

La colección Postman está en `postman/`. Prueba Keycloak y el CRUD de Firestore; no llama al Gateway porque aún no existe.

## Preguntas de revisión senior

1. **Contrato versus runtime:** `oapi-codegen` genera código, pero no garantiza que cada petición entrante cumpla el contrato. ¿Qué validador pondrías en CI y qué middleware usarías en el Gateway? ¿Qué prueba demuestra que `metadata` realmente es obligatorio en una petición?
2. **Outbox y entrega:** hoy existen las tablas `notifications` y `outbox_events`, pero aún no el Gateway ni el forwarder. Cuando se implementen, ¿qué fallo ocurre si se publica el evento y luego falla el `UPDATE published_at`? ¿Cómo evitarías perder el evento y qué duplicados debe tolerar el consumidor?
3. **Portabilidad del broker:** el stack incluye emulador Pub/Sub y Redis, pero todavía no hay un round-trip de mensajes. ¿Qué contrato común definirías para probar la Factory `redis|pubsub` y cómo probarías `Ack`, retry y DLQ sin acoplar la lógica de negocio a un broker?

## Límites actuales

- No existe todavía `POST /api/v1/notifications` ejecutable. El archivo generado establece las interfaces y tipos para el Gateway futuro.
- La colección Postman no prueba JWT contra middleware Go: solo comprueba que Keycloak emite el token.
- El emulador Pub/Sub abre el puerto y arranca; el round-trip publish/subscribe queda pendiente del Bloque 3.
- El experimento de YAML inválido prueba el parser. Las reglas semánticas del contrato y la validación HTTP en runtime requieren validadores separados.
- La importación del realm usa credenciales y grant de desarrollo local; no se deben reutilizar fuera del entorno local.
