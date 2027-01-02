# Spec Delta

## Purpose

Permite etiquetar posts con tags normalizadas y consultar cada tag en su propia página, sin revelar posts `private` ajenos ni la existencia de tags que el lector no puede ver.

## ADDED Requirements

### Requirement: Autenticación obligatoria para tags
El sistema SHALL exigir una sesión autenticada para crear o editar tags de un post, para ver hashtags de posts y para abrir `GET /tags/{name}`. Un visitante sin sesión MUST NOT recibir nombres de tags, listados por tag ni el contenido de ningún post asociado.

#### Scenario: Visitante sin sesión intenta abrir una página de tag
- **WHEN** un visitante sin sesión solicita `/tags/berlin`
- **THEN** el sistema deniega el acceso y no incluye títulos, cuerpos ni el nombre de la tag

#### Scenario: Visitante sin sesión intenta crear un post con tags
- **WHEN** un visitante sin sesión envía un alta de post con tags
- **THEN** el sistema deniega la operación y no persiste el post ni las tags

### Requirement: Asignación de tags al crear y editar
El sistema SHALL permitir al autor autenticado asignar tags a su post mediante un campo de texto separado por comas, tanto al crear como al editar. Las tags SHALL ser opcionales: un post sin tags MUST seguir siendo válido. Solo el `author_id` SHALL poder cambiar las tags de un post. Otro miembro autenticado MUST NOT alterar las tags de un post ajeno.

#### Scenario: Autor crea un post con tags separadas por comas
- **WHEN** un miembro autenticado crea un post válido con el campo de tags `viajes, 2026, berlin`
- **THEN** el post queda guardado con esas tres tags y `author_id` igual al usuario autenticado

#### Scenario: Autor crea un post sin tags
- **WHEN** un miembro autenticado crea un post válido sin indicar tags
- **THEN** el post se guarda sin tags y aparece en el feed según su visibilidad

#### Scenario: Autor cambia las tags al editar
- **WHEN** el autor edita su post y guarda un campo de tags distinto
- **THEN** el post queda asociado solo a las tags resultantes de ese campo

#### Scenario: Otro miembro intenta cambiar tags de un post ajeno
- **WHEN** un miembro autenticado distinto del autor intenta editar las tags de un post `family` ajeno
- **THEN** el sistema rechaza la operación y las tags del post permanecen sin cambios

### Requirement: Normalización de tags a kebab-case
El sistema SHALL normalizar cada pieza del campo de tags a kebab-case en minúsculas, sin espacios. MUST eliminar un `#` inicial de presentación, convertir espacios y `_` en `-`, colapsar guiones repetidos y descartar piezas vacías tras normalizar. MUST conservar letras Unicode, incluidos acentos, y dígitos. Dos entradas que normalizan al mismo nombre SHALL tratarse como la misma tag. En un mismo post, una tag repetida SHALL guardarse una sola vez.

#### Scenario: Espacios se convierten en kebab-case
- **WHEN** el autor guarda la tag `Fin de Semana`
- **THEN** el sistema persiste y muestra la tag `fin-de-semana`

#### Scenario: Mayúsculas y almohadilla no crean tags distintas
- **WHEN** el autor guarda `#Berlin` en un post y `berlin` en otro
- **THEN** ambos posts quedan asociados a la misma tag `berlin`

#### Scenario: Piezas vacías y duplicados se ignoran
- **WHEN** el autor guarda el campo `viajes, , #viajes, ###`
- **THEN** el post queda asociado únicamente a la tag `viajes`

### Requirement: Presentación de tags como hashtags enlazados
El sistema SHALL mostrar las tags de un post visible como hashtags con el formato `#` seguido del nombre normalizado, en el feed y en el detalle. Cada hashtag SHALL ser un enlace a `/tags/{name}` usando ese nombre normalizado. Un post sin tags MUST NOT mostrar hashtags. El HTML de las tags MUST escaparse; el nombre visible SHALL ser solo el valor normalizado.

#### Scenario: Detalle muestra hashtags enlazados
- **WHEN** un miembro autenticado abre un post visible con tags `viajes` y `berlin`
- **THEN** el detalle muestra `#viajes` y `#berlin`, cada uno enlazado a `/tags/viajes` y `/tags/berlin`

#### Scenario: Feed muestra hashtags de un post visible
- **WHEN** un miembro autenticado abre el feed y hay un post visible con la tag `berlin`
- **THEN** la tarjeta de ese post muestra `#berlin` enlazado a `/tags/berlin`

