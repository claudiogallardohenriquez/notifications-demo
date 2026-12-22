# notifications-demo en Postman

Una colección con el estado del API, la obtención del JWT y las solicitudes para crear y consultar notificaciones.

## Preparación

1. Inicia PostgreSQL, Redis y Keycloak con Compose y ejecuta `make db-migrate`.
2. Inicia el API con `make api`.
3. Importa `notifications-demo.postman_collection.json` en Postman. Si ya tienes la colección, reemplázala al importar cuando Postman ofrezca esa opción. Conserva tu entorno local y selecciónalo.
4. Comprueba `api_gateway_url`, `keycloak_host`, `realm`, `client_id`, `username` y `password` en el entorno.
5. Ejecuta las solicitudes en orden. La solicitud de Keycloak guarda `access_token` y su identificador `sub` como `user_id`. La creación usa ese usuario y guarda `notification_id` en el entorno seleccionado.

Usa Postman Desktop o Postman Web con Desktop Agent para acceder a `localhost`.

El gateway permite crear y consultar notificaciones del usuario autenticado. Una creación para otro usuario devuelve 403 y una consulta de una notificación ajena devuelve 404.
