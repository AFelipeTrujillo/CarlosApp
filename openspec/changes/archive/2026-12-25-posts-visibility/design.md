# Design

## Context

El repositorio solo contiene el README y OpenSpec: no hay módulo Go, esquema ni handlers. Ver `proposal.md` para la motivación y `specs/posts-visibility/spec.md` para el contrato de comportamiento.

Este cambio introduce la primera rebanada ejecutable de CarlosApp: sesión mínima, persistencia de posts y las reglas `family` / `private`. El destino es una Raspberry Pi 3B con 1 GB de RAM, así que el diseño prioriza un binario único, SQLite y plantillas embebidas.

## Goals / Non-Goals

**Goals:**

- Encajar la visibilidad en la arquitectura hexagonal del README: reglas en `services/`, SQL en `infrastructure/db`, HTTP y plantillas en `infrastructure/http`.
- Hacer cumplir la lectura tanto en consultas de listado como en detalle, edición y borrado.
- Pedir confirmación en una página intermedia antes de borrar un post.
- Dejar un arranque mínimo (login + seed de al menos dos usuarios) para poder verificar los escenarios de permisos.

**Non-Goals:**

- Etiquetas, Jitsi, imágenes, cabeceras destacadas y un panel de administración de usuarios.
- Un rol `admin` con privilegio de lectura sobre posts `private` ajenos.
- Indexación pública o una API JSON.

## Decisions

### 1. Filtrar visibilidad en SQL y volver a comprobarla en el servicio

Las consultas de feed y de detalle usarán `visibility = 'family' OR (visibility = 'private' AND author_id = ?)`. El servicio repetirá la misma regla antes de devolver o mutar un post.

- Por qué: evita cargar diarios ajenos en memoria y cubre un handler que olvide el filtro.
- Alternativa descartada: filtrar solo en Go tras un `SELECT` sin predicado. Es más simple, pero un olvido en un listado filtra títulos `private`.

### 2. Misma respuesta de no encontrado para post inexistente y `private` ajeno

Detalle, edición y borrado de un post que el usuario no puede ver devolverán el mismo resultado que un id desconocido.

- Por qué: un 403 confirmaría que el diario existe.
- Alternativa descartada: 403 para autenticados. Es más explícito para el autor, pero filtra existencia.

### 3. Autorización de escritura solo por `author_id`

Crear asigna `author_id` desde la sesión, nunca desde el formulario. Editar, cambiar visibilidad y borrar exigen `post.author_id == currentUserID`. El rol `admin` no abre una vía distinta.

- Por qué: el README define `private` como visible solo para el autor; un bypass de admin contradice esa regla.
- Alternativa descartada: admin puede leer o moderar cualquier post. Útil para moderación, fuera del alcance v1 de este cambio.

### 4. Sesión mínima con cookie `HttpOnly` y `SameSite=Lax`

Hace falta login para atribuir `currentUserID`. El middleware rechazará rutas de posts sin sesión válida. El alta de usuarios se limita a un seed inicial o a un comando de arranque; no hay registro público.

- Por qué: sin identidad no hay `author_id` ni diario personal.
- Alternativa descartada: posponer auth y usar un usuario fijo. Impide verificar los escenarios `family` / `private`.

### 5. Esquema SQLite con `visibility` restringida

Tabla `posts` con `author_id`, `title`, `body_markdown`, `visibility` (`CHECK` a `family` | `private`, default `family`), `slug` y marcas de tiempo. SQLite con `modernc.org/sqlite`, WAL y `busy_timeout`. Consultas explícitas vía sqlc.

- Por qué: el README ya fija este stack y el `CHECK` impide valores fuera de dominio aunque falle la validación HTTP.
- Alternativa descartada: visibilidad como entero o flags. Menos legible en SQL y en las specs.

### 6. Markdown con goldmark y sanitizado bluemonday

El cuerpo se guarda como Markdown. Al leer un post autorizado se renderiza y se sanitiza antes de inyectarlo en la plantilla. Las plantillas HTML usan textos en español.

- Por qué: las specs exigen XSS y el README ya elige esas bibliotecas.
- Alternativa descartada: renderizar Markdown sin sanitizar y confiar en `html/template`. El HTML de goldmark es de confianza solo después de bluemonday.

### 7. Confirmar el borrado en una página intermedia

Desde el detalle, **Borrar** abre una página de confirmación en español (`GET /posts/{slug}/delete`) con dos acciones: confirmar envía el `POST /posts/{slug}/delete` ya existente; cancelar vuelve al detalle sin mutar el post. Esa página exige sesión y las mismas reglas de visibilidad y `author_id` que el borrado. No depende de JavaScript.

- Por qué: un clic accidental no debe borrar un recuerdo familiar, y la Pi debe poder usar la UI aunque el navegador no ejecute scripts.
- Alternativa descartada: `confirm()` del navegador. Es más corto, pero el usuario pidió una confirmación explícita y una página funciona sin JavaScript. El servidor sigue siendo la autoridad: un POST directo autorizado todavía borra; la página es una salvaguarda de interfaz, no un permiso nuevo.

## Risks / Trade-offs

- [Un listado o un slug adivinable filtra un post `private`] → Aplicar el predicado SQL en feed, detalle y mutaciones; no registrar títulos `private` ajenos en logs de aplicación.
- [El seed o el primer usuario queda con credenciales débiles] → Documentar el cambio de contraseña y no incluir secretos en el repositorio.
- [La Pi 3B se queda sin RAM al renderizar Markdown] → Mantener v1 solo texto, sanitizar en el proceso de lectura y no añadir un pipeline de imágenes.
- [sqlc y el esquema aún no existen] → Este cambio crea el módulo, el esquema y las queries mínimas; no espera un andamiaje previo.

## Migration Plan

1. Crear el módulo, el esquema inicial y el seed de usuarios en una base nueva `blog.db`.
2. Arrancar el binario; no hay datos previos que migrar.
3. Rollback: detener el servicio y borrar el binario y `blog.db` de ese despliegue. No hay versión anterior de la aplicación.

## Open Questions

Ninguna que cambie las specs o el desglose de tareas. El mecanismo exacto de seed (variables de entorno frente a un comando) puede decidirse al implementar sin alterar el comportamiento observable.
