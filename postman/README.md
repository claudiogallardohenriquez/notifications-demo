# notifications-demo en Postman

La colección prueba Keycloak, Firestore Emulator y el API Gateway del Bloque 1. La creación de notificaciones devuelve una respuesta en memoria; aún no persiste en PostgreSQL.

## Preparación

1. Desde la raíz del proyecto, levanta los servicios: `docker compose -f infra/docker-compose.yml up -d`.
2. En Postman Desktop, importa `notifications-demo.postman_collection.json` y `local.postman_environment.example.json`. Si ya tienes un entorno local, conserva `local.postman_environment.json`; ese archivo está excluido del control de versiones.
3. En el selector de entorno, selecciona **notifications-demo - Local**; ajusta sus variables si cambiaste los puertos locales.
4. Ejecuta las solicitudes de la colección en orden, o usa **Run** para correr toda la colección.

La solicitud de token obtiene un JWT y lo guarda en `access_token`. Las solicitudes siguientes ejercitan Firestore y el API Gateway; el POST guarda el `notification_id` de respuesta. Cada solicitud incluye comprobaciones en **Test Results**.

Las credenciales `demo/demo-password` son de desarrollo local, definidas en el realm importado. No las uses fuera de este entorno.

Usa Postman Desktop o Postman Web con Desktop Agent, porque las solicitudes apuntan a `localhost`.