#### Scenario: Intento de XSS en el campo de tags
- **WHEN** el autor guarda un post cuyo campo de tags incluye un `script` o un manejador de eventos HTML
- **THEN** el sistema no ejecuta ese script y el HTML servido no conserva el marcado peligroso; solo aparecen tags normalizadas o ninguna tag si la pieza queda vacía al normalizar

### Requirement: Página propia de cada tag
El sistema SHALL servir `GET /tags/{name}` a un miembro autenticado. MUST normalizar `{name}` con la misma regla kebab-case antes de buscar. La página SHALL listar únicamente los posts visibles para el usuario actual que tengan esa tag, aplicando `visibility = 'family' OR (visibility = 'private' AND author_id = currentUserID)`. Un post `private` ajeno MUST NOT aparecer en ese listado, incluido para un usuario con rol `admin` que no sea el autor.

#### Scenario: Miembro abre la página de una tag con posts family
- **WHEN** un miembro autenticado solicita `/tags/berlin` y existen posts `family` con esa tag
- **THEN** el sistema muestra una página de esa tag con esos posts family

#### Scenario: Nombre de URL se normaliza
- **WHEN** un miembro autenticado solicita `/tags/Berlin` y existe la tag `berlin` en al menos un post visible para él
- **THEN** el sistema muestra los mismos posts visibles que `/tags/berlin`

#### Scenario: Autor ve su post private en la página de tag
- **WHEN** el autor autenticado solicita `/tags/salud` y su post `private` tiene esa tag
- **THEN** el listado incluye su post `private`

#### Scenario: Otro miembro no ve un post private ajeno en la página de tag
- **WHEN** un miembro autenticado distinto del autor solicita `/tags/berlin` y el autor de un post `private` con esa tag es otra persona
- **THEN** el listado no incluye ese post `private` ni su título

#### Scenario: Admin no ve un post private ajeno en la página de tag
- **WHEN** un usuario autenticado con rol `admin` que no es el `author_id` solicita `/tags/berlin`
- **THEN** el sistema aplica la misma regla que a un miembro `family` y no muestra posts `private` ajenos

### Requirement: Tag sin posts visibles responde como no encontrado
Si, tras normalizar, no hay ningún post visible para el usuario actual con esa tag, el sistema SHALL responder con la misma página de no encontrado que un post inexistente. MUST usar esa misma respuesta cuando la tag nunca existió, cuando solo está en posts `private` ajenos y cuando quedó huérfana. MUST NOT revelar que la tag existe ni listar títulos ocultos.

#### Scenario: Tag inexistente
- **WHEN** un miembro autenticado solicita `/tags/no-existe` y ningún post visible tiene esa tag
- **THEN** el sistema responde con la página de no encontrado y no muestra un listado vacío que confirme la tag

#### Scenario: Tag solo presente en un private ajeno
- **WHEN** un miembro autenticado distinto del autor solicita `/tags/salud` y la única asociación de esa tag es un post `private` de otra persona
- **THEN** el sistema responde igual que ante una tag inexistente y no revela que la tag existe

#### Scenario: Tag huerfana tras borrar el último post visible
- **WHEN** el autor borra el único post visible que tenía la tag `temporal` y un miembro autenticado solicita `/tags/temporal`
- **THEN** el sistema responde con la página de no encontrado

### Requirement: Persistencia indexable y borrado sin recortar el catálogo
El sistema SHALL persistir cada tag una sola vez en un catálogo identificado por su nombre normalizado único, y SHALL asociar posts y tags mediante un vínculo indexable. Al borrar un post, el sistema SHALL eliminar los vínculos de ese post y MUST NOT exigir comprobar cuántos posts siguen usando cada tag. El catálogo de tags MAY conservar nombres huérfanos. Reutilizar una tag huérfana SHALL asociarla de nuevo por el mismo nombre normalizado.

#### Scenario: Dos posts reutilizan la misma tag
- **WHEN** dos posts visibles del mismo u otro autor se guardan con la tag `berlin`
- **THEN** ambos quedan asociados a esa misma tag y `/tags/berlin` lista los dos posts visibles

#### Scenario: Borrar un post no impide conservar una tag compartida
- **WHEN** el autor borra un post que compartía la tag `berlin` con otro post visible
- **THEN** el post borrado desaparece y `/tags/berlin` sigue listando el otro post visible

#### Scenario: Reutilizar una tag cuyo post ya se borró
- **WHEN** el autor crea un post nuevo con la tag `berlin` después de haber borrado el único post anterior que la usaba
- **THEN** el post nuevo queda asociado a `berlin` y `/tags/berlin` muestra ese post si es visible para el lector
