# posts-visibility Specification

## Purpose

Define la visibilidad `family` y `private` de los posts de texto de CarlosApp para que cada miembro autenticado vea el feed familiar y solo el autor vea su diario personal.

## Requirements

### Requirement: Autenticación obligatoria para posts
El sistema SHALL exigir una sesión autenticada para listar, leer, crear, editar o borrar posts. Un visitante sin sesión MUST NOT recibir el contenido de ningún post.

#### Scenario: Visitante sin sesión intenta ver el feed
- **WHEN** un visitante sin sesión solicita el feed de posts
- **THEN** el sistema deniega el acceso al feed y no incluye títulos ni cuerpos de posts

#### Scenario: Visitante sin sesión intenta ver un post
- **WHEN** un visitante sin sesión solicita el detalle de un post existente
- **THEN** el sistema deniega el acceso y no muestra el contenido del post

### Requirement: Valores de visibilidad
Cada post SHALL tener exactamente una visibilidad: `family` o `private`. El sistema MUST rechazar cualquier otro valor. Si al crear un post no se indica visibilidad, el sistema SHALL usar `family`.

#### Scenario: Crear un post sin indicar visibilidad
- **WHEN** un miembro autenticado crea un post válido sin elegir visibilidad
- **THEN** el post queda guardado con visibilidad `family` y `author_id` igual al usuario autenticado

#### Scenario: Crear un post con visibilidad no admitida
- **WHEN** un miembro autenticado intenta crear o editar un post con una visibilidad distinta de `family` o `private`
- **THEN** el sistema rechaza la operación y no persiste el cambio

### Requirement: Lectura de posts family
El sistema SHALL permitir a cualquier miembro autenticado listar y leer un post con visibilidad `family`, con independencia de quién sea el `author_id`.

#### Scenario: Miembro lee un post family de otro autor
- **WHEN** un miembro autenticado distinto del autor solicita el detalle de un post `family`
- **THEN** el sistema muestra el título y el cuerpo renderizado de ese post

#### Scenario: Feed incluye posts family de todos los autores
- **WHEN** un miembro autenticado abre el feed
- **THEN** el feed incluye todos los posts `family` existentes

### Requirement: Lectura de posts private
El sistema SHALL permitir listar y leer un post `private` solo cuando el usuario autenticado es su `author_id`. Cualquier otro miembro autenticado, incluido un usuario con rol `admin`, MUST NOT ver el título, el cuerpo ni la existencia de ese post. La regla de lectura observable es `visibility = 'family' OR (visibility = 'private' AND author_id = currentUserID)`.

#### Scenario: Autor lee su propio post private
- **WHEN** el autor autenticado solicita el detalle de su post `private`
- **THEN** el sistema muestra el título y el cuerpo renderizado de ese post

#### Scenario: Feed del autor incluye sus posts private
- **WHEN** el autor autenticado abre el feed
- **THEN** el feed incluye sus propios posts `private` junto con los posts `family`

#### Scenario: Otro miembro no ve un post private ajeno en el feed
- **WHEN** un miembro autenticado distinto del autor abre el feed
- **THEN** el feed no incluye los posts `private` de otros autores

#### Scenario: Otro miembro no puede abrir un post private ajeno
- **WHEN** un miembro autenticado distinto del autor solicita el detalle de un post `private` ajeno
- **THEN** el sistema responde igual que ante un post inexistente y no revela que el post existe

#### Scenario: Admin no ve un post private ajeno
- **WHEN** un usuario autenticado con rol `admin` que no es el `author_id` solicita el detalle o el feed
- **THEN** el sistema aplica la misma regla que a un miembro `family` y no muestra posts `private` ajenos

### Requirement: Solo el autor modifica sus posts
El sistema SHALL permitir crear un post únicamente a un miembro autenticado, asignando `author_id` al usuario de la sesión. Solo el autor SHALL poder editar el contenido, cambiar la visibilidad entre `family` y `private`, o borrar ese post. Otro miembro autenticado MUST NOT alterar ni borrar un post ajeno, aunque el post sea `family`.

#### Scenario: Autor cambia un post de family a private
- **WHEN** el autor edita su post `family` y guarda visibilidad `private`
- **THEN** el post deja de aparecer en el feed de los demás miembros y sigue visible para el autor

#### Scenario: Autor cambia un post de private a family
- **WHEN** el autor edita su post `private` y guarda visibilidad `family`
- **THEN** el post pasa a ser visible en el feed y el detalle de cualquier miembro autenticado

#### Scenario: Otro miembro intenta editar un post family ajeno
- **WHEN** un miembro autenticado distinto del autor intenta editar o borrar un post `family` ajeno
- **THEN** el sistema rechaza la operación y el post permanece sin cambios

#### Scenario: Otro miembro intenta editar un post private ajeno
- **WHEN** un miembro autenticado distinto del autor intenta editar o borrar un post `private` ajeno
- **THEN** el sistema responde igual que ante un post inexistente y el post permanece sin cambios

### Requirement: Confirmación antes de borrar un post
El sistema SHALL mostrar al autor una página de confirmación en español antes de borrar un post. Si el autor cancela, el sistema MUST NOT borrar el post. Si el autor confirma, el sistema SHALL borrar el post solo cuando se cumplen las reglas de autoría ya definidas. La confirmación MUST NOT permitir que otro miembro borre un post ajeno.

#### Scenario: Autor confirma el borrado
- **WHEN** el autor autenticado abre la confirmación de borrado de su post y confirma la acción
- **THEN** el post se borra y deja de aparecer en el feed y el detalle

#### Scenario: Autor cancela el borrado
- **WHEN** el autor autenticado abre la confirmación de borrado de su post y cancela
- **THEN** el post permanece sin cambios y sigue visible según su visibilidad

#### Scenario: Otro miembro no abre la confirmación de un post family ajeno
- **WHEN** un miembro autenticado distinto del autor solicita la confirmación de borrado de un post `family` ajeno
- **THEN** el sistema rechaza la operación y el post permanece sin cambios

#### Scenario: Otro miembro no abre la confirmación de un post private ajeno
- **WHEN** un miembro autenticado distinto del autor solicita la confirmación de borrado de un post `private` ajeno
- **THEN** el sistema responde igual que ante un post inexistente y no revela que el post existe

### Requirement: Renderizado Markdown sanitizado
El sistema SHALL renderizar el cuerpo Markdown de un post visible a HTML y MUST eliminar marcado o scripts que permitan XSS antes de mostrarlo. El contenido sanitizado SHALL ser el único HTML del post que ve el lector.

#### Scenario: Post visible con Markdown inocuo
- **WHEN** un miembro autenticado abre un post que tiene permiso de leer y cuyo cuerpo es Markdown válido sin HTML peligroso
- **THEN** el sistema muestra el contenido formateado del post

#### Scenario: Post con intento de XSS en el Markdown
- **WHEN** un miembro autenticado abre un post visible cuyo cuerpo incluye un script o un manejador de eventos HTML
- **THEN** el sistema muestra el post sin ejecutar ese script y sin conservar el marcado peligroso en el HTML servido
