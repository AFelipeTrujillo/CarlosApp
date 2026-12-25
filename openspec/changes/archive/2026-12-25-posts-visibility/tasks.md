# Tasks

## 1. Andamiaje del módulo y dominio

- [x] 1.1 Crear el módulo Go y los directorios `domain/`, `services/` e `infrastructure/` del README, y verificar que `go.mod` existe y `go test ./...` se ejecuta (aunque aún no haya tests)
- [x] 1.2 Definir en `domain/` los tipos `Post`, `Visibility` (`family` | `private`) y las reglas puras de visibilidad válida y valor por defecto `family`, y verificar con tests de dominio que un valor distinto se rechaza y que el vacío se interpreta como `family`
- [x] 1.3 Declarar en `domain/ports.go` los puertos mínimos `PostRepo`, `UserRepo`, `SessionStore` y `MarkdownRenderer` sin dependencias de SQLite ni HTTP, y verificar que `domain` compila sin importar `infrastructure`

## 2. Persistencia SQLite

- [x] 2.1 Añadir apertura de SQLite con `modernc.org/sqlite`, WAL y `busy_timeout`, y verificar con un test que una base temporal abre y acepta `PRAGMA journal_mode`
- [x] 2.2 Escribir `schema.sql` con `users` y `posts` (`author_id`, `visibility` con `CHECK` `family`|`private` y default `family`) y verificar que aplicar el esquema crea las tablas y rechaza una visibilidad inválida
- [x] 2.3 Escribir queries sqlc de alta, listado visible, detalle, actualización y borrado con el predicado `visibility = 'family' OR (visibility = 'private' AND author_id = ?)`, generar el código y verificar que `sqlc generate` termina sin error
- [x] 2.4 Implementar `post_repo.go` y tests de repositorio con dos autores: el listado y el detalle de un usuario no devuelven posts `private` ajenos, y sí devuelven posts `family` y los `private` propios

## 3. Sesión mínima

- [x] 3.1 Implementar hash de contraseña y cookies de sesión `HttpOnly` / `SameSite=Lax`, y verificar con tests que una contraseña correcta autentica y una cookie manipulada se rechaza
- [x] 3.2 Añadir seed o comando de arranque para al menos dos usuarios (uno `family` y uno `admin`) sin secretos en el repositorio, y verificar que tras el seed existen ambos usuarios en SQLite
- [x] 3.3 Documentar en el README cómo crear el seed y cambiar la contraseña inicial, y verificar que los pasos descritos coinciden con el comando o variables reales

## 4. Servicio de posts y visibilidad

- [x] 4.1 Implementar creación de posts asignando `author_id` desde la sesión y visibilidad por defecto `family`, y verificar con tests de servicio (fakes en memoria) que un `author_id` enviado por el cliente se ignora
- [x] 4.2 Implementar listado y detalle con la regla `family` o `private` del autor, devolviendo el mismo error de no encontrado para un post inexistente y un `private` ajeno, y verificar tests para autor, otro miembro y `admin` no autor
- [x] 4.3 Implementar edición, cambio `family` ↔ `private` y borrado solo si `author_id` es el usuario actual, y verificar tests de éxito del autor y de rechazo o no encontrado para otro miembro

## 5. Markdown sanitizado

- [x] 5.1 Implementar el renderer con goldmark y bluemonday, y verificar con un test que Markdown inocuo produce HTML formateado
- [x] 5.2 Cubrir sanitización XSS con un test que pase un `script` o un manejador de eventos y compruebe que el HTML de salida no conserva ese marcado

## 6. HTTP y plantillas

- [x] 6.1 Añadir middleware de autenticación y rutas de login, feed, detalle, alta, edición y borrado, y verificar con tests HTTP que un visitante sin sesión no recibe títulos ni cuerpos de posts
- [x] 6.2 Crear plantillas embebidas en español para login, feed, detalle y editor (selector `family` / `private`), y verificar que un usuario autenticado puede crear un post y verlo en el feed
- [x] 6.3 Cubrir con tests HTTP los escenarios de feed y detalle: otro miembro ve posts `family`, no ve `private` ajenos, y un detalle `private` ajeno responde igual que un post inexistente
- [x] 6.4 Cubrir con tests HTTP que solo el autor cambia visibilidad o borra, y que el HTML del detalle no incluye el payload XSS del cuerpo

## 7. Comprobación de integración

- [x] 7.1 Ejecutar `go test ./...` y verificar que todos los tests de dominio, servicio, repositorio, markdown y HTTP pasan
- [x] 7.2 Arrancar la app con dos usuarios seed, crear un post `family` y uno `private`, y verificar en el navegador o con peticiones HTTP que el segundo usuario ve solo el `family` y que el autor ve ambos

## 8. Confirmación al borrar

- [x] 8.1 Añadir en el detalle un enlace a una página de confirmación en español (`GET /posts/{slug}/delete`) con confirmar y cancelar, y verificar que cancelar no borra el post y que confirmar envía el `POST` de borrado
- [x] 8.2 Cubrir con tests HTTP que solo el autor abre la confirmación y borra, que un `private` ajeno responde como inexistente, y verificar en el navegador los escenarios de confirmar y cancelar