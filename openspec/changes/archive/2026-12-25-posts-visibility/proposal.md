# Proposal

## Why

CarlosApp aún no tiene código ni especificaciones, y el README v1 exige un blog familiar privado: cada post debe ser `family` (visible para miembros autenticados) o `private` (diario personal, visible solo para su `author_id`). Hay que fijar esas reglas ahora para que el feed, el detalle y la edición no filtren recuerdos ajenos ni diario personal.

## What Changes

- Introducir la visibilidad de posts con dos valores: `family` y `private`.
- Exigir sesión autenticada para listar, leer, crear, editar o borrar posts.
- Aplicar la regla de lectura `visibility = 'family' OR (visibility = 'private' AND author_id = currentUserID)` en el feed y en el detalle.
- Permitir que solo el autor cree posts, cambie su visibilidad y edite o borre sus propios posts.
- Pedir confirmación al autor en una página intermedia antes de borrar un post. Si cancela, el post no se borra.
- Ocultar la existencia de un post `private` ajeno con la misma respuesta de no encontrado que un post inexistente.
- Renderizar el Markdown del post sanitizado contra XSS.
- Dejar fuera de este cambio: etiquetas y filtrado, enlace a Jitsi, subida de imágenes, cabeceras destacadas y gestión avanzada de usuarios.

Supuestos registrados (el repositorio es greenfield):

- La visibilidad por defecto al crear un post es `family`.
- Un usuario `admin` no ve posts `private` de otros autores; aplica la misma regla que un miembro `family`.
- El autor puede cambiar `family` ↔ `private` al editar.
- El feed del autor incluye sus propios posts `private`; el de otros miembros no.

## Capabilities

### New Capabilities

- `posts-visibility`: Visibilidad `family` / `private` de posts de texto, con autenticación obligatoria, reglas de lectura por `author_id` y renderizado Markdown sanitizado.

### Modified Capabilities

- Ninguna. No hay specs existentes en `openspec/specs/`.

## Impact

- Código nuevo según la estructura del README: `domain/` (`Post`, `Visibility`), `services/` (reglas de visibilidad), `infrastructure/db` (SQLite + sqlc), `infrastructure/auth` (sesión mínima), `infrastructure/markdown`, `infrastructure/http` y plantillas HTML en español.
- Persistencia: tablas de usuarios y posts con columna `visibility` y `author_id`.
- Superficie HTTP: login, feed, detalle, alta, edición, página de confirmación de borrado y borrado de posts.
- Dependencias previstas: Go, `modernc.org/sqlite`, sqlc, `goldmark`, `bluemonday`.
- Sin APIs públicas ni indexación externa; el acceso sigue siendo solo para la familia autenticada.
