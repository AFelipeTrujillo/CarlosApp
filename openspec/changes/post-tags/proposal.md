# Proposal

## Why

CarlosApp ya protege posts `family` y `private`, pero no permite agrupar recuerdos. El README de v1 promete tags y filtrado, y ese trabajo quedó fuera del cambio de visibilidad. Sin tags, un viaje a Berlín no se puede reencontrar salvo recorriendo el feed.

## What Changes

- Permitir que el autor asigne tags a un post mediante un campo de texto separado por comas, tanto al crear como al editar.
- Normalizar cada tag a kebab-case en minúsculas, sin espacios: `Fin de Semana` queda `fin-de-semana`.
- Mostrar las tags como hashtags (`#berlin`) en el feed y en el detalle. Cada hashtag es un enlace a su propia página.
- Añadir la página autenticada `GET /tags/{name}`, que lista solo los posts visibles para el usuario actual que tengan esa tag.
- Aplicar en esa página la misma regla de lectura que el feed: `visibility = 'family' OR (visibility = 'private' AND author_id = currentUserID)`.
- Si la tag no existe, está huérfana o solo aparece en posts `private` ajenos, responder con la misma página de no encontrado que un post oculto, sin revelar que la tag existe.
- Persistir las tags en tablas separadas `tags` y `post_tags`, para poder indexar el nombre y el vínculo post-tag.
- Al borrar o editar un post, quitar solo los vínculos de ese post. El catálogo de tags no se recorta en caliente; las tags huérfanas pueden limpiarse más adelante con un script de mantenimiento.
- Dejar fuera de este cambio: índice global `/tags`, búsqueda de texto libre, script de limpieza de tags huérfanas, enlace a Jitsi, imágenes y gestión avanzada de usuarios.

Supuestos registrados:

- Las tags son opcionales. Un post sin tags sigue siendo válido y se comporta como hoy.
- El campo de comas es solo la entrada. El `#` es presentación; `#Berlin` y `Berlin` acaban en la misma tag `berlin`.
- Piezas vacías tras normalizar (`,,,` o `###`) se ignoran. Tags duplicadas en el mismo post se guardan una sola vez.
- Se conservan letras Unicode (incluidos acentos) y dígitos; espacios y `_` se convierten en `-`.
- Los posts ya existentes quedan sin tags hasta que el autor los edite.
- No hay límite de producto distinto al de un blog familiar pequeño; el diseño no introduce paginación.

## Capabilities

### New Capabilities

- `post-tags`: Tags de posts en kebab-case, persistidas en catálogo propio, mostradas como hashtags y consultables en `/tags/{name}` respetando la visibilidad `family` / `private`.

### Modified Capabilities

- Ninguna. `posts-visibility` sigue definiendo autenticación, lectura y autoría de posts. Este cambio añade una superficie nueva que reutiliza esa regla; no cambia los requisitos ya publicados.

## Impact

- `domain/`: normalización de tags y modelo `Tag` asociado al post.
- `services/`: alta, edición y listado por tag, con la misma regla de visibilidad.
- `infrastructure/db`: tablas `tags` y `post_tags`, consultas sqlc e índices.
- `infrastructure/http`: campo de tags en el editor, hashtags en feed y detalle, ruta `GET /tags/{name}` y reutilización de la página de no encontrado.
- Plantillas HTML en español. Sin dependencias nuevas. Sin API JSON ni indexación pública.
