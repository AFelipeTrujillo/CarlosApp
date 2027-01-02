# Design

## Context

CarlosApp ya lista, lee, crea, edita y borra posts con visibilidad `family` / `private`. El feed y el detalle no muestran tags. El esquema solo tiene `users` y `posts`. `ApplySchema` ejecuta `CREATE TABLE IF NOT EXISTS`, las foreign keys están activas y el borrado actual es un `DELETE` del post. Ver `proposal.md` para la motivación y `specs/post-tags/spec.md` para el contrato.

El destino sigue siendo una Raspberry Pi 3B: un binario, SQLite y plantillas embebidas, sin JavaScript obligatorio.

## Goals / Non-Goals

**Goals:**

- Encajar las tags en la arquitectura hexagonal: normalización en `domain/`, reglas y visibilidad en `services/`, SQL en `infrastructure/db`, HTTP y plantillas en `infrastructure/http`.
- Hacer consultable cada tag por índice, sin `LIKE` sobre una columna de texto.
- Reutilizar el predicado de lectura y la página de no encontrado ya existentes.
- Poder aplicar el esquema nuevo sobre un `blog.db` que ya tiene posts, sin migrador aparte.

**Non-Goals:**

- Índice global `GET /tags`, búsqueda de texto libre y paginación.
- Recortar tags huérfanas en el borrado o en un comando de mantenimiento de este cambio.
- Parsear hashtags desde el Markdown del cuerpo.
- Cambiar las reglas de `posts-visibility`.

## Decisions

### 1. El campo de comas es solo la entrada; el catálogo vive en `tags` y `post_tags`

El editor envía `tags` como texto. El servidor parte por comas, normaliza y persiste:

- `tags(id, name)` con `name` único
- `post_tags(post_id, tag_id)` con clave primaria conjunta
- índice `post_tags(tag_id)` para listar posts de una tag

El `Post` de dominio lleva `Tags []string` con nombres ya normalizados, en el orden estable que elija la implementación (por ejemplo alfabético o el de inserción). La UI antepone `#` al mostrarlos.

- Por qué: el usuario pidió tags indexables. `UNIQUE` en `tags.name` y el índice por `tag_id` bastan en SQLite.
- Alternativa descartada: columna `posts.tags` con `viajes,berlin`. Más simple de escribir, pero la búsqueda acaba en `LIKE` y confunde `berlin` con `berlin-norte`.
- Alternativa descartada: `post_tags(post_id, name)` sin catálogo. Se puede indexar, pero el nombre se repite y reutilizar una tag cuesta más.

### 2. Normalizar en dominio a kebab-case, reutilizando la idea de `Slugify`

Una función pura parte el campo, recorta, quita un `#` inicial, pasa a minúsculas, cambia espacios y `_` por `-`, conserva letras Unicode y dígitos, colapsa `--` y descarta vacíos y duplicados. `Fin de Semana` queda `fin-de-semana`. El slug de posts ya hace minúsculas y guiones; las tags siguen el mismo estilo para que `/tags/fin-de-semana` sea la URL canónica.

- Por qué: kebab-case cierra “sin espacios y todo en minúscula” y sirve para hashtag y URL.
- Alternativa descartada: lower camel (`finDeSemana`). Se leyó bien, pero contradice “todo en minúscula” y es peor en URLs.

### 3. Filtrar la página de tag en SQL y volver a comprobar visibilidad en el servicio

`GET /tags/{name}` normaliza `{name}`, busca `tags.name` y lista posts con el mismo predicado del feed: `visibility = 'family' OR (visibility = 'private' AND author_id = ?)`. El servicio vuelve a aplicar `CanRead`. Si la lista visible queda vacía, el handler reutiliza `notFound`, igual que un post inexistente o un `private` ajeno.

- Por qué: una página vacía distinta del 404 revelaría que la tag existe en un diario ajeno.
- Alternativa descartada: filtrar el feed con `/?tag=berlin`. El usuario pidió página propia `/tags/{name}`.
- Alternativa descartada: mostrar “No hay posts con #salud”. Es más clara si la tag no existe, pero filtra existencia cuando solo hay posts `private` ajenos.

### 4. Sustituir los vínculos del post al guardar; no recortar el catálogo

Crear o editar un post, dentro de una transacción: persistir el post, asegurar cada tag por `name` (insertar si no existe), borrar `post_tags` de ese `post_id` y volver a insertar los vínculos vigentes. Borrar un post elimina el post y, con `ON DELETE CASCADE` en `post_tags.post_id` o con un `DELETE FROM post_tags WHERE post_id = ?` previo, los vínculos. No se cuenta cuántos posts siguen usando la tag ni se borra la fila de `tags`.

- Por qué: el usuario no quiere esa validación. Una tag huérfana no se muestra, porque la página exige al menos un post visible. Si se reutiliza el nombre, el `UNIQUE` recupera la misma fila.
- Alternativa descartada: borrar la tag cuando queda con un solo post. Obliga a contar y complica el borrado.
- Alternativa descartada: script de limpieza en este cambio. Útil más adelante; no cambia el comportamiento observable.

### 5. Cargar tags junto a feed, detalle y página de tag

El listado visible y el detalle deben devolver las tags de cada post. En un blog familiar basta una segunda consulta por lote de ids o un join que el repositorio agrupe. El feed y el detalle pintan los hashtags; la página de tag reutiliza las tarjetas del feed y un título del tipo `Posts con #berlin`. Las plantillas siguen en español y `html/template` escapa el nombre.

- Por qué: el hashtag tiene que verse y enlazar desde los mismos sitios donde hoy se lee el post.
- Alternativa descartada: mostrar tags solo en el detalle. El feed quedaría sin la pista visual que el usuario pidió.

### 6. Esquema aditivo con `IF NOT EXISTS`

Añadir `tags` y `post_tags` al `schema.sql` embebido. Al arrancar, `ApplySchema` crea las tablas nuevas en bases ya existentes. Los posts actuales quedan sin filas en `post_tags`. Tras cambiar `schema.sql` y `queries.sql`, regenerar sqlc.

- Por qué: no hay migrador; el arranque ya reaplica el esquema.
- Alternativa descartada: exigir borrar `blog.db`. Perdería recuerdos familiares.

## Risks / Trade-offs

- [La página de tag filtra un post `private` ajeno] → Aplicar el predicado SQL y `CanRead`; si no queda ningún post visible, responder no encontrado.
- [Una URL `/tags/Berlin` o con caracteres no normalizados] → Normalizar antes de buscar; el enlace canónico usa el nombre kebab-case.
- [Borrar un post deja `post_tags` huérfanos o falla por foreign key] → Borrar vínculos del `post_id` o declarar `ON DELETE CASCADE`; no tocar `tags`.
- [N+1 al cargar tags del feed] → Cargar tags por lote de ids de los posts ya filtrados por visibilidad.
- [El catálogo crece con nombres huérfanos] → Aceptable en v1; un `DELETE FROM tags WHERE id NOT IN (SELECT tag_id FROM post_tags)` puede vivir en un mantenimiento futuro.

## Migration Plan

1. Desplegar el binario nuevo. Al abrir `blog.db`, `ApplySchema` crea `tags` y `post_tags` si no existen.
2. Los posts previos siguen visibles; no tienen tags hasta que el autor los edite.
3. Rollback: volver al binario anterior. Las tablas nuevas pueden quedarse; el binario viejo las ignora. No borrar `blog.db`.

## Open Questions

Ninguna que cambie las specs o el desglose de tareas. El orden de presentación de las tags en un post (inserción o alfabético) puede decidirse al implementar.
