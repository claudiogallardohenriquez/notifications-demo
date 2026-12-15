# notifications-demo en Postman

Una colección con el estado del API, la obtención del JWT y las solicitudes para crear y consultar notificaciones.

## Preparación

1. Inicia PostgreSQL, Redis y Keycloak con Compose y ejecuta `make db-migrate`.
2. Inicia el API con `make api`.
3. Importa `notifications-demo.postman_collection.json` en Postman. Si ya tienes la colección, reemplázala al importar cuando Postman ofrezca esa opción. Conserva tu entorno local y selecciónalo.
4. Comprueba `api_gateway_url`, `keycloak_host`, `realm`, `client_id`, `username` y `password` en el entorno.
5. Ejecuta las solicitudes en orden. Keycloak guarda `access_token` y la creación guarda `notification_id` en el entorno seleccionado.

Usa Postman Desktop o Postman Web con Desktop Agent para acceder a `localhost`.
