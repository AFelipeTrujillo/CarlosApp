# Tasks

## 1. Dominio y normalización

- [x] 1.1 Añadir en `domain/` la normalización de un campo de tags separado por comas a kebab-case (minúsculas, `#` inicial opcional, espacios y `_` a `-`, letras Unicode y dígitos, vacíos y duplicados fuera) y verificar con tests de dominio que `Fin de Semana` queda `fin-de-semana`, que `#Berlin` y `berlin` coinciden, y que `viajes, , #viajes, ###` produce solo `viajes`
- [x] 1.2 Extender `Post` con `Tags []string` ya normalizados y declarar en el puerto de persistencia las operaciones para guardar vínculos y listar posts visibles por tag, y verificar que `domain` sigue compilando sin importar `infrastructure`
- [x] 1.3 Cubrir con tests de dominio que una pieza con marcado HTML o un manejador de eventos no sobrevive como tag usable, y verificar que el resultado es vacío o un nombre kebab-case sin `<`, `>` ni atributos

## 2. Persistencia SQLite

- [x] 2.1 Añadir a `schema.sql` las tablas `tags` (`name` único) y `post_tags` (clave `post_id, tag_id`, índice por `tag_id`, borrado de vínculos al borrar el post) y verificar con un test que `ApplySchema` crea esas tablas sobre una base vacía y sobre una base que ya tenía `users` y `posts`
- [x] 2.2 Escribir queries sqlc para asegurar una tag por nombre, sustituir los vínculos de un post, cargar tags de posts y listar posts visibles de una tag con el predicado `visibility = 'family' OR (visibility = 'private' AND author_id = ?)`, generar el código y verificar que `sqlc generate` termina sin error
- [x] 2.3 Implementar en el repositorio el alta, la edición y el borrado de vínculos sin borrar filas de `tags`, y verificar con tests de repositorio que dos posts reutilizan `berlin`, que borrar un post deja la tag si otro post la usa, y que el listado por tag no devuelve posts `private` ajenos

## 3. Servicio de posts y tags

- [x] 3.1 Extender creación y edición para aceptar el campo de tags, ignorar `author_id` del cliente y persistir las tags normalizadas, y verificar con tests de servicio (fakes en memoria) que un post sin tags sigue siendo válido y que al editar quedan solo las tags del nuevo campo
- [x] 3.2 Implementar el listado por tag con la regla `family` o `private` del autor, devolviendo no encontrado si no hay ningún post visible, y verificar tests para autor, otro miembro y `admin` no autor
- [x] 3.3 Verificar con tests de servicio que otro miembro no puede cambiar las tags de un post ajeno y que, tras borrar el único post visible de una tag, un listado posterior de esa tag responde como no encontrado

## 4. HTTP y plantillas

- [x] 4.1 Añadir el campo de tags al editor de alta y edición, mostrar hashtags enlazados en feed y detalle, y registrar `GET /tags/{name}` detrás de sesión, y verificar que un usuario autenticado puede crear un post con `viajes, 2026, berlin` y ver `#berlin` enlazado a `/tags/berlin`
- [x] 4.2 Reutilizar la página de no encontrado cuando la tag no tiene posts visibles, y verificar con tests HTTP que `/tags/no-existe` y `/tags/salud` (solo `private` ajeno) responden igual, sin títulos ocultos
- [x] 4.3 Cubrir con tests HTTP que un visitante sin sesión no recibe la página de tag, que `/tags/Berlin` muestra los mismos posts visibles que `/tags/berlin`, y que un campo de tags con intento XSS no deja marcado peligroso en el HTML servido

## 5. Comprobación de integración

- [x] 5.1 Ejecutar `go test ./...` y verificar que todos los tests de dominio, servicio, repositorio y HTTP pasan, incluidos los de visibilidad ya existentes
- [x] 5.2 Arrancar la app con dos usuarios, crear un post `family` con tags y un `private` con otra tag, y verificar en el navegador o con peticiones HTTP que el segundo usuario abre `/tags/berlin`, no ve el diario ajeno en su tag, y que una tag solo privada ajena responde como no encontrado
